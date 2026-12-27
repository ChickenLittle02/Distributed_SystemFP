// Pruebas de la tabla y de su HTTP. El reloj se mueve a mano.
package directorio

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

func conReloj(t *testing.T) (*Tabla, func(time.Duration)) {
	t.Helper()
	registro.Configurar(t.TempDir())
	registro.Consola(nil)
	ahora := time.Date(2026, 12, 26, 17, 0, 0, 0, time.UTC)
	tb := NuevaTabla(6 * time.Second)
	tb.ahora = func() time.Time { return ahora }
	tb.desde, tb.visto = ahora, ahora
	return tb, func(d time.Duration) {
		for ; d > 0; d -= time.Second { // como Vigilar: pasa cada segundo
			ahora = ahora.Add(time.Second)
			tb.Foto()
		}
	}
}

func nodo(i int, enc int64) Nodo {
	return Nodo{Nombre: fmt.Sprintf("borde-%d", i), Rol: "borde", Direccion: fmt.Sprintf("127.0.0.1:%d", 8000+i),
		Canal: fmt.Sprintf("127.0.0.1:%d", 8100+i), Encarnacion: enc}
}

func nombres(f Foto) string {
	var xs []string
	for _, n := range f.Nodos {
		xs = append(xs, n.Nombre)
	}
	return strings.Join(xs, ",")
}

// n nodos laten cada 2 s; el último calla. Sale a los 6 s de su último
// latido, no antes, y los demás se quedan.
func TestQuienCallaSaleALosSeisSegundos(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			tb, avanzar := conReloj(t)
			for i := 1; i <= n; i++ {
				tb.Latido(nodo(i, 1))
			}
			for s := 2; s <= 6; s += 2 {
				avanzar(2 * time.Second)
				if s < 6 && len(tb.Barrer()) != 0 {
					t.Fatalf("a los %d s retiró a alguien", s)
				}
				for i := 1; i < n; i++ {
					if got := tb.Latido(nodo(i, 1)); got != Renovado {
						t.Fatalf("borde-%d: %s", i, got)
					}
				}
			}
			fuera := tb.Barrer()
			if len(fuera) != 1 || fuera[0].Nombre != fmt.Sprintf("borde-%d", n) {
				t.Fatalf("retirados: %v", fuera)
			}
			if f := tb.Foto(); len(f.Nodos) != n-1 {
				t.Fatalf("quedan %s", nombres(f))
			}
		})
	}
}

// Un latido demorado del arranque anterior no pisa al nuevo ni le alarga la
// concesión. Si el nuevo ya venció, el nombre está libre.
func TestLatidoDelArranqueAnterior(t *testing.T) {
	tb, avanzar := conReloj(t)
	viejo, nuevo := nodo(1, 10), nodo(1, 20)
	nuevo.Canal = "127.0.0.1:9101"
	if a, b, c := tb.Latido(viejo), tb.Latido(nuevo), tb.Latido(viejo); a != Nuevo || b != Nuevo || c != Rechazado {
		t.Fatalf("%s %s %s", a, b, c)
	}
	avanzar(5 * time.Second)
	tb.Latido(viejo)
	if f := tb.Foto(); f.Nodos[0].Canal != "127.0.0.1:9101" {
		t.Fatalf("ganó el viejo: %+v", f.Nodos)
	}
	avanzar(time.Second)
	if f := tb.Foto(); len(f.Nodos) != 0 {
		t.Fatalf("el latido viejo alargó la concesión: %+v", f.Nodos)
	}
	if got := tb.Latido(viejo); got != Nuevo {
		t.Fatalf("con el nombre libre: %s", got)
	}
}

// La foto es completa tras una concesión entera escuchando. Si el proceso
// estuvo parado, no culpa a los nodos y vuelve a empezar.
func TestFotoCompletaYPausa(t *testing.T) {
	tb, avanzar := conReloj(t)
	tb.Latido(nodo(1, 1))
	avanzar(5 * time.Second)
	if tb.Foto().Completa {
		t.Fatal("completa a los 5 s")
	}
	tb.Latido(nodo(1, 1))
	avanzar(time.Second)
	if !tb.Foto().Completa {
		t.Fatal("incompleta a los 6 s")
	}
	antes := tb.ahora()
	tb.ahora = func() time.Time { return antes.Add(time.Minute) }
	if fuera, f := tb.Barrer(), tb.Foto(); len(fuera) != 0 || len(f.Nodos) != 1 || f.Completa {
		t.Fatalf("tras la pausa: fuera=%v foto=%+v", fuera, f)
	}
}

func TestHTTPDelDirectorio(t *testing.T) {
	tb, _ := conReloj(t)
	h := NuevoServidor("directorio-1", tb).Handler()
	pedir := func(metodo, ruta string, cuerpo any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(cuerpo)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(metodo, ruta, strings.NewReader(string(b))))
		return w
	}
	bueno := nodo(1, 5)
	con := func(f func(*Nodo)) Nodo { n := bueno; f(&n); return n }
	for _, c := range []struct {
		nombre, metodo, ruta string
		cuerpo               any
		estado               int
	}{
		{"registra", "POST", "/_latido/borde-1", bueno, 200},
		{"anterior", "POST", "/_latido/borde-1", con(func(n *Nodo) { n.Encarnacion = 4 }), 409},
		{"otro_nombre", "POST", "/_latido/borde-2", bueno, 400},
		{"rol", "POST", "/_latido/borde-1", con(func(n *Nodo) { n.Rol = "jefe" }), 400},
		{"nombre_dns", "POST", "/_latido/borde-1", con(func(n *Nodo) { n.Canal = "localhost:1" }), 400},
		{"cero", "POST", "/_latido/borde-1", con(func(n *Nodo) { n.Canal = "0.0.0.0:1" }), 400},
		{"sin_direccion", "POST", "/_latido/borde-1", con(func(n *Nodo) { n.Direccion = "" }), 400},
		{"sin_encarnacion", "POST", "/_latido/borde-1", con(func(n *Nodo) { n.Encarnacion = 0 }), 400},
		{"basura", "POST", "/_latido/borde-1", "x", 400},
		{"metodo", "GET", "/_latido/borde-1", nil, 405},
		{"nodos", "GET", "/_nodos", nil, 200},
		{"ruta", "GET", "/a.txt", nil, 404},
	} {
		w := pedir(c.metodo, c.ruta, c.cuerpo)
		if w.Code != c.estado {
			t.Errorf("%s: %d, se esperaba %d", c.nombre, w.Code, c.estado)
		}
		if c.estado == http.StatusOK || c.estado == http.StatusConflict {
			var f Foto
			if err := json.Unmarshal(w.Body.Bytes(), &f); err != nil || len(f.Nodos) != 1 || f.Nodos[0] != bueno {
				t.Errorf("%s: foto %s", c.nombre, w.Body)
			}
		}
	}
}
