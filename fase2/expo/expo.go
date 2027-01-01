// Package expo levanta en esta máquina la red de la exposición, sin Docker
// (código de la exposición: EXP-J02, EXP-S04 y EXP-S05).
//
// Responsabilidad: compilar los binarios y lanzar, cada uno en su proceso
// y en 127.0.0.1, tres directorios, tres orígenes, la intermedia, tres
// bordes y la página (cmd/panel). Deja agregar un borde que no está en el
// JSON, y matar y relanzar un nodo por su nombre. Sirve para ensayar la
// exposición y para probar la página contra procesos de verdad.
//
// No hace: no es la red Docker (esa es docs/fase2/exposicion.md): aquí
// todos los nodos comparten una IP, así que no hay ciudades y el lector de
// la página toma los bordes del directorio en vez del DNS. No mide nada.
package expo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Opciones de Levantar.
//
// Entra: no aplica. Sale: no aplica.
// Si el otro nodo no contesta: no aplica.
type Opciones struct {
	Raiz      string    // raíz del módulo; vacía la busca
	Dir       string    // carpeta de trabajo; vacía crea una temporal
	BinDir    string    // binarios ya compilados; vacía compila
	Panel     string    // dónde abre la página; vacía pide un puerto libre
	Latido    float64   // 2
	TTL       float64   // 30
	Plazo     float64   // 2
	Capacidad int       // 160, como la entrega
	Jerarquia bool      // true arma la intermedia y el salto al origen
	Salida    io.Writer // nil: no dice nada
}

// Red es la red levantada.
//
// Entra: no aplica; la devuelve Levantar.
// Sale: Cfg (la configuración que leen los nodos), Ruta (su JSON), Dir y
// URL (la página).
// Si el otro nodo no contesta: no aplica.
type Red struct {
	Cfg  *config.Config
	Ruta string
	Dir  string
	URL  string

	bin    string
	mu     sync.Mutex
	args   map[string][]string
	procs  map[string]*exec.Cmd
	listos map[string]int
	salida io.Writer
}

func seg(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

func puertoLibre() string {
	l, err := transporte.Escuchar("127.0.0.1:0", time.Second)
	if err != nil {
		return "127.0.0.1:0"
	}
	defer l.Cerrar()
	return l.Direccion()
}

// Levantar arma la configuración, compila y lanza todos los nodos y la página.
//
// Entra: las opciones.
// Sale: la red, con todos los procesos en `listo` y la página contestando.
// Si falla, para lo que había lanzado y devuelve el error.
// Si el otro nodo no contesta: un nodo que no llega a `listo` en 15 s es error.
func Levantar(op Opciones) (*Red, error) {
	if op.Latido <= 0 {
		op.Latido = 2
	}
	if op.TTL <= 0 {
		op.TTL = 30
	}
	if op.Plazo <= 0 {
		op.Plazo = 2
	}
	if op.Capacidad <= 0 {
		op.Capacidad = 160
	}
	if op.Salida == nil {
		op.Salida = io.Discard
	}
	raiz, err := arranque.Raiz(op.Raiz)
	if err != nil {
		return nil, err
	}
	r := &Red{Dir: op.Dir, bin: op.BinDir, args: map[string][]string{}, procs: map[string]*exec.Cmd{}, listos: map[string]int{}, salida: op.Salida}
	if r.Dir == "" {
		if r.Dir, err = os.MkdirTemp("", "p20-expo-"); err != nil {
			return nil, err
		}
	}
	if r.bin == "" {
		r.bin = filepath.Join(r.Dir, "bin")
		if err := Compilar(raiz, r.bin); err != nil {
			return nil, err
		}
	}
	cfg := config.Config{
		Jerarquia: op.Jerarquia, SaltoAlOrigen: op.Jerarquia,
		Intermedia: config.Intermedia{Nombre: "intermedia", Canal: puertoLibre()},
		Clientes:   1, TTL: op.TTL, StaleLimit: 60, Capacidad: op.Capacidad, Expulsion: "LRU",
		Timeout: op.Plazo, VentanaPrimario: op.Plazo, EvitarBorde: op.Plazo,
		Contenido: filepath.Join(r.Dir, "origen-1"), Logs: filepath.Join(r.Dir, "logs"), Latido: op.Latido,
	}
	for i := 1; i <= 3; i++ {
		nombre := fmt.Sprintf("origen-%d", i)
		carpeta := filepath.Join(r.Dir, nombre)
		if err := os.MkdirAll(carpeta, 0o755); err != nil {
			return nil, err
		}
		cfg.Origenes = append(cfg.Origenes, config.Origen{Nombre: nombre, HTTP: puertoLibre(), Canal: puertoLibre(), Contenido: carpeta})
		cfg.Bordes = append(cfg.Bordes, config.Borde{Nombre: fmt.Sprintf("borde-%d", i), Direccion: puertoLibre(), Canal: puertoLibre()})
		cfg.Directorios = append(cfg.Directorios, config.Directorio{Nombre: fmt.Sprintf("directorio-%d", i), Canal: puertoLibre(), DNS: puertoLibre()})
	}
	for nombre, texto := range map[string]string{"uno.txt": "primer archivo\n", "dos.txt": "segundo archivo\n"} {
		if err := os.WriteFile(filepath.Join(r.Dir, "origen-1", nombre), []byte(texto), 0o644); err != nil {
			return nil, err
		}
	}
	datos, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, err
	}
	r.Ruta = filepath.Join(r.Dir, "expo.json")
	if err := os.WriteFile(r.Ruta, datos, 0o644); err != nil {
		return nil, err
	}
	if r.Cfg, err = config.Cargar(r.Ruta); err != nil {
		return nil, err
	}
	var orden []string
	for _, d := range r.Cfg.Directorios {
		r.args[d.Nombre] = []string{"directorio", "-nombre", d.Nombre}
		orden = append(orden, d.Nombre)
	}
	for _, o := range r.Cfg.Origenes {
		r.args[o.Nombre] = []string{"origen", "-nombre", o.Nombre}
		orden = append(orden, o.Nombre)
	}
	if op.Jerarquia {
		r.args["intermedia"] = []string{"borde", "-nombre", "intermedia"}
		orden = append(orden, "intermedia")
	}
	for _, b := range r.Cfg.Bordes {
		r.args[b.Nombre] = []string{"borde", "-nombre", b.Nombre}
		orden = append(orden, b.Nombre)
	}
	for _, n := range orden {
		if err := r.Lanzar(n); err != nil {
			r.Parar()
			return nil, err
		}
	}
	panelDir := op.Panel
	if panelDir == "" {
		panelDir = puertoLibre()
	}
	r.URL = "http://" + panelDir
	r.args["panel"] = []string{"panel", "-escucha", panelDir, "-lector", "directorio"}
	if err := r.Lanzar("panel"); err != nil {
		r.Parar()
		return nil, err
	}
	fmt.Fprintf(r.salida, "expo: %d procesos en %s\nexpo: configuración %s\nexpo: página %s\n", len(r.procs), r.Dir, r.Ruta, r.URL)
	return r, nil
}

