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
// `origenes` (1 ene, dos fallos) es el grupo de orígenes: con esa lista el
// escritor se decide por sucesión y el nodo pegado al origen prueba uno
// por uno. `salto_al_origen` deja que el borde pida al origen si la
// intermedia calla. Sin esas dos claves todo sigue como antes.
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
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Roles con los que un nodo se anuncia en el directorio.
//
// Entra: no aplica. Sale: la palabra que viaja en el latido.
// Si el otro nodo no contesta: no aplica; son solo nombres.
const (
	RolPrimario   = "primario"
	RolRespaldo   = "respaldo"
	RolBorde      = "borde"
	RolIntermedia = "intermedia"
)

// Directorio es un registro de nodos vivos. Su dirección es la única que
// todos tienen que conocer de antemano.
//
// Entra: no aplica; lo lee Cargar.
// Sale: nombre, canal y dns (IP literal y puerto); dns vacía, ese
// directorio no contesta DNS.
// Si el otro nodo no contesta: no aplica; este tipo no llama a nadie.
type Directorio struct {
	Nombre string `json:"nombre"`
	Canal  string `json:"canal"`
	DNS    string `json:"dns"`
}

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

// Origen es un nodo del grupo de orígenes (`origenes`). El primero de la
// lista es quien asume primero; los demás lo siguen en ese orden.
//
// Entra: no aplica; lo lee Cargar.
// Sale: nombre, puerto net/http (vacío: no lo abre), canal y carpeta.
// Si el otro nodo no contesta: no aplica; este tipo no llama a nadie.
type Origen struct {
	Nombre    string `json:"nombre"`
	HTTP      string `json:"http"`
	Canal     string `json:"canal"`
	Contenido string `json:"contenido"`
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

	// Grupo de orígenes (dos fallos, 1 ene). Con esta lista el escritor no
	// es fijo: asume el primero de la lista que esté vivo (fase2/origen,
	// sucesion.go). origen_http y origen_canal, si vienen vacías, quedan en
	// las del primero. Vacía: un primario y, si acaso, un respaldo que no
	// publica, como hasta el 1 ene.
	Origenes []Origen `json:"origenes"`
	// SaltoAlOrigen: con jerarquia, si la intermedia calla el borde pide al
	// origen, y el origen avisa a los bordes si la intermedia no recibió el
	// aviso. En false, el borde no salta (decisión del 17 dic).
	SaltoAlOrigen bool `json:"salto_al_origen"`

	// Directorios: vacía, los nodos usan las direcciones de este archivo. Con
	// al menos uno, a los demás nodos se los encuentra por su nombre o su rol
	// en el directorio, y de aquí cada proceso lee solo dónde escucha él.
	Directorios []Directorio `json:"directorios"`
	Latido      float64      `json:"latido_segundos"` // 0 queda en 2; la concesión son 3

	// DNS de la CDN (F2-S19). Un registro A no lleva puerto: todos los bordes
	// que se dan por DNS atienden al lector en puerto_lector.
	CDN          string `json:"nombre_cdn"`    // vacía queda en cdn.ejemplo.com
	PuertoLector int    `json:"puerto_lector"` // 0 queda en 80
	RedBits      int    `json:"red_bits"`      // bits que hacen una misma red; 0 queda en 24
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
	if len(c.Origenes) > 0 {
		if c.OrigenHTTP == "" {
			c.OrigenHTTP = c.Origenes[0].HTTP
		}
		if c.OrigenCanal == "" {
			c.OrigenCanal = c.Origenes[0].Canal
		}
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
	case len(c.Bordes) == 0 && len(c.Directorios) == 0:
		return errors.New("hace falta al menos un borde")
	case c.Timeout <= 0:
		return errors.New("timeout_segundos tiene que ser mayor que cero")
	case c.VentanaPrimario < 0:
		return errors.New("ventana_primario_segundos no puede ser negativa")
	case c.PuertoLector < 0 || c.PuertoLector > 65535:
		return errors.New("puerto_lector tiene que ser un puerto")
	case c.RedBits < 0 || c.RedBits > 32:
		return errors.New("red_bits va de 1 a 32")
	case c.Latido < 0:
		return errors.New("latido_segundos no puede ser negativo")
	case (c.OrigenHTTP == "" || c.OrigenCanal == "") && len(c.Directorios) == 0:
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
		if !ipLiteral(b.Direccion) || !ipLiteral(b.Canal) {
			return fmt.Errorf("borde %q: direccion y canal son IP literal y puerto", b.Nombre)
		}
	}
	// Ninguna dirección es un nombre: si lo fuera, el resolver de la
	// biblioteca elegiría la IP y no este código.
	for campo, dir := range map[string]string{
		"origen_http": c.OrigenHTTP, "origen_canal": c.OrigenCanal, "siguiente": c.Siguiente,
		"respaldo": c.Respaldo, "respaldo_http": c.RespaldoHTTP,
	} {
		if dir != "" && !ipLiteral(dir) {
			return fmt.Errorf("%s tiene que ser IP literal y puerto: %q", campo, dir)
		}
	}
	for _, o := range c.Origenes {
		if o.Nombre == "" || vistos[o.Nombre] || !ipLiteral(o.Canal) || (o.HTTP != "" && !ipLiteral(o.HTTP)) {
			return fmt.Errorf("origen mal definido o repetido: %q (canal y http son IP literal y puerto)", o.Nombre)
		}
		vistos[o.Nombre] = true
	}
	if len(c.Origenes) > 0 && c.Respaldo != "" {
		return errors.New("origenes y respaldo no van juntos: con origenes, los respaldos son los demás de la lista")
	}
	if c.RespaldoHTTP != "" && c.Respaldo == "" {
		return errors.New("respaldo_http pide también respaldo, que es su canal")
	}
	for _, d := range c.Directorios {
		if _, err := netip.ParseAddrPort(d.Canal); d.Nombre == "" || err != nil || vistos[d.Nombre] {
			return fmt.Errorf("directorio mal definido o repetido: %q en %q", d.Nombre, d.Canal)
		}
		vistos[d.Nombre] = true
		if d.DNS != "" {
			if _, err := netip.ParseAddrPort(d.DNS); err != nil {
				return fmt.Errorf("dns de %q mal definido: %q", d.Nombre, d.DNS)
			}
		}
	}
	return nil
}

