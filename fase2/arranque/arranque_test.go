// Pruebas del arranque: N y M salen de la configuración, y la topología
// corre en procesos separados. Donde hay varios bordes y varios clientes,
// n = 2, 3 y 4 y m = 4.
package arranque

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
)

func TestPlanLeeNYMDeLaConfiguracion(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		n := n
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			cfg := configDePrueba(t, n, 4)
			nodos, err := Plan(cfg, "fase2/config.json")
			if err != nil {
				t.Fatal(err)
			}
			if len(nodos) != 1+n+4 {
				t.Fatalf("procesos=%d; se esperaban origen + %d bordes + 4 clientes", len(nodos), n)
			}
			if nodos[0].Nombre != "origen" || nodos[0].Bin != "origen" {
				t.Fatalf("el primero no es el origen: %+v", nodos[0])
			}
			for i := 0; i < n; i++ {
				quiero := fmt.Sprintf("borde-%d", i+1)
				if nodos[1+i].Nombre != quiero {
					t.Fatalf("borde %d: %s", i, nodos[1+i].Nombre)
				}
			}
			for i := 0; i < 4; i++ {
				quiero := fmt.Sprintf("cliente-%d", i+1)
				got := nodos[1+n+i]
				if got.Nombre != quiero || got.Bin != "cliente" {
					t.Fatalf("cliente %d: %+v", i, got)
				}
				if !tieneArg(got.Args, "-esperar") {
					t.Fatalf("%s no lleva -esperar: el proceso cliente tiene que quedarse vivo", quiero)
				}
			}
		})
	}
}

func TestPlanNoDejaEscritoDosBordesYUnCliente(t *testing.T) {
	cfg := configDePrueba(t, 2, 3)
	nodos, err := Plan(cfg, "x.json")
	if err != nil {
		t.Fatal(err)
	}
	nombres := make([]string, len(nodos))
	for i, n := range nodos {
		nombres[i] = n.Nombre
	}
	junto := strings.Join(nombres, ",")
	if junto != "origen,borde-1,borde-2,cliente-1,cliente-2,cliente-3" {
		t.Fatalf("plan=%s; N y M tienen que salir de esta configuración, no de 2 bordes y 1 cliente fijos", junto)
	}
}

func TestPlanRechazaCeroClientes(t *testing.T) {
	cfg := configDePrueba(t, 3, 0)
	if _, err := Plan(cfg, "x.json"); err == nil {
		t.Fatal("M=0 tenía que rechazarse")
	}
}

func TestPlanJerarquiaSumaLaIntermedia(t *testing.T) {
	cfg := configDePrueba(t, 3, 4)
	cfg.Jerarquia = true
	cfg.Intermedia = config.Intermedia{Nombre: "intermedia", Canal: "127.0.0.1:1", Siguiente: cfg.OrigenCanal}
	nodos, err := Plan(cfg, "x.json")
	if err != nil {
		t.Fatal(err)
	}
	if nodos[1].Nombre != "intermedia" {
		t.Fatalf("con jerarquia el segundo proceso es la intermedia: %+v", nodos[1])
	}
	if len(nodos) != 1+1+3+4 {
		t.Fatalf("procesos=%d", len(nodos))
	}
}

func TestArranqueProcesosSeparados(t *testing.T) {
	raiz, err := Raiz("")
	if err != nil {
		t.Fatal(err)
	}
	binDir := t.TempDir()
	if err := Compilar(raiz, binDir); err != nil {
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
			if err := os.WriteFile(filepath.Join(contenido, "apunte.txt"), []byte("hola"), 0o644); err != nil {
				t.Fatal(err)
			}
			ruta := escribirConfigArranque(t, dir, n, 4, logs, contenido)
			sis, err := Arrancar(Opciones{
				Raiz:   raiz,
				BinDir: binDir,
				Config: ruta,
				Salida: io.Discard,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer sis.Parar()
			if sis.N != n || sis.M != 4 {
				t.Fatalf("N=%d M=%d", sis.N, sis.M)
			}
			if len(sis.cmds) != 1+n+4 {
				t.Fatalf("procesos vivos=%d", len(sis.cmds))
			}
			vistos := map[int]bool{}
			for _, cmd := range sis.cmds {
				if cmd.Process == nil {
					t.Fatal("un nodo no tiene proceso")
				}
				pid := cmd.Process.Pid
				if vistos[pid] {
					t.Fatalf("pid %d repetido: no son procesos separados", pid)
				}
				vistos[pid] = true
			}
			for _, nodo := range sis.Nodos {
				b, err := os.ReadFile(filepath.Join(logs, nodo.Nombre+".log"))
				if err != nil {
					t.Fatalf("log de %s: %v", nodo.Nombre, err)
				}
				if !strings.Contains(string(b), " listo") {
					t.Fatalf("%s no anotó listo: %s", nodo.Nombre, b)
				}
			}
		})
	}
}

func configDePrueba(t *testing.T, n, m int) *config.Config {
	t.Helper()
	bordes := make([]config.Borde, n)
	for i := 0; i < n; i++ {
		bordes[i] = config.Borde{
			Nombre:    fmt.Sprintf("borde-%d", i+1),
			Direccion: fmt.Sprintf("127.0.0.1:%d", 8001+i),
			Canal:     fmt.Sprintf("127.0.0.1:%d", 8101+i),
		}
	}
	return &config.Config{
		OrigenHTTP:  "127.0.0.1:8000",
		OrigenCanal: "127.0.0.1:8100",
		Bordes:      bordes,
		Clientes:    m,
		Timeout:     1,
	}
}

func escribirConfigArranque(t *testing.T, dir string, n, m int, logs, contenido string) string {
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
	cuerpo := map[string]any{
		"origen_http":      puertoLibre(t),
		"origen_canal":     puertoLibre(t),
		"bordes":           bordes,
		"clientes":         m,
		"ttl_segundos":     30,
		"timeout_segundos": 2,
		"cifrado":          false,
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
	return ruta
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

func tieneArg(args []string, quiero string) bool {
	for _, a := range args {
		if a == quiero {
			return true
		}
	}
	return false
}
