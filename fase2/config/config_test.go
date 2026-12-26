// Pruebas de la configuración: valores por defecto, jerarquía, escucha y
// variables P20_*. No abren sockets ni leen el JSON de una corrida real
// más allá de lo que cada prueba escribe.
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func escribir(t *testing.T, cuerpo string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(ruta, []byte(cuerpo), 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta
}

const base = `{
  "origen_http": "127.0.0.1:8000",
  "origen_canal": "127.0.0.1:8100",
  "bordes": [{"nombre": "borde-1", "direccion": "127.0.0.1:8001", "canal": "127.0.0.1:8101"}],
  "timeout_segundos": 1
}`

// Sin capacidad ni política, el arranque queda en 160 bytes y LRU.
func TestCapacidadYPoliticaPorDefecto(t *testing.T) {
	c, err := Cargar(escribir(t, base))
	if err != nil {
		t.Fatal(err)
	}
	if c.Capacidad != 160 || c.Expulsion != "LRU" || c.TTLAusencia != 10 || c.Volumen != "" || c.StaleLimit != 60 {
		t.Fatalf("capacidad=%d expulsion=%s ttl_ausencia=%v volumen=%q stale=%v", c.Capacidad, c.Expulsion, c.TTLAusencia, c.Volumen, c.StaleLimit)
	}
	if c.VentanaPrimario != 1 {
		t.Fatalf("ventana_primario=%v; sin la clave tiene que quedar igual que el plazo", c.VentanaPrimario)
	}
}

// P20_CAPACIDAD cambia el tope sin tocar el archivo.
func TestP20Capacidad(t *testing.T) {
	t.Setenv("P20_CAPACIDAD", "4")
	c, err := Cargar(escribir(t, base))
	if err != nil {
		t.Fatal(err)
	}
	if c.Capacidad != 4 {
		t.Fatalf("capacidad=%d", c.Capacidad)
	}
}

// FIFO no entra: el núcleo de la fase 2 no está verde.
func TestFIFONoEntra(t *testing.T) {
	cuerpo := strings.Replace(base, `"timeout_segundos": 1`, `"timeout_segundos": 1, "capacidad": 2, "expulsion": "FIFO"`, 1)
	if _, err := Cargar(escribir(t, cuerpo)); err == nil {
		t.Fatal("FIFO tenía que rechazarse")
	}
}

// Sin siguiente, el borde pide a origen_canal. Con jerarquia, pide a la intermedia.
func TestSiguienteYJerarquia(t *testing.T) {
	c, err := Cargar(escribir(t, base))
	if err != nil {
		t.Fatal(err)
	}
	if c.HaciaArriba() != "127.0.0.1:8100" || c.SiguienteDelBorde() != "127.0.0.1:8100" {
		t.Fatalf("plana: hacia=%s borde=%s", c.HaciaArriba(), c.SiguienteDelBorde())
	}
	if len(c.DestinosAviso()) != 1 || c.DestinosAviso()[0].Nombre != "borde-1" {
		t.Fatalf("aviso plano: %+v", c.DestinosAviso())
	}

	cuerpo := strings.Replace(base, `"timeout_segundos": 1`, `"timeout_segundos": 1, "siguiente": "127.0.0.1:8100", "respaldo": "", "jerarquia": true, "intermedia": {"nombre": "intermedia", "canal": "127.0.0.1:8104", "siguiente": "127.0.0.1:8100"}`, 1)
	c, err = Cargar(escribir(t, cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	if c.SiguienteDelBorde() != "127.0.0.1:8104" || c.SiguienteDeIntermedia() != "127.0.0.1:8100" {
		t.Fatalf("jerarquia: borde=%s intermedia=%s", c.SiguienteDelBorde(), c.SiguienteDeIntermedia())
	}
	d := c.DestinosAviso()
	if len(d) != 1 || d[0].Nombre != "intermedia" || d[0].Canal != "127.0.0.1:8104" {
		t.Fatalf("aviso jerarquia: %+v", d)
	}
	if c.ParaBorde().Siguiente != "127.0.0.1:8104" || c.ParaIntermedia().Siguiente != "127.0.0.1:8100" {
		t.Fatalf("copias: borde=%s intermedia=%s", c.ParaBorde().Siguiente, c.ParaIntermedia().Siguiente)
	}
}

// jerarquia sin canal de la intermedia no arranca.
func TestJerarquiaSinIntermediaNoArranca(t *testing.T) {
	cuerpo := strings.Replace(base, `"timeout_segundos": 1`, `"timeout_segundos": 1, "jerarquia": true`, 1)
	if _, err := Cargar(escribir(t, cuerpo)); err == nil {
		t.Fatal("jerarquia sin intermedia tenía que rechazarse")
	}
}

// Sin P20_ESCUCHA se escucha en la IP de la configuración. Con 0.0.0.0
// se conserva el puerto y cambia solo el host de escucha.
func TestDireccionEscucha(t *testing.T) {
	t.Setenv("P20_ESCUCHA", "")
	if got := DireccionEscucha("172.28.0.10:8000"); got != "172.28.0.10:8000" {
		t.Fatalf("sin variable: %s", got)
	}
	t.Setenv("P20_ESCUCHA", "0.0.0.0")
	if got := DireccionEscucha("172.28.0.10:8000"); got != "0.0.0.0:8000" {
		t.Fatalf("con 0.0.0.0: %s", got)
	}
	t.Setenv("P20_ESCUCHA", "origen")
	if got := DireccionEscucha("172.28.0.10:8000"); got != "172.28.0.10:8000" {
		t.Fatalf("un nombre no puede ser escucha: %s", got)
	}
}
