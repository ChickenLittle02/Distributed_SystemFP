// Package demo es el guion de la demostración: un lector que solo conoce el
// nombre de la CDN lista los archivos y los pide, mientras el guion mata y
// revive nodos.
//
// El guion arma su propia configuración en una carpeta aparte, lanza cada
// nodo en su proceso (tres directorios con DNS, primario, respaldo y un
// borde por cada IP local) y hace de lector y de quien publica. Los bordes
// no están escritos en ningún JSON: se anuncian en los directorios.
//
// Pasos: base; publicar un archivo; matar el borde cercano; matar el
// primario; revivir el borde con otro canal; matar dos directorios; revivir
// el primario y publicar otro archivo. En cada paso comprueba lo que vio el
// lector y al final imprime la tabla.
//
// No hace: no usa Docker, no prueba la jerarquía y no mide rendimiento. Con
// una sola IP local no puede correr: un registro A no lleva puerto, así que
// cada borde necesita su IP.
package demo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/dns"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// ErrUnaSolaIP: esta máquina no tiene dos IP donde abrir el mismo puerto y
// a las que ella misma pueda marcar.
//
// Entra: no aplica. Sale: el error que devuelve Correr en ese caso.
// Si el otro nodo no contesta: no aplica.
var ErrUnaSolaIP = errors.New("la demo necesita al menos dos IP locales que se puedan marcar desde esta máquina, un borde por IP; " +
	"con una VPN encendida puede quedar solo 127.0.0.1 (en macOS se agregan con: sudo ifconfig lo0 alias 127.0.0.2)")

// Opciones de la corrida. Los ceros quedan en los valores de la demo.
//
// Entra: no aplica; las arma quien llama.
// Sale: Raiz (donde está go.mod), BinDir (binarios ya compilados; vacío
// compila), Dir (carpeta de trabajo; vacío crea una temporal), Latido, TTL,
// Plazo y Evitar en segundos, Paso (cada cuánto pide el lector) y Salida.
// Si el otro nodo no contesta: no aplica.
type Opciones struct {
	Raiz   string
	BinDir string
	Dir    string
	Latido float64       // 2
	TTL    float64       // 5: corto, para ver al respaldo contestar
	Plazo  float64       // 2
	Evitar float64       // 4: cuánto aparta el lector a un borde que no contestó
	Paso   time.Duration // 1 s
	Salida io.Writer
}

// muestra es lo que vio el lector en una vuelta: la lista y un archivo.
type muestra struct {
	cuando                       time.Time
	lista                        []string
	resLista, fuenteLista        string
	recurso, resultado, fuente   string
	versionLista, versionFichero string
}

type fila struct {
	paso, esperado, salio string
	ok                    bool
}

type corrida struct {
	op       Opciones
	bin, dir string
	ruta     string
	cfg      *config.Config
	ips      []string
	procs    map[string]*exec.Cmd
	listos   map[string]int
	salida   io.Writer
	http     *http.Client
	lector   *cliente.Cliente
	mirador  *dns.Resolutor // para mirar el DNS sin tocar el castigo del lector

	muSalida sync.Mutex
	mu       sync.Mutex
	muestras []muestra
	filas    []fila
}

// Correr ejecuta la demo entera.
//
// Entra: las opciones. Sale: nil si todos los pasos cumplen y ningún pedido
// del lector falló; ErrUnaSolaIP si la máquina no alcanza; otro error si un
// nodo no arranca o un paso no cumple.
// Si el otro nodo no contesta: ese es el guion; el paso anota qué vio el
// lector.
func Correr(op Opciones) error {
	if op.Latido <= 0 {
		op.Latido = 2
	}
	if op.TTL <= 0 {
		op.TTL = 5
	}
	if op.Plazo <= 0 {
		op.Plazo = 2
	}
	if op.Evitar <= 0 {
		op.Evitar = 4
	}
	if op.Paso <= 0 {
		op.Paso = time.Second
	}
	if op.Salida == nil {
		op.Salida = os.Stdout
	}
	c := &corrida{op: op, procs: map[string]*exec.Cmd{}, listos: map[string]int{}, salida: op.Salida}
	defer c.pararTodo()
	if err := c.preparar(); err != nil {
		return err
	}
	if err := c.levantar(); err != nil {
		return err
	}
	fin := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); c.leer(fin) }()
	c.guion()
	close(fin)
	wg.Wait()
	return c.informe()
}

