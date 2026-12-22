package borde

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// origenFalso habla el HTTP del canal (protocolo.Servir). Cuenta cada GET
// y puede quedarse callado para probar el plazo y el cerrojo.
type origenFalso struct {
	mu             sync.Mutex
	archivos       map[string][]byte
	version        map[string]int
	gets           int
	metodos        []string
	vioLocal       bool
	locales        []string
	escritos       int
	confirmarMisma bool          // si la versión local coincide, 304 sin cuerpo
	espera         chan struct{} // si no es nil y el recurso está en frenar, no contesta
	frenar         string
	entro          chan struct{}
}

func nuevoOrigen() *origenFalso {
	return &origenFalso{archivos: map[string][]byte{}, version: map[string]int{}}
}

func (o *origenFalso) poner(nombre string, datos []byte, version int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.archivos[nombre] = datos
	o.version[nombre] = version
}

func (o *origenFalso) cuantos() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.gets
}

func (o *origenFalso) bytesEscritos() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.escritos
}

func (o *origenFalso) versionLocal(i int) string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if i < 0 || i >= len(o.locales) {
		return ""
	}
	return o.locales[i]
}

func (o *origenFalso) misma(activo bool) {
	o.mu.Lock()
	o.confirmarMisma = activo
	o.mu.Unlock()
}

func (o *origenFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	recurso := strings.TrimPrefix(r.URL.Path, "/")
	o.mu.Lock()
	o.metodos = append(o.metodos, r.Method)
	o.gets++
	local := r.Header.Get(protocolo.CabVersionLocal)
	o.locales = append(o.locales, local)
	if local != "" {
		o.vioLocal = true
	}
	esperar := o.espera != nil && recurso == o.frenar
	datos, ok := o.archivos[recurso]
	version := o.version[recurso]
	entro := o.entro
	espera := o.espera
	confirmar := o.confirmarMisma
	o.mu.Unlock()

	if esperar {
		if entro != nil {
			entro <- struct{}{}
		}
		<-espera
	}
	if !ok {
		w.Header().Set(protocolo.CabResultado, protocolo.FileDoesntExist)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set(protocolo.CabVersion, strconv.Itoa(version))
	if confirmar && local == strconv.Itoa(version) {
		w.Header().Set(protocolo.CabMisma, "si")
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if local != "" {
		w.Header().Set(protocolo.CabMisma, "no")
	}
	w.WriteHeader(http.StatusOK)
	n, _ := w.Write(datos)
	o.mu.Lock()
	o.escritos += n
	o.mu.Unlock()
}

type banco struct {
	borde *Borde
	url   string
	canal string
	orig  *origenFalso
	logs  string
	reloj time.Time
}

func montar(t *testing.T, plazo time.Duration) *banco {
	t.Helper()
	orig := nuevoOrigen()
	l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Cerrar() })
	go protocolo.Servir(l, orig)

	dir := t.TempDir()
	registro.Configurar(filepath.Join(dir, "logs"))
	registro.Consola(nil)
	ahora := time.Date(2026, 12, 10, 13, 0, 0, 0, time.Local)
	cfg := &config.Config{
		OrigenCanal: l.Direccion(),
		TTL:         30,
		Timeout:     plazo.Seconds(),
	}
	b := Nuevo("borde-1", cfg)
	b.ahora = func() time.Time { return ahora }
	avisos, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { avisos.Cerrar() })
	go protocolo.Servir(avisos, b.Avisos())
	srv := httptest.NewServer(b.Handler())
	t.Cleanup(srv.Close)
	return &banco{
		borde: b, url: srv.URL, canal: avisos.Direccion(), orig: orig,
		logs: filepath.Join(dir, "logs"), reloj: ahora,
	}
}

func avisar(t *testing.T, b *banco, recurso, pedido, version string, borrado bool) *protocolo.Respuesta {
	t.Helper()
	cab := map[string]string{
		protocolo.CabPedidoID: pedido,
		protocolo.CabVersion:  version,
	}
	if borrado {
		cab[protocolo.CabResultado] = protocolo.FileDoesntExist
	}
	r, err := protocolo.Pedir(b.canal, time.Second, http.MethodPost, protocolo.RutaInvalidar+recurso, cab, nil)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (b *banco) avanzar(d time.Duration) {
	b.reloj = b.reloj.Add(d)
	b.borde.ahora = func() time.Time { return b.reloj }
}

func pedir(t *testing.T, url, pedido string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if pedido != "" {
		req.Header.Set(protocolo.CabPedidoID, pedido)
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	cuerpo, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	return r, cuerpo
}

func logDe(t *testing.T, b *banco) string {
	t.Helper()
	return logDeNodo(t, b, "borde-1")
}

func logDeNodo(t *testing.T, b *banco, nombre string) string {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(b.logs, nombre+".log"))
	if err != nil {
		t.Fatal(err)
	}
	return string(datos)
}

// segundosDeExpira lee expira=HH:MM:SS de la línea que contiene prefijo y
// devuelve cuántos segundos hay desde `desde` hasta ese instante.
func segundosDeExpira(t *testing.T, log, prefijo string, desde time.Time) int {
	t.Helper()
	for _, linea := range strings.Split(log, "\n") {
		if !strings.Contains(linea, prefijo) {
			continue
		}
		i := strings.Index(linea, "expira=")
		if i < 0 {
			continue
		}
		hora := linea[i+len("expira="):]
		if j := strings.IndexByte(hora, ' '); j >= 0 {
			hora = hora[:j]
		}
		parsed, err := time.ParseInLocation("15:04:05", hora, desde.Location())
		if err != nil {
			t.Fatalf("expira=%q: %v", hora, err)
		}
		expira := time.Date(desde.Year(), desde.Month(), desde.Day(),
			parsed.Hour(), parsed.Minute(), parsed.Second(), 0, desde.Location())
		return int(expira.Sub(desde).Seconds())
	}
	t.Fatalf("no había expira en una línea con %q:\n%s", prefijo, log)
	return 0
}

// El primer GET baja y guarda. El segundo, dentro del TTL, es hit y el origen no se entera.
func TestMissLuegoHitNoVuelveAlOrigen(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)

	r, cuerpo := pedir(t, b.url+"/apunte.txt", "aaa111")
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabResultado) != protocolo.Miss ||
		r.Header.Get(protocolo.CabVersion) != "1" || r.Header.Get(protocolo.CabPedidoID) != "aaa111" ||
		string(cuerpo) != "hola" {
		t.Fatalf("miss: %d %s v=%s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), r.Header.Get(protocolo.CabVersion), cuerpo)
	}
	r, cuerpo = pedir(t, b.url+"/apunte.txt", "bbb222")
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabResultado) != protocolo.Hit ||
		r.Header.Get(protocolo.CabVersion) != "1" || string(cuerpo) != "hola" {
		t.Fatalf("hit: %d %s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if b.orig.cuantos() != 1 {
		t.Fatalf("el origen vio %d GET; el hit no tenía que bajar", b.orig.cuantos())
	}
	if b.orig.vioLocal {
		t.Fatal("el borde mandó X-Version-Local; la revalidación es F2-R05")
	}
	log := logDe(t, b)
	for _, trozo := range []string{
		"pedido=aaa111 miss recurso=apunte.txt causa=no_esta",
		"pedido=aaa111 pide_origen recurso=apunte.txt",
		"pedido=aaa111 guarda recurso=apunte.txt version=1 bytes=4",
		"pedido=bbb222 hit recurso=apunte.txt version=1 estado=fresca",
	} {
		if !strings.Contains(log, trozo) {
			t.Fatalf("falta %q en\n%s", trozo, log)
		}
	}
}

// Pasado el TTL, más el azar de hasta 3 s, la copia deja de ser hit. Este
// origen contesta 200 con el archivo, no 304: el borde manda la versión
// local, anota revalida renovo=no y vuelve a guardar. El 304 que renueva
// está en TestRevalidaMismaVersionEsHitSinBytes.
func TestTTLVencidoVuelveABajar(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "t1")

	b.avanzar(29 * time.Second)
	r, _ := pedir(t, b.url+"/apunte.txt", "t2")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || b.orig.cuantos() != 1 {
		t.Fatalf("a los 29 s tenía que seguir fresca: %s gets=%d", r.Header.Get(protocolo.CabResultado), b.orig.cuantos())
	}

	b.avanzar(4 * time.Second)
	r, cuerpo := pedir(t, b.url+"/apunte.txt", "t3")
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "hola" {
		t.Fatalf("a los 33 s: %d %s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if b.orig.cuantos() != 2 {
		t.Fatalf("al vencer el TTL el origen tenía que ver otro GET, vio %d", b.orig.cuantos())
	}
	if !b.orig.vioLocal || b.orig.versionLocal(0) != "" || b.orig.versionLocal(1) != "1" {
		t.Fatalf("la copia vencida tenía que revalidar: locales=%q %q", b.orig.versionLocal(0), b.orig.versionLocal(1))
	}
	log := logDe(t, b)
	if !strings.Contains(log, "pedido=t3 miss recurso=apunte.txt causa=expirada version=1") || !strings.Contains(log, "estado=obsoleta") {
		t.Fatalf("falta el miss por expirada, con estado obsoleta:\n%s", log)
	}
	if !strings.Contains(log, "pedido=t3 revalida recurso=apunte.txt version_local=1 version_origen=1 renovo=no") || strings.Contains(log, "bajo_otra") {
		t.Fatalf("un 200 con el mismo número anota renovo=no y no bajo_otra:\n%s", log)
	}
}

// Un archivo que el origen no tiene no guarda bytes. El 404 deja marca de
// ausencia: el pedido siguiente es hit file_doesnt_exist y no llama al origen.
func TestNoExisteNoGuarda(t *testing.T) {
	b := montar(t, time.Second)
	r, cuerpo := pedir(t, b.url+"/nada.txt", "n1")
	if r.StatusCode != 404 || r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist ||
		len(cuerpo) != 0 || r.Header.Get(protocolo.CabVersion) != "" {
		t.Fatalf("no existe: %d %s v=%q cuerpo=%q", r.StatusCode, r.Header.Get(protocolo.CabResultado), r.Header.Get(protocolo.CabVersion), cuerpo)
	}
	r, cuerpo = pedir(t, b.url+"/nada.txt", "n2")
	if r.StatusCode != 404 || r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist || len(cuerpo) != 0 {
		t.Fatalf("marca viva: %d %s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if b.orig.cuantos() != 1 {
		t.Fatalf("la marca tenía que evitar el segundo GET, el origen vio %d", b.orig.cuantos())
	}
	log := logDe(t, b)
	if strings.Contains(log, "guarda recurso=") {
		t.Fatalf("no tenía que guardar bytes:\n%s", log)
	}
	if !strings.Contains(log, "pedido=n1 miss recurso=nada.txt causa=no_esta") ||
		!strings.Contains(log, "pedido=n1 guarda_ausencia recurso=nada.txt") ||
		!strings.Contains(log, "pedido=n2 hit recurso=nada.txt estado=ausente") {
		t.Fatalf("falta el miss, la marca o el hit de ausencia:\n%s", log)
	}
}

// Si el origen borra un archivo que el borde ya tenía vencido, la copia se va y no queda hit.
func TestOrigenBorraCopiaVencida(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "d1")
	b.avanzar(33 * time.Second)
	delete(b.orig.archivos, "apunte.txt")

	r, cuerpo := pedir(t, b.url+"/apunte.txt", "d2")
	if r.StatusCode != 404 || r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist || len(cuerpo) != 0 {
		t.Fatalf("borrado: %d %s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if !strings.Contains(logDe(t, b), "pedido=d2 borra recurso=apunte.txt version=1 causa=file_doesnt_exist") {
		t.Fatalf("falta borra:\n%s", logDe(t, b))
	}
	r, _ = pedir(t, b.url+"/apunte.txt", "d3")
	if r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
		t.Fatalf("la copia borrada volvió: %s", r.Header.Get(protocolo.CabResultado))
	}
	if !strings.Contains(logDe(t, b), "pedido=d3 hit recurso=apunte.txt estado=ausente") {
		t.Fatalf("el tercer pedido tenía que ser hit de la marca de ausencia:\n%s", logDe(t, b))
	}
	if b.orig.cuantos() != 2 {
		t.Fatalf("la marca tenía que evitar otro GET, el origen vio %d", b.orig.cuantos())
	}
}

// PUT y DELETE no escriben la caché ni llegan al origen.
func TestPutYDeleteNoTocanLaCache(t *testing.T) {
	b := montar(t, time.Second)
	for _, metodo := range []string{http.MethodPut, http.MethodDelete} {
		req, err := http.NewRequest(metodo, b.url+"/apunte.txt", strings.NewReader("intruso"))
		if err != nil {
			t.Fatal(err)
		}
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("%s: %d", metodo, r.StatusCode)
		}
	}
	if b.orig.cuantos() != 0 {
		t.Fatalf("el origen vio %d peticiones de un PUT o DELETE", b.orig.cuantos())
	}
	b.orig.poner("apunte.txt", []byte("real"), 1)
	r, cuerpo := pedir(t, b.url+"/apunte.txt", "p1")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "real" {
		t.Fatalf("el PUT no tenía que dejar copia: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
}

// Un nombre que no es un recurso no llama al origen.
func TestNombreInvalidoNoPide(t *testing.T) {
	b := montar(t, time.Second)
	for _, ruta := range []string{"/_invalidar/apunte.txt", "/.oculto", "/a/b"} {
		r, err := http.Get(b.url + ruta)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != 400 {
			t.Fatalf("%s: %d", ruta, r.StatusCode)
		}
	}
	if b.orig.cuantos() != 0 {
		t.Fatalf("un nombre inválido llegó al origen (%d)", b.orig.cuantos())
	}
}

// Con el origen callado no hay copia que servir: rechaza, y la copia vieja no se entrega.
func TestOrigenCalladoEsRechazaYNoSirveLoVencido(t *testing.T) {
	b := montar(t, 200*time.Millisecond)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "c1")
	b.avanzar(33 * time.Second)

	suelta := make(chan struct{})
	b.orig.mu.Lock()
	b.orig.espera = suelta
	b.orig.frenar = "apunte.txt"
	b.orig.mu.Unlock()
	t.Cleanup(func() {
		select {
		case <-suelta:
		default:
			close(suelta)
		}
	})

	inicio := time.Now()
	r, cuerpo := pedir(t, b.url+"/apunte.txt", "c2")
	if time.Since(inicio) > time.Second {
		t.Fatalf("esperó %s; el plazo era 200 ms", time.Since(inicio))
	}
	if r.StatusCode != http.StatusServiceUnavailable || r.Header.Get(protocolo.CabResultado) != protocolo.Rechaza || len(cuerpo) != 0 {
		t.Fatalf("callado: %d %s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	log := logDe(t, b)
	if !strings.Contains(log, "pedido=c2 timeout destino=siguiente") || !strings.Contains(log, "pedido=c2 rechaza recurso=apunte.txt causa=timeout") {
		t.Fatalf("falta el timeout:\n%s", log)
	}
	close(suelta)

	r, cuerpo = pedir(t, b.url+"/apunte.txt", "c3")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "hola" {
		t.Fatalf("al volver el origen: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if !strings.Contains(logDe(t, b), "pedido=c3 miss recurso=apunte.txt causa=expirada") {
		t.Fatalf("la copia tenía que seguir ahí, vencida:\n%s", logDe(t, b))
	}
}

// nClientes son las cantidades de solicitantes de las pruebas que tienen
// que seguir valiendo con más de un nodo. mPedidos es el M de la entrega:
// cada solicitante hace esos pedidos.
var nClientes = []int{2, 3, 4}

const mPedidos = 4

func nombreArchivo(i int) string {
	return fmt.Sprintf("%c.txt", 'a'+i)
}

func cuerpoArchivo(nombre string) string {
	return "CUERPO-" + strings.ToUpper(strings.TrimSuffix(nombre, ".txt"))
}

func pedidosNporM(n, m int, prefijo string, recursoDe func(int) string) []respuestaCliente {
	out := make([]respuestaCliente, 0, n*m)
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			out = append(out, respuestaCliente{
				pedido:  fmt.Sprintf("%s-n%d-m%d", prefijo, i+1, j+1),
				recurso: recursoDe(i),
			})
		}
	}
	return out
}

func comprobarHistoriales(t *testing.T, log string, pedidos []respuestaCliente, otros []string) {
	t.Helper()
	for _, p := range pedidos {
		comprobarHistorial(t, log, p.pedido, p.recurso, otros)
	}
}

func esperarLinea(t *testing.T, b *banco, linea string) {
	t.Helper()
	limite := time.Now().Add(time.Second)
	for !strings.Contains(logDe(t, b), linea) {
		if time.Now().After(limite) {
			t.Fatalf("no apareció %q en\n%s", linea, logDe(t, b))
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// El cerrojo no se sostiene durante la bajada: n clientes, cada uno con m
// hits de su archivo, no esperan al origen mientras otro nombre baja.
func TestHitNoEsperaLaBajadaDeOtro(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.borde.capacidad = 4096
			miss := nombreArchivo(n)
			b.orig.poner(miss, []byte(cuerpoArchivo(miss)), 1)
			for i := 0; i < n; i++ {
				nombre := nombreArchivo(i)
				b.orig.poner(nombre, []byte(cuerpoArchivo(nombre)), 1)
				pedir(t, b.url+"/"+nombre, fmt.Sprintf("h0-%d", i+1))
			}

			entro, soltar := frenarOrigen(t, b, miss)
			hecho := make(chan *http.Response, 1)
			go func() {
				r, _ := pedir(t, b.url+"/"+miss, "hmiss")
				hecho <- r
			}()
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("la bajada no llegó al origen")
			}

			pedidos := pedidosNporM(n, mPedidos, "h", func(i int) string { return nombreArchivo(i) })
			inicio := time.Now()
			got := pedirJuntos(t, b.url, pedidos)
			if time.Since(inicio) > time.Second {
				t.Fatalf("los hits esperaron %s a la bajada de otro archivo", time.Since(inicio))
			}
			quiere := map[string]respuestaCliente{}
			for _, p := range pedidos {
				quiere[p.pedido] = respuestaCliente{
					recurso: p.recurso, resultado: protocolo.Hit, cuerpo: cuerpoArchivo(p.recurso),
				}
			}
			comprobarCadaUnoElSuyo(t, got, quiere)
			if b.orig.cuantos() != n+1 {
				t.Fatalf("los hits volvieron a llamar al origen (%d GET)", b.orig.cuantos())
			}
			soltar()
			select {
			case rb := <-hecho:
				if rb.Header.Get(protocolo.CabResultado) != protocolo.Miss {
					t.Fatalf("%s: %s", miss, rb.Header.Get(protocolo.CabResultado))
				}
			case <-time.After(time.Second):
				t.Fatal("la bajada frenada no terminó")
			}
		})
	}
}

