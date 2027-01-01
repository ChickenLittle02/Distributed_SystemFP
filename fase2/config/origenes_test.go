// Pruebas de la configuración con el grupo `origenes` y `salto_al_origen`
// (1 ene, «Dos fallos a la vez»): los JSON de ejemplo cargan, cada origen
// sale con su carpeta, los plazos cuentan un intento por origen, y las
// listas mal escritas no arrancan. También: todas las configuraciones de
// ejemplo tienen al menos tres bordes y tres directorios donde los usan.
// No arrancan ningún proceso.
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConfiguracionDeEjemploConOrigenes(t *testing.T) {
	c, err := Cargar("../config.dosfallos.json")
	if err != nil {
		t.Fatal(err)
	}
	if !c.VariosOrigenes() || len(c.Origenes) != 3 || !c.SaltoAlOrigen || !c.Jerarquia {
		t.Fatalf("origenes=%d salto=%v jerarquia=%v", len(c.Origenes), c.SaltoAlOrigen, c.Jerarquia)
	}
	// origen_http y origen_canal quedan en las del primero de la lista.
	if c.OrigenHTTP != "127.0.0.1:8000" || c.OrigenCanal != "127.0.0.1:8100" {
		t.Fatalf("origen_http=%q origen_canal=%q", c.OrigenHTTP, c.OrigenCanal)
	}
	carpetas := map[string]bool{}
	for i, o := range c.Origenes {
		cp, fila, pos, err := c.ParaOrigen(o.Nombre)
		if err != nil || pos != i || fila.Canal != o.Canal || cp.Contenido != o.Contenido {
			t.Fatalf("ParaOrigen(%s): %v pos=%d fila=%+v contenido=%q", o.Nombre, err, pos, fila, cp.Contenido)
		}
		carpetas[cp.Contenido] = true
	}
	if len(carpetas) != 3 {
		t.Fatalf("cada origen necesita su carpeta: %v", carpetas)
	}
	if _, _, _, err := c.ParaOrigen("origen-9"); err == nil {
		t.Fatal("un nombre que no está en la lista tiene que ser error")
	}
	if c.VentanaSucesion() != 6*time.Second {
		t.Fatalf("ventana de sucesión: %v", c.VentanaSucesion())
	}
	// La intermedia gasta un intento por origen; el borde la espera eso más
	// el margen, y si salta gasta otros tres; el cliente espera todo.
	if got := c.ParaBorde().PlazoArriba(); got != 6*time.Second+500*time.Millisecond {
		t.Fatalf("plazo del borde hacia la intermedia: %v", got)
	}
	if got := c.PlazoCliente(); got != 13*time.Second {
		t.Fatalf("plazo del cliente: %v", got)
	}
}

func TestOrigenesMalEscritosNoArrancan(t *testing.T) {
	base := `{"timeout_segundos": 2, "ttl_segundos": 30, "stale_limit_segundos": 60, "contenido": "c", "logs": "l",
		"bordes": [{"nombre": "borde-1", "direccion": "127.0.0.1:8001", "canal": "127.0.0.1:8101"}], %s}`
	casos := map[string]string{
		"nombre repetido":     `"origenes": [{"nombre": "a", "http": "127.0.0.1:7", "canal": "127.0.0.1:1"}, {"nombre": "a", "canal": "127.0.0.1:2"}]`,
		"sin nombre":          `"origenes": [{"nombre": "", "http": "127.0.0.1:7", "canal": "127.0.0.1:1"}]`,
		"canal no literal":    `"origenes": [{"nombre": "a", "http": "127.0.0.1:7", "canal": "origen:8100"}]`,
		"origenes y respaldo": `"origenes": [{"nombre": "a", "http": "127.0.0.1:7", "canal": "127.0.0.1:1"}], "respaldo": "127.0.0.1:9"`,
	}
	for nombre, trozo := range casos {
		ruta := filepath.Join(t.TempDir(), "c.json")
		if err := os.WriteFile(ruta, []byte(strings.Replace(base, "%s", trozo, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Cargar(ruta); err == nil {
			t.Fatalf("%s: tenía que ser error", nombre)
		}
	}
	// Dos orígenes en la misma máquina sin carpeta propia: error al abrir.
	ruta := filepath.Join(t.TempDir(), "c.json")
	trozo := `"origenes": [{"nombre": "a", "http": "127.0.0.1:7", "canal": "127.0.0.1:1"}, {"nombre": "b", "canal": "127.0.0.1:2"}]`
	if err := os.WriteFile(ruta, []byte(strings.Replace(base, "%s", trozo, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Cargar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := c.ParaOrigen("a"); err == nil {
		t.Fatal("dos orígenes en la misma máquina con la misma carpeta: tenía que ser error")
	}
}

// Dos fallos a la vez piden al menos tres de cada cosa: ninguna
// configuración de ejemplo puede quedarse con dos bordes o dos directorios.
func TestTodasLasConfiguracionesTienenTresBordes(t *testing.T) {
	rutas, err := filepath.Glob("../config*.json")
	if err != nil || len(rutas) < 5 {
		t.Fatalf("configuraciones: %v %v", rutas, err)
	}
	for _, ruta := range rutas {
		c, err := Cargar(ruta)
		if err != nil {
			t.Fatalf("%s: %v", ruta, err)
		}
		if len(c.Bordes) < 3 {
			t.Errorf("%s: %d bordes, hacen falta al menos 3", ruta, len(c.Bordes))
		}
		if n := len(c.Directorios); n != 0 && n < 3 {
			t.Errorf("%s: %d directorios, hacen falta al menos 3", ruta, n)
		}
	}
}

// La red de la exposición en Docker: tres orígenes, cada uno en su IP y
// con la misma carpeta dentro de su contenedor; intermedia con salto;
// tres bordes, uno por ciudad; tres directorios con DNS.
func TestConfiguracionDeLaExposicion(t *testing.T) {
	c, err := Cargar("../config.docker.expo.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Origenes) != 3 || !c.Jerarquia || !c.SaltoAlOrigen || len(c.Bordes) != 3 || len(c.Directorios) != 3 || c.Cifrado || c.Volumen == "" {
		t.Fatalf("%+v", c)
	}
	for _, o := range c.Origenes {
		if cp, _, _, err := c.ParaOrigen(o.Nombre); err != nil || cp.Contenido != "contenido" {
			t.Fatalf("%s: %v %q", o.Nombre, err, cp.Contenido)
		}
	}
	ciudades := map[string]bool{}
	for _, b := range c.Bordes {
		ciudades[strings.Join(strings.Split(b.Direccion, ".")[:3], ".")] = true
		if !strings.HasSuffix(b.Direccion, ":80") {
			t.Fatalf("%s atiende al lector en %s; el navegador abre el 80", b.Nombre, b.Direccion)
		}
	}
	if len(ciudades) != 3 {
		t.Fatalf("un borde por ciudad: %v", ciudades)
	}
	for _, d := range c.Directorios {
		if !strings.HasSuffix(d.DNS, ":53") {
			t.Fatalf("%s: DNS en %s", d.Nombre, d.DNS)
		}
	}
	if c.SiguienteDeIntermedia() == "" || c.ParaBorde().Siguiente != c.Intermedia.Canal {
		t.Fatalf("los bordes piden a la intermedia: %q", c.ParaBorde().Siguiente)
	}
}
