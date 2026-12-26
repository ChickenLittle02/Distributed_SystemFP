// Package j05 reproduce la partición y las dos ramas de STALE_LIMIT (F2-J05).
//
// Responsabilidad: levantar origen, los bordes de la configuración y un
// cliente, cada uno en su proceso. borde-1 habla con el origen por dos
// cables TCP: uno para la bajada y otro para el aviso. Se cierran esos
// cables: origen y borde-1 siguen vivos, y el mensaje no pasa. Dentro de
// STALE_LIMIT el cliente ve sirve_obsoleta de la versión que el borde
// tenía. Fuera, borde-1 rechaza y borde-2, que sí ve al origen, entrega
// la versión nueva. P20_TTL=3 y P20_STALE_LIMIT=4 acortan la espera.
// Las direcciones salen del JSON. cifrado tiene que estar en false.
//
// No hace: no apaga el origen (eso no es partición), no simula un aviso
// perdido (F2-J04), no corre las tres pautas (F2-J13), no arranca el
// respaldo y no cifra.
package j05

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
)

const (
	// RecursoPorDefecto es el archivo de la partición. No pisa los apuntes.
	//
	// Entra: no aplica. Sale: "j05.txt".
	// Si el otro nodo no contesta: no aplica.
	RecursoPorDefecto = "j05.txt"
	// NombreCliente es el nodo que pide (logs/cliente-1.log).
	//
	// Entra: no aplica. Sale: "cliente-1".
	// Si el otro nodo no contesta: no aplica.
	NombreCliente = "cliente-1"
	// MPedidos es cuántos pedidos siguen a un miss, un hit o un sirve_obsoleta.
	//
	// Entra: no aplica. Sale: 4.
	// Si el otro nodo no contesta: no aplica.
	MPedidos = 4
	// TTLCorrida es el TTL de esta corrida, en segundos. Con 3 no hay azar.
	//
	// Entra: no aplica. Sale: "3".
	// Si el otro nodo no contesta: no aplica.
	TTLCorrida = "3"
	// StaleCorrida es STALE_LIMIT de esta corrida, en segundos.
	//
	// Entra: no aplica. Sale: "4".
	// Si el otro nodo no contesta: no aplica.
	StaleCorrida = "4"
	cuerpoV1     = "j05-v1"
	cuerpoV2     = "j05-v2"
)

// Opciones de Correr.
//
// Entra: no aplica.
// Sale: no aplica.
// Si el otro nodo no contesta: no aplica.
type Opciones struct {
	Raiz    string
	BinDir  string
	Config  string
	Recurso string
	Plazo   time.Duration
	Salida  io.Writer
}