// Tope de 2 bytes. Un hit deja esa copia al final, así que el siguiente archivo nuevo saca a la otra.
func TestHitDejaAlMenosUsadoParaLaExpulsion(t *testing.T) {
	b := montar(t, time.Second)
	b.borde.capacidad = 2
	b.orig.poner("a.txt", []byte("A"), 1)
	b.orig.poner("b.txt", []byte("B"), 1)
	b.orig.poner("c.txt", []byte("C"), 1)
	pedir(t, b.url+"/a.txt", "l1")
	pedir(t, b.url+"/b.txt", "l2")
	r, _ := pedir(t, b.url+"/a.txt", "l3")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit {
		t.Fatalf("a.txt tenía que ser hit: %s", r.Header.Get(protocolo.CabResultado))
	}
	r, cuerpo := pedir(t, b.url+"/c.txt", "l4")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "C" {
		t.Fatalf("c.txt: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	log := logDe(t, b)
	expulsion := "pedido=l4 expulsion recurso=b.txt version=1 politica=LRU entra=c.txt"
	guarda := "pedido=l4 guarda recurso=c.txt"
	if strings.Index(log, expulsion) < 0 || strings.Index(log, expulsion) > strings.Index(log, guarda) {
		t.Fatalf("la expulsión de b.txt no quedó antes de guarda:\n%s", log)
	}
	r, _ = pedir(t, b.url+"/b.txt", "l5")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss {
		t.Fatalf("b.txt expulsada volvió como %s", r.Header.Get(protocolo.CabResultado))
	}
	if !strings.Contains(logDe(t, b), "pedido=l5 miss recurso=b.txt causa=no_esta") {
		t.Fatalf("b.txt tenía que faltar:\n%s", logDe(t, b))
	}
	if !strings.Contains(logDe(t, b), "pedido=l5 expulsion recurso=a.txt version=1 politica=LRU entra=b.txt") {
		t.Fatalf("al volver b.txt tenía que salir a.txt:\n%s", logDe(t, b))
	}
}

// Tope de 3 bytes. Bajar otra versión de un nombre que ya está no trata
// ese nombre como una entrada nueva: a.txt pasa de 1 a 2 bytes y b.txt cabe.
func TestReemplazoNoExpulsa(t *testing.T) {
	b := montar(t, time.Second)
	b.borde.capacidad = 3
	b.orig.poner("a.txt", []byte("A"), 1)
	b.orig.poner("b.txt", []byte("B"), 1)
	pedir(t, b.url+"/a.txt", "r1")
	pedir(t, b.url+"/b.txt", "r2")
	b.avanzar(33 * time.Second)
	b.orig.poner("a.txt", []byte("A2"), 2)

	r, cuerpo := pedir(t, b.url+"/a.txt", "r3")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || r.Header.Get(protocolo.CabVersion) != "2" || string(cuerpo) != "A2" {
		t.Fatalf("reemplazo: %s v=%s %q", r.Header.Get(protocolo.CabResultado), r.Header.Get(protocolo.CabVersion), cuerpo)
	}
	if strings.Contains(logDe(t, b), "expulsion") {
		t.Fatalf("reemplazar a.txt expulsó a alguien:\n%s", logDe(t, b))
	}
	r, _ = pedir(t, b.url+"/b.txt", "r4")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss {
		t.Fatalf("b.txt: %s", r.Header.Get(protocolo.CabResultado))
	}
	if !strings.Contains(logDe(t, b), "pedido=r4 miss recurso=b.txt causa=expirada") {
		t.Fatalf("b.txt tenía que seguir en el borde, vencida:\n%s", logDe(t, b))
	}
}

// Una copia invalidada no se sirve como hit. LRU tampoco la prefiere: si es la más usada, sale la otra.
func TestInvalidadaNoEsHitYLRUNoLaPrefiere(t *testing.T) {
	b := montar(t, time.Second)
	b.borde.capacidad = 2
	b.orig.poner("a.txt", []byte("A"), 1)
	b.orig.poner("b.txt", []byte("B"), 1)
	b.orig.poner("c.txt", []byte("C"), 1)
	pedir(t, b.url+"/a.txt", "i1")
	if !b.borde.MarcarInvalidada("a.txt") {
		t.Fatal("no había copia que marcar")
	}
	r, cuerpo := pedir(t, b.url+"/a.txt", "i2")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "A" {
		t.Fatalf("invalidada se sirvió: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if b.orig.vioLocal {
		t.Fatal("la copia invalidada no se revalida")
	}
	if !strings.Contains(logDe(t, b), "pedido=i2 miss recurso=a.txt causa=invalidada version=1 estado=invalidada") {
		t.Fatalf("falta el miss invalidada:\n%s", logDe(t, b))
	}

	// La bajada anterior dejó a.txt fresca y sola. Se llena el borde y se marca la más usada.
	pedir(t, b.url+"/b.txt", "i3")
	pedir(t, b.url+"/a.txt", "i4")
	if !b.borde.MarcarInvalidada("a.txt") {
		t.Fatal("a.txt tenía que seguir en el borde")
	}
	pedir(t, b.url+"/c.txt", "i5")
	log := logDe(t, b)
	if !strings.Contains(log, "pedido=i5 expulsion recurso=b.txt version=1 politica=LRU entra=c.txt") {
		t.Fatalf("tenía que salir b.txt, la menos usada:\n%s", log)
	}
	if strings.Contains(log, "expulsion recurso=a.txt") {
		t.Fatalf("la marca no decide quién sale:\n%s", log)
	}
	r, _ = pedir(t, b.url+"/a.txt", "i6")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss {
		t.Fatalf("a.txt invalidada no tenía que ser hit: %s", r.Header.Get(protocolo.CabResultado))
	}
	if !strings.Contains(logDe(t, b), "pedido=i6 miss recurso=a.txt causa=invalidada") {
		t.Fatalf("a.txt tenía que seguir marcada, no expulsada:\n%s", logDe(t, b))
	}
}

// El aviso aplicado marca y no borra. El canal responde 200. El pedido siguiente es miss invalidada, sin versión local.
func TestAvisoAplicadoDejaDeSerHit(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "a1")

	b.orig.poner("apunte.txt", []byte("hola"), 2)
	resp := avisar(t, b, "apunte.txt", "a2", "2", false)
	if resp.Estado != http.StatusOK || len(resp.Cuerpo) != 0 {
		t.Fatalf("aviso aplicado: %d %q", resp.Estado, resp.Cuerpo)
	}
	log := logDe(t, b)
	if !strings.Contains(log, "pedido=a2 invalidacion_recibida recurso=apunte.txt version_local=1 version=2 habia_copia=si") {
		t.Fatalf("falta invalidacion_recibida:\n%s", log)
	}
	if strings.Contains(log, "pedido=a2 borra") {
		t.Fatalf("el aviso no tenía que borrar:\n%s", log)
	}

	r, cuerpo := pedir(t, b.url+"/apunte.txt", "a3")
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "hola" {
		t.Fatalf("tras el aviso: %d %s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if b.orig.versionLocal(0) != "" || b.orig.versionLocal(1) != "" {
		t.Fatalf("la copia invalidada bajó con versión local: %q %q", b.orig.versionLocal(0), b.orig.versionLocal(1))
	}
	if !strings.Contains(logDe(t, b), "pedido=a3 miss recurso=apunte.txt causa=invalidada version=1 estado=invalidada") {
		t.Fatalf("falta el miss invalidada:\n%s", logDe(t, b))
	}

	resp = avisar(t, b, "ausente.txt", "a4", "9", false)
	if resp.Estado != http.StatusOK {
		t.Fatalf("aviso sin copia: %d", resp.Estado)
	}
	log = logDe(t, b)
	if !strings.Contains(log, "pedido=a4 invalidacion_recibida recurso=ausente.txt version=9 habia_copia=no") {
		t.Fatalf("falta habia_copia=no:\n%s", log)
	}
	if strings.Contains(log, "pedido=a4 invalidacion_recibida recurso=ausente.txt version_local") {
		t.Fatalf("sin copia no hay version_local:\n%s", log)
	}
}

// El aviso llega, no se aplica, el canal responde 202 y la copia fresca sigue siendo hit.
func TestAvisoNoAplicadoSigueSiendoHit(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "p1")
	if !b.borde.PerderAvisos(true) {
		t.Fatal("el interruptor no quedó activo")
	}

	resp := avisar(t, b, "apunte.txt", "p2", "2", false)
	if resp.Estado != http.StatusAccepted {
		t.Fatalf("aviso no aplicado: %d", resp.Estado)
	}
	log := logDe(t, b)
	if !strings.Contains(log, "pedido=p2 invalidacion_perdida recurso=apunte.txt version_local=1 version=2") {
		t.Fatalf("falta invalidacion_perdida:\n%s", log)
	}
	if strings.Contains(log, "invalidacion_recibida") {
		t.Fatalf("el aviso no aplicado quedó como recibido:\n%s", log)
	}

	r, cuerpo := pedir(t, b.url+"/apunte.txt", "p3")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "hola" {
		t.Fatalf("la copia fresca tenía que seguir en hit: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if b.orig.cuantos() != 1 {
		t.Fatalf("el hit volvió al origen (%d GET)", b.orig.cuantos())
	}
}

// Un aviso de borrado marca y no borra. El GET siguiente baja entero; si el origen dice que no existe, ahí se borra.
func TestAvisoDeBorradoMarcaYElOrigenBorra(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("otro.txt", []byte("x"), 1)
	pedir(t, b.url+"/otro.txt", "b1")
	resp := avisar(t, b, "otro.txt", "b2", "2", true)
	if resp.Estado != http.StatusOK {
		t.Fatalf("aviso de borrado: %d", resp.Estado)
	}
	if strings.Contains(logDe(t, b), "pedido=b2 borra") {
		t.Fatalf("file_doesnt_exist en el aviso no borra la copia:\n%s", logDe(t, b))
	}
	delete(b.orig.archivos, "otro.txt")

	r, cuerpo := pedir(t, b.url+"/otro.txt", "b3")
	if r.StatusCode != 404 || r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist || len(cuerpo) != 0 {
		t.Fatalf("el origen ya no lo tiene: %d %s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if b.orig.versionLocal(1) != "" {
		t.Fatalf("el GET de la copia invalidada llevó X-Version-Local=%q", b.orig.versionLocal(1))
	}
	log := logDe(t, b)
	if !strings.Contains(log, "pedido=b2 invalidacion_recibida recurso=otro.txt version_local=1 version=2 habia_copia=si") ||
		!strings.Contains(log, "pedido=b3 miss recurso=otro.txt causa=invalidada") ||
		!strings.Contains(log, "pedido=b3 borra recurso=otro.txt version=1 causa=file_doesnt_exist") {
		t.Fatalf("falta la marca y el borrado en el GET:\n%s", log)
	}
}

// Copia vencida, el origen confirma la misma versión sin cuerpo: hit, y esa copia queda la más usada.
func TestRevalidaMismaVersionEsHitSinBytes(t *testing.T) {
	b := montar(t, time.Second)
	b.borde.capacidad = 3
	b.orig.poner("a.txt", []byte("A"), 1)
	b.orig.poner("b.txt", []byte("BB"), 1)
	pedir(t, b.url+"/a.txt", "m1")
	pedir(t, b.url+"/b.txt", "m2")
	b.avanzar(33 * time.Second)
	b.orig.misma(true)
	antes := b.orig.bytesEscritos()

	r, cuerpo := pedir(t, b.url+"/a.txt", "m3")
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabResultado) != protocolo.Hit ||
		r.Header.Get(protocolo.CabVersion) != "1" || string(cuerpo) != "A" {
		t.Fatalf("revalidación: %d %s v=%s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), r.Header.Get(protocolo.CabVersion), cuerpo)
	}
	if b.orig.bytesEscritos() != antes {
		t.Fatalf("el origen mandó %d bytes de más en el 304", b.orig.bytesEscritos()-antes)
	}
	if b.orig.versionLocal(2) != "1" {
		t.Fatalf("la revalidación no llevó la versión guardada: %q", b.orig.versionLocal(2))
	}
	log := logDe(t, b)
	if !strings.Contains(log, "pedido=m3 revalida recurso=a.txt version_local=1 version_origen=1 renovo=si") ||
		!strings.Contains(log, "pedido=m3 hit recurso=a.txt version=1 estado=fresca") {
		t.Fatalf("falta revalida renovo=si y el hit:\n%s", log)
	}
	if segs := segundosDeExpira(t, log, "pedido=m3 revalida", b.reloj); segs < 30 || segs > 33 {
		t.Fatalf("el 304 tenía que renovar entre 30 y 33 s, dio %d:\n%s", segs, log)
	}
	if strings.Contains(log, "pedido=m3 guarda") {
		t.Fatalf("la misma versión no se vuelve a guardar:\n%s", log)
	}

	b.orig.poner("c.txt", []byte("C"), 1)
	r, _ = pedir(t, b.url+"/c.txt", "m4")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss {
		t.Fatalf("c.txt: %s", r.Header.Get(protocolo.CabResultado))
	}
	if !strings.Contains(logDe(t, b), "pedido=m4 expulsion recurso=b.txt version=1 politica=LRU entra=c.txt") {
		t.Fatalf("la revalidación tenía que dejar a.txt al final y sacar b.txt:\n%s", logDe(t, b))
	}
	r, cuerpo = pedir(t, b.url+"/a.txt", "m5")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "A" || b.orig.cuantos() != 4 {
		t.Fatalf("a.txt renovada: %s %q gets=%d", r.Header.Get(protocolo.CabResultado), cuerpo, b.orig.cuantos())
	}
}

// Copia vencida y el origen manda otra versión: revalida renovo=no bajo_otra=si, guarda y miss.
func TestRevalidaOtraVersionGuardaYEsMiss(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("v1"), 1)
	pedir(t, b.url+"/apunte.txt", "o1")
	b.avanzar(33 * time.Second)
	b.orig.poner("apunte.txt", []byte("v2-larga"), 2)

	r, cuerpo := pedir(t, b.url+"/apunte.txt", "o2")
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabResultado) != protocolo.Miss ||
		r.Header.Get(protocolo.CabVersion) != "2" || string(cuerpo) != "v2-larga" {
		t.Fatalf("otra versión: %d %s v=%s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), r.Header.Get(protocolo.CabVersion), cuerpo)
	}
	if b.orig.versionLocal(1) != "1" {
		t.Fatalf("tenía que mandar la versión 1, mandó %q", b.orig.versionLocal(1))
	}
	log := logDe(t, b)
	if !strings.Contains(log, "pedido=o2 revalida recurso=apunte.txt version_local=1 version_origen=2 renovo=no bajo_otra=si") ||
		!strings.Contains(log, "pedido=o2 guarda recurso=apunte.txt version=2 bytes=8") {
		t.Fatalf("falta revalida y guarda:\n%s", log)
	}
}

// Una copia invalidada, aunque ya venció el TTL, no se revalida: el GET no lleva X-Version-Local.
func TestCopiaInvalidadaNoMandaVersionLocal(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "v1")
	b.avanzar(33 * time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 4)
	resp := avisar(t, b, "apunte.txt", "v2", "4", false)
	if resp.Estado != http.StatusOK {
		t.Fatalf("aviso: %d", resp.Estado)
	}

	r, cuerpo := pedir(t, b.url+"/apunte.txt", "v3")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "hola" {
		t.Fatalf("invalidada vencida: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if b.orig.versionLocal(0) != "" || b.orig.versionLocal(1) != "" {
		t.Fatalf("llevó X-Version-Local: %q y %q", b.orig.versionLocal(0), b.orig.versionLocal(1))
	}
	log := logDe(t, b)
	if strings.Contains(log, "revalida") || !strings.Contains(log, "pedido=v3 miss recurso=apunte.txt causa=invalidada") {
		t.Fatalf("la invalidada no se revalida:\n%s", log)
	}
}

// frenarOrigen deja el GET de ese recurso esperando hasta que se cierre suelta.
// entro avisa cuando el origen ya recibió ese GET.
func frenarOrigen(t *testing.T, b *banco, recurso string) (entro <-chan struct{}, soltar func()) {
	t.Helper()
	llegada := make(chan struct{}, 1)
	sigue := make(chan struct{})
	var unaVez sync.Once
	soltar = func() { unaVez.Do(func() { close(sigue) }) }
	t.Cleanup(soltar)
	b.orig.mu.Lock()
	b.orig.espera = sigue
	b.orig.frenar = recurso
	b.orig.entro = llegada
	b.orig.mu.Unlock()
	return llegada, soltar
}

// Copia vencida, origen frenado, y un aviso marca la copia antes del 304.
// n clientes piden el mismo nombre: uno revalida y los demás esperan esa
// bajada. El origen está vivo: todos ven miss, no rechaza.
func TestRevalidaAvisoDuranteEsperaBajaEntero(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("hola"), 1)
			pedir(t, b.url+"/apunte.txt", "s1")
			b.avanzar(33 * time.Second)
			b.orig.misma(true)

			entro, soltar := frenarOrigen(t, b, "apunte.txt")
			espera := make(chan respuestaCliente, n)
			go func() {
				r, cuerpo := pedir(t, b.url+"/apunte.txt", "s2")
				espera <- respuestaCliente{
					pedido: "s2", recurso: "apunte.txt", estado: r.StatusCode,
					resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
					eco: r.Header.Get(protocolo.CabPedidoID),
				}
			}()
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("la revalidación no llegó al origen")
			}
			for i := 2; i <= n; i++ {
				pedido := fmt.Sprintf("s2-%d", i)
				go func() {
					r, cuerpo := pedir(t, b.url+"/apunte.txt", pedido)
					espera <- respuestaCliente{
						pedido: pedido, recurso: "apunte.txt", estado: r.StatusCode,
						resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
						eco: r.Header.Get(protocolo.CabPedidoID),
					}
				}()
				esperarLinea(t, b, fmt.Sprintf("pedido=%s espera_bajada recurso=apunte.txt junto=s2", pedido))
			}

			b.orig.poner("apunte.txt", []byte("hola"), 2)
			resp := avisar(t, b, "apunte.txt", "s3", "2", false)
			if resp.Estado != http.StatusOK {
				t.Fatalf("aviso durante la revalidación: %d", resp.Estado)
			}
			soltar()

			for i := 0; i < n; i++ {
				select {
				case r := <-espera:
					if r.estado != 200 || r.resultado != protocolo.Miss || r.cuerpo != "hola" || r.eco != r.pedido {
						t.Fatalf("tras el aviso, %s: %d %s eco=%s %q", r.pedido, r.estado, r.resultado, r.eco, r.cuerpo)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("un pedido revalidado no terminó")
				}
			}
			if b.orig.cuantos() != 3 {
				t.Fatalf("tenían que ser tres GET (miss, revalidar, bajar entero), vio %d", b.orig.cuantos())
			}
			if b.orig.versionLocal(1) != "1" || b.orig.versionLocal(2) != "" {
				t.Fatalf("la revalidación lleva versión local y la bajada no: %q %q", b.orig.versionLocal(1), b.orig.versionLocal(2))
			}
			log := logDe(t, b)
			if !strings.Contains(log, "pedido=s2 revalida recurso=apunte.txt version_local=1 version_origen=1 renovo=no causa=revalida_sin_copia") {
				t.Fatalf("falta revalida_sin_copia:\n%s", log)
			}
			if strings.Contains(log, "pedido=s2 rechaza") || strings.Contains(log, "pedido=s2 hit") {
				t.Fatalf("con el origen vivo no es rechaza ni hit:\n%s", log)
			}
			if !strings.Contains(log, "pedido=s2 guarda recurso=apunte.txt version=2") {
				t.Fatalf("tenía que guardar el archivo bajado entero:\n%s", log)
			}

			hits := pedidosNporM(n, mPedidos, "sh", func(int) string { return "apunte.txt" })
			got := pedirJuntos(t, b.url, hits)
			comprobarTodosElMismo(t, got, protocolo.Hit, "hola")
			if b.orig.cuantos() != 3 {
				t.Fatalf("los hits posteriores no tenían que volver al origen, vio %d", b.orig.cuantos())
			}
		})
	}
}

