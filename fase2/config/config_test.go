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

// Sin capacidad ni política, el arranque queda en 2 y LRU.
func TestCapacidadYPoliticaPorDefecto(t *testing.T) {
	c, err := Cargar(escribir(t, base))
	if err != nil {
		t.Fatal(err)
	}
	if c.Capacidad != 2 || c.Expulsion != "LRU" {
		t.Fatalf("capacidad=%d expulsion=%s", c.Capacidad, c.Expulsion)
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
