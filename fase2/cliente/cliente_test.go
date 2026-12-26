// Pruebas del selector y del cliente: cambio de borde, timeout, nodo_caido
// y rechaza. Corren solas, con bordes falsos. No hablan con cmd/borde.
package cliente

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

// borde falso: contesta lo que le digan, y cuenta pedidos.
func borde(t *testing.T, h http.HandlerFunc) (string, *int) {
	t.Helper()
	n := new(int)
	var mu sync.Mutex
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		*n++
		mu.Unlock()
		h(w, r)
	}))
	t.Cleanup(s.Close)
	return strings.TrimPrefix(s.URL, "http://"), n
}

func sirve(resultado string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(protocolo.CabResultado, resultado)
		w.Header().Set(protocolo.CabVersion, "4")
		w.Write([]byte("archivo:" + r.URL.Path + ":" + r.Header.Get(protocolo.CabPedidoID)))
	}
}

func rechaza(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(protocolo.CabResultado, protocolo.Rechaza)
	w.WriteHeader(503)
}

func armar(t *testing.T, direcciones ...string) (*Cliente, string) {
	t.Helper()
	dir := t.TempDir()
	registro.Configurar(dir)
	registro.Consola(nil)
	cfg := &config.Config{Timeout: 0.5, EvitarBorde: 10}
	for i, d := range direcciones {
		cfg.Bordes = append(cfg.Bordes, config.Borde{Nombre: fmt.Sprintf("borde-%d", i+1), Direccion: d})
	}
	return Nuevo("cliente", cfg), dir
}

func log(t *testing.T, dir string) string {
	b, _ := os.ReadFile(filepath.Join(dir, "cliente.log"))
	return string(b)
}

// Borde caído → el cliente pasa al otro y lo recuerda: el siguiente pedido
// va directo al que respondió.
func TestBordeCaidoPasaAlOtro(t *testing.T) {
	muerto := httptest.NewServer(nil)
	dirMuerto := strings.TrimPrefix(muerto.URL, "http://")
	muerto.Close()
	vivo, n := borde(t, sirve(protocolo.Miss))
	c, dir := armar(t, dirMuerto, vivo)

	r := c.Pedir("a.txt", "p1")
	if r.Resultado != protocolo.Miss || r.Fuente != "borde-2" || r.Version != "4" || string(r.Contenido) != "archivo:/a.txt:p1" {
		t.Fatalf("respuesta: %+v", r)
	}
	r = c.Pedir("a.txt", "p2")
	l := log(t, dir)
	if r.Fuente != "borde-2" || strings.Count(l, "pedido=p2 solicitud recurso=a.txt fuente=borde-1") != 0 {
		t.Fatalf("el segundo pedido debía ir directo a borde-2:\n%s", l)
	}
	for _, quiero := range []string{"pedido=p1 solicitud recurso=a.txt fuente=borde-1", "pedido=p1 nodo_caido destino=borde-1",
		"pedido=p1 solicitud recurso=a.txt fuente=borde-2", "pedido=p1 respuesta version=4 resultado=miss fuente=borde-2"} {
		if !strings.Contains(l, quiero) {
			t.Fatalf("falta %q en:\n%s", quiero, l)
		}
	}
	if *n != 2 {
		t.Fatalf("borde-2 debía recibir 2 pedidos, recibió %d", *n)
	}
}

// Un borde en silencio es timeout, no una espera infinita, y se prueba el otro.
func TestSilencioEsTimeout(t *testing.T) {
	mudo, _ := borde(t, func(w http.ResponseWriter, r *http.Request) { time.Sleep(2 * time.Second) })
	vivo, _ := borde(t, sirve(protocolo.Hit))
	c, dir := armar(t, mudo, vivo)
	ini := time.Now()
	r := c.Pedir("a.txt", "p3")
	if r.Resultado != protocolo.Hit || time.Since(ini) > 1500*time.Millisecond {
		t.Fatalf("resultado %s en %v", r.Resultado, time.Since(ini))
	}
	if !strings.Contains(log(t, dir), "pedido=p3 timeout destino=borde-1") {
		t.Fatalf("falta timeout:\n%s", log(t, dir))
	}
}

// El rechaza de un borde no es final; el final solo cuando ninguno entrega.
// Una redirección no se sigue: cuenta como «no responde».
func TestRechazaNoEsFinalYRedireccionNoSeSigue(t *testing.T) {
	r1, _ := borde(t, rechaza)
	redir, _ := borde(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "http://127.0.0.1:1/x", 302) })
	c, dir := armar(t, r1, redir)
	r := c.Pedir("a.txt", "p4")
	if r.Resultado != protocolo.Rechaza || r.Fuente != "" {
		t.Fatalf("esperaba rechaza final: %+v", r)
	}
	l := log(t, dir)
	if !strings.Contains(l, "pedido=p4 nodo_caido destino=borde-2 causa=estado_302") || !strings.Contains(l, "pedido=p4 respuesta resultado=rechaza fuente=ninguna") {
		t.Fatalf("historial:\n%s", l)
	}

	// con otro borde que sí sirve, el rechaza del primero pasa al segundo
	ok, _ := borde(t, sirve(protocolo.SirveObsoleta))
	c2, _ := armar(t, r1, ok)
	if r := c2.Pedir("a.txt", "p5"); r.Resultado != protocolo.SirveObsoleta || r.Fuente != "borde-2" {
		t.Fatalf("rechaza no pasó al siguiente: %+v", r)
	}
}

// file_doesnt_exist es final: no se prueba otro borde.
func TestFileDoesntExistEsFinal(t *testing.T) {
	a, _ := borde(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(protocolo.CabResultado, protocolo.FileDoesntExist)
		w.WriteHeader(404)
	})
	b, nb := borde(t, sirve(protocolo.Hit))
	c, _ := armar(t, a, b)
	if r := c.Pedir("x", ""); r.Resultado != protocolo.FileDoesntExist || *nb != 0 {
		t.Fatalf("%+v, borde-2 recibió %d", r, *nb)
	}
}

// Dos pedidos a la vez del mismo cliente: cada uno recibe su archivo y su
// pedido_id (la respuesta del borde falso los repite en el cuerpo).
func TestPedidosJuntosNoSeCruzan(t *testing.T) {
	b, _ := borde(t, sirve(protocolo.Hit))
	c, _ := armar(t, b)
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("q%d", i)
			r := c.Pedir(fmt.Sprintf("f%d.txt", i), id)
			if want := fmt.Sprintf("archivo:/f%d.txt:%s", i, id); string(r.Contenido) != want || r.PedidoID != id {
				t.Errorf("pedido %s recibió %q", id, r.Contenido)
			}
		}(i)
	}
	wg.Wait()
}

func TestSelectorCastigaYPerdona(t *testing.T) {
	ahora := time.Now()
	s := NuevoSelector([]string{"a", "b", "c"}, 10*time.Second)
	s.ahora = func() time.Time { return ahora }
	s.NoRespondio("a")
	if got := fmt.Sprint(s.Orden()); got != "[b c a]" {
		t.Fatalf("castigado: %s", got)
	}
	ahora = ahora.Add(11 * time.Second)
	if got := fmt.Sprint(s.Orden()); got != "[a b c]" {
		t.Fatalf("pasó el castigo: %s", got)
	}
	s.NoRespondio("b")
	s.Respondio("b")
	if got := fmt.Sprint(s.Orden()); got != "[a b c]" {
		t.Fatalf("perdonado: %s", got)
	}
}