// Copia vencida, origen frenado, capacidad 1: otro nombre expulsa la copia
// antes del 304. n clientes piden a.txt: uno revalida y los demás esperan.
// El origen está vivo: todos ven miss, no rechaza.
func TestRevalidaExpulsionDuranteEsperaBajaEntero(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.borde.capacidad = 1
			b.orig.poner("a.txt", []byte("A"), 1)
			b.orig.poner("b.txt", []byte("B"), 1)
			pedir(t, b.url+"/a.txt", "e1")
			b.avanzar(33 * time.Second)
			b.orig.misma(true)

			entro, soltar := frenarOrigen(t, b, "a.txt")
			espera := make(chan respuestaCliente, n)
			go func() {
				r, cuerpo := pedir(t, b.url+"/a.txt", "e2")
				espera <- respuestaCliente{
					pedido: "e2", recurso: "a.txt", estado: r.StatusCode,
					resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
					eco: r.Header.Get(protocolo.CabPedidoID),
				}
			}()
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("la revalidación no llegó al origen")
			}
			for i := 2; i <= n; i++ {
				pedido := fmt.Sprintf("e2-%d", i)
				go func() {
					r, cuerpo := pedir(t, b.url+"/a.txt", pedido)
					espera <- respuestaCliente{
						pedido: pedido, recurso: "a.txt", estado: r.StatusCode,
						resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
						eco: r.Header.Get(protocolo.CabPedidoID),
					}
				}()
				esperarLinea(t, b, fmt.Sprintf("pedido=%s espera_bajada recurso=a.txt junto=e2", pedido))
			}

			rb, cuerpoB := pedir(t, b.url+"/b.txt", "e3")
			if rb.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpoB) != "B" {
				t.Fatalf("b.txt: %s %q", rb.Header.Get(protocolo.CabResultado), cuerpoB)
			}
			if !strings.Contains(logDe(t, b), "pedido=e3 expulsion recurso=a.txt version=1 politica=LRU entra=b.txt") {
				t.Fatalf("b.txt tenía que expulsar a.txt:\n%s", logDe(t, b))
			}
			soltar()

			for i := 0; i < n; i++ {
				select {
				case r := <-espera:
					if r.estado != 200 || r.resultado != protocolo.Miss || r.cuerpo != "A" || r.eco != r.pedido {
						t.Fatalf("tras la expulsión, %s: %d %s eco=%s %q", r.pedido, r.estado, r.resultado, r.eco, r.cuerpo)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("un pedido revalidado no terminó")
				}
			}
			if b.orig.versionLocal(1) != "1" || b.orig.versionLocal(3) != "" {
				t.Fatalf("locales: revalida=%q b.txt=%q baja=%q", b.orig.versionLocal(1), b.orig.versionLocal(2), b.orig.versionLocal(3))
			}
			log := logDe(t, b)
			if !strings.Contains(log, "pedido=e2 revalida recurso=a.txt version_local=1 version_origen=1 renovo=no causa=revalida_sin_copia") {
				t.Fatalf("falta revalida_sin_copia:\n%s", log)
			}
			if strings.Contains(log, "pedido=e2 rechaza") || strings.Contains(log, "pedido=e2 hit") {
				t.Fatalf("con el origen vivo no es rechaza ni hit:\n%s", log)
			}
			if !strings.Contains(log, "pedido=e2 guarda recurso=a.txt version=1") {
				t.Fatalf("tenía que guardar a.txt otra vez:\n%s", log)
			}

			hits := pedidosNporM(n, mPedidos, "eh", func(int) string { return "a.txt" })
			got := pedirJuntos(t, b.url, hits)
			comprobarTodosElMismo(t, got, protocolo.Hit, "A")
		})
	}
}

type respuestaCliente struct {
	pedido    string
	recurso   string
	resultado string
	cuerpo    string
	estado    int
	eco       string
	err       error
}

// pedirJuntos lanza un GET por cada pedido y espera a que todos vuelvan.
// El canal de arranque hace que salgan juntos, no uno detrás de otro.
func pedirJuntos(t *testing.T, url string, pedidos []respuestaCliente) []respuestaCliente {
	t.Helper()
	arranque := make(chan struct{})
	salida := make(chan respuestaCliente, len(pedidos))
	var listos sync.WaitGroup
	listos.Add(len(pedidos))
	for _, p := range pedidos {
		p := p
		go func() {
			listos.Done()
			<-arranque
			req, err := http.NewRequest(http.MethodGet, url+"/"+p.recurso, nil)
			if err != nil {
				salida <- respuestaCliente{pedido: p.pedido, recurso: p.recurso, err: err}
				return
			}
			req.Header.Set(protocolo.CabPedidoID, p.pedido)
			r, err := http.DefaultClient.Do(req)
			if err != nil {
				salida <- respuestaCliente{pedido: p.pedido, recurso: p.recurso, err: err}
				return
			}
			cuerpo, err := io.ReadAll(r.Body)
			r.Body.Close()
			salida <- respuestaCliente{
				pedido: p.pedido, recurso: p.recurso, err: err,
				resultado: r.Header.Get(protocolo.CabResultado),
				cuerpo:    string(cuerpo), estado: r.StatusCode,
				eco: r.Header.Get(protocolo.CabPedidoID),
			}
		}()
	}
	listos.Wait()
	close(arranque)
	out := make([]respuestaCliente, 0, len(pedidos))
	for range pedidos {
		select {
		case r := <-salida:
			out = append(out, r)
		case <-time.After(5 * time.Second):
			t.Fatal("un pedido concurrente no terminó")
		}
	}
	return out
}

func comprobarCadaUnoElSuyo(t *testing.T, got []respuestaCliente, quiere map[string]respuestaCliente) {
	t.Helper()
	if len(got) != len(quiere) {
		t.Fatalf("volvieron %d respuestas, se esperaban %d", len(got), len(quiere))
	}
	vistos := map[string]bool{}
	for _, r := range got {
		if r.err != nil {
			t.Fatalf("%s %s: %v", r.pedido, r.recurso, r.err)
		}
		esp, ok := quiere[r.pedido]
		if !ok {
			t.Fatalf("pedido inesperado %s", r.pedido)
		}
		if vistos[r.pedido] {
			t.Fatalf("pedido repetido %s", r.pedido)
		}
		vistos[r.pedido] = true
		if r.estado != 200 || r.eco != r.pedido || r.recurso != esp.recurso ||
			r.resultado != esp.resultado || r.cuerpo != esp.cuerpo {
			t.Fatalf("%s pidió %s: %d %s eco=%s %q; se esperaba %s %q",
				r.pedido, r.recurso, r.estado, r.resultado, r.eco, r.cuerpo, esp.resultado, esp.cuerpo)
		}
	}
}

func historialDe(log, pedido string) string {
	var b strings.Builder
	for _, linea := range strings.Split(log, "\n") {
		if strings.Contains(linea, "pedido="+pedido+" ") {
			b.WriteString(linea)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func comprobarHistorial(t *testing.T, log, pedido, recurso string, otros []string) {
	t.Helper()
	h := historialDe(log, pedido)
	if h == "" {
		t.Fatalf("el historial no tiene pedido=%s:\n%s", pedido, log)
	}
	if !strings.Contains(h, "recurso="+recurso) {
		t.Fatalf("pedido=%s no habla de %s:\n%s", pedido, recurso, h)
	}
	for _, otro := range otros {
		if otro != recurso && strings.Contains(h, "recurso="+otro) {
			t.Fatalf("pedido=%s se cruzó con %s:\n%s", pedido, otro, h)
		}
	}
}

// Varios lectores coinciden en el mismo borde. Cada uno recibe el archivo
// que pidió, también si el de al lado es un miss o si varios piden el mismo.
// Corre con n=2, 3 y 4 clientes, y cada uno hace m pedidos.
func TestVariosClientesAlaVezCadaUnoElSuyo(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.borde.capacidad = 4096
			nombres := make([]string, 0, n+2)
			for i := 0; i < n+2; i++ {
				nombre := nombreArchivo(i)
				nombres = append(nombres, nombre)
				b.orig.poner(nombre, []byte(cuerpoArchivo(nombre)), 1)
			}
			propio := func(i int) string { return nombreArchivo(i) }
			enVuelo := nombreArchivo(n)
			mismo := nombreArchivo(n + 1)

			misses := make([]respuestaCliente, n)
			for i := 0; i < n; i++ {
				misses[i] = respuestaCliente{pedido: fmt.Sprintf("c1-n%d", i+1), recurso: propio(i)}
			}
			got := pedirJuntos(t, b.url, misses)
			quiere := map[string]respuestaCliente{}
			for _, p := range misses {
				quiere[p.pedido] = respuestaCliente{
					recurso: p.recurso, resultado: protocolo.Miss, cuerpo: cuerpoArchivo(p.recurso),
				}
			}
			comprobarCadaUnoElSuyo(t, got, quiere)
			if b.orig.cuantos() != n {
				t.Fatalf("%d misses distintos tenían que bajar %d archivos, el origen vio %d", n, n, b.orig.cuantos())
			}
			comprobarHistoriales(t, logDe(t, b), misses, nombres)

			hits := pedidosNporM(n, mPedidos, "c2", propio)
			got = pedirJuntos(t, b.url, hits)
			quiere = map[string]respuestaCliente{}
			for _, p := range hits {
				quiere[p.pedido] = respuestaCliente{
					recurso: p.recurso, resultado: protocolo.Hit, cuerpo: cuerpoArchivo(p.recurso),
				}
			}
			comprobarCadaUnoElSuyo(t, got, quiere)
			if b.orig.cuantos() != n {
				t.Fatalf("los hits no tenían que volver al origen, vio %d GET", b.orig.cuantos())
			}
			comprobarHistoriales(t, logDe(t, b), hits, nombres)

			entro, soltar := frenarOrigen(t, b, enVuelo)
			hecho := make(chan respuestaCliente, 1)
			go func() {
				r, cuerpo := pedir(t, b.url+"/"+enVuelo, "c3d")
				hecho <- respuestaCliente{
					pedido: "c3d", recurso: enVuelo, estado: r.StatusCode,
					resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
					eco: r.Header.Get(protocolo.CabPedidoID),
				}
			}()
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("el miss frenado no llegó al origen")
			}
			durante := pedidosNporM(n, mPedidos, "c3", propio)
			got = pedirJuntos(t, b.url, durante)
			quiere = map[string]respuestaCliente{}
			for _, p := range durante {
				quiere[p.pedido] = respuestaCliente{
					recurso: p.recurso, resultado: protocolo.Hit, cuerpo: cuerpoArchivo(p.recurso),
				}
			}
			comprobarCadaUnoElSuyo(t, got, quiere)
			soltar()
			var missD respuestaCliente
			select {
			case missD = <-hecho:
			case <-time.After(2 * time.Second):
				t.Fatal("el miss frenado no terminó")
			}
			if missD.estado != 200 || missD.resultado != protocolo.Miss ||
				missD.cuerpo != cuerpoArchivo(enVuelo) || missD.eco != "c3d" {
				t.Fatalf("%s: %d %s eco=%s %q", enVuelo, missD.estado, missD.resultado, missD.eco, missD.cuerpo)
			}
			log := logDe(t, b)
			comprobarHistoriales(t, log, durante, nombres)
			comprobarHistorial(t, log, "c3d", enVuelo, nombres)
			if !strings.Contains(historialDe(log, "c3d"), "miss recurso="+enVuelo) {
				t.Fatalf("c3d tenía que ser miss de %s:\n%s", enVuelo, historialDe(log, "c3d"))
			}

			mismos := pedidosMismoNombre(n, "c4-", mismo)
			got = pedirJuntos(t, b.url, mismos)
			comprobarTodosElMismo(t, got, protocolo.Miss, cuerpoArchivo(mismo))
			if b.orig.cuantos() != n+2 {
				t.Fatalf("los %d de %s tenían que compartir una bajada: el origen vio %d GET", n, mismo, b.orig.cuantos())
			}
			comprobarHistoriales(t, logDe(t, b), mismos, nombres)
			comprobarColapso(t, logDe(t, b), mismo, "no_esta", mismos, "")

			despues := pedidosNporM(n, mPedidos, "c5", func(int) string { return mismo })
			got = pedirJuntos(t, b.url, despues)
			comprobarTodosElMismo(t, got, protocolo.Hit, cuerpoArchivo(mismo))
			if b.orig.cuantos() != n+2 {
				t.Fatalf("los hits de %s no tenían que volver al origen, vio %d GET", mismo, b.orig.cuantos())
			}
			comprobarHistoriales(t, logDe(t, b), despues, nombres)
		})
	}
}

func cuantas(log, trozo string) int {
	return strings.Count(log, trozo)
}

