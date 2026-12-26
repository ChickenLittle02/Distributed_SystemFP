// Pruebas de F2-J03: invalidar, revalidar y expulsión con procesos
// separados. n = 2, 3 y 4 bordes; m = 4 hit donde hay copia usable.
// No simula un aviso perdido (F2-J04) ni corre las tres pautas (F2-J13).
package j03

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

func TestInvalidarRevalidarYExpulsion(t *testing.T) {
	raiz, err := arranque.Raiz("")
	if err != nil {
		t.Fatal(err)
	}
	binDir := t.TempDir()
	if err := arranque.Compilar(raiz, binDir); err != nil {
		t.Fatal(err)
	}
	apuntes := leerApuntes(t, raiz)
	for _, n := range []int{2, 3, 4} {
		n := n
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			dir := t.TempDir()
			logs := filepath.Join(dir, "logs")
			contenido := filepath.Join(dir, "contenido")
			if err := os.MkdirAll(contenido, 0o755); err != nil {
				t.Fatal(err)
			}
			for nombre, cuerpo := range apuntes {
				if err := os.WriteFile(filepath.Join(contenido, nombre), cuerpo, 0o644); err != nil {
					t.Fatal(err)
				}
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
			bor, err := os.ReadFile(filepath.Join(logs, "borde-1.log"))
			if err != nil {
				t.Fatal(err)
			}
			txt := string(bor)
			if !strings.Contains(txt, " expulsion ") || !strings.Contains(txt, "recurso=apunte-2.txt") {
				t.Fatalf("faltó la expulsión: %s", txt)
			}
			if !strings.Contains(txt, "causa=invalidada") {
				t.Fatalf("faltó miss causa=invalidada: %s", txt)
			}
			if !strings.Contains(txt, "renovo=si") || !strings.Contains(txt, "bajo_otra=si") {
				t.Fatalf("faltaron las dos ramas de revalidar: %s", txt)
			}
			if !strings.Contains(txt, "direccion="+borde1) {
				t.Fatalf("el borde no usó %s: %s", borde1, txt)
			}
			cli, err := os.ReadFile(filepath.Join(logs, NombreCliente+".log"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Count(string(cli), "resultado=hit") < 2*MPedidos {
				t.Fatalf("se esperaban al menos %d hit: %s", 2*MPedidos, cli)
			}
			for i := 1; i <= n; i++ {
				b, err := os.ReadFile(filepath.Join(logs, fmt.Sprintf("borde-%d.log", i)))
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(b), "invalidacion_recibida") {
					t.Fatalf("borde-%d no recibió el aviso: %s", i, b)
				}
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
	for nombre, cuerpo := range leerApuntes(t, raiz) {
		if err := os.WriteFile(filepath.Join(contenido, nombre), cuerpo, 0o644); err != nil {
			t.Fatal(err)
		}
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

func leerApuntes(t *testing.T, raiz string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, nombre := range []string{"apunte.txt", "apunte-2.txt", "apunte-3.txt"} {
		b, err := os.ReadFile(filepath.Join(raiz, "contenido", nombre))
		if err != nil {
			t.Fatal(err)
		}
		out[nombre] = b
	}
	return out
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
		"origen_http":      puertoLibre(t),
		"origen_canal":     origenCanal,
		"siguiente":        origenCanal,
		"bordes":           bordes,
		"clientes":         4,
		"ttl_segundos":     30,
		"timeout_segundos": 2,
		"capacidad":        160,
		"cifrado":          cifrado,
		"contenido":        contenido,
		"logs":             logs,
		"volumen":          "",
	}
	b, err := json.Marshal(cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, "config.json")
	if err := os.WriteFile(ruta, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta, bordes[0].Direccion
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
