// Package config lee la configuración de arranque de la fase 2 (F2-J01, F2-J12, F2-R06, F2-R15, F2-R17, F2-R22, F2-R23, F2-R24).
//
// Responsabilidad: direcciones, lista de bordes (de largo N), número de
// clientes (M), TTL, STALE_LIMIT, ttl de la marca de ausencia, capacidad,
// plazo, carpetas, `siguiente`, `respaldo`, `ventana_primario_segundos` y
// `volumen`. Es el «arranque estático»: la lista de miembros está escrita
// aquí, nadie la descubre. Cada caché pide a `siguiente`. `siguiente`
// vacía, en una caché, cae en `origen_canal` para la corrida plana.
// `respaldo` lo lee solo el nodo pegado al origen; este paquete no elige
// entre los dos. `ventana_primario_segundos` vacía queda igual que el
// plazo. `stale_limit_segundos` vacía queda en 60. `volumen` vacía
// quiere decir que el nodo arranca sin copias.
// No hace: no abre sockets y no deja escrito cuántos bordes hay.
// Variables de entorno P20_TTL, P20_STALE_LIMIT (segundos) y P20_CAPACIDAD
// acortan una corrida, como en la fase 1 (README). P20_ESCUCHA, si es una
// IP literal, cambia solo el host donde este proceso abre el socket.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strconv"
	"time"
)

// Borde es un nodo borde de la lista estática.
//
// Entra: no aplica; lo lee Cargar.
// Sale: nombre, dirección del lector y canal de avisos.
// Si el otro nodo no contesta: no aplica; este tipo no llama a nadie.
type Borde struct {
	Nombre string `json:"nombre"`
	// Direccion: donde el lector abre GET /<recurso> (net/http, IP literal).
	Direccion string `json:"direccion"`
	// Canal: donde el origen le manda avisos, por transporte (IP literal).
	Canal string `json:"canal"`
}

// Intermedia es la caché de un paquete. No atiende clientes.
// Canal: ahí entran el GET de los bordes y el aviso del origen.
// Siguiente: a quién le pide ella; vacía usa origen_canal.
//
// Entra: no aplica; lo lee Cargar.
// Sale: nombre, canal y siguiente.
// Si el otro nodo no contesta: no aplica.
type Intermedia struct {
	Nombre    string `json:"nombre"`
	Canal     string `json:"canal"`
	Siguiente string `json:"siguiente"`
}

// Config es la configuración completa.
//
// Entra: no aplica; la arma Cargar.
// Sale: direcciones, lista de bordes, plazos y carpetas.
// Si el otro nodo no contesta: no aplica; este tipo no llama a nadie.
type Config struct {
	OrigenHTTP      string     `json:"origen_http"`               // publicar (PUT/DELETE) y GET, net/http
	OrigenCanal     string     `json:"origen_canal"`              // canal del origen, por transporte
	Siguiente       string     `json:"siguiente"`                 // a quién pide el borde; vacía usa origen_canal
	Respaldo        string     `json:"respaldo"`                  // par del primario; lo usa F2-R17
	VentanaPrimario float64    `json:"ventana_primario_segundos"` // 0 queda igual que el plazo
	Jerarquia       bool       `json:"jerarquia"`                 // true: el borde pide a la intermedia
	Intermedia      Intermedia `json:"intermedia"`
	Bordes          []Borde    `json:"bordes"`
	Clientes        int        `json:"clientes"`
	TTL             float64    `json:"ttl_segundos"`
	StaleLimit      float64    `json:"stale_limit_segundos"`
	TTLAusencia     float64    `json:"ttl_ausencia_segundos"` // 404 recordado; 0 queda en 10
	Capacidad       int        `json:"capacidad"`             // bytes por caché; 0 queda en 160
	Expulsion       string     `json:"expulsion"`             // solo LRU; FIFO no entra
	Timeout         float64    `json:"timeout_segundos"`
	EvitarBorde     float64    `json:"evitar_borde_segundos"`
	Cifrado         bool       `json:"cifrado"`
	Contenido       string     `json:"contenido"`
	Logs            string     `json:"logs"`
	Volumen         string     `json:"volumen"` // carpeta del mapa; vacía arranca vacío

	// Proceso del respaldo (F2-S22). Respaldo, arriba, es su canal: lo usan
	// F2-R17 y la réplica de F2-S23. RespaldoHTTP: donde atiende GET por
	// net/http (vacía: no abre ese puerto). RespaldoContenido: su carpeta;
	// vacía usa contenido (en Docker cada contenedor monta la suya).
	RespaldoHTTP      string `json:"respaldo_http"`
	RespaldoContenido string `json:"respaldo_contenido"`
}