func pedidosMismoNombre(n int, prefijo, recurso string) []respuestaCliente {
	out := make([]respuestaCliente, n)
	for i := 0; i < n; i++ {
		out[i] = respuestaCliente{pedido: fmt.Sprintf("%s%d", prefijo, i+1), recurso: recurso}
	}
	return out
}

func comprobarTodosElMismo(t *testing.T, got []respuestaCliente, resultado, cuerpo string) {
	t.Helper()
	quiere := map[string]respuestaCliente{}
	for _, r := range got {
		quiere[r.pedido] = respuestaCliente{recurso: r.recurso, resultado: resultado, cuerpo: cuerpo}
	}
	comprobarCadaUnoElSuyo(t, got, quiere)
}

// comprobarColapso exige una sola bajada entre esos pedidos: uno tiene
// pide_origen y los demás miss, espera_bajada junto a ese pedido, y ningún
// pide_origen. Un pide_origen anterior del mismo recurso (el miss que dejó
// la copia) no entra en esta cuenta.
func comprobarColapso(t *testing.T, log, recurso, causa string, pedidos []respuestaCliente, extraEspera string) {
	t.Helper()
	bajo := ""
	for _, p := range pedidos {
		h := historialDe(log, p.pedido)
		if strings.Contains(h, "pide_origen") {
			if bajo != "" {
				t.Fatalf("bajaron %s y %s:\n%s", bajo, p.pedido, log)
			}
			bajo = p.pedido
		}
	}
	if bajo == "" {
		t.Fatalf("nadie bajó %s:\n%s", recurso, log)
	}
	for _, p := range pedidos {
		if p.pedido == bajo {
			continue
		}
		h := historialDe(log, p.pedido)
		if !strings.Contains(h, "miss recurso="+recurso+" causa="+causa) ||
			!strings.Contains(h, "espera_bajada recurso="+recurso+" junto="+bajo) {
			t.Fatalf("%s no dejó miss y espera_bajada:\n%s", p.pedido, h)
		}
		if extraEspera != "" && !strings.Contains(h, extraEspera) {
			t.Fatalf("%s no dejó %q:\n%s", p.pedido, extraEspera, h)
		}
		if strings.Contains(h, "pide_origen") {
			t.Fatalf("%s no tenía que bajar otra vez:\n%s", p.pedido, h)
		}
	}
}

// Varios clientes piden el mismo nombre ausente. El origen ve un GET.
func TestColapsaMismoNombreAusente(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("hola"), 1)
			pedidos := pedidosMismoNombre(n, "j", "apunte.txt")
			got := pedirJuntos(t, b.url, pedidos)
			comprobarTodosElMismo(t, got, protocolo.Miss, "hola")
			if b.orig.cuantos() != 1 {
				t.Fatalf("el origen vio %d GET; el colapso deja uno", b.orig.cuantos())
			}
			comprobarColapso(t, logDe(t, b), "apunte.txt", "no_esta", pedidos, "")
		})
	}
}

// Varios clientes piden la misma copia vencida. Un solo GET con X-Version-Local.
// El origen se frena hasta ver los n−1 espera_bajada: si un pedido llega
// después de que el líder renovó, es un hit y no entra en el colapso.
func TestColapsaCopiaVencidaUnSoloGet(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("hola"), 1)
			pedir(t, b.url+"/apunte.txt", "v0")
			b.avanzar(33 * time.Second)
			b.orig.misma(true)

			entro, soltar := frenarOrigen(t, b, "apunte.txt")
			pedidos := pedidosMismoNombre(n, "v", "apunte.txt")
			espera := make(chan respuestaCliente, n)
			lanzar := func(p respuestaCliente) {
				go func() {
					r, cuerpo := pedir(t, b.url+"/"+p.recurso, p.pedido)
					espera <- respuestaCliente{
						pedido: p.pedido, recurso: p.recurso, estado: r.StatusCode,
						resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
						eco: r.Header.Get(protocolo.CabPedidoID),
					}
				}()
			}
			lanzar(pedidos[0])
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("la revalidación no llegó al origen")
			}
			hecho := make(chan struct{})
			t.Cleanup(func() { close(hecho) })
			go func() {
				for {
					select {
					case <-entro:
					case <-hecho:
						return
					}
				}
			}()
			for i := 1; i < n; i++ {
				lanzar(pedidos[i])
				esperarLinea(t, b, fmt.Sprintf("pedido=%s espera_bajada recurso=apunte.txt junto=%s",
					pedidos[i].pedido, pedidos[0].pedido))
			}
			soltar()

			got := make([]respuestaCliente, 0, n)
			for i := 0; i < n; i++ {
				select {
				case r := <-espera:
					got = append(got, r)
				case <-time.After(2 * time.Second):
					t.Fatal("un pedido de la revalidación no terminó")
				}
			}
			comprobarTodosElMismo(t, got, protocolo.Hit, "hola")
			if b.orig.cuantos() != 2 {
				t.Fatalf("tras el miss inicial, la revalidación tenía que ser un GET, vio %d", b.orig.cuantos())
			}
			if b.orig.versionLocal(1) != "1" {
				t.Fatalf("la revalidación tenía que llevar X-Version-Local=1, llevó %q", b.orig.versionLocal(1))
			}
			log := logDe(t, b)
			if cuantas(log, "pide_origen recurso=apunte.txt") != 2 {
				t.Fatalf("miss inicial y una revalidación: dos pide_origen en total:\n%s", log)
			}
			comprobarColapso(t, log, "apunte.txt", "expirada", pedidos, "hit recurso=apunte.txt")
		})
	}
}

// Si la bajada falla, los que esperaban reciben el mismo rechaza y no se relanza.
func TestColapsaFalloTodosRechazan(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, 200*time.Millisecond)
			b.orig.poner("apunte.txt", []byte("hola"), 1)
			suelta := make(chan struct{})
			b.orig.mu.Lock()
			b.orig.espera = suelta
			b.orig.frenar = "apunte.txt"
			b.orig.mu.Unlock()
			t.Cleanup(func() {
				select {
				case <-suelta:
				default:
					close(suelta)
				}
			})

			pedidos := pedidosMismoNombre(n, "f", "apunte.txt")
			got := pedirJuntos(t, b.url, pedidos)
			for _, r := range got {
				if r.err != nil {
					t.Fatal(r.err)
				}
				if r.estado != http.StatusServiceUnavailable || r.resultado != protocolo.Rechaza || r.cuerpo != "" {
					t.Fatalf("%s: %d %s %q", r.pedido, r.estado, r.resultado, r.cuerpo)
				}
			}
			if b.orig.cuantos() != 1 {
				t.Fatalf("el fallo no se relanza: el origen vio %d GET", b.orig.cuantos())
			}
			comprobarColapso(t, logDe(t, b), "apunte.txt", "no_esta", pedidos, "rechaza recurso=apunte.txt")
		})
	}
}

// Quien disparó la bajada cierra el socket. La bajada termina, los que
// esperan reciben el archivo y el pedido siguiente es hit.
func TestBajadaSigueSiElPrimeroCierra(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("hola"), 1)
			entro, soltar := frenarOrigen(t, b, "apunte.txt")

			ctx, cancel := context.WithCancel(context.Background())
			primeroListo := make(chan struct{})
			go func() {
				defer close(primeroListo)
				req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.url+"/apunte.txt", nil)
				if err != nil {
					return
				}
				req.Header.Set(protocolo.CabPedidoID, "k1")
				r, err := http.DefaultClient.Do(req)
				if err == nil {
					r.Body.Close()
				}
			}()
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("la bajada no llegó al origen")
			}

			espera := make(chan respuestaCliente, n-1)
			for i := 2; i <= n; i++ {
				pedido := fmt.Sprintf("k%d", i)
				go func() {
					r, cuerpo := pedir(t, b.url+"/apunte.txt", pedido)
					espera <- respuestaCliente{
						pedido: pedido, estado: r.StatusCode,
						resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
					}
				}()
			}
			limite := time.Now().Add(time.Second)
			for i := 2; i <= n; i++ {
				linea := fmt.Sprintf("pedido=k%d espera_bajada recurso=apunte.txt junto=k1", i)
				for !strings.Contains(logDe(t, b), linea) {
					if time.Now().After(limite) {
						t.Fatalf("k%d no se anotó en la bajada de k1", i)
					}
					time.Sleep(5 * time.Millisecond)
				}
			}
			cancel()

			soltar()
			for i := 0; i < n-1; i++ {
				select {
				case segundo := <-espera:
					if segundo.estado != 200 || segundo.cuerpo != "hola" {
						t.Fatalf("%s: %d %s %q", segundo.pedido, segundo.estado, segundo.resultado, segundo.cuerpo)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("quien esperaba no recibió la bajada")
				}
			}
			<-primeroListo

			r, cuerpo := pedir(t, b.url+"/apunte.txt", "khit")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "hola" {
				t.Fatalf("tras la bajada tenía que quedar guardada: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			if b.orig.cuantos() != 1 {
				t.Fatalf("cerrar el primer socket no tenía que abrir otro GET, vio %d", b.orig.cuantos())
			}
			if cuantas(logDe(t, b), "pide_origen recurso=apunte.txt") != 1 {
				t.Fatalf("una sola bajada:\n%s", logDe(t, b))
			}
		})
	}
}

func comprobarNoExiste(t *testing.T, got []respuestaCliente) {
	t.Helper()
	for _, r := range got {
		if r.err != nil {
			t.Fatalf("%s: %v", r.pedido, r.err)
		}
		if r.estado != 404 || r.resultado != protocolo.FileDoesntExist || r.cuerpo != "" || r.eco != r.pedido {
			t.Fatalf("%s: %d %s eco=%s %q", r.pedido, r.estado, r.resultado, r.eco, r.cuerpo)
		}
	}
}

// El aviso llega mientras baja un nombre que no estaba. La bajada trae una
// versión anterior: el cliente recibe esos bytes, no se guarda, y el
// pedido siguiente no es hit de esa versión.
func TestAvisoDuranteBajadaNoGuardaVersionVieja(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("viejo"), 1)
			entro, soltar := frenarOrigen(t, b, "apunte.txt")

			espera := make(chan respuestaCliente, n)
			go func() {
				r, cuerpo := pedir(t, b.url+"/apunte.txt", "a1")
				espera <- respuestaCliente{
					pedido: "a1", recurso: "apunte.txt", estado: r.StatusCode,
					resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
					eco: r.Header.Get(protocolo.CabPedidoID),
				}
			}()
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("la bajada no llegó al origen")
			}
			for i := 2; i <= n; i++ {
				pedido := fmt.Sprintf("a1-%d", i)
				go func() {
					r, cuerpo := pedir(t, b.url+"/apunte.txt", pedido)
					espera <- respuestaCliente{
						pedido: pedido, recurso: "apunte.txt", estado: r.StatusCode,
						resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
						eco: r.Header.Get(protocolo.CabPedidoID),
					}
				}()
				esperarLinea(t, b, fmt.Sprintf("pedido=%s espera_bajada recurso=apunte.txt junto=a1", pedido))
			}

			b.orig.poner("apunte.txt", []byte("nuevo"), 2)
			resp := avisar(t, b, "apunte.txt", "av2", "2", false)
			if resp.Estado != http.StatusOK {
				t.Fatalf("aviso durante la bajada: %d", resp.Estado)
			}
			soltar()

			for i := 0; i < n; i++ {
				select {
				case r := <-espera:
					if r.estado != 200 || r.resultado != protocolo.Miss || r.cuerpo != "viejo" || r.eco != r.pedido {
						t.Fatalf("%s: %d %s eco=%s %q", r.pedido, r.estado, r.resultado, r.eco, r.cuerpo)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("un pedido de la bajada no terminó")
				}
			}
			log := logDe(t, b)
			if !strings.Contains(log, "pedido=a1 no_guarda recurso=apunte.txt causa=aviso_en_vuelo") {
				t.Fatalf("falta no_guarda:\n%s", log)
			}
			if strings.Contains(log, "pedido=a1 guarda recurso=apunte.txt") {
				t.Fatalf("la versión vieja no tenía que quedar guardada:\n%s", log)
			}
			if b.orig.cuantos() != 1 {
				t.Fatalf("el aviso no tenía que abrir otro GET de esa bajada, vio %d", b.orig.cuantos())
			}

			r, cuerpo := pedir(t, b.url+"/apunte.txt", "a2")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "nuevo" ||
				r.Header.Get(protocolo.CabVersion) != "2" {
				t.Fatalf("el pedido siguiente no tenía que ser hit de la versión vieja: %s v=%s %q",
					r.Header.Get(protocolo.CabResultado), r.Header.Get(protocolo.CabVersion), cuerpo)
			}
			if b.orig.cuantos() != 2 {
				t.Fatalf("el pedido siguiente tenía que bajar otra vez, vio %d", b.orig.cuantos())
			}

			hits := pedidosNporM(n, mPedidos, "ah", func(int) string { return "apunte.txt" })
			got := pedirJuntos(t, b.url, hits)
			comprobarTodosElMismo(t, got, protocolo.Hit, "nuevo")
			if b.orig.cuantos() != 2 {
				t.Fatalf("los hits de la versión nueva no tenían que volver al origen, vio %d", b.orig.cuantos())
			}
		})
	}
}

func versionAnotada(b *banco, recurso string) (int, bool) {
	b.borde.mu.Lock()
	defer b.borde.mu.Unlock()
	av, ok := b.borde.avisos[recurso]
	return av.version, ok
}

