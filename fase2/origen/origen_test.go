// Pruebas del origen HTTP: GET, revalidación, PUT, DELETE, aviso e
// invalidación perdida. Entran por httptest. No levantan cmd/origen.
package origen

import (
	"bytes"
	"fmt"
	"io"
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
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// bordeFalso escucha por transporte y contesta a los avisos con `estado`.
// Cuenta los avisos recibidos.
type bordeFalso struct {
	dir    string
	mu     sync.Mutex
	avisos []string
}

func nuevoBordeFalso(t *testing.T, estado int) *bordeFalso {
	t.Helper()
	l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Cerrar() })
	b := &bordeFalso{dir: l.Direccion()}
	go protocolo.Servir(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.mu.Lock()
		b.avisos = append(b.avisos, r.URL.Path+" v="+r.Header.Get(protocolo.CabVersion)+" "+r.Header.Get(protocolo.CabResultado))
		b.mu.Unlock()
		w.WriteHeader(estado)
	}))
	return b
}

func (b *bordeFalso) recibidos() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.avisos...)
}

// montar arma un origen con carpeta temporal y bordes con esas direcciones de canal.
func montar(t *testing.T, canales ...string) (*Origen, *httptest.Server, string) {
	t.Helper()
	dir := t.TempDir()
	registro.Configurar(filepath.Join(dir, "logs"))
	registro.Consola(nil)
	cfg := &config.Config{Contenido: filepath.Join(dir, "contenido"), Timeout: 1}
	for i, c := range canales {
		cfg.Bordes = append(cfg.Bordes, config.Borde{Nombre: fmt.Sprintf("borde-%d", i+1), Direccion: "x", Canal: c})
	}
	o := Nuevo(cfg)
	srv := httptest.NewServer(o.Handler())
	t.Cleanup(srv.Close)
	return o, srv, dir
}

func peticion(t *testing.T, metodo, url, cuerpo string, cab map[string]string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(metodo, url, strings.NewReader(cuerpo))
	for k, v := range cab {
		req.Header.Set(k, v)
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	return r, leer(r)
}

// separarIndice aparta los avisos de indice.txt de los demás.
func separarIndice(avisos []string) (resto, indice []string) {
	for _, a := range avisos {
		if strings.HasPrefix(a, protocolo.RutaInvalidar+protocolo.RecursoIndice+" ") {
			indice = append(indice, a)
		} else {
			resto = append(resto, a)
		}
	}
	return resto, indice
}

func leer(r *http.Response) string {
	var sb strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := r.Body.Read(buf)
		sb.Write(buf[:n])
		if err != nil {
			return sb.String()
		}
	}
}

// Respuesta, revalidación y recurso que no existe.
func TestGetRevalidaYNoExiste(t *testing.T) {
	_, srv, dir := montar(t)
	os.MkdirAll(filepath.Join(dir, "contenido"), 0o755)
	os.WriteFile(filepath.Join(dir, "contenido", "a.txt"), []byte("uno"), 0o644)

	r, cuerpo := peticion(t, "GET", srv.URL+"/a.txt", "", map[string]string{protocolo.CabPedidoID: "p1"})
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabVersion) != "1" || cuerpo != "uno" {
		t.Fatalf("primer GET: %d v=%s %q", r.StatusCode, r.Header.Get(protocolo.CabVersion), cuerpo)
	}
	r, cuerpo = peticion(t, "GET", srv.URL+"/a.txt", "", map[string]string{protocolo.CabVersionLocal: "1"})
	if r.StatusCode != 304 || cuerpo != "" || r.Header.Get(protocolo.CabMisma) != "si" {
		t.Fatalf("misma versión: %d %q", r.StatusCode, cuerpo)
	}
	// Cambio por fuera del origen: la versión sube y viaja el archivo.
	os.WriteFile(filepath.Join(dir, "contenido", "a.txt"), []byte("dos"), 0o644)
	r, cuerpo = peticion(t, "GET", srv.URL+"/a.txt", "", map[string]string{protocolo.CabVersionLocal: "1"})
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabVersion) != "2" || cuerpo != "dos" || r.Header.Get(protocolo.CabMisma) != "no" {
		t.Fatalf("versión nueva: %d v=%s %q", r.StatusCode, r.Header.Get(protocolo.CabVersion), cuerpo)
	}
	r, _ = peticion(t, "GET", srv.URL+"/nada.txt", "", nil)
	if r.StatusCode != 404 || r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
		t.Fatalf("no existe: %d", r.StatusCode)
	}
	r, _ = peticion(t, "GET", srv.URL+"/..%2Fsecreto", "", nil)
	if r.StatusCode != 400 {
		t.Fatalf("ruta fuera de contenido: %d", r.StatusCode)
	}
}