// ParaRespaldo copia la configuración para el proceso del respaldo.
//
// Entra: nada. Sale: una copia cuyo Contenido es respaldo_contenido (si no
// está vacía). Error si no hay canal del respaldo, o si el respaldo tiene
// la misma IP que el primario y quedaría escribiendo en la misma carpeta:
// contenido/ no se comparte entre los dos procesos.
// Si el otro nodo no contesta: no aplica.
func (c *Config) ParaRespaldo() (*Config, error) {
	if c.Respaldo == "" {
		return nil, errors.New("el rol respaldo pide la dirección respaldo")
	}
	cp := *c
	if c.RespaldoContenido != "" {
		cp.Contenido = c.RespaldoContenido
	}
	if mismoHost(c.Respaldo, c.OrigenCanal) && filepath.Clean(cp.Contenido) == filepath.Clean(c.Contenido) {
		return nil, errors.New("primario y respaldo están en la misma máquina: respaldo_contenido tiene que ser otra carpeta")
	}
	return &cp, nil
}

// VariosOrigenes dice si la configuración trae el grupo `origenes`.
//
// Entra: nada. Sale: true si el escritor se decide por sucesión.
// Si el otro nodo no contesta: no aplica.
func (c *Config) VariosOrigenes() bool { return len(c.Origenes) > 0 }

// ParaOrigen copia la configuración para un nodo del grupo `origenes`.
//
// Entra: el nombre del nodo. Sale: una copia cuyo Contenido es la carpeta de
// ese nodo (si la trae), su fila y su posición en la lista. Error si el
// nombre no está, o si dos orígenes de la misma máquina quedarían
// escribiendo en la misma carpeta.
// Si el otro nodo no contesta: no aplica.
func (c *Config) ParaOrigen(nombre string) (*Config, Origen, int, error) {
	pos := -1
	for i, o := range c.Origenes {
		if o.Nombre == nombre {
			pos = i
		}
	}
	if pos < 0 {
		return nil, Origen{}, 0, fmt.Errorf("no está %q en la lista de orígenes", nombre)
	}
	yo := c.Origenes[pos]
	cp := *c
	if yo.Contenido != "" {
		cp.Contenido = yo.Contenido
	}
	for i, o := range c.Origenes {
		carpeta := o.Contenido
		if carpeta == "" {
			carpeta = c.Contenido
		}
		if i != pos && mismoHost(o.Canal, yo.Canal) && filepath.Clean(carpeta) == filepath.Clean(cp.Contenido) {
			return nil, Origen{}, 0, fmt.Errorf("%s y %s están en la misma máquina: cada uno necesita su carpeta en `contenido`", yo.Nombre, o.Nombre)
		}
	}
	return &cp, yo, pos, nil
}

// VentanaSucesion es cuánto tiene que durar el silencio del primario para
// que otro origen asuma: una concesión, lo mismo que tarda un directorio en
// retirarlo.
//
// Entra: nada. Sale: tres latidos.
// Si el otro nodo no contesta: pasada esta, el siguiente de la lista asume.
func (c *Config) VentanaSucesion() time.Duration { return c.Concesion() }

// ipLiteral dice si dir es IP y puerto, sin nombre que resolver.
func ipLiteral(dir string) bool {
	_, err := netip.ParseAddrPort(dir)
	return err == nil
}

// mismoHost dice si dos direcciones tienen la misma IP.
func mismoHost(a, b string) bool {
	x, errA := netip.ParseAddrPort(a)
	y, errB := netip.ParseAddrPort(b)
	return errA == nil && errB == nil && x.Addr() == y.Addr()
}

