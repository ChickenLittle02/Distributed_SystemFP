// Pruebas de F2-J13: las tres pautas con procesos separados. n = 2, 3 y 4
// bordes; m = 4 clientes, cada uno con varios pedidos. No arranca el
// respaldo ni usa jerarquía.
package j13

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque"
)

func TestTresPautasProcesosSeparados(t *testing.T) {
	raiz, err := arranque.Raiz("")
	if err != nil {
		t.Fatal(err)
	}
	binDir := t.TempDir()
	if err := arranque.Compilar(raiz, binDir); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{2, 3, 4} {
		n := n
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			dir := t.TempDir()
			logs := filepath.Join(dir, "logs")
			contenido := filepath.Join(dir, "contenido")
			if err := os.MkdirAll(contenido, 0o755); err != nil {
				t.Fatal(err)
			}
			recursos := make([]string, n)
			for i := 0; i < n; i++ {
				recursos[i] = fmt.Sprintf("j13-%d.txt", i+1)
				cuerpo := fmt.Sprintf("cuerpo-j13-%d", i+1)
				if err := os.WriteFile(filepath.Join(contenido, recursos[i]), []byte(cuerpo), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			ruta, borde1 := escribirConfig(t, dir, n, 4, logs, contenido, false)
			if err := Correr(Opciones{
				Raiz:     raiz,
				BinDir:   binDir,
				Config:   ruta,
				Recursos: recursos,
				Salida:   io.Discard,
			}); err != nil {
				t.Fatal(err)
			}
			ori, err := os.ReadFile(filepath.Join(logs, "origen.log"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Count(string(ori), " responde ") < n {
				t.Fatalf("el origen tenía que responder al menos %d GET: %s", n, ori)
			}
			b1, err := os.ReadFile(filepath.Join(logs, "borde-1.log"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(b1), "direccion="+borde1) {
				t.Fatalf("borde-1 no usó %s: %s", borde1, b1)
			}
			if !strings.Contains(string(b1), "recurso="+recursos[0]) || !strings.Contains(string(b1), "recurso="+recursos[1]) {
				t.Fatalf("borde-1 no atendió los dos archivos: %s", b1)
			}
			c4, err := os.ReadFile(filepath.Join(logs, "cliente-4.log"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(c4), "fuente=borde-1") {
				t.Fatalf("cliente-4 no habló con borde-1: %s", c4)
			}
		})
	}
}

func TestCifradoTrueNoCorre(t *testing.T) {
	dir := t.TempDir()
	ruta, _ := escribirConfig(t, dir, 2, 4, filepath.Join(dir, "logs"), dir, true)
	err := Correr(Opciones{Config: ruta, Salida: io.Discard})
	if err == nil {
		t.Fatal("cifrado=true tenía que rechazarse")
	}
}

func TestHaceFaltaDosClientes(t *testing.T) {
	dir := t.TempDir()
	ruta, _ := escribirConfig(t, dir, 2, 1, filepath.Join(dir, "logs"), dir, false)
	err := Correr(Opciones{Config: ruta, Salida: io.Discard})
	if err == nil {
		t.Fatal("con un solo cliente no hay dos pedidos al mismo borde")
	}
}

func TestDireccionSaleDeLaConfiguracion(t *testing.T) {
	raiz, err := arranque.Raiz("")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	logs := filepath.Join(dir, "logs")
	contenido := filepath.Join(dir, "contenido")
	if err := os.MkdirAll(contenido, 0o755); err != nil {
		t.Fatal(err)
	}
	recursos := []string{"j13-1.txt", "j13-2.txt"}
	for i, nombre := range recursos {
		if err := os.WriteFile(filepath.Join(contenido, nombre), []byte(fmt.Sprintf("cuerpo-%d", i+1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ruta, borde1 := escribirConfig(t, dir, 2, 4, logs, contenido, false)
	if borde1 == "127.0.0.1:8001" {
		t.Fatal("la prueba tiene que usar un puerto distinto del JSON de ejemplo")
	}
	if err := Correr(Opciones{
		Raiz:     raiz,
		BinDir:   t.TempDir(),
		Config:   ruta,
		Recursos: recursos,
		Salida:   io.Discard,
	}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(logs, "borde-1.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "direccion="+borde1) {
		t.Fatalf("el borde no escuchó en %s: %s", borde1, b)
	}
}

func escribirConfig(t *testing.T, dir string, n, m int, logs, contenido string, cifrado bool) (string, string) {
	t.Helper()
	type borde struct {
		Nombre    string `json:"nombre"`
		Direccion string `json:"direccion"`
		Canal     string `json:"canal"`
	}
	bordes := make([]borde, n)
	for i := 0; i < n; i++ {
		bordes[i] = borde{
			Nombre:    fmt.Sprintf("borde-%d", i+1),
			Direccion: puertoLibre(t),
			Canal:     puertoLibre(t),
		}
	}
	origenCanal := puertoLibre(t)
	cuerpo := map[string]any{
		"origen_http":           puertoLibre(t),
		"origen_canal":          origenCanal,
		"siguiente":             origenCanal,
		"bordes":                bordes,
		"clientes":              m,
		"ttl_segundos":          30,
		"stale_limit_segundos":  60,
		"timeout_segundos":      2,
		"evitar_borde_segundos": 10,
		"capacidad":             4096,
		"cifrado":               cifrado,
		"contenido":             contenido,
		"logs":                  logs,
		"volumen":               "",
	}
	b, err := json.Marshal(cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, "config.json")
	if err := os.WriteFile(ruta, b, 0o644); err != nil {
		t.Fatal(err)
	}
	borde1 := ""
	if n > 0 {
		borde1 = bordes[0].Direccion
	}
	return ruta, borde1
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
