// Package config lee la configuración de arranque de la fase 2 (F2-J01, F2-J12).
//
// Responsabilidad: direcciones, lista de bordes (de largo N), número de
// clientes (M), TTL, STALE_LIMIT, capacidad, plazo y carpetas. Es el
// «arranque estático»: la lista de miembros está escrita aquí, nadie la
// descubre. No hace: no abre sockets y no deja escrito cuántos bordes hay.
// Variables de entorno P20_TTL, P20_STALE_LIMIT (segundos) y P20_CAPACIDAD
// acortan una corrida, como en la fase 1 (README).
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Borde es un nodo borde de la lista estática.
type Borde struct {
	Nombre string `json:"nombre"`
	// Direccion: donde el lector abre GET /<recurso> (net/http, IP literal).
	Direccion string `json:"direccion"`
	// Canal: donde el origen le manda avisos, por transporte (IP literal).
	Canal string `json:"canal"`
}

// Config es la configuración completa.
type Config struct {
	OrigenHTTP  string  `json:"origen_http"`  // publicar (PUT/DELETE) y GET, net/http
	OrigenCanal string  `json:"origen_canal"` // bordes → origen, por transporte
	Bordes      []Borde `json:"bordes"`
	Clientes    int     `json:"clientes"`
	TTL         float64 `json:"ttl_segundos"`
	StaleLimit  float64 `json:"stale_limit_segundos"`
	Capacidad   int     `json:"capacidad"` // copias por borde; 0 queda en 2
	Expulsion   string  `json:"expulsion"` // solo LRU; FIFO no entra
	Timeout     float64 `json:"timeout_segundos"`
	EvitarBorde float64 `json:"evitar_borde_segundos"`
	Cifrado     bool    `json:"cifrado"`
	Contenido   string  `json:"contenido"`
	Logs        string  `json:"logs"`
}

// Cargar lee el JSON, aplica P20_TTL, P20_STALE_LIMIT y P20_CAPACIDAD, y valida.
// Entra: la ruta del archivo. Sale: la configuración o un error.
// Capacidad vacía queda en 2. Expulsión vacía queda en LRU.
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
		c.Capacidad = 2
	}
	if c.Expulsion == "" {
		c.Expulsion = "LRU"
	}
	return &c, c.Validar()
}

// Validar comprueba lo mínimo para arrancar. Cifrado sigue en false hasta
// que las fases 2 y 3 estén verdes (schedule.md).
func (c *Config) Validar() error {
	switch {
	case c.Cifrado:
		return errors.New("cifrado=true todavía no está implementado")
	case len(c.Bordes) == 0:
		return errors.New("hace falta al menos un borde")
	case c.Timeout <= 0:
		return errors.New("timeout_segundos tiene que ser mayor que cero")
	case c.OrigenHTTP == "" || c.OrigenCanal == "":
		return errors.New("faltan las direcciones del origen")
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

// Plazo es el timeout de un intento hacia otro nodo.
func (c *Config) Plazo() time.Duration { return segundos(c.Timeout) }

// ParaTTL, ParaStale y ParaEvitar devuelven los tiempos como Duration.
func (c *Config) ParaTTL() time.Duration    { return segundos(c.TTL) }
func (c *Config) ParaStale() time.Duration  { return segundos(c.StaleLimit) }
func (c *Config) ParaEvitar() time.Duration { return segundos(c.EvitarBorde) }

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