// Dos avisos del mismo nombre: primero versión 3, después versión 2.
// La anotación se queda en 3. Un aviso sin X-Version tampoco la pisa.
// Una bajada de versión 2 no queda como hit. Corre con n=2, 3 y 4.
func TestAvisoVersionMenorNoPisaAnotacion(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("uno"), 1)
			r, cuerpo := pedir(t, b.url+"/apunte.txt", "m1")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "uno" {
				t.Fatalf("primer miss: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}

			resp := avisar(t, b, "apunte.txt", "av3", "3", false)
			if resp.Estado != http.StatusOK {
				t.Fatalf("aviso versión 3: %d", resp.Estado)
			}
			resp = avisar(t, b, "apunte.txt", "av2", "2", false)
			if resp.Estado != http.StatusOK {
				t.Fatalf("aviso versión 2: %d", resp.Estado)
			}
			if v, ok := versionAnotada(b, "apunte.txt"); !ok || v != 3 {
				t.Fatalf("tras el aviso de versión 2 la anotación tenía que seguir en 3, quedó %d ok=%v", v, ok)
			}

			cab := map[string]string{protocolo.CabPedidoID: "av0"}
			sinVersion, err := protocolo.Pedir(b.canal, time.Second, http.MethodPost, protocolo.RutaInvalidar+"apunte.txt", cab, nil)
			if err != nil {
				t.Fatal(err)
			}
			if sinVersion.Estado != http.StatusOK {
				t.Fatalf("aviso sin X-Version: %d", sinVersion.Estado)
			}
			if v, ok := versionAnotada(b, "apunte.txt"); !ok || v != 3 {
				t.Fatalf("un aviso sin X-Version no tenía que bajar la anotación, quedó %d ok=%v", v, ok)
			}

			b.orig.poner("apunte.txt", []byte("dos"), 2)
			got := pedirJuntos(t, b.url, pedidosMismoNombre(n, "v2", "apunte.txt"))
			comprobarTodosElMismo(t, got, protocolo.Miss, "dos")
			for _, p := range got {
				if p.eco != p.pedido {
					t.Fatalf("%s eco=%s", p.pedido, p.eco)
				}
			}
			log := logDe(t, b)
			if !strings.Contains(log, "no_guarda recurso=apunte.txt causa=aviso_en_vuelo") {
				t.Fatalf("la bajada de versión 2 tenía que no guardarse:\n%s", log)
			}
			if strings.Contains(log, "guarda recurso=apunte.txt version=2") {
				t.Fatalf("la versión 2 no tenía que quedar guardada:\n%s", log)
			}
			if b.orig.cuantos() != 2 {
				t.Fatalf("los %d de la bajada de versión 2 tenían que compartir un GET, vio %d", n, b.orig.cuantos())
			}

			r, cuerpo = pedir(t, b.url+"/apunte.txt", "tras2")
			if r.Header.Get(protocolo.CabResultado) == protocolo.Hit {
				t.Fatalf("la versión 2 no tenía que quedar como hit: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "dos" {
				t.Fatalf("el pedido siguiente tenía que volver a bajar: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			if !strings.Contains(logDe(t, b), "pedido=tras2 miss recurso=apunte.txt causa=invalidada") {
				t.Fatalf("el aviso tenía que seguir marcando la copia:\n%s", logDe(t, b))
			}
			if b.orig.cuantos() != 3 {
				t.Fatalf("sin hit de la versión 2 tenía que preguntar otra vez, vio %d", b.orig.cuantos())
			}

			b.orig.poner("apunte.txt", []byte("tres"), 3)
			r, cuerpo = pedir(t, b.url+"/apunte.txt", "v3")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "tres" ||
				r.Header.Get(protocolo.CabVersion) != "3" {
				t.Fatalf("la versión 3 tenía que guardarse: %s v=%s %q",
					r.Header.Get(protocolo.CabResultado), r.Header.Get(protocolo.CabVersion), cuerpo)
			}
			hits := pedidosNporM(n, mPedidos, "vh", func(int) string { return "apunte.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, b.url, hits), protocolo.Hit, "tres")
			if b.orig.cuantos() != 4 {
				t.Fatalf("los hits de la versión 3 no tenían que volver al origen, vio %d", b.orig.cuantos())
			}
		})
	}
}

// Un pedido que entra después de un aviso aplicado no se une a la bajada
// que ya había salido. Quien ya esperaba recibe esa entrega. Los que
// llegan después comparten otra bajada y reciben la versión nueva.
func TestPedidoTrasAvisoNoSeUneALaBajadaVieja(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("viejo"), 1)
			entro, soltar := frenarOrigen(t, b, "apunte.txt")

			antes := make(chan respuestaCliente, n)
			go func() {
				r, cuerpo := pedir(t, b.url+"/apunte.txt", "a1")
				antes <- respuestaCliente{
					pedido: "a1", recurso: "apunte.txt", estado: r.StatusCode,
					resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
					eco: r.Header.Get(protocolo.CabPedidoID),
				}
			}()
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("la bajada no llegó al origen")
			}
			hecho := make(chan struct{})
			t.Cleanup(func() { close(hecho) })
			go func() {
				for {
					select {
					case <-entro:
					case <-hecho:
						return
					}
				}
			}()
			for i := 2; i <= n; i++ {
				pedido := fmt.Sprintf("a1-%d", i)
				go func() {
					r, cuerpo := pedir(t, b.url+"/apunte.txt", pedido)
					antes <- respuestaCliente{
						pedido: pedido, recurso: "apunte.txt", estado: r.StatusCode,
						resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
						eco: r.Header.Get(protocolo.CabPedidoID),
					}
				}()
				esperarLinea(t, b, fmt.Sprintf("pedido=%s espera_bajada recurso=apunte.txt junto=a1", pedido))
			}

			b.orig.poner("apunte.txt", []byte("nuevo"), 2)
			resp := avisar(t, b, "apunte.txt", "av2", "2", false)
			if resp.Estado != http.StatusOK {
				t.Fatalf("aviso durante la bajada: %d", resp.Estado)
			}

			despues := pedidosMismoNombre(n, "p", "apunte.txt")
			gotDespues := make(chan []respuestaCliente, 1)
			go func() {
				gotDespues <- pedirJuntos(t, b.url, despues)
			}()
			limite := time.Now().Add(time.Second)
			for {
				log := logDe(t, b)
				juntos := 0
				for _, p := range despues {
					if strings.Contains(historialDe(log, p.pedido), "espera_bajada recurso=apunte.txt") {
						juntos++
					}
				}
				if cuantas(log, "pide_origen recurso=apunte.txt") >= 2 && juntos == n-1 {
					break
				}
				if time.Now().After(limite) {
					t.Fatalf("los pedidos posteriores al aviso no abrieron otra bajada:\n%s", log)
				}
				time.Sleep(5 * time.Millisecond)
			}
			soltar()

			for i := 0; i < n; i++ {
				select {
				case r := <-antes:
					if r.estado != 200 || r.resultado != protocolo.Miss || r.cuerpo != "viejo" || r.eco != r.pedido {
						t.Fatalf("%s: %d %s eco=%s %q", r.pedido, r.estado, r.resultado, r.eco, r.cuerpo)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("un pedido de la bajada anterior no terminó")
				}
			}
			var nuevos []respuestaCliente
			select {
			case nuevos = <-gotDespues:
			case <-time.After(2 * time.Second):
				t.Fatal("los pedidos posteriores al aviso no terminaron")
			}
			comprobarTodosElMismo(t, nuevos, protocolo.Miss, "nuevo")
			for _, r := range nuevos {
				if r.eco != r.pedido {
					t.Fatalf("%s eco=%s", r.pedido, r.eco)
				}
			}

			log := logDe(t, b)
			hA1 := historialDe(log, "a1")
			if !strings.Contains(hA1, "no_guarda recurso=apunte.txt") {
				t.Fatalf("la bajada anterior no tenía que quedar guardada:\n%s", hA1)
			}
			if strings.Contains(hA1, "guarda recurso=apunte.txt version=1") {
				t.Fatalf("la versión vieja no tenía que pisar a la nueva:\n%s", hA1)
			}
			for _, p := range despues {
				h := historialDe(log, p.pedido)
				if strings.Contains(h, "junto=a1") {
					t.Fatalf("%s se unió a la bajada anterior:\n%s", p.pedido, h)
				}
			}
			comprobarColapso(t, log, "apunte.txt", "no_esta", despues, "")
			if b.orig.cuantos() != 2 {
				t.Fatalf("tenían que ser dos bajadas, vio %d", b.orig.cuantos())
			}
			if !strings.Contains(log, "guarda recurso=apunte.txt version=2") {
				t.Fatalf("la segunda bajada tenía que guardar la versión nueva:\n%s", log)
			}
			r, cuerpo := pedir(t, b.url+"/apunte.txt", "hit")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "nuevo" ||
				r.Header.Get(protocolo.CabVersion) != "2" {
				t.Fatalf("después tenía que quedar la versión nueva: %s v=%s %q",
					r.Header.Get(protocolo.CabResultado), r.Header.Get(protocolo.CabVersion), cuerpo)
			}
			if b.orig.cuantos() != 2 {
				t.Fatalf("el hit de la versión nueva no tenía que volver al origen, vio %d", b.orig.cuantos())
			}
		})
	}
}

// Un aviso perdido no saca la bajada en curso. El pedido que llega
// después sigue esperando esa misma entrega.
func TestAvisoPerdidoNoSacaLaBajada(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("hola"), 1)
			entro, soltar := frenarOrigen(t, b, "apunte.txt")

			espera := make(chan respuestaCliente, n+1)
			go func() {
				r, cuerpo := pedir(t, b.url+"/apunte.txt", "a1")
				espera <- respuestaCliente{
					pedido: "a1", recurso: "apunte.txt", estado: r.StatusCode,
					resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
					eco: r.Header.Get(protocolo.CabPedidoID),
				}
			}()
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("la bajada no llegó al origen")
			}
			hecho := make(chan struct{})
			t.Cleanup(func() { close(hecho) })
			go func() {
				for {
					select {
					case <-entro:
					case <-hecho:
						return
					}
				}
			}()
			for i := 2; i <= n; i++ {
				pedido := fmt.Sprintf("a1-%d", i)
				go func() {
					r, cuerpo := pedir(t, b.url+"/apunte.txt", pedido)
					espera <- respuestaCliente{
						pedido: pedido, recurso: "apunte.txt", estado: r.StatusCode,
						resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
						eco: r.Header.Get(protocolo.CabPedidoID),
					}
				}()
				esperarLinea(t, b, fmt.Sprintf("pedido=%s espera_bajada recurso=apunte.txt junto=a1", pedido))
			}

			if !b.borde.PerderAvisos(true) {
				t.Fatal("PerderAvisos tenía que quedar activo")
			}
			resp := avisar(t, b, "apunte.txt", "av2", "2", false)
			if resp.Estado != http.StatusAccepted {
				t.Fatalf("aviso perdido: %d", resp.Estado)
			}

			go func() {
				r, cuerpo := pedir(t, b.url+"/apunte.txt", "despues")
				espera <- respuestaCliente{
					pedido: "despues", recurso: "apunte.txt", estado: r.StatusCode,
					resultado: r.Header.Get(protocolo.CabResultado), cuerpo: string(cuerpo),
					eco: r.Header.Get(protocolo.CabPedidoID),
				}
			}()
			esperarLinea(t, b, "pedido=despues espera_bajada recurso=apunte.txt junto=a1")
			soltar()

			for i := 0; i < n+1; i++ {
				select {
				case r := <-espera:
					if r.estado != 200 || r.resultado != protocolo.Miss || r.cuerpo != "hola" || r.eco != r.pedido {
						t.Fatalf("%s: %d %s eco=%s %q", r.pedido, r.estado, r.resultado, r.eco, r.cuerpo)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("un pedido de la bajada no terminó")
				}
			}
			if b.orig.cuantos() != 1 {
				t.Fatalf("el aviso perdido no tenía que abrir otro GET, vio %d", b.orig.cuantos())
			}
			if cuantas(logDe(t, b), "pide_origen recurso=apunte.txt") != 1 {
				t.Fatalf("una sola bajada:\n%s", logDe(t, b))
			}
		})
	}
}

func pedirPlazo(url, pedido string, plazo time.Duration) (int, string, string, error) {
	cli := &http.Client{
		Timeout:   plazo,
		Transport: &http.Transport{DisableKeepAlives: true},
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, "", "", err
	}
	if pedido != "" {
		req.Header.Set(protocolo.CabPedidoID, pedido)
	}
	r, err := cli.Do(req)
	if err != nil {
		return 0, "", "", err
	}
	defer r.Body.Close()
	cuerpo, err := io.ReadAll(r.Body)
	if err != nil {
		return r.StatusCode, r.Header.Get(protocolo.CabResultado), "", err
	}
	return r.StatusCode, r.Header.Get(protocolo.CabResultado), string(cuerpo), nil
}

func relojQueEntraEnPanico(b *banco, desde int) {
	var mu sync.Mutex
	n := 0
	b.borde.ahora = func() time.Time {
		mu.Lock()
		n++
		c := n
		mu.Unlock()
		if desde > 0 && c >= desde {
			panic("reloj")
		}
		return b.reloj
	}
}

func restaurarReloj(b *banco) {
	b.borde.ahora = func() time.Time { return b.reloj }
}

func exigirPedidoTrasPanico(t *testing.T, b *banco, recurso, pedido, resultado, cuerpo string) {
	t.Helper()
	estado, got, bytes, err := pedirPlazo(b.url+"/"+recurso, pedido, time.Second)
	if err != nil {
		t.Fatalf("tras el pánico el nodo tenía que atender: %v", err)
	}
	if got != resultado || bytes != cuerpo {
		t.Fatalf("tras el pánico: %d %s %q", estado, got, bytes)
	}
}

// Un pánico en guardar suelta el cerrojo. El GET siguiente no se cuelga.
func TestPanicoAlGuardarSueltaElCerrojo(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	relojQueEntraEnPanico(b, 2)
	_, _, _, err := pedirPlazo(b.url+"/apunte.txt", "p1", time.Second)
	if err == nil {
		t.Fatal("el pánico en guardar tenía que cortar el GET")
	}
	restaurarReloj(b)
	exigirPedidoTrasPanico(t, b, "apunte.txt", "p2", protocolo.Miss, "hola")
}

// Un pánico en renovar suelta el cerrojo. El GET siguiente no se cuelga.
func TestPanicoAlRenovarSueltaElCerrojo(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "r0")
	b.avanzar(33 * time.Second)
	b.orig.misma(true)
	relojQueEntraEnPanico(b, 2)
	_, _, _, err := pedirPlazo(b.url+"/apunte.txt", "r1", time.Second)
	if err == nil {
		t.Fatal("el pánico en renovar tenía que cortar el GET")
	}
	restaurarReloj(b)
	exigirPedidoTrasPanico(t, b, "apunte.txt", "r2", protocolo.Hit, "hola")
}

// Un pánico en noExiste suelta el cerrojo. El GET siguiente no se cuelga.
func TestPanicoAlNoExisteSueltaElCerrojo(t *testing.T) {
	b := montar(t, time.Second)
	relojQueEntraEnPanico(b, 2)
	_, _, _, err := pedirPlazo(b.url+"/falta.txt", "n1", time.Second)
	if err == nil {
		t.Fatal("el pánico en noExiste tenía que cortar el GET")
	}
	restaurarReloj(b)
	estado, resultado, cuerpo, err := pedirPlazo(b.url+"/falta.txt", "n2", time.Second)
	if err != nil {
		t.Fatalf("tras el pánico el nodo tenía que atender: %v", err)
	}
	if estado != http.StatusNotFound || resultado != protocolo.FileDoesntExist || cuerpo != "" {
		t.Fatalf("tras el pánico: %d %s %q", estado, resultado, cuerpo)
	}
}

// Si el líder entra en pánico, cierra listo con rechaza. Quien esperaba
// no se queda colgado, y el pedido siguiente vuelve a bajar.
func TestPanicoDelLiderDespiertaAQuienEspera(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("hola"), 1)
			entro, soltar := frenarOrigen(t, b, "apunte.txt")

			var panico sync.Mutex
			cae := false
			b.borde.ahora = func() time.Time {
				panico.Lock()
				p := cae
				panico.Unlock()
				if p {
					panic("reloj")
				}
				return b.reloj
			}

			espera := make(chan respuestaCliente, n)
			lanzar := func(pedido string) {
				go func() {
					estado, resultado, cuerpo, err := pedirPlazo(b.url+"/apunte.txt", pedido, 2*time.Second)
					espera <- respuestaCliente{
						pedido: pedido, recurso: "apunte.txt", estado: estado,
						resultado: resultado, cuerpo: cuerpo, err: err,
					}
				}()
			}
			lanzar("a1")
			select {
			case <-entro:
			case <-time.After(time.Second):
				t.Fatal("la bajada no llegó al origen")
			}
			hecho := make(chan struct{})
			t.Cleanup(func() { close(hecho) })
			go func() {
				for {
					select {
					case <-entro:
					case <-hecho:
						return
					}
				}
			}()
			for i := 2; i <= n; i++ {
				pedido := fmt.Sprintf("a1-%d", i)
				lanzar(pedido)
				esperarLinea(t, b, fmt.Sprintf("pedido=%s espera_bajada recurso=apunte.txt junto=a1", pedido))
			}

			panico.Lock()
			cae = true
			panico.Unlock()
			soltar()

			errores, rechazos := 0, 0
			for i := 0; i < n; i++ {
				select {
				case r := <-espera:
					if r.err != nil {
						errores++
						continue
					}
					if r.estado != http.StatusServiceUnavailable || r.resultado != protocolo.Rechaza || r.cuerpo != "" {
						t.Fatalf("%s: %d %s %q err=%v", r.pedido, r.estado, r.resultado, r.cuerpo, r.err)
					}
					rechazos++
				case <-time.After(2 * time.Second):
					t.Fatal("un pedido de la bajada no terminó")
				}
			}
			if errores != 1 || rechazos != n-1 {
				t.Fatalf("el líder tenía que cortar y los demás recibir rechaza: errores=%d rechazos=%d", errores, rechazos)
			}
			log := logDe(t, b)
			for i := 2; i <= n; i++ {
				h := historialDe(log, fmt.Sprintf("a1-%d", i))
				if !strings.Contains(h, "rechaza recurso=apunte.txt") {
					t.Fatalf("quien esperaba no anotó rechaza:\n%s", h)
				}
			}

			restaurarReloj(b)
			exigirPedidoTrasPanico(t, b, "apunte.txt", "despues", protocolo.Miss, "hola")
		})
	}
}

// Un 404 repetido no llama al origen mientras la marca vive. n clientes,
// cada uno con m pedidos, reciben file_doesnt_exist. A los 10 s la marca
// ya no está y el pedido siguiente vuelve a preguntar.
func TestMarcaAusenciaNoLlamaAlOrigen(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			primera := pedidosMismoNombre(n, "z", "nada.txt")
			got := pedirJuntos(t, b.url, primera)
			comprobarNoExiste(t, got)
			if b.orig.cuantos() != 1 {
				t.Fatalf("los %d del mismo nombre ausente tenían que compartir una bajada, vio %d", n, b.orig.cuantos())
			}

			despues := pedidosNporM(n, mPedidos, "zh", func(int) string { return "nada.txt" })
			got = pedirJuntos(t, b.url, despues)
			comprobarNoExiste(t, got)
			if b.orig.cuantos() != 1 {
				t.Fatalf("mientras la marca vive no se llama al origen, vio %d GET", b.orig.cuantos())
			}
			log := logDe(t, b)
			if !strings.Contains(log, "guarda_ausencia recurso=nada.txt") {
				t.Fatalf("falta guarda_ausencia:\n%s", log)
			}
			if !strings.Contains(log, "hit recurso=nada.txt estado=ausente") {
				t.Fatalf("falta el hit de ausencia:\n%s", log)
			}

			b.avanzar(9 * time.Second)
			r, _ := pedir(t, b.url+"/nada.txt", "z9")
			if r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist || b.orig.cuantos() != 1 {
				t.Fatalf("a los 9 s la marca tenía que seguir: %s gets=%d", r.Header.Get(protocolo.CabResultado), b.orig.cuantos())
			}

			b.avanzar(time.Second)
			r, _ = pedir(t, b.url+"/nada.txt", "z10")
			if r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
				t.Fatalf("a los 10 s: %s", r.Header.Get(protocolo.CabResultado))
			}
			if b.orig.cuantos() != 2 {
				t.Fatalf("a los 10 s la marca ya no está y tenía que preguntar otra vez, vio %d", b.orig.cuantos())
			}
			if !strings.Contains(logDe(t, b), "pedido=z10 miss recurso=nada.txt causa=no_esta") {
				t.Fatalf("a los 10 s tenía que ser miss:\n%s", logDe(t, b))
			}
		})
	}
}