// decir escribe en la salida. El lector y el guion escriben a la vez, así
// que pasa por un cerrojo propio.
func (c *corrida) decir(formato string, args ...any) {
	c.muSalida.Lock()
	defer c.muSalida.Unlock()
	fmt.Fprintf(c.salida, formato, args...)
}

func seg(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// preparar elige IP y puertos, copia el contenido y escribe la configuración.
func (c *corrida) preparar() error {
	raiz, err := arranque.Raiz(c.op.Raiz)
	if err != nil {
		return err
	}
	if c.dir = c.op.Dir; c.dir == "" {
		if c.dir, err = os.MkdirTemp("", "p20-demo-"); err != nil {
			return err
		}
	}
	if c.bin = c.op.BinDir; c.bin == "" {
		c.bin = filepath.Join(c.dir, "bin")
		if err := arranque.Compilar(raiz, c.bin); err != nil {
			return err
		}
	}
	puertoLector, err := c.elegirIPs()
	if err != nil {
		return err
	}
	tam, err := copiarContenido(filepath.Join(raiz, "contenido"), filepath.Join(c.dir, "primario"))
	if err != nil {
		return err
	}
	local := func() string { return "127.0.0.1:" + strconv.Itoa(puertoLibre("127.0.0.1")) }
	cfg := config.Config{
		OrigenHTTP: local(), OrigenCanal: local(),
		Respaldo: local(), RespaldoHTTP: local(), RespaldoContenido: filepath.Join(c.dir, "respaldo"),
		Clientes: 1, TTL: c.op.TTL, StaleLimit: 60, Capacidad: 4*tam + 4096, Expulsion: "LRU",
		Timeout: c.op.Plazo, EvitarBorde: c.op.Evitar,
		Contenido: filepath.Join(c.dir, "primario"), Logs: filepath.Join(c.dir, "logs"),
		Latido: c.op.Latido, PuertoLector: puertoLector,
		RedBits: 32, // cada IP es su propia red: el borde cercano al lector es el de 127.0.0.1
	}
	for i := 1; i <= 3; i++ {
		cfg.Directorios = append(cfg.Directorios, config.Directorio{Nombre: fmt.Sprintf("directorio-%d", i), Canal: local(), DNS: local()})
	}
	datos, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	c.ruta = filepath.Join(c.dir, "demo.json")
	if err := os.WriteFile(c.ruta, datos, 0o644); err != nil {
		return err
	}
	if c.cfg, err = config.Cargar(c.ruta); err != nil {
		return err
	}
	registro.Configurar(c.cfg.Logs)
	registro.Consola(nil)
	c.http = &http.Client{Timeout: 4 * seg(c.op.Plazo), Transport: &http.Transport{DisableKeepAlives: true}}
	c.lector = cliente.Nuevo("lector", c.cfg)
	c.lector.SeguirBordes(dns.NuevoResolutor("lector", c.cfg).Bordes)
	c.mirador = dns.NuevoResolutor("demo", c.cfg)
	return nil
}

// elegirIPs busca hasta tres IP locales y un puerto libre en todas.
//
// Una IP entra solo si desde esta máquina se puede escuchar en ella y
// además marcarla. Antes bastaba con escuchar, y con una VPN encendida
// entraba la IP del túnel: el borde arrancaba ahí, el DNS la daba y el
// lector nunca llegaba (pasos 3 y 4 de la demo). Las candidatas son
// 127.0.0.1, las IP de las interfaces de la máquina y, donde el sistema
// las tiene (Linux), 127.0.0.2 y 127.0.0.3.
func (c *corrida) elegirIPs() (int, error) {
	candidatas := append([]string{"127.0.0.1"}, transporte.IPsLocales()...)
	candidatas = append(candidatas, "127.0.0.2", "127.0.0.3")
	vistas := map[string]bool{}
	for _, ip := range candidatas {
		if vistas[ip] {
			continue
		}
		vistas[ip] = true
		if len(c.ips) < 3 && seAlcanza(ip) {
			c.ips = append(c.ips, ip)
		}
	}
	if len(c.ips) < 2 {
		return 0, ErrUnaSolaIP
	}
	for intento := 0; intento < 20; intento++ {
		p := puertoLibre(c.ips[0])
		libre := p != 0
		for _, ip := range c.ips[1:] {
			libre = libre && abre(net.JoinHostPort(ip, strconv.Itoa(p)))
		}
		if libre {
			return p, nil
		}
	}
	return 0, errors.New("no hay un puerto libre en todas las IP")
}

// seAlcanza abre un puerto en esa IP y lo marca desde esta máquina, con
// medio segundo de plazo. Devuelve true si la conexión se abre.
func seAlcanza(ip string) bool {
	l, err := transporte.Escuchar(net.JoinHostPort(ip, "0"), time.Second)
	if err != nil {
		return false
	}
	defer l.Cerrar()
	c, err := transporte.Marcar(l.Direccion(), 500*time.Millisecond)
	if err != nil {
		return false
	}
	c.Cerrar()
	return true
}

func abre(dir string) bool {
	l, err := transporte.Escuchar(dir, time.Second)
	if err != nil {
		return false
	}
	l.Cerrar()
	return true
}

// puertoLibre pide un puerto al sistema en esa IP; 0 si la IP no se puede abrir.
func puertoLibre(ip string) int {
	l, err := transporte.Escuchar(net.JoinHostPort(ip, "0"), time.Second)
	if err != nil {
		return 0
	}
	defer l.Cerrar()
	_, p, _ := net.SplitHostPort(l.Direccion())
	n, _ := strconv.Atoi(p)
	return n
}

// copiarContenido copia los archivos publicables de la carpeta del
// repositorio; si no hay, escribe tres. Devuelve los bytes copiados.
func copiarContenido(de, a string) (int, error) {
	if err := os.MkdirAll(a, 0o755); err != nil {
		return 0, err
	}
	total, cuantos := 0, 0
	ents, _ := os.ReadDir(de)
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_") || n == protocolo.RecursoIndice {
			continue
		}
		datos, err := os.ReadFile(filepath.Join(de, n))
		if err != nil || len(datos) > 64<<10 {
			continue
		}
		if err := os.WriteFile(filepath.Join(a, n), datos, 0o644); err != nil {
			return 0, err
		}
		total, cuantos = total+len(datos), cuantos+1
	}
	if cuantos == 0 {
		for _, n := range []string{"uno.txt", "dos.txt", "tres.txt"} {
			datos := []byte("contenido de " + n + "\n")
			if err := os.WriteFile(filepath.Join(a, n), datos, 0o644); err != nil {
				return 0, err
			}
			total += len(datos)
		}
	}
	return total, nil
}