// Compilar deja en binDir los binarios de la red y el de la página.
//
// Entra: la raíz del módulo y la carpeta de destino.
// Sale: origen, borde, cliente, directorio y panel, o el error de go build.
// Si el otro nodo no contesta: no aplica.
func Compilar(raiz, binDir string) error {
	if err := arranque.Compilar(raiz, binDir); err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-o", filepath.Join(binDir, "panel"), "./fase2/cmd/panel")
	cmd.Dir = raiz
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("compilar panel: %w", err)
	}
	return nil
}

// Lanzar arranca (o relanza) un nodo por su nombre y espera a que esté listo.
//
// Entra: el nombre (directorio-N, origen-N, intermedia, borde-N o panel).
// Sale: nil cuando el nodo anotó `listo`, o cuando la página contesta.
// Si el otro nodo no contesta: error a los 15 s.
func (r *Red) Lanzar(nombre string) error {
	r.mu.Lock()
	a, viva := r.args[nombre], r.procs[nombre] != nil
	r.mu.Unlock()
	if a == nil {
		return fmt.Errorf("no conozco el nodo %q", nombre)
	}
	if viva {
		return fmt.Errorf("%s ya está corriendo", nombre)
	}
	cmd := exec.Command(filepath.Join(r.bin, a[0]), append([]string{"-config", r.Ruta}, a[1:]...)...)
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%s: %w", nombre, err)
	}
	r.mu.Lock()
	r.procs[nombre] = cmd
	antes := r.listos[nombre]
	r.mu.Unlock()
	log := filepath.Join(r.Cfg.Logs, nombre+".log")
	tope := time.Now().Add(15 * time.Second)
	for time.Now().Before(tope) {
		listo := false
		if nombre == "panel" {
			if resp, err := http.Get(r.URL + "/api/red"); err == nil {
				listo = resp.StatusCode == http.StatusOK
				_ = resp.Body.Close()
			}
		} else if datos, _ := os.ReadFile(log); bytes.Count(datos, []byte("pedido=arranque listo")) > antes {
			listo = true
		}
		if listo {
			r.mu.Lock()
			r.listos[nombre]++
			r.mu.Unlock()
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	r.Matar(nombre)
	return fmt.Errorf("%s no llegó a listo", nombre)
}

// AgregarBorde da de alta un borde que no está en el JSON: elige dos
// puertos libres y lo lanza con -nombre, -direccion y -canal. El borde se
// anuncia solo en los directorios.
//
// Entra: el nombre del borde nuevo.
// Sale: sus direcciones, cuando ya anotó `listo`.
// Si el otro nodo no contesta: el error de Lanzar.
func (r *Red) AgregarBorde(nombre string) (config.Borde, error) {
	b := config.Borde{Nombre: nombre, Direccion: puertoLibre(), Canal: puertoLibre()}
	r.mu.Lock()
	if r.args[nombre] != nil {
		r.mu.Unlock()
		return b, fmt.Errorf("%s ya existe", nombre)
	}
	r.args[nombre] = []string{"borde", "-nombre", nombre, "-direccion", b.Direccion, "-canal", b.Canal}
	r.mu.Unlock()
	return b, r.Lanzar(nombre)
}

// Matar termina el proceso de ese nodo, como un kill -9.
//
// Entra: el nombre. Sale: nada. Si el otro nodo no contesta: no aplica.
func (r *Red) Matar(nombre string) {
	r.mu.Lock()
	cmd := r.procs[nombre]
	delete(r.procs, nombre)
	r.mu.Unlock()
	if cmd != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}

// Nodos dice qué procesos están corriendo, por nombre.
//
// Entra: nada. Sale: los nombres. Si el otro nodo no contesta: no aplica.
func (r *Red) Nodos() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for n := range r.procs {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Parar termina todos los procesos.
//
// Entra: nada. Sale: nada. Si el otro nodo no contesta: no aplica.
func (r *Red) Parar() {
	for _, n := range r.Nodos() {
		r.Matar(n)
	}
}
