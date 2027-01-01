// Package dosfallos es la corrida de dos fallos a la vez (1 ene, «Dos fallos
// a la vez: tres orígenes y sucesión del escritor»).
//
// Responsabilidad: levantar la red entera con procesos de verdad (tres
// directorios, tres orígenes del grupo `origenes`, la intermedia y tres
// bordes con `salto_al_origen`), y por cada par de componentes: matar los
// dos a la vez, comprobar que un lector sigue recibiendo los archivos y que
// se puede publicar, volver a levantarlos y comprobar que la red queda
// como antes (los tres orígenes con la misma tabla y un solo primario, los
// tres bordes en la lista). La corrida arma su propia configuración en una
// carpeta aparte y al final imprime la tabla.
//
// Los pares cubren cada combinación de tipos de nodo: dos orígenes (con y
// sin el primario), primario con directorio, con la intermedia y con un
// borde, dos directorios, directorio con intermedia y con borde, intermedia
// con borde y dos bordes.
//
// No hace: no usa Docker ni el DNS (un registro A no lleva puerto y esta
// corrida usa una sola IP: el lector toma los bordes de los directorios),
// no corta la red entre nodos vivos (eso lo prueban fase2/origen con
// aislar) y no mata tres nodos a la vez.
package dosfallos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/miembros"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Opciones de la corrida. Los ceros quedan en los valores de la entrega.
//
// Entra: no aplica; las arma quien llama.
// Sale: Raiz (donde está go.mod), BinDir (binarios ya compilados; vacío
// compila), Dir (carpeta de trabajo; vacío crea una temporal), Latido, TTL y
// Plazo en segundos, Paso (cada cuánto pide el lector), Pares (vacío: todos)
// y Salida.
// Si el otro nodo no contesta: no aplica.
type Opciones struct {
	Raiz   string
	BinDir string
	Dir    string
	Latido float64       // 2
	TTL    float64       // 3: corto, para que los bordes vuelvan a preguntar arriba
	Plazo  float64       // 2
	Paso   time.Duration // 500 ms
	Pares  []string      // nombres de par, como "primario+respaldo"
	Salida io.Writer
}

// Pares son los pares que prueba la corrida, en orden. «primario» y
// «respaldo» se resuelven en cada par: el primario es el origen que escribe
// en ese momento.
//
// Entra: no aplica. Sale: los nombres de par.
// Si el otro nodo no contesta: no aplica.
var Pares = []string{
	"primario+respaldo", "respaldo+respaldo", "primario+directorio", "primario+intermedia", "primario+borde",
	"directorio+directorio", "directorio+intermedia", "directorio+borde", "intermedia+borde", "borde+borde",
}

type fila struct {
	par, mato, salio string
	ok               bool
}

type corrida struct {
	op       Opciones
	bin, dir string
	ruta     string
	cfg      *config.Config
	args     map[string][]string // nodo → binario y argumentos, para relanzarlo
	procs    map[string]*exec.Cmd
	listos   map[string]int
	http     *http.Client
	lector   *cliente.Cliente
	vista    *miembros.Vista
	salida   io.Writer
	ronda    int

	muSalida sync.Mutex
	mu       sync.Mutex
	vueltas  int
	fallos   []string
	ultimo   string // último cuerpo de prueba.txt que vio el lector
	filas    []fila
}

