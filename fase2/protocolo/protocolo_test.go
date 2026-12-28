// Pruebas de Pedir, Servir y LeerCuerpo: ida y vuelta, 304, nodo_caido y
// cuerpos binarios. Arman un oyente en 127.0.0.1. No levantan origen ni borde.
package protocolo

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

func servidor(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	o, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { o.Cerrar() })
	go Servir(o, h)
	return o.Direccion()
}

func TestIdaYVueltaConCuerpoYCabeceras(t *testing.T) {
	dir := servidor(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.Header().Set(CabVersion, "7")
		w.Header().Set(CabPedidoID, r.Header.Get(CabPedidoID))
		w.WriteHeader(201)
		w.Write(append([]byte(r.Method+" "+r.URL.Path+" "), b...))
	})
	r, err := Pedir(dir, time.Second, "PUT", "/a.txt", map[string]string{CabPedidoID: "abc"}, []byte("hola\x00mundo"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Estado != 201 || r.Cabeceras.Get(CabVersion) != "7" || r.Cabeceras.Get(CabPedidoID) != "abc" {
		t.Fatalf("respuesta: %+v", r)
	}
	if string(r.Cuerpo) != "PUT /a.txt hola\x00mundo" {
		t.Fatalf("cuerpo: %q", r.Cuerpo)
	}
}

func TestSinCuerpo304(t *testing.T) {
	dir := servidor(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(CabMisma, "si")
		w.WriteHeader(304)
	})
	r, err := Pedir(dir, time.Second, "GET", "/a.txt", map[string]string{CabVersionLocal: "3"}, nil)
	if err != nil || r.Estado != 304 || len(r.Cuerpo) != 0 || r.Cabeceras.Get(CabMisma) != "si" {
		t.Fatalf("304: %+v %v", r, err)
	}
}

func TestCuerpoBinarioMayorQue16MiB(t *testing.T) {
	cuerpo := make([]byte, 17<<20)
	for i := range cuerpo {
		cuerpo[i] = byte(i)
	}
	cuerpo[0], cuerpo[1] = 0, 0xff
	dir := servidor(t, func(w http.ResponseWriter, r *http.Request) {
		b, err := LeerCuerpo(r.Body, MaxCuerpo)
		if err != nil {
			t.Error(err)
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write(b)
	})
	r, err := Pedir(dir, 10*time.Second, "PUT", "/bloque.bin", nil, cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	if r.Estado != 200 || !bytes.Equal(r.Cuerpo, cuerpo) {
		t.Fatalf("cuerpo: estado %d largo %d", r.Estado, len(r.Cuerpo))
	}
}

func TestLeerCuerpoNoRecorta(t *testing.T) {
	_, err := LeerCuerpo(bytes.NewReader([]byte("abcd")), 3)
	if err != ErrCuerpoGrande {
		t.Fatalf("tenía que fallar sin recortar: %v", err)
	}
	b, err := LeerCuerpo(bytes.NewReader([]byte{0, 0xff, 'a'}), 3)
	if err != nil || !bytes.Equal(b, []byte{0, 0xff, 'a'}) {
		t.Fatalf("bytes: %v %v", b, err)
	}
}

// Nadie escucha en esa dirección. El error es nodo_caido y llega enseguida:
// un intento rechazado tarda milisegundos, así que un Pedir que reintentara
// con pausas o esperara el plazo entero (2 s) no pasa el tope de 500 ms.
// Se repite con n = 2, 3 y 4 llamadores a la vez y m = 4 pedidos cada uno.
func TestNodoCaidoNoReintenta(t *testing.T) {
	o, _ := transporte.Escuchar("127.0.0.1:0", time.Second)
	dir := o.Direccion()
	o.Cerrar()
	const plazo, tope, m = 2 * time.Second, 500 * time.Millisecond, 4
	for _, n := range []int{1, 2, 3, 4} {
		errs := make(chan string, n*m)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < m; j++ {
					antes := time.Now()
					_, err := Pedir(dir, plazo, "GET", "/a", nil, nil)
					tardo := time.Since(antes)
					f, ok := err.(*transporte.Fallo)
					if !ok || f.Clase != transporte.NodoCaido {
						errs <- fmt.Sprintf("esperaba nodo_caido, vino %v", err)
					}
					if tardo > tope {
						errs <- fmt.Sprintf("tardó %v: reintentó o esperó el plazo", tardo)
					}
				}
			}()
		}
		wg.Wait()
		close(errs)
		for e := range errs {
			t.Errorf("n=%d: %s", n, e)
		}
	}
}

// Quien atiende gasta más que el plazo de su oyente antes de responder (la
// intermedia esperando al origen). La respuesta sale igual: el plazo del
// envío cuenta desde que se decide.
func TestRespuestaSaleAunqueElManejadorTarde(t *testing.T) {
	l, err := transporte.Escuchar("127.0.0.1:0", 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Cerrar() })
	go Servir(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond)
		w.Write([]byte("tarde"))
	}))
	r, err := Pedir(l.Direccion(), 2*time.Second, http.MethodGet, "/a.txt", nil, nil)
	if err != nil || string(r.Cuerpo) != "tarde" {
		t.Fatalf("respuesta: %v %v", r, err)
	}
}
