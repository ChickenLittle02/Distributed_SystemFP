package borde

import (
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
	datos, err := os.ReadFile(filepath.Join(b.logs, "borde-1.log"))
	if err != nil {
		t.Fatal(err)
	}
	return string(datos)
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

// Pasado el TTL la copia deja de ser hit. Este origen contesta 200 con el
// archivo, no 304: el borde manda la versión local, anota revalida renovo=no
// y vuelve a guardar. El 304 que renueva está en TestRevalidaMismaVersionEsHitSinBytes.
func TestTTLVencidoVuelveABajar(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "t1")

	b.avanzar(29 * time.Second)
	r, _ := pedir(t, b.url+"/apunte.txt", "t2")
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || b.orig.cuantos() != 1 {
		t.Fatalf("a los 29 s tenía que seguir fresca: %s gets=%d", r.Header.Get(protocolo.CabResultado), b.orig.cuantos())
	}

	b.avanzar(time.Second)
	r, cuerpo := pedir(t, b.url+"/apunte.txt", "t3")
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "hola" {
		t.Fatalf("a los 30 s: %d %s %q", r.StatusCode, r.Header.Get(protocolo.CabResultado), cuerpo)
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

// Un archivo que el origen no tiene no se guarda. El pedido siguiente vuelve a preguntar.
func TestNoExisteNoGuarda(t *testing.T) {
	b := montar(t, time.Second)
	r, cuerpo := pedir(t, b.url+"/nada.txt", "n1")
	if r.StatusCode != 404 || r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist ||
		len(cuerpo) != 0 || r.Header.Get(protocolo.CabVersion) != "" {
		t.Fatalf("no existe: %d %s v=%q cuerpo=%q", r.StatusCode, r.Header.Get(protocolo.CabResultado), r.Header.Get(protocolo.CabVersion), cuerpo)
	}
	pedir(t, b.url+"/nada.txt", "n2")
	if b.orig.cuantos() != 2 {
		t.Fatalf("se guardó algo: el origen solo vio %d GET", b.orig.cuantos())
	}
	log := logDe(t, b)
	if strings.Contains(log, "guarda") {
		t.Fatalf("no tenía que guardar:\n%s", log)
	}
	if !strings.Contains(log, "pedido=n1 miss recurso=nada.txt causa=no_esta") {
		t.Fatalf("falta el miss:\n%s", log)
	}
}

// Si el origen borra un archivo que el borde ya tenía vencido, la copia se va y no queda hit.
func TestOrigenBorraCopiaVencida(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "d1")
	b.avanzar(30 * time.Second)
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
	if !strings.Contains(logDe(t, b), "pedido=d3 miss recurso=apunte.txt causa=no_esta") {
		t.Fatalf("el tercer pedido tenía que ser un miss limpio:\n%s", logDe(t, b))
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
	b.avanzar(30 * time.Second)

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
	if !strings.Contains(log, "pedido=c2 timeout destino=origen") || !strings.Contains(log, "pedido=c2 rechaza recurso=apunte.txt causa=timeout") {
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

// El cerrojo no se sostiene durante la bajada: un hit de otro archivo no espera al origen.
func TestHitNoEsperaLaBajadaDeOtro(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("a.txt", []byte("A"), 1)
	b.orig.poner("b.txt", []byte("B"), 1)
	pedir(t, b.url+"/a.txt", "h1")

	entro := make(chan struct{}, 1)
	sigue := make(chan struct{})
	var unaVez sync.Once
	soltar := func() { unaVez.Do(func() { close(sigue) }) }
	t.Cleanup(soltar)
	b.orig.mu.Lock()
	b.orig.espera = sigue
	b.orig.frenar = "b.txt"
	b.orig.entro = entro
	b.orig.mu.Unlock()

	hecho := make(chan *http.Response, 1)
	go func() {
		r, _ := pedir(t, b.url+"/b.txt", "h2")
		hecho <- r
	}()
	select {
	case <-entro:
	case <-time.After(time.Second):
		t.Fatal("la bajada de b.txt no llegó al origen")
	}

	inicio := time.Now()
	cli := &http.Client{Timeout: time.Second}
	req, err := http.NewRequest(http.MethodGet, b.url+"/a.txt", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(protocolo.CabPedidoID, "h3")
	r, err := cli.Do(req)
	if err != nil {
		t.Fatalf("el hit no salió mientras el origen seguía callado en b.txt: %v", err)
	}
	cuerpo, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if time.Since(inicio) > 200*time.Millisecond {
		t.Fatalf("el hit esperó %s a la bajada de otro archivo", time.Since(inicio))
	}
	if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "A" {
		t.Fatalf("hit de a.txt: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	if b.orig.cuantos() != 2 {
		t.Fatalf("el hit volvió a llamar al origen (%d GET)", b.orig.cuantos())
	}
	soltar()
	select {
	case rb := <-hecho:
		if rb.Header.Get(protocolo.CabResultado) != protocolo.Miss {
			t.Fatalf("b.txt: %s", rb.Header.Get(protocolo.CabResultado))
		}
	case <-time.After(time.Second):
		t.Fatal("la bajada de b.txt no terminó")
	}
}

// Capacidad 2. Un hit deja esa copia al final, así que el siguiente archivo nuevo saca a la otra.
func TestHitDejaAlMenosUsadoParaLaExpulsion(t *testing.T) {
	b := montar(t, time.Second)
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

// Bajar otra versión de un nombre que ya está no ocupa un hueco nuevo.
func TestReemplazoNoExpulsa(t *testing.T) {
	b := montar(t, time.Second)
	b.orig.poner("a.txt", []byte("A"), 1)
	b.orig.poner("b.txt", []byte("B"), 1)
	pedir(t, b.url+"/a.txt", "r1")
	pedir(t, b.url+"/b.txt", "r2")
	b.avanzar(30 * time.Second)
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
	b.orig.poner("a.txt", []byte("A"), 1)
	b.orig.poner("b.txt", []byte("BB"), 1)
	pedir(t, b.url+"/a.txt", "m1")
	pedir(t, b.url+"/b.txt", "m2")
	b.avanzar(30 * time.Second)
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
	if !strings.Contains(log, "pedido=m3 revalida recurso=a.txt version_local=1 version_origen=1 renovo=si expira=13:01:00") ||
		!strings.Contains(log, "pedido=m3 hit recurso=a.txt version=1 estado=fresca") {
		t.Fatalf("falta revalida renovo=si y el hit:\n%s", log)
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
	b.avanzar(30 * time.Second)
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
	b.avanzar(30 * time.Second)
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