// El aviso de un DELETE y el de un PUT borran la marca. El GET siguiente
// llama al origen. Tras el PUT, n clientes hacen m hits del archivo.
func TestAvisoBorraMarcaAusencia(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			r, _ := pedir(t, b.url+"/nada.txt", "p1")
			if r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist || b.orig.cuantos() != 1 {
				t.Fatalf("primer 404: %s gets=%d", r.Header.Get(protocolo.CabResultado), b.orig.cuantos())
			}

			resp := avisar(t, b, "nada.txt", "p2d", "1", true)
			if resp.Estado != http.StatusOK {
				t.Fatalf("aviso de borrado: %d", resp.Estado)
			}
			r, _ = pedir(t, b.url+"/nada.txt", "p2e")
			if r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist || b.orig.cuantos() != 2 {
				t.Fatalf("el DELETE tenía que borrar la marca y dejar salir el GET: %s gets=%d",
					r.Header.Get(protocolo.CabResultado), b.orig.cuantos())
			}

			b.orig.poner("nada.txt", []byte("ahora"), 1)
			resp = avisar(t, b, "nada.txt", "p2", "1", false)
			if resp.Estado != http.StatusOK {
				t.Fatalf("aviso: %d", resp.Estado)
			}

			r, cuerpo := pedir(t, b.url+"/nada.txt", "p3")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "ahora" {
				t.Fatalf("tras el aviso tenía que bajar el archivo: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			if b.orig.cuantos() != 3 {
				t.Fatalf("el aviso tenía que borrar la marca y dejar salir el GET, vio %d", b.orig.cuantos())
			}

			hits := pedidosNporM(n, mPedidos, "ph", func(int) string { return "nada.txt" })
			got := pedirJuntos(t, b.url, hits)
			comprobarTodosElMismo(t, got, protocolo.Hit, "ahora")
			if b.orig.cuantos() != 3 {
				t.Fatalf("los hits no tenían que volver al origen, vio %d", b.orig.cuantos())
			}
		})
	}
}

// Tope de 2 bytes. Una marca de ausencia ocupa 0 y no echa a una copia.
// n clientes hacen m hits de cada archivo que ya estaba.
func TestAusenciaNoExpulsaCopia(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.borde.capacidad = 2
			b.orig.poner("a.txt", []byte("A"), 1)
			b.orig.poner("b.txt", []byte("B"), 1)
			pedir(t, b.url+"/a.txt", "x1")
			pedir(t, b.url+"/b.txt", "x2")
			pedir(t, b.url+"/nada.txt", "x3")
			if strings.Contains(logDe(t, b), "expulsion") {
				t.Fatalf("la marca de ausencia expulsó una copia:\n%s", logDe(t, b))
			}

			hitsA := pedidosNporM(n, mPedidos, "xa", func(int) string { return "a.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, b.url, hitsA), protocolo.Hit, "A")
			hitsB := pedidosNporM(n, mPedidos, "xb", func(int) string { return "b.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, b.url, hitsB), protocolo.Hit, "B")
			if b.orig.cuantos() != 3 {
				t.Fatalf("los hits no tenían que volver al origen, vio %d", b.orig.cuantos())
			}
		})
	}
}

func marcasAusencia(b *Borde) []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var nombres []string
	for nombre, el := range b.copias {
		if el.Value.(*copia).ausente {
			nombres = append(nombres, nombre)
		}
	}
	return nombres
}

func ordenEnMapa(t *testing.T, vol string) []string {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(vol, "mapa.json"))
	if err != nil {
		t.Fatal(err)
	}
	var disco discoMapa
	if err := json.Unmarshal(datos, &disco); err != nil {
		t.Fatal(err)
	}
	return disco.Orden
}

func marcasEnMapa(t *testing.T, vol string) []string {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(vol, "mapa.json"))
	if err != nil {
		t.Fatal(err)
	}
	var disco discoMapa
	if err := json.Unmarshal(datos, &disco); err != nil {
		t.Fatal(err)
	}
	var nombres []string
	for nombre, c := range disco.Copias {
		if c.Ausente {
			nombres = append(nombres, nombre)
		}
	}
	return nombres
}

func comprobarSinMarcas(t *testing.T, nombres []string, donde string) {
	t.Helper()
	if len(nombres) != 0 {
		t.Fatalf("%s todavía tiene marcas de ausencia: %v", donde, nombres)
	}
}

// Varios 404 de nombres distintos. Tras más de 10 s, guardar o volcar
// saca esas marcas. El pedido posterior de uno de esos nombres vuelve a
// ser miss causa=no_esta. Corre con n=2, 3 y 4.
func TestAusenciasVencidasSePurganAlGuardarOVolcar(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			t.Run("guardar", func(t *testing.T) {
				b := montar(t, time.Second)
				nombres := make([]string, n+1)
				for i := range nombres {
					nombres[i] = fmt.Sprintf("nada-%d.txt", i)
					r, _ := pedir(t, b.url+"/"+nombres[i], fmt.Sprintf("g%d", i))
					if r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
						t.Fatalf("%s: %s", nombres[i], r.Header.Get(protocolo.CabResultado))
					}
				}
				if got := marcasAusencia(b.borde); len(got) != len(nombres) {
					t.Fatalf("tenían que quedar %d marcas, hay %v", len(nombres), got)
				}

				b.avanzar(11 * time.Second)
				if got := marcasAusencia(b.borde); len(got) != len(nombres) {
					t.Fatalf("sin guardar ni volcar las marcas vencidas seguían en el mapa, hay %v", got)
				}

				b.orig.poner("apunte.txt", []byte("hola"), 1)
				r, cuerpo := pedir(t, b.url+"/apunte.txt", "guarda")
				if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "hola" {
					t.Fatalf("guardar apunte.txt: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
				}
				comprobarSinMarcas(t, marcasAusencia(b.borde), "el mapa")

				antes := b.orig.cuantos()
				got := pedirJuntos(t, b.url, pedidosMismoNombre(n, "pg", nombres[0]))
				comprobarNoExiste(t, got)
				if b.orig.cuantos() != antes+1 {
					t.Fatalf("tras la purga el pedido tenía que volver a preguntar, vio %d y antes %d",
						b.orig.cuantos(), antes)
				}
				if !strings.Contains(logDe(t, b), "miss recurso="+nombres[0]+" causa=no_esta") {
					t.Fatalf("el pedido posterior tenía que ser miss causa=no_esta:\n%s", logDe(t, b))
				}
			})

			t.Run("volcar", func(t *testing.T) {
				nv := montarVolumen(t, time.Second, true)
				nombres := make([]string, n+1)
				for i := range nombres {
					nombres[i] = fmt.Sprintf("nada-%d.txt", i)
					r, _ := pedir(t, nv.url+"/"+nombres[i], fmt.Sprintf("v%d", i))
					if r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
						t.Fatalf("%s: %s", nombres[i], r.Header.Get(protocolo.CabResultado))
					}
				}
				if got := marcasAusencia(nv.borde); len(got) != len(nombres) {
					t.Fatalf("tenían que quedar %d marcas, hay %v", len(nombres), got)
				}
				if got := marcasEnMapa(t, nv.vol); len(got) != len(nombres) {
					t.Fatalf("mapa.json tenía que llevar %d marcas, hay %v", len(nombres), got)
				}

				nv.avanzar(11 * time.Second)
				nv.borde.volcar()
				comprobarSinMarcas(t, marcasAusencia(nv.borde), "el mapa")
				comprobarSinMarcas(t, marcasEnMapa(t, nv.vol), "mapa.json")

				antes := nv.orig.cuantos()
				got := pedirJuntos(t, nv.url, pedidosMismoNombre(n, "pv", nombres[0]))
				comprobarNoExiste(t, got)
				if nv.orig.cuantos() != antes+1 {
					t.Fatalf("tras volcar el pedido tenía que volver a preguntar, vio %d y antes %d",
						nv.orig.cuantos(), antes)
				}
				if !strings.Contains(logDe(t, nv.banco), "miss recurso="+nombres[0]+" causa=no_esta") {
					t.Fatalf("el pedido posterior tenía que ser miss causa=no_esta:\n%s", logDe(t, nv.banco))
				}
			})
		})
	}
}

// Con TTL de 30 s, cada guarda cae entre 30 y 33. n bordes guardan el mismo
// archivo. A los 29 s, n clientes hacen m hits y nadie revalida.
func TestAzarTTLGuardaEntre30y33(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("hola"), 1)
			inicio := b.reloj
			for i := 0; i < n; i++ {
				nombre := fmt.Sprintf("borde-%d", i+1)
				nodo := b.borde
				if i > 0 {
					cfg := *b.borde.cfg
					nodo = Nuevo(nombre, &cfg)
					nodo.ahora = b.borde.ahora
				}
				e := nodo.Pedir(fmt.Sprintf("g%d", i+1), "apunte.txt")
				if e.Resultado != protocolo.Miss || string(e.Bytes) != "hola" {
					t.Fatalf("%s: %s %q", nombre, e.Resultado, e.Bytes)
				}
				segs := segundosDeExpira(t, logDeNodo(t, b, nombre), "guarda recurso=apunte.txt", inicio)
				if segs < 30 || segs > 33 {
					t.Fatalf("%s guardó con vencimiento a %d s; tenía que caer entre 30 y 33", nombre, segs)
				}
			}
			if b.orig.cuantos() != n {
				t.Fatalf("cada borde tenía que bajar una vez, vio %d", b.orig.cuantos())
			}

			b.avanzar(29 * time.Second)
			hits := pedidosNporM(n, mPedidos, "gh", func(int) string { return "apunte.txt" })
			got := pedirJuntos(t, b.url, hits)
			comprobarTodosElMismo(t, got, protocolo.Hit, "hola")
			if b.orig.cuantos() != n {
				t.Fatalf("a los 29 s los hits no tenían que revalidar, vio %d", b.orig.cuantos())
			}
		})
	}
}

// Un 304 vuelve a sumar el azar: el vencimiento nuevo cae entre 30 y 33
// desde ahora. Después, n clientes hacen m hits.
func TestAzarTTLRenovar304SumaOtraVez(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", []byte("hola"), 1)
			pedir(t, b.url+"/apunte.txt", "r1")
			b.avanzar(33 * time.Second)
			b.orig.misma(true)
			ahora := b.reloj

			r, cuerpo := pedir(t, b.url+"/apunte.txt", "r2")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "hola" {
				t.Fatalf("304: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			log := logDe(t, b)
			if !strings.Contains(log, "pedido=r2 revalida recurso=apunte.txt version_local=1 version_origen=1 renovo=si") {
				t.Fatalf("falta revalida renovo=si:\n%s", log)
			}
			segs := segundosDeExpira(t, log, "pedido=r2 revalida", ahora)
			if segs < 30 || segs > 33 {
				t.Fatalf("el 304 renovó a %d s; tenía que caer entre 30 y 33:\n%s", segs, log)
			}

			hits := pedidosNporM(n, mPedidos, "rh", func(int) string { return "apunte.txt" })
			got := pedirJuntos(t, b.url, hits)
			comprobarTodosElMismo(t, got, protocolo.Hit, "hola")
			if b.orig.cuantos() != 2 {
				t.Fatalf("los hits posteriores al 304 no tenían que volver al origen, vio %d", b.orig.cuantos())
			}
		})
	}
}

// Con TTL de 3 s la décima parte es 0: no se suma azar. A los 4 s la copia
// está obsoleta. n clientes hacen m hits mientras sigue fresca.
func TestTTLDe3SegundosNoSumaAzar(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.borde.cfg.TTL = 3
			b.orig.poner("apunte.txt", []byte("hola"), 1)
			inicio := b.reloj
			pedir(t, b.url+"/apunte.txt", "t3a")
			segs := segundosDeExpira(t, logDe(t, b), "pedido=t3a guarda", inicio)
			if segs != 3 {
				t.Fatalf("con TTL de 3 s el vencimiento tenía que ser 3 s, dio %d", segs)
			}

			b.avanzar(2 * time.Second)
			hits := pedidosNporM(n, mPedidos, "t3h", func(int) string { return "apunte.txt" })
			got := pedirJuntos(t, b.url, hits)
			comprobarTodosElMismo(t, got, protocolo.Hit, "hola")
			if b.orig.cuantos() != 1 {
				t.Fatalf("a los 2 s tenía que seguir fresca, vio %d", b.orig.cuantos())
			}

			b.avanzar(2 * time.Second)
			r, cuerpo := pedir(t, b.url+"/apunte.txt", "t3b")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "hola" {
				t.Fatalf("a los 4 s: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			if !strings.Contains(logDe(t, b), "pedido=t3b miss recurso=apunte.txt causa=expirada") {
				t.Fatalf("a los 4 s tenía que estar obsoleta:\n%s", logDe(t, b))
			}
		})
	}
}

// jerarquia arma un origen falso, una intermedia y n bordes. Cada borde
// tiene siguiente = canal de la intermedia y no lleva la dirección del
// origen. La intermedia pide al origen y reenvía el aviso al paquete.
type jerarquia struct {
	orig       *origenFalso
	inter      *Borde
	canalInter string
	urls       []string
	canales    []string
	bordes     []*Borde
	logs       string
	reloj      time.Time
}

func montarJerarquia(t *testing.T, n int, plazo time.Duration, viva bool) *jerarquia {
	t.Helper()
	orig := nuevoOrigen()
	lOrig, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lOrig.Cerrar() })
	go protocolo.Servir(lOrig, orig)

	dir := t.TempDir()
	registro.Configurar(filepath.Join(dir, "logs"))
	registro.Consola(nil)
	ahora := time.Date(2026, 12, 20, 13, 0, 0, 0, time.Local)

	lInter, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	canalInter := lInter.Direccion()
	cfgInter := &config.Config{
		Siguiente: lOrig.Direccion(),
		TTL:       30,
		Timeout:   plazo.Seconds(),
		Capacidad: 160,
	}
	inter := Nuevo("intermedia", cfgInter)
	inter.ahora = func() time.Time { return ahora }
	if viva {
		go protocolo.Servir(lInter, inter.Canal())
		t.Cleanup(func() { lInter.Cerrar() })
	} else {
		lInter.Cerrar()
	}

	j := &jerarquia{
		orig: orig, inter: inter, canalInter: canalInter,
		logs: filepath.Join(dir, "logs"), reloj: ahora,
	}
	var paquete []config.Borde
	for i := 0; i < n; i++ {
		nombre := fmt.Sprintf("borde-%d", i+1)
		cfg := &config.Config{
			Siguiente: canalInter,
			TTL:       30,
			Timeout:   plazo.Seconds(),
			Capacidad: 160,
		}
		b := Nuevo(nombre, cfg)
		b.ahora = func() time.Time { return ahora }
		avisos, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { avisos.Cerrar() })
		go protocolo.Servir(avisos, b.Avisos())
		srv := httptest.NewServer(b.Handler())
		t.Cleanup(srv.Close)
		j.urls = append(j.urls, srv.URL)
		j.canales = append(j.canales, avisos.Direccion())
		j.bordes = append(j.bordes, b)
		paquete = append(paquete, config.Borde{Nombre: nombre, Canal: avisos.Direccion()})
	}
	inter.ReenviarAvisosA(paquete)
	return j
}

func (j *jerarquia) avanzarBordes(d time.Duration) {
	j.reloj = j.reloj.Add(d)
	ahora := j.reloj
	for _, b := range j.bordes {
		b.ahora = func() time.Time { return ahora }
	}
}

func (j *jerarquia) log(t *testing.T, nombre string) string {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(j.logs, nombre+".log"))
	if err != nil {
		t.Fatal(err)
	}
	return string(datos)
}

func pedirCadaBorde(t *testing.T, urls []string, recurso, prefijo string) []respuestaCliente {
	t.Helper()
	arranque := make(chan struct{})
	salida := make(chan respuestaCliente, len(urls))
	var listos sync.WaitGroup
	listos.Add(len(urls))
	for i, url := range urls {
		i, url := i, url
		pedido := fmt.Sprintf("%s%d", prefijo, i+1)
		go func() {
			listos.Done()
			<-arranque
			req, err := http.NewRequest(http.MethodGet, url+"/"+recurso, nil)
			if err != nil {
				salida <- respuestaCliente{pedido: pedido, recurso: recurso, err: err}
				return
			}
			req.Header.Set(protocolo.CabPedidoID, pedido)
			r, err := http.DefaultClient.Do(req)
			if err != nil {
				salida <- respuestaCliente{pedido: pedido, recurso: recurso, err: err}
				return
			}
			cuerpo, err := io.ReadAll(r.Body)
			r.Body.Close()
			salida <- respuestaCliente{
				pedido: pedido, recurso: recurso, err: err,
				resultado: r.Header.Get(protocolo.CabResultado),
				cuerpo:    string(cuerpo), estado: r.StatusCode,
				eco: r.Header.Get(protocolo.CabPedidoID),
			}
		}()
	}
	listos.Wait()
	close(arranque)
	got := make([]respuestaCliente, 0, len(urls))
	for i := 0; i < len(urls); i++ {
		got = append(got, <-salida)
	}
	return got
}

