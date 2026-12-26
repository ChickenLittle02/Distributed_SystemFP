// Pruebas de F2-J01: dos procesos, una línea, los dos la anotan.
// La dirección sale de la configuración. cifrado=false.
package linea

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDosProcesosAnotanLaMismaLinea(t *testing.T) {
	raiz, err := raizModulo("")
	if err != nil {
		t.Fatal(err)
	}
	binDir := t.TempDir()
	if err := compilar(raiz, binDir); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{2, 3, 4} {
		n := n
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			dir := t.TempDir()
			logs := filepath.Join(dir, "logs")
			ruta, canal := escribirConfig(t, dir, n, logs, false)
			texto := fmt.Sprintf("hola-j01-n%d", n)
			if err := Correr(Opciones{
				Raiz:   raiz,
				BinDir: binDir,
				Config: ruta,
				Texto:  texto,
				Salida: io.Discard,
			}); err != nil {
				t.Fatal(err)
			}
			for _, nombre := range []string{NombreEscucha, NombreEnvia} {
				b, err := os.ReadFile(filepath.Join(logs, nombre+".log"))
				if err != nil {
					t.Fatal(err)
				}
				txt := string(b)
				if !strings.Contains(txt, "linea="+texto) {
					t.Fatalf("%s no anotó la línea: %s", nombre, txt)
				}
				if !strings.Contains(txt, "cifrado=false") {
					t.Fatalf("%s no anotó cifrado=false: %s", nombre, txt)
				}
				if !strings.Contains(txt, canal) {
					t.Fatalf("%s no usó la dirección %s de la configuración: %s", nombre, canal, txt)
				}
			}
		})
	}
}

func TestCifradoTrueNoCorre(t *testing.T) {
	dir := t.TempDir()
	ruta, _ := escribirConfig(t, dir, 3, filepath.Join(dir, "logs"), true)
	err := Correr(Opciones{Config: ruta, Salida: io.Discard})
	if err == nil {
		t.Fatal("cifrado=true tenía que rechazarse")
	}
}

func TestDireccionSaleDeLaConfiguracion(t *testing.T) {
	raiz, err := raizModulo("")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	logs := filepath.Join(dir, "logs")
	ruta, canal := escribirConfig(t, dir, 2, logs, false)
	if canal == "127.0.0.1:8100" {
		t.Fatal("la prueba tiene que usar un puerto distinto del JSON de ejemplo")
	}
	if err := Correr(Opciones{
		Raiz:   raiz,
		BinDir: t.TempDir(),
		Config: ruta,
		Texto:  "linea-de-config",
		Salida: io.Discard,
	}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(logs, NombreEnvia+".log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "destino="+canal) {
		t.Fatalf("el envío no fue a %s: %s", canal, b)
	}
}

func escribirConfig(t *testing.T, dir string, n int, logs string, cifrado bool) (string, string) {
	t.Helper()
	canal := puertoLibre(t)
	bordes := make([]map[string]string, n)
	for i := 0; i < n; i++ {
		bordes[i] = map[string]string{
			"nombre":    fmt.Sprintf("borde-%d", i+1),
			"direccion": puertoLibre(t),
			"canal":     puertoLibre(t),
		}
	}
	cuerpo := map[string]any{
		"origen_http":      puertoLibre(t),
		"origen_canal":     canal,
		"bordes":           bordes,
		"clientes":         4,
		"timeout_segundos": 2,
		"cifrado":          cifrado,
		"contenido":        dir,
		"logs":             logs,
	}
	b, err := json.Marshal(cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, "config.json")
	if err := os.WriteFile(ruta, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta, canal
}

func puertoLibre(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	dir := ln.Addr().String()
	_ = ln.Close()
	return dir
}
