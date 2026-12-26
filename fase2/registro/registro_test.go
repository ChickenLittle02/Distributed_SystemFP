// Pruebas del historial: formato, archivo del nodo y líneas que no se
// mezclan. Escriben en una carpeta temporal y apagan la consola.
package registro

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

func TestFormatoYArchivo(t *testing.T) {
	dir := t.TempDir()
	Configurar(dir)
	Consola(nil)
	l := Registrar("borde-1", "7d2", "guarda", D("recurso", "a.txt"), D("version", 1), D("expira", "12:01:33"))
	re := regexp.MustCompile(`^\d\d:\d\d:\d\d\.\d{3} borde-1 pedido=7d2 guarda recurso=a\.txt version=1 expira=12:01:33$`)
	if !re.MatchString(l) {
		t.Fatalf("formato inesperado: %q", l)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "borde-1.log"))
	if strings.TrimSpace(string(b)) != l {
		t.Fatalf("el archivo no tiene la línea: %q", b)
	}
}

func TestLineasNoSeMezclan(t *testing.T) {
	dir := t.TempDir()
	Configurar(dir)
	Consola(nil)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); Registrar("origen", "x", "responde", D("recurso", "a")) }()
	}
	wg.Wait()
	b, _ := os.ReadFile(filepath.Join(dir, "origen.log"))
	ls := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(ls) != 50 {
		t.Fatalf("esperaba 50 líneas, hay %d", len(ls))
	}
	for _, l := range ls {
		if strings.Count(l, "pedido=") != 1 {
			t.Fatalf("línea mezclada: %q", l)
		}
	}
}