// n bordes del mismo paquete fallan el mismo nombre. La intermedia
// colapsa y el origen ve un GET. Cada borde no tiene escrita la
// dirección del origen. Después cada borde hace m hits.
func TestIntermediaColapsaPaqueteUnSoloGet(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			j := montarJerarquia(t, n, time.Second, true)
			j.orig.poner("apunte.txt", []byte("hola"), 1)
			for i, b := range j.bordes {
				if b.cfg.OrigenCanal != "" || b.cfg.HaciaArriba() != j.canalInter {
					t.Fatalf("borde-%d tenía que pedir solo a la intermedia: origen=%q siguiente=%q",
						i+1, b.cfg.OrigenCanal, b.cfg.HaciaArriba())
				}
			}

			suelta := make(chan struct{})
			entro := make(chan struct{}, 1)
			j.orig.mu.Lock()
			j.orig.espera = suelta
			j.orig.frenar = "apunte.txt"
			j.orig.entro = entro
			j.orig.mu.Unlock()

			hecho := make(chan []respuestaCliente, 1)
			go func() { hecho <- pedirCadaBorde(t, j.urls, "apunte.txt", "p") }()
			select {
			case <-entro:
			case <-time.After(2 * time.Second):
				t.Fatal("el origen no vio la bajada de la intermedia")
			}
			close(suelta)
			got := <-hecho
			comprobarTodosElMismo(t, got, protocolo.Miss, "hola")
			if j.orig.cuantos() != 1 {
				t.Fatalf("el origen vio %d GET; la intermedia tenía que dejar uno", j.orig.cuantos())
			}
			logInter := j.log(t, "intermedia")
			if strings.Count(logInter, "pide_origen recurso=apunte.txt") != 1 {
				t.Fatalf("la intermedia tenía que bajar una vez:\n%s", logInter)
			}
			if n > 1 && !strings.Contains(logInter, "espera_bajada") {
				t.Fatalf("los otros bordes tenían que esperar la bajada:\n%s", logInter)
			}

			for i, url := range j.urls {
				for m := 0; m < mPedidos; m++ {
					r, cuerpo := pedir(t, url+"/apunte.txt", fmt.Sprintf("h%d-%d", i+1, m+1))
					if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "hola" {
						t.Fatalf("hit borde-%d: %s %q", i+1, r.Header.Get(protocolo.CabResultado), cuerpo)
					}
				}
			}
			if j.orig.cuantos() != 1 {
				t.Fatalf("los hits no tenían que salir del borde, origen vio %d", j.orig.cuantos())
			}
		})
	}
}

// La intermedia no está. El borde anota el fallo de siguiente y el
// origen no ve el GET. n bordes, cada uno m pedidos.
func TestIntermediaCaidaNoSaltaAlOrigen(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			j := montarJerarquia(t, n, 200*time.Millisecond, false)
			j.orig.poner("apunte.txt", []byte("hola"), 1)
			for i, url := range j.urls {
				for m := 0; m < mPedidos; m++ {
					pedido := fmt.Sprintf("c%d-%d", i+1, m+1)
					r, cuerpo := pedir(t, url+"/apunte.txt", pedido)
					if r.StatusCode != http.StatusServiceUnavailable || r.Header.Get(protocolo.CabResultado) != protocolo.Rechaza || len(cuerpo) != 0 {
						t.Fatalf("borde-%d: %d %s %q", i+1, r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
					}
					log := j.log(t, fmt.Sprintf("borde-%d", i+1))
					if !strings.Contains(log, "pedido="+pedido+" nodo_caido destino=siguiente") &&
						!strings.Contains(log, "pedido="+pedido+" timeout destino=siguiente") {
						t.Fatalf("faltaba el fallo de siguiente:\n%s", log)
					}
				}
			}
			if j.orig.cuantos() != 0 {
				t.Fatalf("el origen vio %d GET; el borde no tenía que saltarse la intermedia", j.orig.cuantos())
			}
		})
	}
}

// Copia vencida en el borde, fresca en la intermedia. El GET lleva
// X-Version-Local, la intermedia responde 304 y el origen no ve otro GET.
func TestIntermediaRevalida304SinCuerpo(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			j := montarJerarquia(t, n, time.Second, true)
			j.orig.misma(true)
			j.orig.poner("apunte.txt", []byte("hola"), 1)
			pedirCadaBorde(t, j.urls, "apunte.txt", "v")
			if j.orig.cuantos() != 1 {
				t.Fatalf("primera bajada: origen vio %d", j.orig.cuantos())
			}

			j.avanzarBordes(33 * time.Second)
			got := pedirCadaBorde(t, j.urls, "apunte.txt", "r")
			comprobarTodosElMismo(t, got, protocolo.Hit, "hola")
			if j.orig.cuantos() != 1 {
				t.Fatalf("el 304 de la intermedia no tenía que llegar al origen, vio %d", j.orig.cuantos())
			}
			for i := 0; i < n; i++ {
				log := j.log(t, fmt.Sprintf("borde-%d", i+1))
				if !strings.Contains(log, "revalida") || !strings.Contains(log, "renovo=si") {
					t.Fatalf("borde-%d no revalidó contra la intermedia:\n%s", i+1, log)
				}
			}
			for i, url := range j.urls {
				for m := 0; m < mPedidos; m++ {
					r, cuerpo := pedir(t, url+"/apunte.txt", fmt.Sprintf("rh%d-%d", i+1, m+1))
					if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "hola" {
						t.Fatalf("tras renovar, borde-%d: %s %q", i+1, r.Header.Get(protocolo.CabResultado), cuerpo)
					}
				}
			}
		})
	}
}

// El origen avisa a la intermedia y ella reenvía al paquete. El pedido
// siguiente de cada borde es miss invalidada. n bordes, m hits después
// de volver a bajar.
func TestAvisoPasaPorIntermedia(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			j := montarJerarquia(t, n, time.Second, true)
			j.orig.poner("apunte.txt", []byte("hola"), 1)
			pedirCadaBorde(t, j.urls, "apunte.txt", "a")

			j.orig.poner("apunte.txt", []byte("nuevo"), 2)
			r, err := protocolo.Pedir(j.canalInter, time.Second, http.MethodPost,
				protocolo.RutaInvalidar+"apunte.txt",
				map[string]string{protocolo.CabPedidoID: "av1", protocolo.CabVersion: "2"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if r.Estado != http.StatusOK {
				t.Fatalf("aviso a la intermedia: %d", r.Estado)
			}
			if !strings.Contains(j.log(t, "intermedia"), "pedido=av1 invalidacion_recibida") {
				t.Fatalf("la intermedia no aplicó:\n%s", j.log(t, "intermedia"))
			}

			got := pedirCadaBorde(t, j.urls, "apunte.txt", "n")
			comprobarTodosElMismo(t, got, protocolo.Miss, "nuevo")
			for i := 0; i < n; i++ {
				log := j.log(t, fmt.Sprintf("borde-%d", i+1))
				if !strings.Contains(log, "invalidacion_recibida") || !strings.Contains(log, "causa=invalidada") {
					t.Fatalf("borde-%d no recibió el reenvío:\n%s", i+1, log)
				}
			}
			for i, url := range j.urls {
				for m := 0; m < mPedidos; m++ {
					hr, cuerpo := pedir(t, url+"/apunte.txt", fmt.Sprintf("ah%d-%d", i+1, m+1))
					if hr.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "nuevo" {
						t.Fatalf("hit nuevo borde-%d: %s %q", i+1, hr.Header.Get(protocolo.CabResultado), cuerpo)
					}
				}
			}
		})
	}
}

