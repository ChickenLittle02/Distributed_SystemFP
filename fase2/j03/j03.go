// Package j03 congela invalidar y revalidar, y deja ver la expulsión (F2-J03).
//
// Responsabilidad: levantar origen, los bordes de la configuración y un
// cliente, cada uno en su proceso. Invalidar: el PUT avisa, el borde
// marca la copia y el GET siguiente es miss causa=invalidada. Revalidar:
// la copia vencida pregunta con X-Version-Local; misma versión es 304 y
// hit; otra versión baja el archivo y es miss. La expulsión LRU se ve
// en el log cuando el trío de apuntes no cabe en 160 bytes. P20_TTL=3
// acorta la espera de la revalidación. Las direcciones salen del JSON.
//
// No hace: no simula un aviso perdido (F2-J04), no parte el origen
// (F2-J05), no corre las tres pautas (F2-J13) y no cifra.
package j03

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
)

const (
	// RecursoPorDefecto es el archivo de invalidar y revalidar.
	//
	// Entra: no aplica. Sale: "j03.txt".
	// Si el otro nodo no contesta: no aplica.
	RecursoPorDefecto = "j03.txt"
	// NombreCliente es el nodo que pide (logs/cliente-1.log).
	//
	// Entra: no aplica. Sale: "cliente-1".
	// Si el otro nodo no contesta: no aplica.
	NombreCliente = "cliente-1"
	// MPedidos es cuántos hit siguen a un miss o a una revalidación.
	//
	// Entra: no aplica. Sale: 4.
	// Si el otro nodo no contesta: no aplica.
	MPedidos = 4
	// TTLCorrida es el TTL de esta corrida, en segundos. Con 3 no hay azar.
	//
	// Entra: no aplica. Sale: "3".
	// Si el otro nodo no contesta: no aplica.
	TTLCorrida = "3"
	cuerpoV1   = "j03-v1"
	cuerpoV2   = "j03-v2"
	cuerpoV3   = "j03-v3"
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

// Correr levanta la topología y deja en logs/ la invalidación, las dos
// ramas de la revalidación y la expulsión LRU.
//
// Entra: raíz del módulo, carpeta de binarios, ruta del JSON y el recurso.
// Sale: nil si el texto congelado se cumple y la expulsión aparece.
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
	cfg, err := cargarConTTL(ruta)
	if err != nil {
		return err
	}
	if cfg.Cifrado {
		return fmt.Errorf("cifrado=true: F2-J03 pide cifrado=false")
	}
	if len(cfg.Bordes) == 0 {
		return fmt.Errorf("hace falta al menos un borde")
	}
	contenido := cfg.Contenido
	if !filepath.IsAbs(contenido) {
		contenido = filepath.Join(raiz, contenido)
	}
	for _, nombre := range []string{"apunte.txt", "apunte-2.txt", "apunte-3.txt"} {
		if _, err := os.Stat(filepath.Join(contenido, nombre)); err != nil {
			return fmt.Errorf("hace falta %s para la expulsión: %w", nombre, err)
		}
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

	sis := &vivos{}
	defer sis.parar()
	defer os.Remove(filepath.Join(contenido, op.Recurso))

	if err := lanzar(sis, raiz, binDir, "origen", []string{"-config", ruta, "-rol", "primario"}, op.Salida); err != nil {
		return err
	}
	if err := esperarNodo(logs, "origen", []string{cfg.OrigenHTTP, cfg.OrigenCanal}, op.Plazo); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "origen listo\n")

	for _, b := range cfg.Bordes {
		if err := lanzar(sis, raiz, binDir, "borde", []string{"-config", ruta, "-nombre", b.Nombre}, op.Salida); err != nil {
			return err
		}
		if err := esperarNodo(logs, b.Nombre, []string{b.Direccion, b.Canal}, op.Plazo); err != nil {
			return err
		}
		fmt.Fprintf(op.Salida, "%s listo\n", b.Nombre)
	}

	// Expulsión: el par cabe, el trío no. Un hit de apunte.txt deja a
	// apunte-2.txt como la menos usada; al entrar apunte-3.txt sale esa.
	if err := pedirCliente(sis, raiz, binDir, ruta, []string{"apunte.txt", "apunte-2.txt", "apunte.txt", "apunte-3.txt", "apunte-2.txt"}, op.Plazo, op.Salida); err != nil {
		return err
	}

	httpCli := clienteHTTP(cfg.Plazo())
	origenURL := "http://" + cfg.OrigenHTTP + "/" + op.Recurso
	if _, _, err := publicarPUT(httpCli, origenURL, []byte(cuerpoV1)); err != nil {
		return fmt.Errorf("PUT v1: %w", err)
	}
	if err := pedirCliente(sis, raiz, binDir, ruta, repetir(op.Recurso, 1+MPedidos), op.Plazo, op.Salida); err != nil {
		return err
	}
	if _, _, err := publicarPUT(httpCli, origenURL, []byte(cuerpoV2)); err != nil {
		return fmt.Errorf("PUT v2: %w", err)
	}
	fmt.Fprintf(op.Salida, "invalidar: PUT %s\n", cuerpoV2)
	if err := pedirCliente(sis, raiz, binDir, ruta, repetir(op.Recurso, 1+MPedidos), op.Plazo, op.Salida); err != nil {
		return err
	}

	espera := 4 * time.Second
	fmt.Fprintf(op.Salida, "revalidar: espera %s (TTL=%s)\n", espera, TTLCorrida)
	time.Sleep(espera)
	if err := pedirCliente(sis, raiz, binDir, ruta, repetir(op.Recurso, 1+MPedidos), op.Plazo, op.Salida); err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(contenido, op.Recurso), []byte(cuerpoV3), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "revalidar: disco cambió a %s, sin PUT\n", cuerpoV3)
	time.Sleep(espera)
	if err := pedirCliente(sis, raiz, binDir, ruta, []string{op.Recurso}, op.Plazo, op.Salida); err != nil {
		return err
	}

	if err := comprobar(logs, cfg, op.Recurso, sis.pids()); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "j03 recurso=%s expulsion=apunte-2.txt ttl=%s cifrado=%v fuente=%s\n",
		op.Recurso, TTLCorrida, cfg.Cifrado, cfg.Bordes[0].Nombre)
	return nil
}

