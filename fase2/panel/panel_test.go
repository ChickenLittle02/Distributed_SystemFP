// Pruebas de la página de la exposición sin procesos: el historial por
// pedido_id, a quién va el PUT (al origen que escribe, con n = 2, 3 y 4
// orígenes), la lista de cachés (los de la configuración más los que laten
// en el directorio, con n = 2, 3 y 4 bordes) y que una red caída no cuelga
// la página ni le hace escribir nada. Los nodos son de mentira o, para los
// bordes, un borde de verdad sin origen. La página contra la red entera
// está en fase2/expo.
package panel

import (
	"encoding/json"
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

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

func escuchar(t *testing.T, h http.Handler) string {
	t.Helper()
	l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Cerrar() })
	go protocolo.Servir(l, h)
	return l.Direccion()
}

// puertoMuerto da una dirección donde nadie escucha.
func puertoMuerto(t *testing.T) string {
	t.Helper()
	l, err := transporte.Escuchar("127.0.0.1:0", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	dir := l.Direccion()
	l.Cerrar()
	return dir
}

func pedirJSON(t *testing.T, metodo, url, cuerpo string, v any) int {
	t.Helper()
	req, err := http.NewRequest(metodo, url, strings.NewReader(cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	datos, _ := io.ReadAll(resp.Body)
	if v != nil {
		if err := json.Unmarshal(datos, v); err != nil {
			t.Fatalf("%s %s: %d %s", metodo, url, resp.StatusCode, datos)
		}
	}
	return resp.StatusCode
}

func TestHistorialSigueUnPedidoDePuntaAPunta(t *testing.T) {
	dir := t.TempDir()
	archivos := map[string]string{
		"lector-panel.log": "10:00:00.100 lector-panel pedido=abc pide recurso=a.txt borde=borde-2\n10:00:00.900 lector-panel pedido=abc recibe resultado=miss\n10:00:05.000 lector-panel pedido=zzz pide recurso=b.txt\n",
		"borde-2.log":      "10:00:00.200 borde-2 pedido=abc pide_origen recurso=a.txt destino=siguiente\n10:00:00.800 borde-2 pedido=abc miss recurso=a.txt version=3\nesto no es una línea\n\n",
		"intermedia.log":   "10:00:00.300 intermedia pedido=abc pide_origen recurso=a.txt\n",
		"origen-1.log":     "09:59:00.000 origen-1 pedido=arranque listo\n10:00:00.400 origen-1 pedido=abc sirve recurso=a.txt version=3\n",
		"notas.txt":        "10:00:00.000 otro pedido=abc no_cuenta\n",
	}
	for n, texto := range archivos {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(texto), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := LeerHistorial(dir, "", "abc", 0)
	var orden []string
	for _, l := range h.Lineas {
		orden = append(orden, l.Nodo+":"+l.Operacion)
	}
	quiere := "lector-panel:pide borde-2:pide_origen intermedia:pide_origen origen-1:sirve borde-2:miss lector-panel:recibe"
	if strings.Join(orden, " ") != quiere {
		t.Fatalf("pedido abc:\n tengo  %s\n quiero %s", strings.Join(orden, " "), quiere)
	}
	if h.Lineas[3].Datos != "recurso=a.txt version=3" || h.Lineas[3].Hora != "10:00:00.400" || h.Lineas[3].Pedido != "abc" {
		t.Fatalf("línea del origen: %+v", h.Lineas[3])
	}
	if strings.Join(h.Nodos, ",") != "borde-2,intermedia,lector-panel,origen-1" {
		t.Fatalf("nodos: %v", h.Nodos)
	}
	if h := LeerHistorial(dir, "borde-2", "", 0); len(h.Lineas) != 2 {
		t.Fatalf("solo borde-2: %+v", h.Lineas)
	}
	if h := LeerHistorial(dir, "", "", 2); len(h.Lineas) != 2 || h.Total != 8 || h.Lineas[1].Pedido != "zzz" {
		t.Fatalf("las dos últimas de 8: total=%d %+v", h.Total, h.Lineas)
	}
	if h := LeerHistorial(filepath.Join(dir, "no-existe"), "", "", 0); len(h.Lineas) != 0 || len(h.Nodos) != 0 {
		t.Fatalf("carpeta que no existe: %+v", h)
	}
}

// origenFalso contesta /_estado por el canal y cuenta los PUT y DELETE que
// le llegan por HTTP.
type origenFalso struct {
	mu       sync.Mutex
	rol      string
	recibido []string
	contesta func(w http.ResponseWriter, r *http.Request)
}

func (o *origenFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	datos, _ := io.ReadAll(r.Body)
	o.mu.Lock()
	o.recibido = append(o.recibido, r.Method+" "+r.URL.Path+" "+string(datos)+" pedido="+r.Header.Get(protocolo.CabPedidoID))
	f := o.contesta
	o.mu.Unlock()
	if f != nil {
		f(w, r)
		return
	}
	w.Header().Set(protocolo.CabVersion, "7")
	w.Header().Set(protocolo.CabBordes, "borde-1,borde-2")
	w.Header().Set(origen.CabRespaldo, "origen-x=aplicado")
}

func (o *origenFalso) vistos() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.recibido...)
}

func TestPublicarVaAlOrigenQueEscribe(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			cfg := &config.Config{Timeout: 1, Logs: t.TempDir()}
			var falsos []*origenFalso
			for i := 0; i < n; i++ {
				o := &origenFalso{rol: config.RolRespaldo}
				nombre := fmt.Sprintf("origen-%d", i+1)
				canal := escuchar(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					o.mu.Lock()
					e := origen.Estado{Nombre: nombre, Rol: o.rol, Mandato: 1}
					o.mu.Unlock()
					_ = json.NewEncoder(w).Encode(e)
				}))
				srv := httptest.NewServer(o)
				t.Cleanup(srv.Close)
				cfg.Origenes = append(cfg.Origenes, config.Origen{Nombre: nombre, HTTP: strings.TrimPrefix(srv.URL, "http://"), Canal: canal})
				falsos = append(falsos, o)
			}
			// Escribe el último de la lista: la página lo elige por su rol,
			// no por el orden.
			falsos[n-1].rol = config.RolPrimario
			pag := httptest.NewServer(Nuevo(cfg, "", LectorLista).Handler())
			t.Cleanup(pag.Close)

			var filas []FilaOrigen
			pedirJSON(t, http.MethodGet, pag.URL+"/api/origenes", "", &filas)
			if len(filas) != n || !filas[n-1].Contesta || filas[n-1].Estado.Rol != config.RolPrimario || filas[0].Estado.Rol != config.RolRespaldo {
				t.Fatalf("lectura de los orígenes: %+v", filas)
			}

			var pub Publicacion
			pedirJSON(t, http.MethodPut, pag.URL+"/api/archivo?recurso=a.txt", "hola", &pub)
			if pub.Estado != 200 || pub.Origen != fmt.Sprintf("origen-%d", n) || pub.Version != "7" || pub.Avisados != "borde-1,borde-2" || pub.Respaldo != "origen-x=aplicado" || pub.PedidoID == "" {
				t.Fatalf("PUT: %+v", pub)
			}
			pedirJSON(t, http.MethodDelete, pag.URL+"/api/archivo?recurso=a.txt", "", &pub)
			got := falsos[n-1].vistos()
			if len(got) != 2 || !strings.HasPrefix(got[0], "PUT /a.txt hola pedido=") || !strings.HasPrefix(got[1], "DELETE /a.txt  pedido=") || strings.HasSuffix(got[0], "pedido=") {
				t.Fatalf("al primario le llegó: %q", got)
			}
			for i := 0; i < n-1; i++ {
				if v := falsos[i].vistos(); len(v) != 0 {
					t.Fatalf("origen-%d no escribe y recibió %q", i+1, v)
				}
			}

			// Nadie dice ser primario: va al primero, que contesta 403 y
			// señala a otro. La página lo repite allí una sola vez.
			falsos[n-1].mu.Lock()
			falsos[n-1].rol = config.RolRespaldo
			falsos[n-1].mu.Unlock()
			falsos[0].mu.Lock()
			falsos[0].contesta = func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(protocolo.CabPrimarioHTTP, cfg.Origenes[1].HTTP)
				http.Error(w, "respaldo_no_publica", http.StatusForbidden)
			}
			falsos[0].mu.Unlock()
			pedirJSON(t, http.MethodPut, pag.URL+"/api/archivo?recurso=b.txt", "chao", &pub)
			if pub.Estado != 200 || pub.Origen != "origen-2" || len(falsos[0].vistos()) != 1 || len(falsos[1].vistos()) == 0 {
				t.Fatalf("tras el 403: %+v; origen-1 vio %q", pub, falsos[0].vistos())
			}

			// Nombres que no son un archivo, y métodos que no son publicar.
			for _, malo := range []string{"", "a/b.txt", "_estado", ".estado.json", "con espacio.txt"} {
				if st := pedirJSON(t, http.MethodPut, pag.URL+"/api/archivo?recurso="+strings.ReplaceAll(malo, " ", "%20"), "x", &pub); st != http.StatusBadRequest {
					t.Errorf("nombre %q: %d", malo, st)
				}
			}
			if st := pedirJSON(t, http.MethodGet, pag.URL+"/api/archivo?recurso=a.txt", "", nil); st != http.StatusMethodNotAllowed {
				t.Errorf("GET /api/archivo: %d", st)
			}
			if st := pedirJSON(t, http.MethodPost, pag.URL+"/api/origenes", "", nil); st != http.StatusMethodNotAllowed {
				t.Errorf("POST /api/origenes: %d", st)
			}
		})
	}
}