// El lector no revalida: aunque mande X-Version-Local, el borde entrega
// el cuerpo. El 304 queda en el canal de la intermedia.
func TestLectorNoRecibe304(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "l1")

	req, err := http.NewRequest(http.MethodGet, b.url+"/apunte.txt", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(protocolo.CabPedidoID, "l2")
	req.Header.Set(protocolo.CabVersionLocal, "1")
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	cuerpo, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "hola" {
		t.Fatalf("el lector tenía que recibir el cuerpo: %d %s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
	}
}

func leerApunte(t *testing.T, nombre string) []byte {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join("..", "..", "contenido", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

// Tope por defecto 160 bytes. Cualquier par de apuntes cabe (123, 126 y
// 149). Los tres juntos pesan 199 y no caben: entra el tercero y sale el
// menos usado. Después n clientes hacen m hits de los dos que quedaron.
func TestApuntesParCabeYTrioExpulsa(t *testing.T) {
	a := leerApunte(t, "apunte.txt")
	dos := leerApunte(t, "apunte-2.txt")
	tres := leerApunte(t, "apunte-3.txt")
	if len(a) != 50 || len(dos) != 73 || len(tres) != 76 {
		t.Fatalf("tamaños de los apuntes: %d %d %d", len(a), len(dos), len(tres))
	}
	pares := [][2]string{{"apunte.txt", "apunte-2.txt"}, {"apunte.txt", "apunte-3.txt"}, {"apunte-2.txt", "apunte-3.txt"}}
	cuerpos := map[string][]byte{"apunte.txt": a, "apunte-2.txt": dos, "apunte-3.txt": tres}
	for _, par := range pares {
		b := montar(t, time.Second)
		if b.borde.capacidad != 160 {
			t.Fatalf("el tope por defecto tenía que ser 160, dio %d", b.borde.capacidad)
		}
		b.orig.poner(par[0], cuerpos[par[0]], 1)
		b.orig.poner(par[1], cuerpos[par[1]], 1)
		pedir(t, b.url+"/"+par[0], "p1")
		pedir(t, b.url+"/"+par[1], "p2")
		if strings.Contains(logDe(t, b), "expulsion") {
			t.Fatalf("el par %s + %s no tenía que expulsar:\n%s", par[0], par[1], logDe(t, b))
		}
		r, cuerpo := pedir(t, b.url+"/"+par[0], "p3")
		if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != string(cuerpos[par[0]]) {
			t.Fatalf("hit de %s: %s", par[0], r.Header.Get(protocolo.CabResultado))
		}
		r, cuerpo = pedir(t, b.url+"/"+par[1], "p4")
		if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != string(cuerpos[par[1]]) {
			t.Fatalf("hit de %s: %s", par[1], r.Header.Get(protocolo.CabResultado))
		}
	}

	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.orig.poner("apunte.txt", a, 1)
			b.orig.poner("apunte-2.txt", dos, 1)
			b.orig.poner("apunte-3.txt", tres, 1)
			pedir(t, b.url+"/apunte.txt", "t1")
			pedir(t, b.url+"/apunte-2.txt", "t2")
			pedir(t, b.url+"/apunte.txt", "t3")
			r, cuerpo := pedir(t, b.url+"/apunte-3.txt", "t4")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != string(tres) {
				t.Fatalf("apunte-3: %s", r.Header.Get(protocolo.CabResultado))
			}
			log := logDe(t, b)
			if !strings.Contains(log, "pedido=t4 expulsion recurso=apunte-2.txt version=1 politica=LRU entra=apunte-3.txt") ||
				!strings.Contains(log, "bytes=73") || !strings.Contains(log, "entra_bytes=76") {
				t.Fatalf("el trío tenía que sacar apunte-2.txt:\n%s", log)
			}

			hitsA := pedidosNporM(n, mPedidos, "ta", func(int) string { return "apunte.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, b.url, hitsA), protocolo.Hit, string(a))
			hits3 := pedidosNporM(n, mPedidos, "t3", func(int) string { return "apunte-3.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, b.url, hits3), protocolo.Hit, string(tres))
		})
	}
}

// Tope de 10 bytes. Un cuerpo de 11 se entrega, se anota no_guarda
// causa=no_cabe y no se expulsa nada. n clientes hacen m hits de las
// copias que ya estaban.
func TestCuerpoMayorQueTopeNoGuardaNiExpulsa(t *testing.T) {
	grande := []byte("12345678901")
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.borde.capacidad = 10
			b.orig.poner("a.txt", []byte("AAAA"), 1)
			b.orig.poner("b.txt", []byte("BBBB"), 1)
			b.orig.poner("grande.txt", grande, 1)
			pedir(t, b.url+"/a.txt", "g1")
			pedir(t, b.url+"/b.txt", "g2")
			r, cuerpo := pedir(t, b.url+"/grande.txt", "g3")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != string(grande) {
				t.Fatalf("grande: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			log := logDe(t, b)
			if !strings.Contains(log, "pedido=g3 no_guarda recurso=grande.txt causa=no_cabe bytes=11 capacidad=10") {
				t.Fatalf("faltaba no_guarda causa=no_cabe:\n%s", log)
			}
			if strings.Contains(log, "pedido=g3 expulsion") || strings.Contains(log, "pedido=g3 guarda") {
				t.Fatalf("el cuerpo grande no tenía que expulsar ni guardarse:\n%s", log)
			}
			r, cuerpo = pedir(t, b.url+"/grande.txt", "g4")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != string(grande) {
				t.Fatalf("grande otra vez: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			if b.orig.cuantos() != 4 {
				t.Fatalf("grande.txt no tenía que quedar en caché, vio %d GET", b.orig.cuantos())
			}

			hitsA := pedidosNporM(n, mPedidos, "ga", func(int) string { return "a.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, b.url, hitsA), protocolo.Hit, "AAAA")
			hitsB := pedidosNporM(n, mPedidos, "gb", func(int) string { return "b.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, b.url, hitsB), protocolo.Hit, "BBBB")
			if b.orig.cuantos() != 4 {
				t.Fatalf("los hits de a.txt y b.txt no tenían que volver al origen, vio %d", b.orig.cuantos())
			}
		})
	}
}

// Tope de 10 bytes. Reemplazar a.txt por un cuerpo de 11 borra la copia
// vieja, entrega los bytes y no echa a b.txt. n clientes hacen m hits de b.txt.
func TestReemplazoMayorQueTopeBorraCopiaVieja(t *testing.T) {
	grande := []byte("12345678901")
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.borde.capacidad = 10
			b.orig.poner("a.txt", []byte("AAAA"), 1)
			b.orig.poner("b.txt", []byte("BBBB"), 1)
			pedir(t, b.url+"/a.txt", "q1")
			pedir(t, b.url+"/b.txt", "q2")
			b.orig.poner("a.txt", grande, 2)
			if !b.borde.MarcarInvalidada("a.txt") {
				t.Fatal("a.txt tenía que estar en el borde")
			}

			r, cuerpo := pedir(t, b.url+"/a.txt", "q3")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || r.Header.Get(protocolo.CabVersion) != "2" || string(cuerpo) != string(grande) {
				t.Fatalf("reemplazo grande: %s v=%s %q", r.Header.Get(protocolo.CabResultado), r.Header.Get(protocolo.CabVersion), cuerpo)
			}
			log := logDe(t, b)
			if !strings.Contains(log, "pedido=q3 borra recurso=a.txt version=1 causa=no_cabe") ||
				!strings.Contains(log, "pedido=q3 no_guarda recurso=a.txt causa=no_cabe bytes=11 capacidad=10") {
				t.Fatalf("el reemplazo grande tenía que borrar la copia vieja:\n%s", log)
			}
			if strings.Contains(log, "pedido=q3 expulsion") {
				t.Fatalf("el reemplazo grande no tenía que expulsar a b.txt:\n%s", log)
			}
			r, _ = pedir(t, b.url+"/a.txt", "q4")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss {
				t.Fatalf("a.txt tenía que faltar: %s", r.Header.Get(protocolo.CabResultado))
			}

			hitsB := pedidosNporM(n, mPedidos, "qb", func(int) string { return "b.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, b.url, hitsB), protocolo.Hit, "BBBB")
			if b.orig.cuantos() != 4 {
				t.Fatalf("b.txt tenía que seguir en el borde, vio %d GET", b.orig.cuantos())
			}
		})
	}
}

// Tope de 5 bytes. a.txt y b.txt ocupan 2 cada uno. c.txt pesa 4: hay que
// sacar las dos menos usadas hasta que quepa. n clientes hacen m hits de c.txt.
func TestExpulsionPorBytesSacaHastaQueQuepa(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			b := montar(t, time.Second)
			b.borde.capacidad = 5
			b.orig.poner("a.txt", []byte("AA"), 1)
			b.orig.poner("b.txt", []byte("BB"), 1)
			b.orig.poner("c.txt", []byte("CCCC"), 1)
			pedir(t, b.url+"/a.txt", "e1")
			pedir(t, b.url+"/b.txt", "e2")
			r, cuerpo := pedir(t, b.url+"/c.txt", "e3")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "CCCC" {
				t.Fatalf("c.txt: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			log := logDe(t, b)
			if !strings.Contains(log, "pedido=e3 expulsion recurso=a.txt version=1 politica=LRU entra=c.txt bytes=2 entra_bytes=4") ||
				!strings.Contains(log, "pedido=e3 expulsion recurso=b.txt version=1 politica=LRU entra=c.txt bytes=2 entra_bytes=4") {
				t.Fatalf("tenían que salir a.txt y b.txt:\n%s", log)
			}

			hits := pedidosNporM(n, mPedidos, "ec", func(int) string { return "c.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, b.url, hits), protocolo.Hit, "CCCC")
		})
	}
}

type bancoVolumen struct {
	*banco
	vol    string
	origen string
	plazo  time.Duration
	oyente *transporte.Oyente
	cfg    *config.Config
}

func montarVolumen(t *testing.T, plazo time.Duration, conVolumen bool) *bancoVolumen {
	t.Helper()
	orig := nuevoOrigen()
	l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Cerrar() })
	go protocolo.Servir(l, orig)

	dir := t.TempDir()
	registro.Configurar(filepath.Join(dir, "logs"))
	registro.Consola(nil)
	ahora := time.Date(2026, 12, 20, 14, 0, 0, 0, time.Local)
	vol := ""
	if conVolumen {
		vol = filepath.Join(dir, "volumen")
	}
	cfg := &config.Config{
		OrigenCanal: l.Direccion(),
		TTL:         30,
		Timeout:     plazo.Seconds(),
		Volumen:     vol,
	}
	b := Nuevo("borde-1", cfg)
	b.ahora = func() time.Time { return ahora }
	b.Reconciliar()
	avisos, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { avisos.Cerrar() })
	go protocolo.Servir(avisos, b.Avisos())
	srv := httptest.NewServer(b.Handler())
	t.Cleanup(srv.Close)
	base := &banco{
		borde: b, url: srv.URL, canal: avisos.Direccion(), orig: orig,
		logs: filepath.Join(dir, "logs"), reloj: ahora,
	}
	return &bancoVolumen{banco: base, vol: vol, origen: l.Direccion(), plazo: plazo, oyente: l, cfg: cfg}
}

func (n *bancoVolumen) rearrancar(t *testing.T) {
	t.Helper()
	b := Nuevo("borde-1", n.cfg)
	ahora := n.reloj
	b.ahora = func() time.Time { return ahora }
	b.Reconciliar()
	avisos, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { avisos.Cerrar() })
	go protocolo.Servir(avisos, b.Avisos())
	srv := httptest.NewServer(b.Handler())
	t.Cleanup(srv.Close)
	n.borde = b
	n.url = srv.URL
	n.canal = avisos.Direccion()
}

// Sin volumen, un borde nuevo arranca vacío: el primer GET es miss.
func TestSinVolumenArrancaVacio(t *testing.T) {
	n := montarVolumen(t, time.Second, false)
	n.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, n.url+"/apunte.txt", "v1")
	n.rearrancar(t)
	r, cuerpo := pedir(t, n.url+"/apunte.txt", "v2")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "hola" {
		t.Fatalf("sin volumen: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if n.orig.cuantos() != 2 {
		t.Fatalf("sin volumen el segundo arranque tenía que bajar otra vez, vio %d", n.orig.cuantos())
	}
}

// Con volumen, misma versión y TTL vigente: tras rearrancar y reconciliar,
// n clientes hacen m hits y siguiente no ve otro GET de esos hits.
func TestVolumenMismaVersionEsHit(t *testing.T) {
	for _, ncli := range nClientes {
		t.Run(fmt.Sprintf("%d", ncli), func(t *testing.T) {
			n := montarVolumen(t, time.Second, true)
			n.orig.poner("apunte.txt", []byte("hola"), 1)
			n.orig.misma(true)
			pedir(t, n.url+"/apunte.txt", "m1")
			n.rearrancar(t)
			if !strings.Contains(logDe(t, n.banco), "carga_volumen") ||
				!strings.Contains(logDe(t, n.banco), "reconcilia recurso=apunte.txt resultado=misma") {
				t.Fatalf("faltaba la carga o la misma versión:\n%s", logDe(t, n.banco))
			}
			if n.orig.versionLocal(1) != "" {
				t.Fatalf("la reconciliación no tenía que mandar X-Version-Local, llevó %q", n.orig.versionLocal(1))
			}
			antes := n.orig.cuantos()
			hits := pedidosNporM(ncli, mPedidos, "mh", func(int) string { return "apunte.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, n.url, hits), protocolo.Hit, "hola")
			if n.orig.cuantos() != antes {
				t.Fatalf("los hits tras cargar no tenían que volver a siguiente, vio %d", n.orig.cuantos())
			}
		})
	}
}

// Si siguiente vuelve a numerar desde 1 con otros bytes, la copia vieja
// no sale como hit. El GET de reconciliar no lleva X-Version-Local, así
// que un 304 no puede dejar el contenido viejo. Corre con n=2, 3 y 4.
func TestVolumenMismaVersionOtroHashNoEsHit(t *testing.T) {
	for _, ncli := range nClientes {
		t.Run(fmt.Sprintf("%d", ncli), func(t *testing.T) {
			n := montarVolumen(t, time.Second, true)
			n.orig.poner("apunte.txt", []byte("viejo"), 1)
			n.orig.misma(true)
			pedir(t, n.url+"/apunte.txt", "h1")
			n.orig.poner("apunte.txt", []byte("nuevo"), 1)
			n.rearrancar(t)
			if n.orig.versionLocal(1) != "" {
				t.Fatalf("la reconciliación no tenía que mandar X-Version-Local, llevó %q", n.orig.versionLocal(1))
			}
			if !strings.Contains(logDe(t, n.banco), "reconcilia recurso=apunte.txt resultado=tira") {
				t.Fatalf("el otro hash tenía que tirar la copia:\n%s", logDe(t, n.banco))
			}
			r, cuerpo := pedir(t, n.url+"/apunte.txt", "h2")
			if r.Header.Get(protocolo.CabResultado) == protocolo.Hit || string(cuerpo) == "viejo" {
				t.Fatalf("el contenido viejo no tenía que ser hit: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "nuevo" {
				t.Fatalf("tras el otro hash: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			hits := pedidosNporM(ncli, mPedidos, "hh", func(int) string { return "apunte.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, n.url, hits), protocolo.Hit, "nuevo")
		})
	}
}

// Si siguiente tiene una versión mayor, la copia cargada no sale como hit.
func TestVolumenVersionMayorNoEsHit(t *testing.T) {
	for _, ncli := range nClientes {
		t.Run(fmt.Sprintf("%d", ncli), func(t *testing.T) {
			n := montarVolumen(t, time.Second, true)
			n.orig.poner("apunte.txt", []byte("hola"), 1)
			pedir(t, n.url+"/apunte.txt", "y1")
			n.orig.poner("apunte.txt", []byte("nuevo"), 2)
			n.rearrancar(t)
			if !strings.Contains(logDe(t, n.banco), "reconcilia recurso=apunte.txt resultado=tira") {
				t.Fatalf("la versión mayor tenía que tirar la copia:\n%s", logDe(t, n.banco))
			}
			r, cuerpo := pedir(t, n.url+"/apunte.txt", "y2")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "nuevo" {
				t.Fatalf("tras versión mayor: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			hits := pedidosNporM(ncli, mPedidos, "yh", func(int) string { return "apunte.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, n.url, hits), protocolo.Hit, "nuevo")
		})
	}
}

// Si siguiente ya no tiene el archivo, la copia cargada no sale como hit.
func TestVolumenBorradoNoEsHit(t *testing.T) {
	n := montarVolumen(t, time.Second, true)
	n.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, n.url+"/apunte.txt", "d1")
	n.orig.mu.Lock()
	delete(n.orig.archivos, "apunte.txt")
	n.orig.mu.Unlock()
	n.rearrancar(t)
	if !strings.Contains(logDe(t, n.banco), "reconcilia recurso=apunte.txt resultado=tira causa=borrado") {
		t.Fatalf("el borrado tenía que tirar la copia:\n%s", logDe(t, n.banco))
	}
	r, _ := pedir(t, n.url+"/apunte.txt", "d2")
	if r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
		t.Fatalf("tras el borrado: %s", r.Header.Get(protocolo.CabResultado))
	}
}

// Si siguiente calla al reconciliar, se deja lo cargado. Con TTL vigente, es hit.
func TestVolumenSiguienteCallaDejaCargado(t *testing.T) {
	for _, ncli := range nClientes {
		t.Run(fmt.Sprintf("%d", ncli), func(t *testing.T) {
			n := montarVolumen(t, 200*time.Millisecond, true)
			n.orig.poner("apunte.txt", []byte("hola"), 1)
			pedir(t, n.url+"/apunte.txt", "c1")
			n.oyente.Cerrar()
			n.rearrancar(t)
			if !strings.Contains(logDe(t, n.banco), "reconcilia recurso=apunte.txt resultado=calla") {
				t.Fatalf("siguiente callado tenía que dejar lo cargado:\n%s", logDe(t, n.banco))
			}
			hits := pedidosNporM(ncli, mPedidos, "ch", func(int) string { return "apunte.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, n.url, hits), protocolo.Hit, "hola")
		})
	}
}

// Copia cargada con el TTL vencido: el primer pedido revalida.
func TestVolumenVencidaRevalida(t *testing.T) {
	n := montarVolumen(t, time.Second, true)
	n.orig.poner("apunte.txt", []byte("hola"), 1)
	n.orig.misma(true)
	pedir(t, n.url+"/apunte.txt", "e1")
	n.reloj = n.reloj.Add(33 * time.Second)
	n.rearrancar(t)
	r, cuerpo := pedir(t, n.url+"/apunte.txt", "e2")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "hola" {
		t.Fatalf("revalidación tras cargar: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if !strings.Contains(logDe(t, n.banco), "pedido=e2 miss recurso=apunte.txt causa=expirada") ||
		!strings.Contains(logDe(t, n.banco), "pedido=e2 revalida") {
		t.Fatalf("la copia vencida tenía que revalidar:\n%s", logDe(t, n.banco))
	}
}

// La expulsión queda en el volumen: al volver, el nombre que salió no está.
func TestVolumenExpulsionSobrevive(t *testing.T) {
	n := montarVolumen(t, time.Second, true)
	n.borde.capacidad = 2
	n.cfg.Capacidad = 2
	n.orig.poner("a.txt", []byte("A"), 1)
	n.orig.poner("b.txt", []byte("B"), 1)
	n.orig.poner("c.txt", []byte("C"), 1)
	n.orig.misma(true)
	pedir(t, n.url+"/a.txt", "x1")
	pedir(t, n.url+"/b.txt", "x2")
	pedir(t, n.url+"/c.txt", "x3")
	n.rearrancar(t)
	n.borde.capacidad = 2
	r, cuerpo := pedir(t, n.url+"/b.txt", "x4")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "B" {
		t.Fatalf("b.txt tenía que seguir: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	r, cuerpo = pedir(t, n.url+"/c.txt", "x5")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "C" {
		t.Fatalf("c.txt tenía que seguir: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	r, _ = pedir(t, n.url+"/a.txt", "x6")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Miss {
		t.Fatalf("a.txt expulsada volvió como %s", r.Header.Get(protocolo.CabResultado))
	}
}

// Un hit mueve la copia al final. Ese orden tiene que quedar en
// mapa.json: al reiniciar, si hay que expulsar, sale la menos usada
// de ahora, no la de cuando se guardó. Corre con n=2, 3 y 4.
func TestVolumenHitConservaOrdenLRU(t *testing.T) {
	for _, ncli := range nClientes {
		t.Run(fmt.Sprintf("%d", ncli), func(t *testing.T) {
			n := montarVolumen(t, time.Second, true)
			n.borde.capacidad = 2
			n.cfg.Capacidad = 2
			n.orig.poner("a.txt", []byte("A"), 1)
			n.orig.poner("b.txt", []byte("B"), 1)
			n.orig.poner("c.txt", []byte("C"), 1)
			n.orig.misma(true)
			pedir(t, n.url+"/a.txt", "o1")
			pedir(t, n.url+"/b.txt", "o2")
			r, cuerpo := pedir(t, n.url+"/a.txt", "o3")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "A" {
				t.Fatalf("a.txt tenía que ser hit: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			orden := ordenEnMapa(t, n.vol)
			if len(orden) != 2 || orden[0] != "b.txt" || orden[1] != "a.txt" {
				t.Fatalf("tras el hit de a.txt el disco tenía que quedar b.txt, a.txt: %v", orden)
			}
			n.rearrancar(t)
			n.borde.capacidad = 2
			r, cuerpo = pedir(t, n.url+"/c.txt", "o4")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "C" {
				t.Fatalf("c.txt: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			if !strings.Contains(logDe(t, n.banco), "pedido=o4 expulsion recurso=b.txt") {
				t.Fatalf("tras el reinicio tenía que salir b.txt, la menos usada:\n%s", logDe(t, n.banco))
			}
			r, cuerpo = pedir(t, n.url+"/a.txt", "o5")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "A" {
				t.Fatalf("a.txt tenía que seguir: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
			}
			hitsA := pedidosNporM(ncli, mPedidos, "oa", func(int) string { return "a.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, n.url, hitsA), protocolo.Hit, "A")
			hitsC := pedidosNporM(ncli, mPedidos, "oc", func(int) string { return "c.txt" })
			comprobarTodosElMismo(t, pedirJuntos(t, n.url, hitsC), protocolo.Hit, "C")
			r, _ = pedir(t, n.url+"/b.txt", "o6")
			if r.Header.Get(protocolo.CabResultado) != protocolo.Miss {
				t.Fatalf("b.txt expulsada volvió como %s", r.Header.Get(protocolo.CabResultado))
			}
		})
	}
}

// Pedir saca la marca de ausencia vencida de memoria y vuelca: mapa.json
// ya no la lleva, aunque siguiente no conteste. Corre con n=2, 3 y 4.
func TestVolumenPedirSacaMarcaVencidaDelDisco(t *testing.T) {
	for _, ncli := range nClientes {
		t.Run(fmt.Sprintf("%d", ncli), func(t *testing.T) {
			n := montarVolumen(t, 200*time.Millisecond, true)
			r, _ := pedir(t, n.url+"/nada.txt", "m1")
			if r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
				t.Fatalf("nada.txt: %s", r.Header.Get(protocolo.CabResultado))
			}
			if got := marcasEnMapa(t, n.vol); len(got) != 1 || got[0] != "nada.txt" {
				t.Fatalf("mapa.json tenía que llevar la marca: %v", got)
			}
			n.avanzar(11 * time.Second)
			n.oyente.Cerrar()
			got := pedirJuntos(t, n.url, pedidosMismoNombre(ncli, "mx", "nada.txt"))
			for _, p := range got {
				if p.resultado != protocolo.Rechaza {
					t.Fatalf("siguiente callado: %s %s", p.pedido, p.resultado)
				}
			}
			comprobarSinMarcas(t, marcasAusencia(n.borde), "el mapa")
			comprobarSinMarcas(t, marcasEnMapa(t, n.vol), "mapa.json")
			n.rearrancar(t)
			comprobarSinMarcas(t, marcasAusencia(n.borde), "el mapa tras rearrancar")
			comprobarSinMarcas(t, marcasEnMapa(t, n.vol), "mapa.json tras rearrancar")
		})
	}
}

// El aviso queda en el volumen: al volver, la copia marcada no es hit.
func TestVolumenAvisoSobrevive(t *testing.T) {
	n := montarVolumen(t, time.Second, true)
	n.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, n.url+"/apunte.txt", "a1")
	avisar(t, n.banco, "apunte.txt", "av1", "2", false)
	n.orig.poner("apunte.txt", []byte("nuevo"), 2)
	n.rearrancar(t)
	r, cuerpo := pedir(t, n.url+"/apunte.txt", "a2")
	if r.Header.Get(protocolo.CabResultado) == protocolo.Hit || string(cuerpo) == "hola" {
		t.Fatalf("la copia marcada no tenía que ser hit: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if string(cuerpo) != "nuevo" {
		t.Fatalf("tenía que bajar la versión nueva: %q", cuerpo)
	}
}

// Un cuerpo que no es texto llega entero: el 0 y el 0xff no se interpretan.
func TestCuerpoBinarioNoSeTrataComoTexto(t *testing.T) {
	b := montar(t, time.Second)
	datos := []byte{0, 1, 0xff, 'a', 0, '\n', 0xfe}
	b.orig.poner("bloque.bin", datos, 1)
	r, cuerpo := pedir(t, b.url+"/bloque.bin", "bin1")
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabResultado) != protocolo.Miss || !bytes.Equal(cuerpo, datos) {
		t.Fatalf("miss binario: %d %s %v", r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	r, cuerpo = pedir(t, b.url+"/bloque.bin", "bin2")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || !bytes.Equal(cuerpo, datos) {
		t.Fatalf("hit binario: %s %v", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
}

// El tope viejo de 16 MiB ya no corta. 17 MiB llegan enteros y, si caben
// en la capacidad de esa corrida, el segundo pedido es hit. 1 GB es F2-J17.
func TestCuerpoMayorQue16MiBLlegaEntero(t *testing.T) {
	b := montar(t, 10*time.Second)
	b.borde.capacidad = 20 << 20
	datos := make([]byte, 17<<20)
	for i := range datos {
		datos[i] = byte(i)
	}
	datos[0], datos[1] = 0, 0xff
	b.orig.poner("grande.bin", datos, 1)
	r, cuerpo := pedir(t, b.url+"/grande.bin", "g1")
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabResultado) != protocolo.Miss || !bytes.Equal(cuerpo, datos) {
		t.Fatalf("miss grande: %d %s largo %d", r.StatusCode, r.Header.Get(protocolo.CabResultado), len(cuerpo))
	}
	r, cuerpo = pedir(t, b.url+"/grande.bin", "g2")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || !bytes.Equal(cuerpo, datos) {
		t.Fatalf("hit grande: %s largo %d", r.Header.Get(protocolo.CabResultado), len(cuerpo))
	}
	if b.orig.cuantos() != 1 {
		t.Fatalf("el origen vio %d GET", b.orig.cuantos())
	}
}