func cargarConTTL(ruta string) (*config.Config, error) {
	prev, habia := os.LookupEnv("P20_TTL")
	if err := os.Setenv("P20_TTL", TTLCorrida); err != nil {
		return nil, err
	}
	cfg, err := config.Cargar(ruta)
	if habia {
		_ = os.Setenv("P20_TTL", prev)
	} else {
		_ = os.Unsetenv("P20_TTL")
	}
	return cfg, err
}

func repetir(recurso string, n int) []string {
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = recurso
	}
	return out
}

type vivos struct {
	cmds []*exec.Cmd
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

func lanzar(sis *vivos, raiz, binDir, bin string, args []string, salida io.Writer) error {
	cmd := exec.Command(filepath.Join(binDir, bin), args...)
	cmd.Dir = raiz
	cmd.Stdout = salida
	cmd.Stderr = salida
	cmd.Env = entornoHijo()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("arrancar %s: %w", bin, err)
	}
	sis.cmds = append(sis.cmds, cmd)
	return nil
}

func entornoHijo() []string {
	base := os.Environ()
	out := make([]string, 0, len(base)+1)
	for _, e := range base {
		if strings.HasPrefix(e, "P20_TTL=") {
			continue
		}
		out = append(out, e)
	}
	return append(out, "P20_TTL="+TTLCorrida)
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
	if err := lanzar(sis, raiz, binDir, "cliente", args, salida); err != nil {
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

func comprobar(logs string, cfg *config.Config, recurso string, pids []int) error {
	if len(pids) < 3 {
		return fmt.Errorf("hacen falta origen, borde y cliente: pids=%v", pids)
	}
	vistos := map[int]bool{}
	for _, pid := range pids {
		if pid <= 0 || vistos[pid] {
			return fmt.Errorf("pids no son procesos separados: %v", pids)
		}
		vistos[pid] = true
	}
	borde := cfg.Bordes[0]
	bor, err := os.ReadFile(filepath.Join(logs, borde.Nombre+".log"))
	if err != nil {
		return err
	}
	ori, err := os.ReadFile(filepath.Join(logs, "origen.log"))
	if err != nil {
		return err
	}
	cli, err := os.ReadFile(filepath.Join(logs, NombreCliente+".log"))
	if err != nil {
		return err
	}
	borTxt, oriTxt, cliTxt := string(bor), string(ori), string(cli)

	if !strings.Contains(borTxt, " expulsion ") || !strings.Contains(borTxt, "recurso=apunte-2.txt") || !strings.Contains(borTxt, "politica=LRU") || !strings.Contains(borTxt, "entra=apunte-3.txt") {
		return fmt.Errorf("%s no anotó la expulsión de apunte-2.txt: %s", borde.Nombre, borTxt)
	}
	if !strings.Contains(borTxt, "invalidacion_recibida") || !strings.Contains(borTxt, "causa=invalidada") {
		return fmt.Errorf("%s no anotó invalidar: %s", borde.Nombre, borTxt)
	}
	if !strings.Contains(borTxt, "revalida") || !strings.Contains(borTxt, "renovo=si") {
		return fmt.Errorf("%s no anotó revalida renovo=si: %s", borde.Nombre, borTxt)
	}
	if !strings.Contains(borTxt, "renovo=no") || !strings.Contains(borTxt, "bajo_otra=si") {
		return fmt.Errorf("%s no anotó revalida renovo=no bajo_otra=si: %s", borde.Nombre, borTxt)
	}
	if !strings.Contains(borTxt, "causa=expirada") {
		return fmt.Errorf("%s no anotó miss causa=expirada: %s", borde.Nombre, borTxt)
	}
	if !strings.Contains(oriTxt, "misma=si") {
		return fmt.Errorf("el origen no confirmó la misma versión: %s", oriTxt)
	}
	if !strings.Contains(oriTxt, "misma=no") {
		return fmt.Errorf("el origen no entregó otra versión al revalidar: %s", oriTxt)
	}
	if !strings.Contains(cliTxt, "resultado=miss") || !strings.Contains(cliTxt, "resultado=hit") {
		return fmt.Errorf("el cliente no vio miss y hit: %s", cliTxt)
	}
	if !strings.Contains(borTxt, "direccion="+borde.Direccion) {
		return fmt.Errorf("%s no anotó la dirección %s", borde.Nombre, borde.Direccion)
	}
	for _, b := range cfg.Bordes {
		txt, err := os.ReadFile(filepath.Join(logs, b.Nombre+".log"))
		if err != nil {
			return err
		}
		if !strings.Contains(string(txt), "invalidacion_recibida") {
			return fmt.Errorf("%s no recibió el aviso: %s", b.Nombre, txt)
		}
	}
	_ = recurso
	return nil
}