// PUT crea y sube la versión; DELETE borra. Los tres avisos llegan a los
// tres bordes, con el borrado marcado.
func TestPutDeleteInvalidanAlosBordes(t *testing.T) {
	b1, b2 := nuevoBordeFalso(t, 200), nuevoBordeFalso(t, 200)
	_, srv, dir := montar(t, b1.dir, b2.dir)

	r, _ := peticion(t, "PUT", srv.URL+"/n.txt", "contenido 1", nil)
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabVersion) != "1" || r.Header.Get(protocolo.CabBordes) != "borde-1,borde-2" {
		t.Fatalf("PUT nuevo: %d v=%s bordes=%s", r.StatusCode, r.Header.Get(protocolo.CabVersion), r.Header.Get(protocolo.CabBordes))
	}
	r, _ = peticion(t, "PUT", srv.URL+"/n.txt", "contenido 1", nil) // mismo contenido: igual sube
	if r.Header.Get(protocolo.CabVersion) != "2" {
		t.Fatalf("PUT igual debería subir la versión, vino %s", r.Header.Get(protocolo.CabVersion))
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "contenido", "n.txt")); string(b) != "contenido 1" {
		t.Fatalf("archivo en disco: %q", b)
	}
	r, _ = peticion(t, "DELETE", srv.URL+"/n.txt", "", nil)
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabVersion) != "3" {
		t.Fatalf("DELETE: %d v=%s", r.StatusCode, r.Header.Get(protocolo.CabVersion))
	}
	r, _ = peticion(t, "GET", srv.URL+"/n.txt", "", nil)
	if r.StatusCode != 404 {
		t.Fatalf("tras DELETE, GET: %d", r.StatusCode)
	}
	for _, b := range []*bordeFalso{b1, b2} {
		av, indice := separarIndice(b.recibidos())
		// El índice avisa al crear (v2; la v1 es el índice vacío del arranque)
		// y al borrar (v3). El PUT que solo modifica no lo toca.
		if len(indice) != 2 || indice[0] != "/_invalidar/indice.txt v=2 " || indice[1] != "/_invalidar/indice.txt v=3 " {
			t.Fatalf("avisos del índice: %q", indice)
		}
		if len(av) != 3 || av[0] != "/_invalidar/n.txt v=1 " || av[2] != "/_invalidar/n.txt v=3 "+protocolo.FileDoesntExist {
			t.Fatalf("avisos: %q", av)
		}
	}
}

// Invalidación perdida: un borde recibe y no aplica (202), otro no está.
// Los dos quedan fuera de bordes= y el historial dice por qué.
func TestInvalidacionPerdidaYBordeQueNoEsta(t *testing.T) {
	ok, perdido := nuevoBordeFalso(t, 200), nuevoBordeFalso(t, 202)
	l, _ := transporte.Escuchar("127.0.0.1:0", time.Second)
	caido := l.Direccion()
	l.Cerrar()
	_, srv, dir := montar(t, ok.dir, perdido.dir, caido)

	r, _ := peticion(t, "PUT", srv.URL+"/n.txt", "x", map[string]string{protocolo.CabPedidoID: "pp1"})
	if got := r.Header.Get(protocolo.CabBordes); got != "borde-1" {
		t.Fatalf("avisados: %q", got)
	}
	log, _ := os.ReadFile(filepath.Join(dir, "logs", "origen.log"))
	s := string(log)
	for _, quiero := range []string{
		"pedido=pp1 nodo_caido destino=borde-3",
		"pedido=pp1 invalidar recurso=n.txt version=1 bordes=borde-1 perdido=borde-2 sin_respuesta=borde-3",
	} {
		if !strings.Contains(s, quiero) {
			t.Fatalf("falta %q en:\n%s", quiero, s)
		}
	}
}

