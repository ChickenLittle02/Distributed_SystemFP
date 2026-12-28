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

// Si el .log no se puede escribir, la línea sale igual por la consola, el
// fallo se dice por stderr con la línea y Fallos lo cuenta. Con n = 2, 3 y
// 4 goroutines y m = 4 líneas cada una, cada línea perdida queda contada.
func TestFalloDeEscrituraSeVe(t *testing.T) {
	dir := t.TempDir()
	// Un archivo donde debería ir la carpeta: MkdirAll falla.
	tapa := filepath.Join(dir, "logs")
	if err := os.WriteFile(tapa, []byte("no soy una carpeta"), 0o644); err != nil {
		t.Fatal(err)
	}
	Configurar(tapa)
	var pantalla, queja strings.Builder
	Consola(&pantalla)
	mu.Lock()
	quejas = &queja
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		quejas = os.Stderr
		mu.Unlock()
		Consola(nil)
	})

	antes := Fallos()
	total := 0
	for _, n := range []int{2, 3, 4} {
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < 4; j++ {
					Registrar("origen", "p1", "responde", D("recurso", "a.txt"))
				}
			}()
		}
		wg.Wait()
		total += n * 4
	}
	if got := Fallos() - antes; got != total {
		t.Fatalf("fallos contados: %d, quería %d", got, total)
	}
	mu.Lock()
	defer mu.Unlock()
	if strings.Count(queja.String(), "registro_fallo nodo=origen") != total ||
		!strings.Contains(queja.String(), "pedido=p1 responde recurso=a.txt") {
		t.Fatalf("stderr: %q", queja.String())
	}
	if strings.Count(pantalla.String(), "origen pedido=p1 responde recurso=a.txt") != total {
		t.Fatalf("la consola perdió líneas: %q", pantalla.String())
	}
}