// Correr ejecuta la corrida entera.
//
// Entra: las opciones. Sale: nil si todos los pares cumplen; si no, un error
// que los nombra.
// Si el otro nodo no contesta: ese es el guion; la fila del par anota qué
// vio el lector y cuánto tardó en poder publicar.
func Correr(op Opciones) error {
	if op.Latido <= 0 {
		op.Latido = 2
	}
	if op.TTL <= 0 {
		op.TTL = 3
	}
	if op.Plazo <= 0 {
		op.Plazo = 2
	}
	if op.Paso <= 0 {
		op.Paso = 500 * time.Millisecond
	}
	if op.Salida == nil {
		op.Salida = os.Stdout
	}
	if len(op.Pares) == 0 {
		op.Pares = Pares
	}
	c := &corrida{op: op, args: map[string][]string{}, procs: map[string]*exec.Cmd{}, listos: map[string]int{}, salida: op.Salida}
	defer c.pararTodo()
	if err := c.preparar(); err != nil {
		return err
	}
	if err := c.levantar(); err != nil {
		return err
	}
	fin := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); c.vista.Seguir(fin) }()
	go func() { defer wg.Done(); c.leer(fin) }()
	for _, par := range op.Pares {
		c.probar(par)
	}
	close(fin)
	wg.Wait()
	return c.informe()
}

func (c *corrida) decir(formato string, args ...any) {
	c.muSalida.Lock()
	defer c.muSalida.Unlock()
	fmt.Fprintf(c.salida, formato, args...)
}