// lanzar arranca un nodo en su proceso y espera su `listo`.
func (c *corrida) lanzar(nombre, bin string, args ...string) error {
	cmd := exec.Command(filepath.Join(c.bin, bin), append([]string{"-config", c.ruta}, args...)...)
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%s: %w", nombre, err)
	}
	c.procs[nombre] = cmd
	log := filepath.Join(c.cfg.Logs, nombre+".log")
	tope := time.Now().Add(15 * time.Second)
	for time.Now().Before(tope) {
		if cuenta(log, "pedido=arranque listo") > c.listos[nombre] {
			c.listos[nombre]++
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return fmt.Errorf("%s no llegó a listo", nombre)
}

func (c *corrida) matar(nombre string) {
	if cmd := c.procs[nombre]; cmd != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		delete(c.procs, nombre)
	}
}

func (c *corrida) pararTodo() {
	for nombre := range c.procs {
		c.matar(nombre)
	}
}

func (c *corrida) borde(i int) error {
	ip := c.ips[i-1]
	return c.lanzar(fmt.Sprintf("borde-%d", i), "borde", "-nombre", fmt.Sprintf("borde-%d", i),
		"-direccion", net.JoinHostPort(ip, strconv.Itoa(c.cfg.PuertoLector)),
		"-canal", net.JoinHostPort(ip, strconv.Itoa(puertoLibre(ip))))
}