// Correr levanta la topología, corta el camino de borde-1 al origen y
// deja en logs/ sirve_obsoleta dentro del límite y rechaza fuera.
//
// Entra: raíz del módulo, carpeta de binarios, ruta del JSON y el recurso.
// Sale: nil si, con origen y borde-1 vivos, se sirvió dentro de
// STALE_LIMIT y se rechazó fuera.
// Si el otro nodo no contesta: error, y se paran los hijos.
func Correr(op Opciones) error {
	if op.Plazo <= 0 {
		op.Plazo = 20 * time.Second
	}
	if op.Salida == nil {
		op.Salida = os.Stdout
	}
	if op.Recurso == "" {
		op.Recurso = RecursoPorDefecto
	}
	raiz := op.Raiz
	if raiz == "" {
		var err error
		raiz, err = arranque.Raiz("")
		if err != nil {
			return err
		}
	}
	ruta := op.Config
	if ruta == "" {
		ruta = "fase2/config.json"
	}
	if !filepath.IsAbs(ruta) {
		ruta = filepath.Join(raiz, ruta)
	}
	cfg, err := cargarConLimites(ruta)
	if err != nil {
		return err
	}
	if cfg.Cifrado {
		return fmt.Errorf("cifrado=true: F2-J05 pide cifrado=false")
	}
	if cfg.Jerarquia {
		return fmt.Errorf("jerarquia=true: F2-J05 corre plana")
	}
	if len(cfg.Bordes) < 2 {
		return fmt.Errorf("hacen falta al menos dos bordes: uno queda partido y otro resuelve")
	}
	contenido := cfg.Contenido
	if !filepath.IsAbs(contenido) {
		contenido = filepath.Join(raiz, contenido)
	}
	_ = os.Remove(filepath.Join(contenido, op.Recurso))

	binDir := op.BinDir
	if binDir == "" {
		binDir = filepath.Join(raiz, "fase2", "bin")
	}
	if err := arranque.Compilar(raiz, binDir); err != nil {
		return err
	}
	logs := cfg.Logs
	if !filepath.IsAbs(logs) {
		logs = filepath.Join(raiz, logs)
	}
	if err := os.MkdirAll(logs, 0o755); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(logs, "origen.log"))
	_ = os.Remove(filepath.Join(logs, NombreCliente+".log"))
	for _, b := range cfg.Bordes {
		_ = os.Remove(filepath.Join(logs, b.Nombre+".log"))
	}

	bajada, err := abrirCable(cfg.OrigenCanal)
	if err != nil {
		return fmt.Errorf("cable de bajada: %w", err)
	}
	defer bajada.cerrar()
	aviso, err := abrirCable(cfg.Bordes[0].Canal)
	if err != nil {
		return fmt.Errorf("cable de aviso: %w", err)
	}
	defer aviso.cerrar()

	dirCfg, err := os.MkdirTemp("", "j05-cfg-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dirCfg)

	cfgOrigen := copiaCfg(cfg)
	cfgOrigen.Bordes[0].Canal = aviso.escucha
	cfgBorde1 := copiaCfg(cfg)
	cfgBorde1.Siguiente = bajada.escucha
	rutaOrigen := filepath.Join(dirCfg, "origen.json")
	rutaBorde1 := filepath.Join(dirCfg, "borde-1.json")
	rutaResto := filepath.Join(dirCfg, "resto.json")
	if err := escribirJSON(rutaOrigen, cfgOrigen); err != nil {
		return err
	}
	if err := escribirJSON(rutaBorde1, cfgBorde1); err != nil {
		return err
	}
	if err := escribirJSON(rutaResto, cfg); err != nil {
		return err
	}

	sis := &vivos{porNombre: map[string]*exec.Cmd{}}
	defer sis.parar()
	defer os.Remove(filepath.Join(contenido, op.Recurso))

	if err := lanzar(sis, raiz, binDir, "origen", "origen", []string{"-config", rutaOrigen, "-rol", "primario"}, op.Salida); err != nil {
		return err
	}
	if err := esperarNodo(logs, "origen", []string{cfg.OrigenHTTP, cfg.OrigenCanal}, op.Plazo); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "origen listo\n")

	partido := cfg.Bordes[0]
	for i, b := range cfg.Bordes {
		rutaBorde := rutaResto
		if i == 0 {
			rutaBorde = rutaBorde1
		}
		if err := lanzar(sis, raiz, binDir, "borde", b.Nombre, []string{"-config", rutaBorde, "-nombre", b.Nombre}, op.Salida); err != nil {
			return err
		}
		if err := esperarNodo(logs, b.Nombre, []string{b.Direccion, b.Canal}, op.Plazo); err != nil {
			return err
		}
		fmt.Fprintf(op.Salida, "%s listo\n", b.Nombre)
	}

	httpCli := clienteHTTP(op.Plazo)
	origenURL := "http://" + cfg.OrigenHTTP + "/" + op.Recurso
	v1, avisados1, err := publicarPUT(httpCli, origenURL, []byte(cuerpoV1))
	if err != nil {
		return fmt.Errorf("PUT v1: %w", err)
	}
	fmt.Fprintf(op.Salida, "put v1 version=%d bordes=%s\n", v1, avisados1)
	if err := pedirCliente(sis, raiz, binDir, rutaResto, repetir(op.Recurso, 1+MPedidos), op.Plazo, op.Salida); err != nil {
		return err
	}

	bajada.cortar()
	aviso.cortar()
	if err := esperarCerrado(bajada.escucha, op.Plazo); err != nil {
		return fmt.Errorf("el cable de bajada sigue abierto: %w", err)
	}
	if err := esperarCerrado(aviso.escucha, op.Plazo); err != nil {
		return fmt.Errorf("el cable de aviso sigue abierto: %w", err)
	}
	if err := esperarEscucha(cfg.OrigenCanal, op.Plazo); err != nil {
		return fmt.Errorf("el origen no sigue vivo: %w", err)
	}
	if err := esperarEscucha(partido.Direccion, op.Plazo); err != nil {
		return fmt.Errorf("%s no sigue vivo: %w", partido.Nombre, err)
	}
	fmt.Fprintf(op.Salida, "particion cortada origen=%s borde=%s\n", cfg.OrigenCanal, partido.Nombre)

	if err := pedirCliente(sis, raiz, binDir, rutaResto, []string{op.Recurso}, op.Plazo, op.Salida); err != nil {
		return err
	}

	v2, avisados2, err := publicarPUT(httpCli, origenURL, []byte(cuerpoV2))
	if err != nil {
		return fmt.Errorf("PUT v2: %w", err)
	}
	fmt.Fprintf(op.Salida, "put v2 version=%d bordes=%s\n", v2, avisados2)
	cuerpoOrigen, versionOrigen, err := leerOrigen(httpCli, origenURL)
	if err != nil {
		return err
	}
	if versionOrigen != 2 || string(cuerpoOrigen) != cuerpoV2 {
		return fmt.Errorf("el origen no quedó en v2: version=%d cuerpo=%q", versionOrigen, cuerpoOrigen)
	}

	esperaTTL := cfg.ParaTTL() + time.Second
	fmt.Fprintf(op.Salida, "espera ttl %s\n", esperaTTL)
	time.Sleep(esperaTTL)
	if err := pedirCliente(sis, raiz, binDir, rutaResto, repetir(op.Recurso, 1+MPedidos), op.Plazo, op.Salida); err != nil {
		return err
	}

	esperaStale := cfg.ParaStale() + time.Second
	fmt.Fprintf(op.Salida, "espera stale %s\n", esperaStale)
	time.Sleep(esperaStale)
	if err := pedirCliente(sis, raiz, binDir, rutaResto, repetir(op.Recurso, 1+MPedidos), op.Plazo, op.Salida); err != nil {
		return err
	}

	if err := bajada.reparar(); err != nil {
		return fmt.Errorf("reparar bajada: %w", err)
	}
	if err := aviso.reparar(); err != nil {
		return fmt.Errorf("reparar aviso: %w", err)
	}
	if err := esperarEscucha(bajada.escucha, op.Plazo); err != nil {
		return err
	}
	if err := esperarEscucha(aviso.escucha, op.Plazo); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "particion reparada\n")
	if err := pedirCliente(sis, raiz, binDir, rutaResto, []string{op.Recurso}, op.Plazo, op.Salida); err != nil {
		return err
	}

	if err := comprobar(logs, cfg, op.Recurso, sis.pids()); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "j05 recurso=%s ttl=%s stale=%s cifrado=%v fuente=%s\n",
		op.Recurso, TTLCorrida, StaleCorrida, cfg.Cifrado, cfg.Bordes[1].Nombre)
	return nil
}