// Cargar lee el JSON, aplica P20_TTL, P20_STALE_LIMIT y P20_CAPACIDAD, y valida.
//
// Entra: la ruta del archivo. Sale: la configuración o un error.
// Capacidad vacía queda en 160 bytes. Expulsión vacía queda en LRU.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func Cargar(ruta string) (*Config, error) {
	b, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	if v, ok := entorno("P20_TTL"); ok {
		c.TTL = v
	}
	if v, ok := entorno("P20_STALE_LIMIT"); ok {
		c.StaleLimit = v
	}
	if v, ok := entornoEntero("P20_CAPACIDAD"); ok {
		c.Capacidad = v
	}
	if c.Capacidad == 0 {
		c.Capacidad = 160
	}
	if c.TTLAusencia == 0 {
		c.TTLAusencia = 10
	}
	if c.StaleLimit == 0 {
		c.StaleLimit = 60
	}
	if c.VentanaPrimario == 0 {
		c.VentanaPrimario = c.Timeout
	}
	if c.Expulsion == "" {
		c.Expulsion = "LRU"
	}
	return &c, c.Validar()
}

// Validar comprueba lo mínimo para arrancar. Cifrado sigue en false hasta
// que las fases 2 y 3 estén verdes (schedule.md).
//
// Entra: nada. Sale: nil, o el error que impide arrancar.
// Si el otro nodo no contesta: no aplica.
func (c *Config) Validar() error {
	switch {
	case c.Cifrado:
		return errors.New("cifrado=true todavía no está implementado")
	case len(c.Bordes) == 0:
		return errors.New("hace falta al menos un borde")
	case c.Timeout <= 0:
		return errors.New("timeout_segundos tiene que ser mayor que cero")
	case c.VentanaPrimario < 0:
		return errors.New("ventana_primario_segundos no puede ser negativa")
	case c.OrigenHTTP == "" || c.OrigenCanal == "":
		return errors.New("faltan las direcciones del origen")
	case c.Jerarquia && (c.Intermedia.Nombre == "" || c.Intermedia.Canal == ""):
		return errors.New("jerarquia pide nombre y canal de la intermedia")
	case c.Capacidad < 1:
		return errors.New("capacidad tiene que ser al menos 1")
	case c.Expulsion != "LRU":
		return errors.New("la política de expulsión es LRU; FIFO no entra mientras el núcleo no esté verde")
	}
	vistos := map[string]bool{}
	for _, b := range c.Bordes {
		if b.Nombre == "" || b.Direccion == "" || b.Canal == "" || vistos[b.Nombre] {
			return fmt.Errorf("borde mal definido o repetido: %q", b.Nombre)
		}
		vistos[b.Nombre] = true
	}
	return nil
}

// ParaRespaldo copia la configuración para el proceso del respaldo.
//
// Entra: nada. Sale: una copia cuyo Contenido es respaldo_contenido (si no
// está vacía). Error si no hay canal del respaldo.
// Si el otro nodo no contesta: no aplica.
func (c *Config) ParaRespaldo() (*Config, error) {
	if c.Respaldo == "" {
		return nil, errors.New("el rol respaldo pide la dirección respaldo")
	}
	cp := *c
	if c.RespaldoContenido != "" {
		cp.Contenido = c.RespaldoContenido
	}
	return &cp, nil
}

// Plazo es el timeout de un intento hacia otro nodo.
//
// Entra: nada. Sale: timeout_segundos como Duration.
// Si el otro nodo no contesta: no aplica; el plazo lo usa quien llama.
func (c *Config) Plazo() time.Duration { return segundos(c.Timeout) }

// DireccionEscucha es la IP y el puerto donde este proceso abre el socket.
//
// Entra: una dirección "ip:puerto" de la configuración.
// Sale: esa misma dirección, o "P20_ESCUCHA:puerto" si esa variable es
// una IP literal. En Docker vale 0.0.0.0: así el puerto publicado llega
// al proceso. Quien marca a otro nodo sigue usando la IP de la
// configuración, no esta dirección de escucha.
// Si el otro nodo no contesta: no aplica.
func DireccionEscucha(dir string) string {
	host := os.Getenv("P20_ESCUCHA")
	if host == "" {
		return dir
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.IsValid() {
		return dir
	}
	_, puerto, err := net.SplitHostPort(dir)
	if err != nil || puerto == "" {
		return dir
	}
	return net.JoinHostPort(ip.String(), puerto)
}

// HaciaArriba es la dirección a la que esta caché hace el GET.
//
// Entra: nada; lee siguiente y, si está vacía, origen_canal.
// Sale: una IP literal, o vacío si no hay ninguna de las dos.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func (c *Config) HaciaArriba() string {
	if c.Siguiente != "" {
		return c.Siguiente
	}
	return c.OrigenCanal
}