func (c *corrida) levantar() error {
	c.decir("demo: carpeta %s\n", c.dir)
	for _, d := range c.cfg.Directorios {
		if err := c.lanzar(d.Nombre, "directorio", "-nombre", d.Nombre); err != nil {
			return err
		}
	}
	if err := c.lanzar("origen", "origen"); err != nil {
		return err
	}
	if err := c.lanzar("respaldo", "origen", "-rol", "respaldo"); err != nil {
		return err
	}
	for i := range c.ips {
		if err := c.borde(i + 1); err != nil {
			return err
		}
	}
	c.decir("demo: 3 directorios, primario, respaldo y %d bordes en %s, puerto %d. El lector solo conoce %s\n",
		len(c.ips), strings.Join(c.ips, ", "), c.cfg.PuertoLector, c.cfg.NombreCDN())
	// Un latido para que todos se vean antes de empezar.
	time.Sleep(c.cfg.CadaLatido() + c.cfg.CadaLatido()/4)
	return nil
}

// leer es el lector: en cada vuelta pide la lista y un archivo de ella.
func (c *corrida) leer(fin <-chan struct{}) {
	tic := time.NewTicker(c.op.Paso)
	defer tic.Stop()
	for i := 0; ; i++ {
		m := muestra{cuando: time.Now()}
		r := c.lector.Pedir(protocolo.RecursoIndice, "")
		m.resLista, m.fuenteLista, m.versionLista = r.Resultado, r.Fuente, r.Version
		if sirvio(r.Resultado) {
			m.lista = strings.Fields(string(r.Contenido))
		}
		if len(m.lista) > 0 {
			m.recurso = m.lista[i%len(m.lista)]
			a := c.lector.Pedir(m.recurso, "")
			m.resultado, m.fuente, m.versionFichero = a.Resultado, a.Fuente, a.Version
		}
		c.mu.Lock()
		c.muestras = append(c.muestras, m)
		c.mu.Unlock()
		c.decir("  %s lista: %d nombres, %s de %s | %s: %s v%s de %s\n", m.cuando.Format("15:04:05.0"),
			len(m.lista), m.resLista, o(m.fuenteLista), o(m.recurso), o(m.resultado), o(m.versionFichero), o(m.fuente))
		select {
		case <-fin:
			return
		case <-tic.C:
		}
	}
}