func cargarConLimites(ruta string) (*config.Config, error) {
	prevTTL, habiaTTL := os.LookupEnv("P20_TTL")
	prevStale, habiaStale := os.LookupEnv("P20_STALE_LIMIT")
	if err := os.Setenv("P20_TTL", TTLCorrida); err != nil {
		return nil, err
	}
	if err := os.Setenv("P20_STALE_LIMIT", StaleCorrida); err != nil {
		return nil, err
	}
	cfg, err := config.Cargar(ruta)
	if habiaTTL {
		_ = os.Setenv("P20_TTL", prevTTL)
	} else {
		_ = os.Unsetenv("P20_TTL")
	}
	if habiaStale {
		_ = os.Setenv("P20_STALE_LIMIT", prevStale)
	} else {
		_ = os.Unsetenv("P20_STALE_LIMIT")
	}
	return cfg, err
}

func copiaCfg(c *config.Config) *config.Config {
	cp := *c
	cp.Bordes = append([]config.Borde(nil), c.Bordes...)
	return &cp
}

func escribirJSON(ruta string, cfg *config.Config) error {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ruta, b, 0o644)
}

func repetir(recurso string, n int) []string {
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = recurso
	}
	return out
}

// cable es el camino TCP entre borde-1 y el origen. Cerrarlo deja los
// dos procesos vivos y corta el mensaje. No interpreta HTTP.
type cable struct {
	escucha string
	destino string
	ln      net.Listener
	mu      sync.Mutex
	conns   []net.Conn
	vivo    bool
}