func seg(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// puertoLibre pide un puerto al sistema en 127.0.0.1.
func puertoLibre() string {
	l, err := transporte.Escuchar("127.0.0.1:0", time.Second)
	if err != nil {
		return "127.0.0.1:0"
	}
	defer l.Cerrar()
	return l.Direccion()
}

// preparar elige puertos, escribe el contenido y la configuración.
func (c *corrida) preparar() error {
	raiz, err := arranque.Raiz(c.op.Raiz)
	if err != nil {
		return err
	}
	if c.dir = c.op.Dir; c.dir == "" {
		if c.dir, err = os.MkdirTemp("", "p20-dosfallos-"); err != nil {
			return err
		}
	}
	if c.bin = c.op.BinDir; c.bin == "" {
		c.bin = filepath.Join(c.dir, "bin")
		if err := arranque.Compilar(raiz, c.bin); err != nil {
			return err
		}
	}
	cfg := config.Config{
		Jerarquia: true, SaltoAlOrigen: true,
		Intermedia: config.Intermedia{Nombre: "intermedia", Canal: puertoLibre()},
		Clientes:   1, TTL: c.op.TTL, StaleLimit: 60, Capacidad: 1 << 16, Expulsion: "LRU",
		Timeout: c.op.Plazo, VentanaPrimario: c.op.Plazo, EvitarBorde: c.op.Plazo,
		Contenido: filepath.Join(c.dir, "origen-1"), Logs: filepath.Join(c.dir, "logs"), Latido: c.op.Latido,
	}
	for i := 1; i <= 3; i++ {
		nombre := fmt.Sprintf("origen-%d", i)
		carpeta := filepath.Join(c.dir, nombre)
		if err := os.MkdirAll(carpeta, 0o755); err != nil {
			return err
		}
		cfg.Origenes = append(cfg.Origenes, config.Origen{Nombre: nombre, HTTP: puertoLibre(), Canal: puertoLibre(), Contenido: carpeta})
		cfg.Bordes = append(cfg.Bordes, config.Borde{Nombre: fmt.Sprintf("borde-%d", i), Direccion: puertoLibre(), Canal: puertoLibre()})
		cfg.Directorios = append(cfg.Directorios, config.Directorio{Nombre: fmt.Sprintf("directorio-%d", i), Canal: puertoLibre(), DNS: puertoLibre()})
	}
	// El contenido inicial va solo a la carpeta del primero: los otros dos
	// lo reciben al igualarse con él.
	for _, n := range []string{"uno.txt", "dos.txt"} {
		if err := os.WriteFile(filepath.Join(c.dir, "origen-1", n), []byte("contenido de "+n+"\n"), 0o644); err != nil {
			return err
		}
	}
	datos, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	c.ruta = filepath.Join(c.dir, "dosfallos.json")
	if err := os.WriteFile(c.ruta, datos, 0o644); err != nil {
		return err
	}
	if c.cfg, err = config.Cargar(c.ruta); err != nil {
		return err
	}
	registro.Configurar(c.cfg.Logs)
	registro.Consola(nil)
	c.http = &http.Client{Timeout: seg(c.op.Plazo) * 3, Transport: &http.Transport{DisableKeepAlives: true}}
	c.vista = miembros.Nueva("lector", c.cfg, nil)
	c.lector = cliente.Nuevo("lector", c.cfg)
	c.lector.SeguirBordes(c.vista.Bordes)
	for _, d := range c.cfg.Directorios {
		c.args[d.Nombre] = []string{"directorio", "-nombre", d.Nombre}
	}
	for _, o := range c.cfg.Origenes {
		c.args[o.Nombre] = []string{"origen", "-nombre", o.Nombre}
	}
	c.args["intermedia"] = []string{"borde", "-nombre", "intermedia"}
	for _, b := range c.cfg.Bordes {
		c.args[b.Nombre] = []string{"borde", "-nombre", b.Nombre}
	}
	return nil
}

// lanzar arranca un nodo en su proceso y espera su `listo`.
func (c *corrida) lanzar(nombre string) error {
	a := c.args[nombre]
	cmd := exec.Command(filepath.Join(c.bin, a[0]), append([]string{"-config", c.ruta}, a[1:]...)...)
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

func cuenta(archivo, texto string) int {
	datos, _ := os.ReadFile(archivo)
	return bytes.Count(datos, []byte(texto))
}

func (c *corrida) levantar() error {
	c.decir("dosfallos: carpeta %s\n", c.dir)
	orden := []string{"directorio-1", "directorio-2", "directorio-3", "origen-1", "origen-2", "origen-3", "intermedia", "borde-1", "borde-2", "borde-3"}
	for _, n := range orden {
		if err := c.lanzar(n); err != nil {
			return err
		}
	}
	if _, ok := c.esperar(c.cfg.Concesion()+4*c.cfg.CadaLatido()+seg(c.op.Plazo), c.sana); !ok {
		return fmt.Errorf("la red no quedó lista: %s", c.estadoRed())
	}
	c.decir("dosfallos: 3 directorios, 3 orígenes (escribe %s), intermedia y 3 bordes. latido %.1f s, plazo %.1f s, TTL %.1f s\n",
		c.primario(), c.op.Latido, c.op.Plazo, c.op.TTL)
	return nil
}

func (c *corrida) esperar(tope time.Duration, cond func() bool) (time.Duration, bool) {
	inicio := time.Now()
	for time.Since(inicio) < tope {
		if cond() {
			return time.Since(inicio), true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return time.Since(inicio), cond()
}

// estados pregunta GET /_estado a cada origen vivo, por net/http.
func (c *corrida) estados() map[string]origen.Estado {
	out := map[string]origen.Estado{}
	for _, o := range c.cfg.Origenes {
		r, err := c.http.Get("http://" + o.HTTP + origen.RutaEstado)
		if err != nil {
			continue
		}
		var e origen.Estado
		datos, _ := io.ReadAll(r.Body)
		r.Body.Close()
		if r.StatusCode == http.StatusOK && json.Unmarshal(datos, &e) == nil {
			out[o.Nombre] = e
		}
	}
	return out
}

// primario es el origen que escribe ahora; vacío si ninguno, o si hay dos.
func (c *corrida) primario() string {
	nombre := ""
	for n, e := range c.estados() {
		if e.Rol == origen.RolPrimario {
			if nombre != "" {
				return ""
			}
			nombre = n
		}
	}
	return nombre
}

// sana: los tres orígenes contestan, uno solo escribe, los tres tienen la
// misma tabla, y el lector ve los tres bordes y recibe un archivo.
func (c *corrida) sana() bool {
	es := c.estados()
	if len(es) != len(c.cfg.Origenes) {
		return false
	}
	primarios, tabla := 0, ""
	for _, o := range c.cfg.Origenes {
		e := es[o.Nombre]
		if e.Rol == origen.RolPrimario {
			primarios++
		}
		t, _ := json.Marshal(e.Recursos)
		if tabla != "" && string(t) != tabla {
			return false
		}
		tabla = string(t)
	}
	c.vista.Consultar()
	if primarios != 1 || len(c.vista.Bordes()) != len(c.cfg.Bordes) {
		return false
	}
	return sirvio(c.lector.Pedir("uno.txt", "").Resultado)
}

func (c *corrida) estadoRed() string {
	var b strings.Builder
	es := c.estados()
	for _, o := range c.cfg.Origenes {
		if e, ok := es[o.Nombre]; ok {
			fmt.Fprintf(&b, "%s=%s/m%d/seq%d ", o.Nombre, e.Rol, e.Mandato, e.Seq)
		} else {
			fmt.Fprintf(&b, "%s=caído ", o.Nombre)
		}
	}
	fmt.Fprintf(&b, "bordes=%d", len(c.vista.Bordes()))
	return b.String()
}

func sirvio(resultado string) bool {
	return resultado == protocolo.Hit || resultado == protocolo.Miss || resultado == protocolo.SirveObsoleta
}

// leer es el lector: en cada vuelta pide la lista, un archivo fijo y el
// archivo que la corrida publica en cada par.
func (c *corrida) leer(fin <-chan struct{}) {
	tic := time.NewTicker(c.op.Paso)
	defer tic.Stop()
	for {
		lista := c.lector.Pedir(protocolo.RecursoIndice, "")
		uno := c.lector.Pedir("uno.txt", "")
		prueba := c.lector.Pedir("prueba.txt", "")
		c.mu.Lock()
		c.vueltas++
		if !sirvio(lista.Resultado) || !sirvio(uno.Resultado) {
			c.fallos = append(c.fallos, fmt.Sprintf("%s lista=%s uno.txt=%s", time.Now().Format("15:04:05.0"), lista.Resultado, uno.Resultado))
		}
		if sirvio(prueba.Resultado) {
			c.ultimo = string(prueba.Contenido)
		}
		c.mu.Unlock()
		select {
		case <-fin:
			return
		case <-tic.C:
		}
	}
}

func (c *corrida) cuentas() (vueltas, fallos int, ultimo string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.vueltas, len(c.fallos), c.ultimo
}

// publicar hace el PUT como quien publica: prueba cada origen y, si uno
// contesta 403 y señala al primario, va a ese. Devuelve true con el 200.
func (c *corrida) publicar(nombre, cuerpo string) (bool, string) {
	probar := []string{}
	for _, o := range c.cfg.Origenes {
		probar = append(probar, o.HTTP)
	}
	ultimo := "nadie contestó"
	for i := 0; i < len(probar) && i < 2*len(c.cfg.Origenes); i++ {
		req, _ := http.NewRequest(http.MethodPut, "http://"+probar[i]+"/"+nombre, strings.NewReader(cuerpo))
		r, err := c.http.Do(req)
		if err != nil {
			continue
		}
		_, _ = io.Copy(io.Discard, r.Body)
		r.Body.Close()
		if r.StatusCode == http.StatusOK {
			return true, fmt.Sprintf("avisados=%s respaldo=%s", r.Header.Get(protocolo.CabBordes), r.Header.Get(origen.CabRespaldo))
		}
		ultimo = fmt.Sprintf("%d %s", r.StatusCode, r.Header.Get(protocolo.CabResultado))
		if senalado := r.Header.Get(protocolo.CabPrimarioHTTP); r.StatusCode == http.StatusForbidden && senalado != "" {
			probar = append(probar, senalado)
		}
	}
	return false, ultimo
}

// elegir resuelve un par en dos nombres de nodo. Devuelve también el
// primario de ese momento.
func (c *corrida) elegir(par string) (a, b, primario string) {
	primario = c.primario()
	var respaldos []string
	for _, o := range c.cfg.Origenes {
		if o.Nombre != primario {
			respaldos = append(respaldos, o.Nombre)
		}
	}
	usados := map[string]int{}
	uno := func(tipo string) string {
		usados[tipo]++
		k := usados[tipo]
		switch tipo {
		case "primario":
			return primario
		case "respaldo":
			return respaldos[(k-1)%len(respaldos)]
		case "intermedia":
			return "intermedia"
		}
		// directorio y borde: no siempre los mismos dos.
		return tipo + "-" + strconv.Itoa((c.ronda+k-1)%3+1)
	}
	partes := strings.SplitN(par, "+", 2)
	return uno(partes[0]), uno(partes[1]), primario
}

// probar mata los dos nodos de un par, mira al lector y a quien publica,
// los vuelve a levantar y comprueba que la red queda como antes.
func (c *corrida) probar(par string) {
	c.ronda++
	plazo, latido := seg(c.op.Plazo), c.cfg.CadaLatido()
	a, b, primario := c.elegir(par)
	c.decir("\n>> %s: mueren %s y %s (escribía %s)\n", par, a, b, primario)
	_, fallosAntes, _ := c.cuentas()
	c.matar(a)
	c.matar(b)

	// Publicar: se insiste hasta que algún origen acepte. Si murió el
	// primario, eso tarda lo que tarda la sucesión.
	cuerpo := fmt.Sprintf("par %d (%s)\n", c.ronda, par)
	topePublicar := c.cfg.Concesion() + c.cfg.VentanaSucesion() + 4*latido + 2*plazo
	detalle := ""
	hueco, publico := c.esperar(topePublicar, func() bool {
		var ok bool
		ok, detalle = c.publicar("prueba.txt", cuerpo)
		return ok
	})
	// El lector tiene que llegar a ver lo publicado: aviso o TTL.
	visto, llego := c.esperar(seg(c.op.TTL)+2*plazo+4*c.op.Paso, func() bool { _, _, u := c.cuentas(); return u == cuerpo })
	// Y seguir un rato más con los dos nodos caídos.
	time.Sleep(seg(c.op.TTL) + c.op.Paso)
	_, fallosCaidos, _ := c.cuentas()

	errA, errB := c.lanzar(a), c.lanzar(b)
	recupero, sana := c.esperar(c.cfg.Concesion()+6*latido+2*plazo, c.sana)
	_, fallosFin, _ := c.cuentas()

	ok := publico && llego && sana && errA == nil && errB == nil && fallosFin == fallosAntes
	c.mu.Lock()
	c.filas = append(c.filas, fila{par, a + " y " + b,
		fmt.Sprintf("lector: %d fallidos con los dos caídos, %d al volver; publicar: %.1f s (%s); el lector lo vio a los %.1f s; red como antes a los %.1f s (%s)",
			fallosCaidos-fallosAntes, fallosFin-fallosCaidos, hueco.Seconds(), detalle, visto.Seconds(), recupero.Seconds(), c.estadoRed()), ok})
	c.mu.Unlock()
	marca := "cumple"
	if !ok {
		marca = "NO CUMPLE"
	}
	c.decir("== %s: publicar a los %.1f s, visto a los %.1f s, recuperada a los %.1f s, fallidos %d [%s]\n", par,
		hueco.Seconds(), visto.Seconds(), recupero.Seconds(), fallosFin-fallosAntes, marca)
}

// informe imprime la tabla y decide el resultado.
func (c *corrida) informe() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.decir("\n| par | se mató | salió | |\n|---|---|---|---|\n")
	var malos []string
	for _, f := range c.filas {
		marca := "cumple"
		if !f.ok {
			marca = "NO CUMPLE"
			malos = append(malos, f.par)
		}
		c.decir("| %s | %s | %s | %s |\n", f.par, f.mato, f.salio, marca)
	}
	c.decir("\nvueltas del lector: %d; fallidas: %d\nhistoriales: %s\n", c.vueltas, len(c.fallos), c.cfg.Logs)
	for _, f := range c.fallos {
		c.decir("  fallida: %s\n", f)
	}
	if len(malos) > 0 {
		return fmt.Errorf("no cumplen: %s", strings.Join(malos, ", "))
	}
	return nil
}