func o(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func sirvio(resultado string) bool {
	return resultado == protocolo.Hit || resultado == protocolo.Miss || resultado == protocolo.SirveObsoleta
}

// desde da las muestras tomadas después de un instante.
func (c *corrida) desde(t time.Time) []muestra {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []muestra
	for _, m := range c.muestras {
		if m.cuando.After(t) {
			out = append(out, m)
		}
	}
	return out
}

// fallidos cuenta las vueltas en las que el lector se quedó sin la lista o
// sin el archivo.
func fallidos(ms []muestra) int {
	n := 0
	for _, m := range ms {
		if !sirvio(m.resLista) || (m.recurso != "" && !sirvio(m.resultado)) {
			n++
		}
	}
	return n
}

func (c *corrida) esperar(tope time.Duration, cond func() bool) (time.Duration, bool) {
	inicio := time.Now()
	for time.Since(inicio) < tope {
		if cond() {
			return time.Since(inicio), true
		}
		time.Sleep(25 * time.Millisecond)
	}
	return time.Since(inicio), cond()
}

func (c *corrida) ultima(t time.Time) (muestra, bool) {
	ms := c.desde(t)
	if len(ms) == 0 {
		return muestra{}, false
	}
	return ms[len(ms)-1], true
}

func (c *corrida) anotar(paso, esperado, salio string, ok bool) {
	c.mu.Lock()
	c.filas = append(c.filas, fila{paso, esperado, salio, ok})
	c.mu.Unlock()
	marca := "cumple"
	if !ok {
		marca = "NO CUMPLE"
	}
	c.decir("== %s: %s [%s]\n", paso, salio, marca)
}

func (c *corrida) titulo(s string) { c.decir("\n>> %s\n", s) }

func contiene(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func (c *corrida) dnsDa(ip string) bool {
	for _, b := range c.mirador.Bordes() {
		if b.Nombre == ip {
			return true
		}
	}
	return false
}

func cuenta(archivo, texto string) int {
	datos, _ := os.ReadFile(archivo)
	return bytes.Count(datos, []byte(texto))
}

func (c *corrida) log(nodo string) string { return filepath.Join(c.cfg.Logs, nodo+".log") }

// publicar hace el PUT al primario, como quien publica.
func (c *corrida) publicar(nombre, cuerpo string) (int, string) {
	req, err := http.NewRequest(http.MethodPut, "http://"+c.cfg.OrigenHTTP+"/"+nombre, strings.NewReader(cuerpo))
	if err != nil {
		return 0, err.Error()
	}
	r, err := c.http.Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer r.Body.Close()
	_, _ = io.Copy(io.Discard, r.Body)
	return r.StatusCode, "avisados=" + o(r.Header.Get(protocolo.CabBordes))
}

// guion son los pasos. Cada uno anota qué se esperaba y qué vio el lector.
func (c *corrida) guion() {
	paso, plazo, latido := c.op.Paso, seg(c.op.Plazo), c.cfg.CadaLatido()
	cerca := c.ips[0]
	vueltas := func(n int) time.Duration { return time.Duration(n)*paso + plazo }

	c.titulo("1. Base: el lector pide la lista y un archivo por DNS")
	inicio := time.Now()
	_, ok := c.esperar(vueltas(4), func() bool {
		ms := c.desde(inicio)
		return len(ms) >= 3 && ms[len(ms)-1].resultado == protocolo.Hit && ms[len(ms)-1].resLista == protocolo.Hit
	})
	m, _ := c.ultima(inicio)
	base := append([]string(nil), m.lista...)
	c.anotar("1 base", "lista con los archivos del origen; hit desde el borde cercano",
		fmt.Sprintf("%d nombres (%s); lista %s y archivo %s de %s", len(base), strings.Join(base, " "), m.resLista, m.resultado, o(m.fuente)),
		ok && len(base) > 0 && m.fuente == cerca && fallidos(c.desde(inicio)) == 0)

	c.titulo("2. Se publica demo.txt en el primario")
	t := time.Now()
	estado, avisos := c.publicar("demo.txt", "publicado durante la demo\n")
	tardo, ok := c.esperar(vueltas(3), func() bool { m, hay := c.ultima(t); return hay && contiene(m.lista, "demo.txt") })
	m, _ = c.ultima(t)
	c.anotar("2 publicar", fmt.Sprintf("la lista pasa a %d nombres en la vuelta siguiente", len(base)+1),
		fmt.Sprintf("PUT %d %s; %d nombres a los %.1f s", estado, avisos, len(m.lista), tardo.Seconds()),
		ok && estado == http.StatusOK && len(m.lista) == len(base)+1 && fallidos(c.desde(t)) == 0)

	c.titulo("3. Muere el borde cercano al lector (" + cerca + ")")
	t = time.Now()
	c.matar("borde-1")
	_, ok = c.esperar(vueltas(3), func() bool { m, hay := c.ultima(t); return hay && m.fuente != "" && m.fuente != cerca })
	m, _ = c.ultima(t)
	retiro, fuera := c.esperar(c.cfg.Concesion()+latido+plazo, func() bool { return !c.dnsDa(cerca) })
	c.anotar("3 muere el borde", "ningún pedido falla: sirve otra IP; el DNS deja de darlo en una concesión más el barrido",
		fmt.Sprintf("sirve %s; %d fallidos; el DNS lo retiró a los %.1f s", o(m.fuente), fallidos(c.desde(t)), retiro.Seconds()),
		ok && fuera && fallidos(c.desde(t)) == 0)

	c.titulo("4. Muere el primario")
	t = time.Now()
	antes := cuenta(c.log("respaldo"), " responde ")
	c.matar("origen")
	time.Sleep(seg(c.op.TTL) + vueltas(2))
	contesto := cuenta(c.log("respaldo"), " responde ") - antes
	c.anotar("4 muere el primario", "ningún pedido falla; al vencer el TTL contesta el respaldo",
		fmt.Sprintf("%d vueltas, %d fallidos; el respaldo contestó %d veces", len(c.desde(t)), fallidos(c.desde(t)), contesto),
		contesto > 0 && fallidos(c.desde(t)) == 0)

	c.titulo("5. El borde cercano vuelve, con otro canal")
	t = time.Now()
	err := c.borde(1)
	vuelta, enDNS := c.esperar(latido+plazo, func() bool { return c.dnsDa(cerca) })
	_, ok = c.esperar(seg(c.op.Evitar)+vueltas(3), func() bool { m, hay := c.ultima(t); return hay && m.fuente == cerca })
	c.anotar("5 vuelve el borde", "el DNS lo da en un latido y el lector vuelve a él",
		fmt.Sprintf("en el DNS a los %.1f s; el lector volvió: %v; %d fallidos", vuelta.Seconds(), ok, fallidos(c.desde(t))),
		err == nil && enDNS && ok && fallidos(c.desde(t)) == 0)

	c.titulo("6. Mueren dos de los tres directorios")
	t = time.Now()
	antes = cuenta(c.log("lector"), "servidor=directorio-3")
	c.matar("directorio-1")
	c.matar("directorio-2")
	time.Sleep(vueltas(3))
	porElTercero := cuenta(c.log("lector"), "servidor=directorio-3") - antes
	c.anotar("6 mueren dos directorios", "ningún pedido falla; el nombre lo resuelve el tercero",
		fmt.Sprintf("%d vueltas, %d fallidos; directorio-3 resolvió %d veces", len(c.desde(t)), fallidos(c.desde(t)), porElTercero),
		porElTercero > 0 && fallidos(c.desde(t)) == 0)

	c.titulo("7. Vuelve el primario y se publica otra.txt")
	t = time.Now()
	err = c.lanzar("origen", "origen")
	estado, avisos = c.publicar("otra.txt", "publicado al volver el primario\n")
	tardo, ok = c.esperar(vueltas(3)+latido, func() bool { m, hay := c.ultima(t); return hay && contiene(m.lista, "otra.txt") })
	m, _ = c.ultima(t)
	c.anotar("7 vuelve el primario", fmt.Sprintf("la lista pasa a %d nombres", len(base)+2),
		fmt.Sprintf("PUT %d %s; %d nombres a los %.1f s; %d fallidos", estado, avisos, len(m.lista), tardo.Seconds(), fallidos(c.desde(t))),
		err == nil && ok && estado == http.StatusOK && len(m.lista) == len(base)+2 && fallidos(c.desde(t)) == 0)
}

// informe imprime la tabla y decide el resultado.
func (c *corrida) informe() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.decir("\n| paso | esperado | salió | |\n|---|---|---|---|\n")
	malos := []string{}
	for _, f := range c.filas {
		marca := "cumple"
		if !f.ok {
			marca = "NO CUMPLE"
			malos = append(malos, f.paso)
		}
		c.decir("| %s | %s | %s | %s |\n", f.paso, f.esperado, f.salio, marca)
	}
	fuentes := map[string]int{}
	for _, m := range c.muestras {
		if m.fuente != "" {
			fuentes[m.fuente]++
		}
	}
	var reparto []string
	for ip, n := range fuentes {
		reparto = append(reparto, fmt.Sprintf("%s=%d", ip, n))
	}
	sort.Strings(reparto)
	c.decir("\nvueltas del lector: %d; fallidas: %d; archivos servidos por IP: %s\nhistoriales: %s\n",
		len(c.muestras), fallidos(c.muestras), strings.Join(reparto, " "), c.cfg.Logs)
	if len(malos) > 0 {
		return fmt.Errorf("no cumplen: %s", strings.Join(malos, ", "))
	}
	if n := fallidos(c.muestras); n > 0 {
		return fmt.Errorf("%d vueltas del lector fallaron", n)
	}
	return nil
}