func abrirCable(destino string) (*cable, error) {
	c := &cable{destino: destino}
	if err := c.escuchar("127.0.0.1:0"); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *cable) escuchar(dir string) error {
	ln, err := net.Listen("tcp", dir)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.ln = ln
	c.escucha = ln.Addr().String()
	c.vivo = true
	c.mu.Unlock()
	go c.aceptar(ln)
	return nil
}

func (c *cable) aceptar(ln net.Listener) {
	for {
		cli, err := ln.Accept()
		if err != nil {
			return
		}
		arriba, err := net.DialTimeout("tcp", c.destino, 2*time.Second)
		if err != nil {
			_ = cli.Close()
			continue
		}
		c.mu.Lock()
		if !c.vivo {
			c.mu.Unlock()
			_ = cli.Close()
			_ = arriba.Close()
			return
		}
		c.conns = append(c.conns, cli, arriba)
		c.mu.Unlock()
		go copiar(cli, arriba)
		go copiar(arriba, cli)
	}
}

func copiar(dst, src net.Conn) {
	_, _ = io.Copy(dst, src)
	_ = dst.Close()
	_ = src.Close()
}

func (c *cable) cortar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.vivo = false
	if c.ln != nil {
		_ = c.ln.Close()
		c.ln = nil
	}
	for _, conn := range c.conns {
		_ = conn.Close()
	}
	c.conns = nil
}

func (c *cable) reparar() error {
	c.mu.Lock()
	dir := c.escucha
	vivo := c.vivo
	c.mu.Unlock()
	if vivo {
		return nil
	}
	return c.escuchar(dir)
}

func (c *cable) cerrar() {
	c.cortar()
}

type vivos struct {
	cmds      []*exec.Cmd
	porNombre map[string]*exec.Cmd
}

func (s *vivos) pids() []int {
	out := make([]int, 0, len(s.cmds))
	for _, cmd := range s.cmds {
		if cmd.Process != nil {
			out = append(out, cmd.Process.Pid)
		}
	}
	return out
}

func (s *vivos) esperarUltimo(plazo time.Duration) error {
	if len(s.cmds) == 0 {
		return fmt.Errorf("no hay proceso cliente")
	}
	cmd := s.cmds[len(s.cmds)-1]
	hecho := make(chan error, 1)
	go func() { hecho <- cmd.Wait() }()
	select {
	case err := <-hecho:
		s.cmds = s.cmds[:len(s.cmds)-1]
		return err
	case <-time.After(plazo):
		pararCmd(cmd)
		return fmt.Errorf("no terminó a tiempo")
	}
}

func (s *vivos) parar() {
	for i := len(s.cmds) - 1; i >= 0; i-- {
		pararCmd(s.cmds[i])
	}
	for _, cmd := range s.cmds {
		if cmd.Process != nil {
			_ = cmd.Wait()
		}
	}
	s.cmds = nil
}

func lanzar(sis *vivos, raiz, binDir, bin, nombre string, args []string, salida io.Writer) error {
	cmd := exec.Command(filepath.Join(binDir, bin), args...)
	cmd.Dir = raiz
	cmd.Stdout = salida
	cmd.Stderr = salida
	cmd.Env = entornoHijo()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("arrancar %s: %w", nombre, err)
	}
	sis.cmds = append(sis.cmds, cmd)
	sis.porNombre[nombre] = cmd
	return nil
}