// SiguienteDelBorde es a quién pide un borde.
//
// Entra: nada. Sale: el canal de la intermedia si jerarquia, si no HaciaArriba.
// Si el otro nodo no contesta: no aplica.
func (c *Config) SiguienteDelBorde() string {
	if c.Jerarquia && c.Intermedia.Canal != "" {
		return c.Intermedia.Canal
	}
	return c.HaciaArriba()
}

// SiguienteDeIntermedia es a quién pide la intermedia.
//
// Entra: nada. Sale: intermedia.siguiente, o origen_canal si esa está vacía.
// Si el otro nodo no contesta: no aplica.
func (c *Config) SiguienteDeIntermedia() string {
	if c.Intermedia.Siguiente != "" {
		return c.Intermedia.Siguiente
	}
	return c.OrigenCanal
}

// DestinosAviso es a quién avisa el origen.
//
// Entra: nada. Sale: la intermedia sola si jerarquia; si no, la lista de bordes.
// Si el otro nodo no contesta: no aplica; el aviso lo manda el origen.
func (c *Config) DestinosAviso() []Borde {
	if c.Jerarquia && c.Intermedia.Canal != "" {
		nombre := c.Intermedia.Nombre
		if nombre == "" {
			nombre = "intermedia"
		}
		return []Borde{{Nombre: nombre, Canal: c.Intermedia.Canal}}
	}
	return c.Bordes
}

// ParaBorde copia la configuración con siguiente ya resuelta para un borde.
//
// Entra: nada. Sale: una copia; el original no se toca.
// Si el otro nodo no contesta: no aplica.
func (c *Config) ParaBorde() *Config {
	cp := *c
	cp.Siguiente = c.SiguienteDelBorde()
	return &cp
}

// ParaIntermedia copia la configuración con siguiente ya resuelta para la intermedia.
//
// Entra: nada. Sale: una copia; el original no se toca.
// Si el otro nodo no contesta: no aplica.
func (c *Config) ParaIntermedia() *Config {
	cp := *c
	cp.Siguiente = c.SiguienteDeIntermedia()
	return &cp
}

// ParaTTL devuelve el TTL como Duration.
//
// Entra: nada. Sale: ttl_segundos.
// Si el otro nodo no contesta: no aplica.
func (c *Config) ParaTTL() time.Duration { return segundos(c.TTL) }

// ParaStale devuelve STALE_LIMIT como Duration. Vacía o ≤0, 60 s.
//
// Entra: nada. Sale: el límite.
// Si el otro nodo no contesta: no aplica.
func (c *Config) ParaStale() time.Duration {
	if c.StaleLimit <= 0 {
		return 60 * time.Second
	}
	return segundos(c.StaleLimit)
}

// ParaEvitar devuelve cuánto se aparta un borde que no contestó.
//
// Entra: nada. Sale: evitar_borde_segundos.
// Si el otro nodo no contesta: no aplica.
func (c *Config) ParaEvitar() time.Duration { return segundos(c.EvitarBorde) }

// ParaTTLAusencia devuelve cuánto se recuerda un 404. Vacía o ≤0, 10 s.
//
// Entra: nada. Sale: ese plazo.
// Si el otro nodo no contesta: no aplica.
func (c *Config) ParaTTLAusencia() time.Duration {
	if c.TTLAusencia <= 0 {
		return 10 * time.Second
	}
	return segundos(c.TTLAusencia)
}

// ParaVentanaPrimario es cuánto se aparta al primario tras un timeout o
// un nodo_caido. Vacía, vale lo mismo que el plazo.
//
// Entra: nada. Sale: esa duración.
// Si el otro nodo no contesta: no aplica.
func (c *Config) ParaVentanaPrimario() time.Duration {
	if c.VentanaPrimario <= 0 {
		return c.Plazo()
	}
	return segundos(c.VentanaPrimario)
}

func segundos(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

func entorno(nombre string) (float64, bool) {
	s := os.Getenv(nombre)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil && v > 0
}

func entornoEntero(nombre string) (int, bool) {
	s := os.Getenv(nombre)
	if s == "" {
		return 0, false
	}
	v, err := strconv.Atoi(s)
	return v, err == nil && v > 0
}
