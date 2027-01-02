// Pruebas de F2-S22, F2-S23 y F2-S24: el estado sobrevive al proceso, el
// respaldo no publica, y las líneas del primario llegan al respaldo (en el
// momento, o después con la puesta al día). Donde el mecanismo atiende a
// varios, corren con n = 2, 3 y 4 solicitantes y m = 4 pedidos cada uno
// (decisión del 20 dic «Las pruebas corren con n solicitantes y m pedidos»).
// No levantan los dos procesos con el JSON de la entrega.
package origen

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
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// par es un primario y un respaldo, cada uno con su carpeta y su canal.
type par struct {
	t        *testing.T
	base     string
	prim     *Origen
	primHTTP *httptest.Server
	primCan  string
	resp     *Origen
	respCan  string
	respLis  *transporte.Oyente
}

func escuchar(t *testing.T, h http.Handler) (*transporte.Oyente, string) {
	t.Helper()
	l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Cerrar() })
	go protocolo.Servir(l, h)
	return l, l.Direccion()
}

// dirMuerta es una dirección donde nadie escucha: el intento es nodo_caido.
func dirMuerta(t *testing.T) string {
	t.Helper()
	l, err := transporte.Escuchar("127.0.0.1:0", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	d := l.Direccion()
	l.Cerrar()
	return d
}

// montarPar arma el primario. Si conRespaldo, arranca también el respaldo y
// lo pone al día; si no, el primario apunta a una dirección muerta.
func montarPar(t *testing.T, conRespaldo bool) *par {
	t.Helper()
	p := &par{t: t, base: t.TempDir()}
	registro.Configurar(filepath.Join(p.base, "logs"))
	registro.Consola(nil)
	cfgP := &config.Config{Contenido: filepath.Join(p.base, "primario"), Timeout: 1, Respaldo: dirMuerta(t)}
	var err error
	if p.prim, err = Abrir(cfgP, RolPrimario); err != nil {
		t.Fatal(err)
	}
	_, p.primCan = escuchar(t, p.prim.CanalHandler())
	cfgP.OrigenCanal = p.primCan
	p.primHTTP = httptest.NewServer(p.prim.Handler())
	t.Cleanup(p.primHTTP.Close)
	if conRespaldo {
		p.levantarRespaldo(true)
	}
	return p
}

// levantarRespaldo abre (o reabre) el respaldo sobre su carpeta y hace que
// el primario le entregue las líneas siguientes. alArrancar: hace la
// puesta al día de arranque, como cmd/origen.
func (p *par) levantarRespaldo(alArrancar bool) {
	p.t.Helper()
	if p.respLis != nil {
		p.respLis.Cerrar()
	}
	cfgR := &config.Config{Contenido: filepath.Join(p.base, "respaldo"), Timeout: 1, OrigenCanal: p.primCan}
	var err error
	if p.resp, err = Abrir(cfgR, RolRespaldo); err != nil {
		p.t.Fatal(err)
	}
	p.respLis, p.respCan = escuchar(p.t, p.resp.CanalHandler())
	cfgR.Respaldo = p.respCan
	p.prim.mu.Lock()
	p.prim.cfg.Respaldo = p.respCan
	p.prim.mu.Unlock()
	if alArrancar {
		p.resp.PonerseAlDia("arranque")
	}
}

func (p *par) apagarRespaldo() {
	p.t.Helper()
	p.respLis.Cerrar()
	p.prim.mu.Lock()
	p.prim.cfg.Respaldo = dirMuerta(p.t)
	p.prim.mu.Unlock()
}

func (p *par) put(nombre, cuerpo string) *http.Response {
	p.t.Helper()
	r, _ := peticion(p.t, http.MethodPut, p.primHTTP.URL+"/"+nombre, cuerpo, nil)
	return r
}

func (p *par) del(nombre string) *http.Response {
	p.t.Helper()
	r, _ := peticion(p.t, http.MethodDelete, p.primHTTP.URL+"/"+nombre, "", nil)
	return r
}

// foto es la tabla de versiones y el seq, para comparar los dos almacenes.
func foto(o *Origen) (string, int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	var b strings.Builder
	nombres := make([]string, 0, len(o.est))
	for n := range o.est {
		nombres = append(nombres, n)
	}
	sortStrings(nombres)
	for _, n := range nombres {
		e := o.est[n]
		fmt.Fprintf(&b, "%s v%d %t %x\n", n, e.version, e.existe, e.hash[:4])
	}
	return b.String(), o.seq
}

func sortStrings(xs []string) {
	for i := 1; i < len(xs); i++ {
		for j := i; j > 0 && xs[j] < xs[j-1]; j-- {
			xs[j], xs[j-1] = xs[j-1], xs[j]
		}
	}
}

// esperarIguales espera hasta 3 s a que los dos almacenes coincidan.
func (p *par) esperarIguales() {
	p.t.Helper()
	limite := time.Now().Add(3 * time.Second)
	for {
		fp, sp := foto(p.prim)
		fr, sr := foto(p.resp)
		if fp == fr && sp == sr {
			return
		}
		if time.Now().After(limite) {
			p.t.Fatalf("los almacenes no coinciden\nprimario seq=%d\n%s\nrespaldo seq=%d\n%s\n%s", sp, fp, sr, fr, logs(p.t, p.base))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func logs(t *testing.T, base string) string {
	t.Helper()
	var out strings.Builder
	for _, n := range []string{"origen", "respaldo"} {
		b, _ := os.ReadFile(filepath.Join(base, "logs", n+".log"))
		out.Write(b)
	}
	return out.String()
}

// getCanal pide un recurso por el canal, como lo haría un borde.
func getCanal(t *testing.T, dir, nombre, versionLocal string) *protocolo.Respuesta {
	t.Helper()
	cab := map[string]string{}
	if versionLocal != "" {
		cab[protocolo.CabVersionLocal] = versionLocal
	}
	r, err := protocolo.Pedir(dir, time.Second, http.MethodGet, "/"+nombre, cab, nil)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// La versión, el hash y el borrado sobreviven a reabrir el primario. Si el
// archivo cambió en disco con el proceso caído, la versión sube y esa
// subida es una línea de la bitácora.
func TestEstadoSobreviveAlReiniciar(t *testing.T) {
	p := montarPar(t, false)
	p.put("a.txt", "uno")
	p.put("a.txt", "dos")
	p.put("b.txt", "be")
	p.del("b.txt")

	o2, err := Abrir(p.prim.cfg, RolPrimario)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(o2.Handler())
	defer srv.Close()
	r, cuerpo := peticion(t, http.MethodGet, srv.URL+"/a.txt", "", nil)
	if r.StatusCode != 200 || r.Header.Get(protocolo.CabVersion) != "2" || cuerpo != "dos" {
		t.Fatalf("a.txt tras reabrir: %d v=%s %q", r.StatusCode, r.Header.Get(protocolo.CabVersion), cuerpo)
	}
	r, _ = peticion(t, http.MethodGet, srv.URL+"/a.txt", "", map[string]string{protocolo.CabVersionLocal: "2"})
	if r.StatusCode != http.StatusNotModified {
		t.Fatalf("la misma versión tras reabrir tenía que ser 304: %d", r.StatusCode)
	}
	r, _ = peticion(t, http.MethodGet, srv.URL+"/b.txt", "", nil)
	if r.StatusCode != 404 {
		t.Fatalf("b.txt borrado tras reabrir: %d", r.StatusCode)
	}
	r, _ = peticion(t, http.MethodPut, srv.URL+"/b.txt", "otra", nil)
	if r.Header.Get(protocolo.CabVersion) != "3" {
		t.Fatalf("b.txt vuelve: la versión sigue (3), no empieza en 1: %s", r.Header.Get(protocolo.CabVersion))
	}

	// Cambio en disco con el proceso caído.
	if err := os.WriteFile(filepath.Join(p.prim.cfg.Contenido, "a.txt"), []byte("cambiado a mano"), 0o644); err != nil {
		t.Fatal(err)
	}
	o3, err := Abrir(p.prim.cfg, RolPrimario)
	if err != nil {
		t.Fatal(err)
	}
	o3.mu.Lock()
	ult := o3.bitacora[len(o3.bitacora)-1]
	v := o3.est["a.txt"].version
	o3.mu.Unlock()
	if v != 3 || ult.Recurso != "a.txt" || ult.Version != 3 {
		t.Fatalf("el hash cambió en disco: versión %d, última línea %+v", v, ult)
	}
	r2 := getCanal(t, mustCanal(t, o3), "a.txt", "2")
	if r2.Estado != 200 || string(r2.Cuerpo) != "cambiado a mano" {
		t.Fatalf("un borde con la versión 2 no puede recibir 304 con otros bytes: %d %q", r2.Estado, r2.Cuerpo)
	}
}

func mustCanal(t *testing.T, o *Origen) string {
	t.Helper()
	_, d := escuchar(t, o.CanalHandler())
	return d
}

// Un archivo de arranque roto no se ignora: Abrir devuelve el error.
func TestEstadoIlegibleEsError(t *testing.T) {
	dir := t.TempDir()
	registro.Configurar(filepath.Join(dir, "logs"))
	registro.Consola(nil)
	cfg := &config.Config{Contenido: dir, Timeout: 1}
	if err := os.WriteFile(filepath.Join(dir, archivoEstado), []byte("{roto"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Abrir(cfg, RolPrimario); err == nil {
		t.Fatal("un .estado.json roto tenía que dar error")
	}
}

// El respaldo rechaza PUT y DELETE siempre: un solo escritor.
func TestRespaldoNoPublica(t *testing.T) {
	p := montarPar(t, true)
	p.put("a.txt", "uno")
	p.esperarIguales()
	srv := httptest.NewServer(p.resp.Handler())
	defer srv.Close()
	for _, m := range []string{http.MethodPut, http.MethodDelete} {
		r, _ := peticion(t, m, srv.URL+"/a.txt", "pirata", nil)
		if r.StatusCode != http.StatusForbidden || r.Header.Get(protocolo.CabResultado) != protocolo.Rechaza {
			t.Fatalf("%s al respaldo: %d %s", m, r.StatusCode, r.Header.Get(protocolo.CabResultado))
		}
	}
	r := getCanal(t, p.respCan, "a.txt", "")
	if r.Estado != 200 || string(r.Cuerpo) != "uno" || r.Cabeceras.Get(protocolo.CabVersion) != "1" {
		t.Fatalf("el respaldo cambió: %d %q", r.Estado, r.Cuerpo)
	}
	if !strings.Contains(logs(t, p.base), "rechaza_publicacion recurso=a.txt metodo=PUT causa=respaldo_no_publica") {
		t.Fatalf("falta rechaza_publicacion:\n%s", logs(t, p.base))
	}
}

// n publicadores a la vez, m cambios cada uno (alta, reemplazo, borrado):
// el respaldo termina con la misma tabla y el mismo seq. Las líneas pueden
// llegar desordenadas; el hueco dispara la puesta al día.
func TestReplicaVariosPublicadoresALaVez(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			p := montarPar(t, true)
			const m = 4
			var wg sync.WaitGroup
			for i := 0; i < n; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					for j := 0; j < m; j++ {
						nombre := fmt.Sprintf("p%d-%d.txt", i, j%2)
						switch j {
						case 0, 1, 2:
							p.put(nombre, fmt.Sprintf("autor %d cambio %d", i, j))
						case 3:
							p.del(fmt.Sprintf("p%d-0.txt", i))
						}
					}
				}(i)
			}
			wg.Wait()
			p.esperarIguales()
			for i := 0; i < n; i++ {
				vivo := getCanal(t, p.respCan, fmt.Sprintf("p%d-1.txt", i), "")
				if vivo.Estado != 200 || string(vivo.Cuerpo) != fmt.Sprintf("autor %d cambio 1", i) {
					t.Fatalf("p%d-1.txt en el respaldo: %d %q", i, vivo.Estado, vivo.Cuerpo)
				}
				if borrado := getCanal(t, p.respCan, fmt.Sprintf("p%d-0.txt", i), ""); borrado.Estado != 404 {
					t.Fatalf("p%d-0.txt borrado en el primario y no en el respaldo: %d", i, borrado.Estado)
				}
			}
		})
	}
}

// El respaldo responde igual que el primario a la revalidación: 304 si la
// versión coincide (lo usa el nodo pegado al origen, F2-R17).
func TestRespaldoRevalidaComoElPrimario(t *testing.T) {
	p := montarPar(t, true)
	r := p.put("a.txt", "uno")
	if r.Header.Get(CabRespaldo) != "aplicado" {
		t.Fatalf("X-Respaldo: %q", r.Header.Get(CabRespaldo))
	}
	if g := getCanal(t, p.respCan, "a.txt", "1"); g.Estado != http.StatusNotModified || len(g.Cuerpo) != 0 {
		t.Fatalf("304 del respaldo: %d %d bytes", g.Estado, len(g.Cuerpo))
	}
	if g := getCanal(t, p.respCan, "a.txt", "0"); g.Estado != 200 || string(g.Cuerpo) != "uno" {
		t.Fatalf("200 del respaldo: %d %q", g.Estado, g.Cuerpo)
	}
}

// La corrida de F2-J16 en pequeño: con el respaldo apagado se crea un
// archivo, se modifica otro, se borra un tercero y un cuarto no se toca.
// Al levantar el respaldo, la cola trae tres líneas, dos archivos viajan,
// el cuarto no, y los almacenes coinciden.
func TestRespaldoVuelveYPideLaCola(t *testing.T) {
	p := montarPar(t, true)
	p.put("modificar.txt", "v1")
	p.put("borrar.txt", "adios")
	p.put("quieto.txt", "no me toques")
	p.esperarIguales()

	p.apagarRespaldo()
	if r := p.put("nuevo.txt", "hola"); r.Header.Get(CabRespaldo) != "sin_respuesta" {
		t.Fatalf("con el respaldo apagado X-Respaldo tenía que ser sin_respuesta: %q", r.Header.Get(CabRespaldo))
	}
	p.put("modificar.txt", "v2")
	p.del("borrar.txt")

	p.levantarRespaldo(true)
	p.esperarIguales()
	l := logs(t, p.base)
	if !strings.Contains(l, "da_bitacora desde=7 lineas=5 seq_actual=12") {
		t.Fatalf("la cola tenía que ser de cinco líneas (tres cambios y dos del índice) desde aplicado_hasta=7:\n%s", l)
	}
	if !strings.Contains(l, "pide_bitacora desde=7 lineas=5 archivos=3 aplicado_hasta=12 resultado=al_dia") {
		t.Fatalf("tenían que viajar tres archivos (nuevo.txt, modificar.txt y el índice):\n%s", l)
	}
	if strings.Count(l, "responde recurso=quieto.txt") != 0 {
		t.Fatalf("quieto.txt no tenía que viajar en la puesta al día:\n%s", l)
	}
	if g := getCanal(t, p.respCan, "modificar.txt", ""); string(g.Cuerpo) != "v2" || g.Cabeceras.Get(protocolo.CabVersion) != "2" {
		t.Fatalf("modificar.txt: %q v=%s", g.Cuerpo, g.Cabeceras.Get(protocolo.CabVersion))
	}
	if g := getCanal(t, p.respCan, "borrar.txt", ""); g.Estado != 404 {
		t.Fatalf("borrar.txt: %d", g.Estado)
	}
}

// Si el respaldo se perdió una línea y la siguiente llega con hueco,
// contesta 409 y se pone al día solo, sin esperar a un reinicio.
func TestHuecoDisparaPuestaAlDia(t *testing.T) {
	p := montarPar(t, true)
	p.put("a.txt", "uno")
	p.esperarIguales()
	p.apagarRespaldo()
	p.put("b.txt", "perdida")
	p.levantarRespaldo(false) // sin la puesta al día de arranque
	if r := p.put("c.txt", "con hueco"); r.Header.Get(CabRespaldo) != "hueco" {
		t.Fatalf("X-Respaldo tenía que ser hueco: %q", r.Header.Get(CabRespaldo))
	}
	p.esperarIguales()
	if g := getCanal(t, p.respCan, "b.txt", ""); string(g.Cuerpo) != "perdida" {
		t.Fatalf("b.txt no llegó con la puesta al día: %d %q", g.Estado, g.Cuerpo)
	}
}

// La misma línea dos veces no duplica nada: la segunda es «duplicado».
func TestMismaLineaDosVecesNoDuplica(t *testing.T) {
	p := montarPar(t, true)
	p.put("a.txt", "uno")
	p.esperarIguales()
	cab := map[string]string{
		protocolo.CabVersion: "1", cabSeq: "2", cabBorrado: "false", // la línea 1 es el índice vacío
		cabHash: hashATexto(hashDe([]byte("uno")), true),
	}
	r, err := protocolo.Pedir(p.respCan, time.Second, http.MethodPost, RutaReplica+"a.txt", cab, []byte("uno"))
	if err != nil || r.Estado != 200 || r.Cabeceras.Get(cabReplica) != "duplicado" {
		t.Fatalf("línea repetida: %v %+v", err, r)
	}
	_, seq := foto(p.resp)
	p.resp.mu.Lock()
	largo := len(p.resp.bitacora)
	p.resp.mu.Unlock()
	if seq != 3 || largo != 3 { // índice vacío, a.txt e índice con a.txt
		t.Fatalf("la línea repetida cambió el respaldo: seq=%d líneas=%d", seq, largo)
	}
}

// Una línea cuyo hash no es el del cuerpo no se aplica.
func TestLineaConHashDistintoNoSeAplica(t *testing.T) {
	p := montarPar(t, true)
	cab := map[string]string{
		protocolo.CabVersion: "1", cabSeq: "1", cabBorrado: "false",
		cabHash: hashATexto(hashDe([]byte("otro")), true),
	}
	r, err := protocolo.Pedir(p.respCan, time.Second, http.MethodPost, RutaReplica+"a.txt", cab, []byte("uno"))
	if err != nil || r.Estado != http.StatusBadRequest {
		t.Fatalf("hash distinto: %v %+v", err, r)
	}
	if _, err := os.Stat(filepath.Join(p.resp.cfg.Contenido, "a.txt")); err == nil {
		t.Fatal("el respaldo escribió un archivo con el hash equivocado")
	}
}

// Los archivos que ya estaban en contenido/ al arrancar entran con versión
// 1 en la bitácora, y el respaldo los recibe sin que nadie los haya pedido.
func TestArranqueEscaneaElContenido(t *testing.T) {
	base := t.TempDir()
	registro.Configurar(filepath.Join(base, "logs"))
	registro.Consola(nil)
	dirP := filepath.Join(base, "primario")
	if err := os.MkdirAll(dirP, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"apunte.txt", "apunte-2.txt"} {
		if err := os.WriteFile(filepath.Join(dirP, n), []byte("texto de "+n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfgP := &config.Config{Contenido: dirP, Timeout: 1}
	prim, err := Abrir(cfgP, RolPrimario)
	if err != nil {
		t.Fatal(err)
	}
	_, canP := escuchar(t, prim.CanalHandler())
	cfgR := &config.Config{Contenido: filepath.Join(base, "respaldo"), Timeout: 1, OrigenCanal: canP}
	resp, err := Abrir(cfgR, RolRespaldo)
	if err != nil {
		t.Fatal(err)
	}
	resp.PonerseAlDia("arranque")
	fp, sp := foto(prim)
	fr, sr := foto(resp)
	if sp != 3 || fp != fr || sp != sr { // dos archivos y el índice
		t.Fatalf("primario seq=%d\n%s\nrespaldo seq=%d\n%s", sp, fp, sr, fr)
	}
}

// Con el primario apagado, la puesta al día no frena al respaldo: anota el
// fallo y atiende con lo que tenía.
func TestRespaldoSinPrimarioAtiendeConLoCargado(t *testing.T) {
	p := montarPar(t, true)
	p.put("a.txt", "uno")
	p.esperarIguales()
	p.resp.cfg.OrigenCanal = dirMuerta(t)
	inicio := time.Now()
	p.resp.PonerseAlDia("arranque")
	if time.Since(inicio) > 1500*time.Millisecond {
		t.Fatalf("la puesta al día esperó %s con el primario muerto", time.Since(inicio))
	}
	if !strings.Contains(logs(t, p.base), "pide_bitacora desde=3 resultado=nodo_caido") {
		t.Fatalf("falta el fallo de pide_bitacora:\n%s", logs(t, p.base))
	}
	if g := getCanal(t, p.respCan, "a.txt", ""); g.Estado != 200 || string(g.Cuerpo) != "uno" {
		t.Fatalf("el respaldo dejó de servir lo que tenía: %d", g.Estado)
	}
}

// Con jerarquia, PUT y DELETE avisan solo a la intermedia, no a los bordes
// (prueba pedida en la revisión de F2-R22).
func TestJerarquiaAvisaSoloALaIntermedia(t *testing.T) {
	intermedia := nuevoBordeFalso(t, http.StatusOK)
	b1 := nuevoBordeFalso(t, http.StatusOK)
	b2 := nuevoBordeFalso(t, http.StatusOK)
	o, srv, _ := montar(t, b1.dir, b2.dir)
	o.cfg.Jerarquia = true
	o.cfg.Intermedia = config.Intermedia{Nombre: "intermedia", Canal: intermedia.dir}

	r, _ := peticion(t, http.MethodPut, srv.URL+"/a.txt", "uno", nil)
	if r.Header.Get(protocolo.CabBordes) != "intermedia" {
		t.Fatalf("PUT con jerarquía: X-Bordes-Avisados=%q", r.Header.Get(protocolo.CabBordes))
	}
	r, _ = peticion(t, http.MethodDelete, srv.URL+"/a.txt", "", nil)
	if r.Header.Get(protocolo.CabBordes) != "intermedia" {
		t.Fatalf("DELETE con jerarquía: X-Bordes-Avisados=%q", r.Header.Get(protocolo.CabBordes))
	}
	got, _ := separarIndice(intermedia.recibidos())
	if len(got) != 2 || !strings.HasPrefix(got[0], protocolo.RutaInvalidar+"a.txt v=1") ||
		!strings.Contains(got[1], "v=2 "+protocolo.FileDoesntExist) {
		t.Fatalf("avisos de la intermedia: %v", got)
	}
	if len(b1.recibidos())+len(b2.recibidos()) != 0 {
		t.Fatalf("con jerarquía los bordes no reciben el aviso del origen: %v %v", b1.recibidos(), b2.recibidos())
	}
}

// El 404 de un borrado conocido trae la versión del borrado, en el primario
// y en el respaldo. El de un nombre que nadie publicó no trae ninguna.
func Test404DiceEnQueVersionSeBorro(t *testing.T) {
	p := montarPar(t, true)
	p.put("a.txt", "uno")
	p.del("a.txt")
	p.esperarIguales()
	for _, dir := range []string{p.primCan, p.respCan} {
		if g := getCanal(t, dir, "a.txt", ""); g.Estado != 404 || g.Cabeceras.Get(protocolo.CabVersion) != "2" {
			t.Fatalf("borrado: %d v=%q", g.Estado, g.Cabeceras.Get(protocolo.CabVersion))
		}
		if g := getCanal(t, dir, "nunca.txt", ""); g.Estado != 404 || g.Cabeceras.Get(protocolo.CabVersion) != "" {
			t.Fatalf("desconocido: %d v=%q", g.Estado, g.Cabeceras.Get(protocolo.CabVersion))
		}
	}
}

// El escritor anota un DELETE en versión 1 (nadie vivo tenía el archivo).
// La réplica todavía tiene el archivo en versión 1, o en una más alta.
// Al ponerse al día tiene que borrarlo: si no, cuando esa réplica escriba
// otra vez, el archivo reaparece.
func TestPuestaAlDiaBorraAunqueLaVersionNoSuba(t *testing.T) {
	casos := []struct {
		nombre  string
		puts    int
		version string
	}{
		{"misma versión", 1, "1"},
		{"versión local más alta", 2, "1"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := montarPar(t, true)
			for i := 0; i < c.puts; i++ {
				if r := p.put("a.txt", "uno"); r.StatusCode != 200 {
					t.Fatalf("PUT: %d", r.StatusCode)
				}
			}
			p.esperarIguales()
			p.apagarRespaldo()

			p.prim.mu.Lock()
			e := p.prim.est["a.txt"]
			e.existe = false
			e.hash = [32]byte{}
			e.version = 1
			_ = os.Remove(p.prim.ruta("a.txt"))
			_, err := p.prim.apuntar("a.txt")
			p.prim.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}

			p.levantarRespaldo(true)
			g := getCanal(t, p.respCan, "a.txt", "")
			if g.Estado != 404 || g.Cabeceras.Get(protocolo.CabVersion) != c.version {
				t.Fatalf("la réplica tenía que borrar a.txt: %d v=%q", g.Estado, g.Cabeceras.Get(protocolo.CabVersion))
			}
			if _, err := os.Stat(filepath.Join(p.base, "respaldo", "a.txt")); err == nil {
				t.Fatal("a.txt sigue en el disco de la réplica")
			}
		})
	}
}