func entornoHijo() []string {
	base := os.Environ()
	out := make([]string, 0, len(base)+2)
	for _, e := range base {
		if strings.HasPrefix(e, "P20_TTL=") || strings.HasPrefix(e, "P20_STALE_LIMIT=") {
			continue
		}
		out = append(out, e)
	}
	return append(out, "P20_TTL="+TTLCorrida, "P20_STALE_LIMIT="+StaleCorrida)
}

func pararCmd(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
}

func pedirCliente(sis *vivos, raiz, binDir, ruta string, recursos []string, plazo time.Duration, salida io.Writer) error {
	args := []string{"-config", ruta, "-nombre", NombreCliente}
	args = append(args, recursos...)
	if err := lanzar(sis, raiz, binDir, "cliente", NombreCliente, args, salida); err != nil {
		return err
	}
	if err := sis.esperarUltimo(plazo); err != nil {
		return fmt.Errorf("%s: %w", NombreCliente, err)
	}
	return nil
}

func esperarNodo(logs, nombre string, escuchas []string, plazo time.Duration) error {
	rutaLog := filepath.Join(logs, nombre+".log")
	if err := esperarListo(rutaLog, plazo); err != nil {
		extra, _ := os.ReadFile(rutaLog)
		return fmt.Errorf("%s: %w; log=%q", nombre, err, extra)
	}
	for _, dir := range escuchas {
		if err := esperarEscucha(dir, plazo); err != nil {
			return fmt.Errorf("%s no escucha en %s: %w", nombre, dir, err)
		}
	}
	return nil
}

func esperarListo(ruta string, plazo time.Duration) error {
	fin := time.Now().Add(plazo)
	for time.Now().Before(fin) {
		b, err := os.ReadFile(ruta)
		if err == nil {
			txt := string(b)
			if strings.Contains(txt, "pedido=arranque") && strings.Contains(txt, " listo") {
				return nil
			}
		}
		time.Sleep(40 * time.Millisecond)
	}
	return fmt.Errorf("no llegó listo en %s", ruta)
}

func esperarEscucha(dir string, plazo time.Duration) error {
	fin := time.Now().Add(plazo)
	var ultimo error
	for time.Now().Before(fin) {
		c, err := net.DialTimeout("tcp", dir, 200*time.Millisecond)
		if err == nil {
			_ = c.Close()
			return nil
		}
		ultimo = err
		time.Sleep(40 * time.Millisecond)
	}
	if ultimo == nil {
		ultimo = fmt.Errorf("plazo vencido")
	}
	return ultimo
}

func esperarCerrado(dir string, plazo time.Duration) error {
	fin := time.Now().Add(plazo)
	for time.Now().Before(fin) {
		c, err := net.DialTimeout("tcp", dir, 200*time.Millisecond)
		if err != nil {
			return nil
		}
		_ = c.Close()
		time.Sleep(40 * time.Millisecond)
	}
	return fmt.Errorf("%s sigue abierto", dir)
}

func clienteHTTP(plazo time.Duration) *http.Client {
	return &http.Client{
		Timeout: plazo,
		Transport: &http.Transport{
			Proxy:             nil,
			DisableKeepAlives: true,
			DialContext:       (&net.Dialer{Timeout: plazo, FallbackDelay: -1}).DialContext,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func publicarPUT(c *http.Client, url string, cuerpo []byte) (int, string, error) {
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(cuerpo))
	if err != nil {
		return 0, "", err
	}
	resp, err := c.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return 0, "", fmt.Errorf("PUT %s: estado %d", url, resp.StatusCode)
	}
	var version int
	if _, err := fmt.Sscanf(resp.Header.Get(protocolo.CabVersion), "%d", &version); err != nil || version < 1 {
		return 0, "", fmt.Errorf("PUT %s: falta X-Version", url)
	}
	return version, resp.Header.Get(protocolo.CabBordes), nil
}

func leerOrigen(c *http.Client, url string) ([]byte, int, error) {
	resp, err := c.Get(url)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	cuerpo, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("GET origen: estado %d", resp.StatusCode)
	}
	var version int
	if _, err := fmt.Sscanf(resp.Header.Get(protocolo.CabVersion), "%d", &version); err != nil || version < 1 {
		return nil, 0, fmt.Errorf("GET origen: falta X-Version")
	}
	return cuerpo, version, nil
}

