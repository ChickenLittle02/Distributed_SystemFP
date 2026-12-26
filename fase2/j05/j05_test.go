// Pruebas de F2-J05: partición de borde-1 contra el origen, con procesos
// separados. n = 2, 3 y 4 bordes; m = 4 pedidos donde hay copia usable.
// No apaga el origen y no corre las tres pautas (F2-J13).
package j05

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

func TestParticionStaleDentroYFuera(t *testing.T) {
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
			ruta, borde1 := escribirConfig(t, dir, n, logs, contenido, false)
			if err := Correr(Opciones{
				Raiz:   raiz,
				BinDir: binDir,
				Config: ruta,
				Salida: io.Discard,
			}); err != nil {
				t.Fatal(err)
			}
			cli, err := os.ReadFile(filepath.Join(logs, NombreCliente+".log"))
			if err != nil {
				t.Fatal(err)
			}
			txt := string(cli)
			if !strings.Contains(txt, "resultado=sirve_obsoleta") {
				t.Fatalf("faltó sirve_obsoleta: %s", txt)
			}
			if !strings.Contains(txt, "fuente=borde-2") {
				t.Fatalf("el rechazo no pasó a borde-2: %s", txt)
			}
			b1, err := os.ReadFile(filepath.Join(logs, "borde-1.log"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(b1), "causa=supera_limite") {
				t.Fatalf("borde-1 no rechazó fuera del límite: %s", b1)
			}
			if !strings.Contains(string(b1), "direccion="+borde1) {
				t.Fatalf("borde-1 no usó %s: %s", borde1, b1)
			}
			if strings.Count(txt, "resultado=hit") < MPedidos {
				t.Fatalf("se esperaban al menos %d hit: %s", MPedidos, txt)
			}
			if strings.Count(txt, "resultado=sirve_obsoleta") < MPedidos {
				t.Fatalf("se esperaban al menos %d sirve_obsoleta: %s", MPedidos, txt)
			}
		})
	}
}

func TestCifradoTrueNoCorre(t *testing.T) {
	dir := t.TempDir()
	ruta, _ := escribirConfig(t, dir, 2, filepath.Join(dir, "logs"), dir, true)
	err := Correr(Opciones{Config: ruta, Salida: io.Discard})
	if err == nil {
		t.Fatal("cifrado=true tenía que rechazarse")
	}
}

func TestHaceFaltaDosBordes(t *testing.T) {
	dir := t.TempDir()
	ruta, _ := escribirConfig(t, dir, 1, filepath.Join(dir, "logs"), dir, false)
	err := Correr(Opciones{Config: ruta, Salida: io.Discard})
	if err == nil {
		t.Fatal("con un solo borde no se puede partir uno y resolver en otro")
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
	ruta, borde1 := escribirConfig(t, dir, 2, logs, contenido, false)
	if borde1 == "127.0.0.1:8001" {
		t.Fatal("la prueba tiene que usar un puerto distinto del JSON de ejemplo")
	}
	if err := Correr(Opciones{
		Raiz:   raiz,
		BinDir: t.TempDir(),
		Config: ruta,
		Salida: io.Discard,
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

func escribirConfig(t *testing.T, dir string, n int, logs, contenido string, cifrado bool) (string, string) {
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
		"clientes":              4,
		"ttl_segundos":          30,
		"stale_limit_segundos":  60,
		"timeout_segundos":      2,
		"evitar_borde_segundos": 10,
		"capacidad":             160,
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