func TestCachesJuntaLaListaConElDirectorio(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			dir := t.TempDir()
			registro.Configurar(filepath.Join(dir, "logs"))
			registro.Consola(nil)
			cfg := &config.Config{Timeout: 1, TTL: 30, StaleLimit: 60, Capacidad: 160, Logs: filepath.Join(dir, "logs"), OrigenCanal: puertoMuerto(t)}
			foto := directorio.Foto{Completa: true}
			// n bordes vivos: todos menos el último están en el JSON; el
			// último se dio de alta después y solo sale por el directorio.
			for i := 1; i <= n; i++ {
				nombre := fmt.Sprintf("borde-%d", i)
				canal := escuchar(t, borde.Nuevo(nombre, cfg).Avisos())
				if i < n {
					cfg.Bordes = append(cfg.Bordes, config.Borde{Nombre: nombre, Direccion: "127.0.0.1:1", Canal: canal})
				}
				foto.Nodos = append(foto.Nodos, directorio.Nodo{Nombre: nombre, Rol: config.RolBorde, Direccion: "127.0.0.1:1", Canal: canal})
			}
			// Uno más en el JSON que no arrancó.
			cfg.Bordes = append(cfg.Bordes, config.Borde{Nombre: "borde-apagado", Direccion: "127.0.0.1:1", Canal: puertoMuerto(t)})
			foto.Nodos = append(foto.Nodos, directorio.Nodo{Nombre: "origen-1", Rol: config.RolPrimario, Canal: "127.0.0.1:1"})
			canalDir := escuchar(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != directorio.RutaNodos {
					http.NotFound(w, r)
					return
				}
				_ = json.NewEncoder(w).Encode(foto)
			}))
			cfg.Directorios = []config.Directorio{{Nombre: "directorio-1", Canal: canalDir}, {Nombre: "directorio-2", Canal: puertoMuerto(t)}}
			pag := httptest.NewServer(Nuevo(cfg, "", LectorLista).Handler())
			t.Cleanup(pag.Close)

			var dirs []FilaDirectorio
			pedirJSON(t, http.MethodGet, pag.URL+"/api/directorios", "", &dirs)
			if len(dirs) != 2 || !dirs[0].Contesta || len(dirs[0].Foto.Nodos) != n+1 || dirs[1].Contesta || dirs[1].Error == "" {
				t.Fatalf("directorios: %+v", dirs)
			}
			var filas []FilaCache
			pedirJSON(t, http.MethodGet, pag.URL+"/api/caches", "", &filas)
			if len(filas) != n+1 {
				t.Fatalf("filas: %+v", filas)
			}
			por := map[string]FilaCache{}
			for _, f := range filas {
				por[f.Nombre] = f
			}
			for i := 1; i <= n; i++ {
				f := por[fmt.Sprintf("borde-%d", i)]
				if !f.Contesta || !f.EnDirectorio || f.EnLista != (i < n) || f.Vista == nil || f.Vista.Nodo != f.Nombre || f.Vista.Capacidad != 160 {
					t.Errorf("borde-%d: %+v", i, f)
				}
			}
			if f := por["borde-apagado"]; f.Contesta || f.EnDirectorio || !f.EnLista || f.Error == "" {
				t.Errorf("borde-apagado: %+v", f)
			}
			if _, hay := por["origen-1"]; hay {
				t.Error("un origen no es una caché")
			}
		})
	}
}