// F2-S21: tres bordes piden a la vez, cada uno su archivo y repetido varias
// veces, y cada uno recibe el suyo con su pedido_id. Con -race, además,
// comprueba que la tabla de versiones está protegida.
func TestVariosBordesAlaVezCadaUnoElSuyo(t *testing.T) {
	_, srv, dir := montar(t)
	os.MkdirAll(filepath.Join(dir, "contenido"), 0o755)
	const bordes, vueltas = 3, 20
	for i := 0; i < bordes; i++ {
		os.WriteFile(filepath.Join(dir, "contenido", fmt.Sprintf("f%d.txt", i)), []byte(fmt.Sprintf("bytes-del-archivo-%d", i)), 0o644)
	}
	var wg sync.WaitGroup
	errs := make(chan string, bordes*vueltas)
	for i := 0; i < bordes; i++ {
		for v := 0; v < vueltas; v++ {
			wg.Add(1)
			go func(i, v int) {
				defer wg.Done()
				id := fmt.Sprintf("b%d-%d", i, v)
				req, _ := http.NewRequest("GET", fmt.Sprintf("%s/f%d.txt", srv.URL, i), nil)
				req.Header.Set(protocolo.CabPedidoID, id)
				r, err := http.DefaultClient.Do(req)
				if err != nil {
					errs <- err.Error()
					return
				}
				defer r.Body.Close()
				cuerpo := leer(r)
				if cuerpo != fmt.Sprintf("bytes-del-archivo-%d", i) || r.Header.Get(protocolo.CabVersion) != "1" {
					errs <- fmt.Sprintf("%s recibió %q v=%s", id, cuerpo, r.Header.Get(protocolo.CabVersion))
				}
			}(i, v)
		}
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
	log, _ := os.ReadFile(filepath.Join(dir, "logs", "origen.log"))
	if n := strings.Count(string(log), " responde "); n != bordes*vueltas {
		t.Fatalf("esperaba %d líneas responde, hay %d", bordes*vueltas, n)
	}
	for i := 0; i < bordes; i++ {
		if !strings.Contains(string(log), fmt.Sprintf("pedido=b%d-%d responde recurso=f%d.txt version=1", i, vueltas-1, i)) {
			t.Fatalf("falta la línea del pedido b%d-%d", i, vueltas-1)
		}
	}
}

// Un PUT binario se guarda y el GET devuelve los mismos bytes, también
// el 0 y el 0xff. No se interpreta como texto.
func TestPutYGetBinarioNoSeTrataComoTexto(t *testing.T) {
	_, srv, dir := montar(t)
	datos := []byte{0, 1, 0xff, 'a', 0, '\n', 0xfe}
	req, err := http.NewRequest(http.MethodPut, srv.URL+"/bloque.bin", bytes.NewReader(datos))
	if err != nil {
		t.Fatal(err)
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatalf("PUT binario: %d", r.StatusCode)
	}
	enDisco, err := os.ReadFile(filepath.Join(dir, "contenido", "bloque.bin"))
	if err != nil || !bytes.Equal(enDisco, datos) {
		t.Fatalf("disco: %v %v", enDisco, err)
	}
	gr, err := http.Get(srv.URL + "/bloque.bin")
	if err != nil {
		t.Fatal(err)
	}
	defer gr.Body.Close()
	cuerpo, err := io.ReadAll(gr.Body)
	if err != nil || gr.StatusCode != 200 || !bytes.Equal(cuerpo, datos) {
		t.Fatalf("GET binario: %d %v %v", gr.StatusCode, cuerpo, err)
	}
}