func comprobar(logs string, cfg *config.Config, recurso string, pids []int) error {
	if len(pids) < 3 {
		return fmt.Errorf("hacen falta origen y dos bordes: pids=%v", pids)
	}
	vistos := map[int]bool{}
	for _, pid := range pids {
		if pid <= 0 || vistos[pid] {
			return fmt.Errorf("pids no son procesos separados: %v", pids)
		}
		vistos[pid] = true
	}
	partido := cfg.Bordes[0].Nombre
	otro := cfg.Bordes[1].Nombre
	cli, err := os.ReadFile(filepath.Join(logs, NombreCliente+".log"))
	if err != nil {
		return err
	}
	ori, err := os.ReadFile(filepath.Join(logs, "origen.log"))
	if err != nil {
		return err
	}
	b1, err := os.ReadFile(filepath.Join(logs, partido+".log"))
	if err != nil {
		return err
	}
	b2, err := os.ReadFile(filepath.Join(logs, otro+".log"))
	if err != nil {
		return err
	}
	cliTxt, oriTxt, b1Txt, b2Txt := string(cli), string(ori), string(b1), string(b2)

	if !strings.Contains(cliTxt, "resultado=miss") {
		return fmt.Errorf("faltó el miss inicial: %s", cliTxt)
	}
	if !strings.Contains(cliTxt, "resultado=hit") {
		return fmt.Errorf("faltó el hit con la copia aún fresca: %s", cliTxt)
	}
	if !strings.Contains(cliTxt, "resultado=sirve_obsoleta") {
		return fmt.Errorf("faltó sirve_obsoleta dentro de STALE_LIMIT: %s", cliTxt)
	}
	if !strings.Contains(cliTxt, "fuente="+otro) {
		return fmt.Errorf("el rechazo no pasó a %s: %s", otro, cliTxt)
	}
	if !strings.Contains(b1Txt, "sirve_obsoleta recurso="+recurso) {
		return fmt.Errorf("%s no anotó sirve_obsoleta: %s", partido, b1Txt)
	}
	if !strings.Contains(b1Txt, "origen_no_responde") {
		return fmt.Errorf("%s no anotó origen_no_responde: %s", partido, b1Txt)
	}
	if !strings.Contains(b1Txt, "causa=supera_limite") {
		return fmt.Errorf("%s no rechazó fuera del límite: %s", partido, b1Txt)
	}
	if strings.Contains(b1Txt, "sirve_obsoleta recurso="+recurso+" version=2") {
		return fmt.Errorf("%s sirvió la versión 2 durante el corte: %s", partido, b1Txt)
	}
	if strings.Contains(b1Txt, "invalidacion_recibida recurso="+recurso+" version_local=1 version=2") {
		return fmt.Errorf("%s recibió el aviso de la versión 2: el corte no era de los dos sentidos: %s", partido, b1Txt)
	}
	if !strings.Contains(oriTxt, "sin_respuesta=") || !strings.Contains(oriTxt, partido) {
		return fmt.Errorf("el origen no dejó %s en sin_respuesta=: %s", partido, oriTxt)
	}
	if !strings.Contains(oriTxt, "version=2") {
		return fmt.Errorf("el origen no anotó la versión 2: %s", oriTxt)
	}
	if !strings.Contains(b2Txt, "invalidacion_recibida recurso="+recurso) {
		return fmt.Errorf("%s no recibió el aviso: el lado grande no vio al origen: %s", otro, b2Txt)
	}
	if strings.Contains(b1Txt, "borra recurso="+recurso) {
		return fmt.Errorf("%s borró la copia por el silencio: %s", partido, b1Txt)
	}
	return nil
}