func TestRedCaidaNoCuelgaNiEscribe(t *testing.T) {
	dir := t.TempDir()
	logs := filepath.Join(dir, "logs")
	cfg := &config.Config{Timeout: 0.3, Logs: logs, Jerarquia: true,
		Intermedia:  config.Intermedia{Nombre: "intermedia", Canal: puertoMuerto(t)},
		Origenes:    []config.Origen{{Nombre: "origen-1", HTTP: puertoMuerto(t), Canal: puertoMuerto(t)}, {Nombre: "origen-2", HTTP: puertoMuerto(t), Canal: puertoMuerto(t)}},
		Bordes:      []config.Borde{{Nombre: "borde-1", Direccion: puertoMuerto(t), Canal: puertoMuerto(t)}},
		Directorios: []config.Directorio{{Nombre: "directorio-1", Canal: puertoMuerto(t)}},
	}
	pag := httptest.NewServer(Nuevo(cfg, logs, LectorLista).Handler())
	t.Cleanup(pag.Close)
	inicio := time.Now()
	var red Red
	pedirJSON(t, http.MethodGet, pag.URL+"/api/red", "", &red)
	if len(red.Origenes) != 2 || !red.Jerarquia || red.Lector != LectorLista || red.Intermedia == "" {
		t.Fatalf("red: %+v", red)
	}
	var os1 []FilaOrigen
	pedirJSON(t, http.MethodGet, pag.URL+"/api/origenes", "", &os1)
	var cs []FilaCache
	pedirJSON(t, http.MethodGet, pag.URL+"/api/caches", "", &cs)
	var ds []FilaDirectorio
	pedirJSON(t, http.MethodGet, pag.URL+"/api/directorios", "", &ds)
	if len(os1) != 2 || os1[0].Contesta || os1[0].Error == "" || len(cs) != 2 || cs[0].Rol != config.RolIntermedia || cs[0].Contesta || len(ds) != 1 || ds[0].Contesta {
		t.Fatalf("todo caído: %+v %+v %+v", os1, cs, ds)
	}
	var pub Publicacion
	if st := pedirJSON(t, http.MethodPut, pag.URL+"/api/archivo?recurso=a.txt", "x", &pub); st != http.StatusBadGateway || pub.Error == "" {
		t.Fatalf("PUT sin orígenes: %d %+v", st, pub)
	}
	var h Historial
	pedirJSON(t, http.MethodGet, pag.URL+"/api/logs", "", &h)
	if time.Since(inicio) > 5*time.Second {
		t.Fatalf("las lecturas tardaron %v con la red caída", time.Since(inicio))
	}
	// La página no escribió nada: la carpeta de logs ni existe.
	if _, err := os.Stat(logs); !os.IsNotExist(err) {
		entradas, _ := os.ReadDir(logs)
		t.Fatalf("la página escribió en %s: %v", logs, entradas)
	}
	resp, err := http.Get(pag.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	html, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, trozo := range []string{"<title>", "Orígenes", "Cachés", "Directorios", "Lector", "Historial", "Nodos"} {
		if !strings.Contains(string(html), trozo) {
			t.Errorf("a la página le falta %q", trozo)
		}
	}
	if resp, _ := http.Get(pag.URL + "/otra"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("/otra: %d", resp.StatusCode)
	}
}