// Plazo es el timeout de un intento hacia otro nodo.
//
// Entra: nada. Sale: timeout_segundos como Duration.
// Si el otro nodo no contesta: no aplica; el plazo lo usa quien llama.
func (c *Config) Plazo() time.Duration { return segundos(c.Timeout) }

// CadaLatido es cada cuánto late un nodo. Vacía, 2 s.
//
// Entra: nada. Sale: latido_segundos como Duration.
// Si el otro nodo no contesta: no aplica.
func (c *Config) CadaLatido() time.Duration {
	if c.Latido <= 0 {
		return 2 * time.Second
	}
	return segundos(c.Latido)
}

// Concesion es cuánto vale un latido: tres. Perder dos no retira a nadie.
//
// Entra: nada. Sale: la duración.
// Si el otro nodo no contesta: pasada esta, el directorio lo retira.
func (c *Config) Concesion() time.Duration { return 3 * c.CadaLatido() }

// NombreCDN es el nombre que contesta el DNS, en minúsculas.
//
// Entra: nada. Sale: nombre_cdn, o cdn.ejemplo.com.
// Si el otro nodo no contesta: no aplica.
func (c *Config) NombreCDN() string {
	if c.CDN == "" {
		return "cdn.ejemplo.com"
	}
	return strings.ToLower(strings.TrimSuffix(c.CDN, "."))
}

// PuertoDelLector es el puerto de los bordes que se dan por DNS.
//
// Entra: nada. Sale: puerto_lector, u 80.
// Si el otro nodo no contesta: no aplica.
func (c *Config) PuertoDelLector() uint16 {
	if c.PuertoLector <= 0 {
		return 80
	}
	return uint16(c.PuertoLector)
}

// BitsDeRed es cuántos bits comparten dos IP de la misma red (ciudad).
//
// Entra: nada. Sale: red_bits, o 24.
// Si el otro nodo no contesta: no aplica.
func (c *Config) BitsDeRed() int {
	if c.RedBits <= 0 {
		return 24
	}
	return c.RedBits
}

// margenPlazo es lo que un nivel espera de más sobre el de abajo: un
// cuarto del plazo de un intento (0,5 s con 2 s).
func (c *Config) margenPlazo() time.Duration { return c.Plazo() / 4 }

// esperaPegado es lo que tarda en decidir el nodo pegado al origen si
// nadie contesta: un intento al primario y, si hay respaldo, otro a él.
// Con directorios el respaldo puede aparecer en cualquier momento: se cuenta.
// Con el grupo `origenes` es un intento por cada origen de la lista.
func (c *Config) esperaPegado() time.Duration {
	if n := len(c.Origenes); n > 0 {
		return time.Duration(n) * c.Plazo()
	}
	if c.Respaldo != "" || len(c.Directorios) > 0 {
		return 2 * c.Plazo()
	}
	return c.Plazo()
}

// PlazoArriba es cuánto espera este nodo a su siguiente. Si es la
// intermedia, ella puede gastar sus propios intentos antes de contestar:
// se espera eso más el margen. Si es el origen, un intento.
//
// Entra: nada. Sale: el plazo del GET hacia arriba.
// Si el otro nodo no contesta: es el tiempo que se le da antes de timeout.
func (c *Config) PlazoArriba() time.Duration {
	if c.DetrasDeIntermedia() {
		return c.esperaPegado() + c.margenPlazo()
	}
	return c.Plazo()
}

// DetrasDeIntermedia dice si lo que este nodo tiene arriba es la intermedia.
//
// Entra: nada; se llama sobre ParaBorde o ParaIntermedia. Sale: true o false.
// Si el otro nodo no contesta: no aplica.
func (c *Config) DetrasDeIntermedia() bool {
	return c.Intermedia.Canal != "" && c.HaciaArriba() == c.Intermedia.Canal
}

// PlazoCliente es cuánto espera el cliente a un borde. Es mayor que lo que
// el borde gasta en decidir: si fueran iguales, el cliente se iría justo
// antes de recibir sirve_obsoleta.
//
// Entra: nada. Sale: el plazo del GET del cliente.
// Si el otro nodo no contesta: es el tiempo que se le da antes de timeout.
func (c *Config) PlazoCliente() time.Duration {
	if c.Jerarquia {
		espera := c.ParaBorde().PlazoArriba()
		if c.SaltoAlOrigen {
			// La intermedia calló y el borde gasta después sus propios intentos.
			espera += c.esperaPegado()
		}
		return espera + c.margenPlazo()
	}
	return c.esperaPegado() + c.margenPlazo()
}

// PlazoAviso es cuánto espera el origen a quien avisa. La intermedia
// reenvía el aviso a sus bordes, con un intento cada uno, antes de contestar.
//
// Entra: nada. Sale: el plazo del POST /_invalidar del origen.
// Si el otro nodo no contesta: es el tiempo que se le da antes de timeout.
func (c *Config) PlazoAviso() time.Duration {
	if c.Jerarquia {
		return c.Plazo() + c.margenPlazo()
	}
	return c.Plazo()
}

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
