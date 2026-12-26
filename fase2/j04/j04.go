// Package j04 apaga un borde y deja la invalidación perdida en el historial (F2-J04).
//
// Responsabilidad: levantar origen, los bordes de la configuración y un
// cliente, cada uno en su proceso. borde-2 arranca con -perder-avisos.
// Un GET llena borde-1. Se apaga borde-1: el cliente anota nodo_caido y
// el pedido lo resuelve borde-2. Un PUT con borde-1 apagado deja
// sin_respuesta=borde-1 en el origen; borde-1 no escribe. El mismo PUT
// llega a borde-2, que anota invalidacion_perdida y responde 202. El
// GET siguiente a borde-2 es hit de la versión vieja. Las direcciones
// salen del JSON. cifrado tiene que estar en false.
//
// No hace: no parte el origen (F2-J05), no corre las tres pautas
// (F2-J13), no arranca el respaldo y no cifra.
package j04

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
	// RecursoPorDefecto es el archivo de la invalidación. No pisa los apuntes.
	//
	// Entra: no aplica. Sale: "j04.txt".
	// Si el otro nodo no contesta: no aplica.
	RecursoPorDefecto = "j04.txt"
	// RecursoLectura es el archivo del GET con el borde apagado.
	//
	// Entra: no aplica. Sale: "apunte.txt".
	// Si el otro nodo no contesta: no aplica.
	RecursoLectura = "apunte.txt"
	// NombreCliente es el nodo que pide (logs/cliente-1.log).
	//
	// Entra: no aplica. Sale: "cliente-1".
	// Si el otro nodo no contesta: no aplica.
	NombreCliente = "cliente-1"
	// MPedidos es cuántos hit siguen a un miss o a un hit de versión vieja.
	//
	// Entra: no aplica. Sale: 4.
	// Si el otro nodo no contesta: no aplica.
	MPedidos = 4
	cuerpoV1 = "j04-v1"
	cuerpoV2 = "j04-v2"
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

// Correr levanta la topología, apaga borde-1 y deja en logs/ el cambio
// de fuente y las dos huellas de la invalidación perdida.
//
// Entra: raíz del módulo, carpeta de binarios, ruta del JSON y el recurso.
// Sale: nil si el pedido se resolvió con borde-1 apagado y el historial
// tiene sin_respuesta e invalidacion_perdida.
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
	cfg, err := config.Cargar(ruta)
	if err != nil {
		return err
	}
	if cfg.Cifrado {
		return fmt.Errorf("cifrado=true: F2-J04 pide cifrado=false")
	}
	if len(cfg.Bordes) < 2 {
		return fmt.Errorf("hacen falta al menos dos bordes: uno se apaga y otro resuelve")
	}
	contenido := cfg.Contenido
	if !filepath.IsAbs(contenido) {
		contenido = filepath.Join(raiz, contenido)
	}
	if _, err := os.Stat(filepath.Join(contenido, RecursoLectura)); err != nil {
		return fmt.Errorf("hace falta %s: %w", RecursoLectura, err)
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

	sis := &vivos{porNombre: map[string]*exec.Cmd{}}
	defer sis.parar()
	defer os.Remove(filepath.Join(contenido, op.Recurso))

	if err := lanzar(sis, raiz, binDir, "origen", "origen", []string{"-config", ruta, "-rol", "primario"}, op.Salida); err != nil {
		return err
	}
	if err := esperarNodo(logs, "origen", []string{cfg.OrigenHTTP, cfg.OrigenCanal}, op.Plazo); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "origen listo\n")

	pierde := cfg.Bordes[1].Nombre
	for _, b := range cfg.Bordes {
		args := []string{"-config", ruta, "-nombre", b.Nombre}
		if b.Nombre == pierde {
			args = append(args, "-perder-avisos")
		}
		if err := lanzar(sis, raiz, binDir, "borde", b.Nombre, args, op.Salida); err != nil {
			return err
		}
		if err := esperarNodo(logs, b.Nombre, []string{b.Direccion, b.Canal}, op.Plazo); err != nil {
			return err
		}
		fmt.Fprintf(op.Salida, "%s listo\n", b.Nombre)
	}

	if err := pedirCliente(sis, raiz, binDir, ruta, []string{RecursoLectura}, op.Plazo, op.Salida); err != nil {
		return err
	}

	caido := cfg.Bordes[0]
	if err := sis.apagar(caido.Nombre); err != nil {
		return err
	}
	if err := esperarCerrado(caido.Direccion, op.Plazo); err != nil {
		return fmt.Errorf("%s sigue escuchando: %w", caido.Nombre, err)
	}
	if err := esperarCerrado(caido.Canal, op.Plazo); err != nil {
		return fmt.Errorf("%s sigue el canal: %w", caido.Nombre, err)
	}
	fmt.Fprintf(op.Salida, "%s apagado\n", caido.Nombre)

	if err := pedirCliente(sis, raiz, binDir, ruta, repetir(RecursoLectura, 1+MPedidos), op.Plazo, op.Salida); err != nil {
		return err
	}

	httpCli := clienteHTTP(cfg.Plazo())
	origenURL := "http://" + cfg.OrigenHTTP + "/" + op.Recurso
	v1, avisados1, err := publicarPUT(httpCli, origenURL, []byte(cuerpoV1))
	if err != nil {
		return fmt.Errorf("PUT v1: %w", err)
	}
	fmt.Fprintf(op.Salida, "put v1 version=%d bordes=%s\n", v1, avisados1)
	if err := pedirCliente(sis, raiz, binDir, ruta, repetir(op.Recurso, 1+MPedidos), op.Plazo, op.Salida); err != nil {
		return err
	}

	v2, avisados2, err := publicarPUT(httpCli, origenURL, []byte(cuerpoV2))
	if err != nil {
		return fmt.Errorf("PUT v2: %w", err)
	}
	fmt.Fprintf(op.Salida, "put v2 version=%d bordes=%s\n", v2, avisados2)
	if err := pedirCliente(sis, raiz, binDir, ruta, repetir(op.Recurso, 1+MPedidos), op.Plazo, op.Salida); err != nil {
		return err
	}

	if err := comprobar(logs, cfg, op.Recurso, pierde, sis.pids()); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "j04 recurso=%s apagado=%s pierde=%s cifrado=%v fuente=%s\n",
		op.Recurso, caido.Nombre, pierde, cfg.Cifrado, pierde)
	return nil
}

func repetir(recurso string, n int) []string {
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = recurso
	}
	return out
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

func (s *vivos) apagar(nombre string) error {
	cmd := s.porNombre[nombre]
	if cmd == nil || cmd.Process == nil {
		return fmt.Errorf("no está el proceso %s", nombre)
	}
	pararCmd(cmd)
	_ = cmd.Wait()
	return nil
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
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("arrancar %s: %w", nombre, err)
	}
	sis.cmds = append(sis.cmds, cmd)
	sis.porNombre[nombre] = cmd
	return nil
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

func comprobar(logs string, cfg *config.Config, recurso, pierde string, pids []int) error {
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
	caido := cfg.Bordes[0].Nombre
	cli, err := os.ReadFile(filepath.Join(logs, NombreCliente+".log"))
	if err != nil {
		return err
	}
	ori, err := os.ReadFile(filepath.Join(logs, "origen.log"))
	if err != nil {
		return err
	}
	b1, err := os.ReadFile(filepath.Join(logs, caido+".log"))
	if err != nil {
		return err
	}
	b2, err := os.ReadFile(filepath.Join(logs, pierde+".log"))
	if err != nil {
		return err
	}
	cliTxt, oriTxt, b1Txt, b2Txt := string(cli), string(ori), string(b1), string(b2)

	if !strings.Contains(cliTxt, "nodo_caido destino="+caido) && !strings.Contains(cliTxt, "timeout destino="+caido) {
		return fmt.Errorf("el cliente no anotó el fallo de %s: %s", caido, cliTxt)
	}
	if !strings.Contains(cliTxt, "fuente="+pierde) {
		return fmt.Errorf("el pedido no se resolvió en %s: %s", pierde, cliTxt)
	}
	if !strings.Contains(cliTxt, "resultado=hit") {
		return fmt.Errorf("faltó el hit de la versión vieja: %s", cliTxt)
	}
	if !strings.Contains(oriTxt, "nodo_caido destino="+caido) && !strings.Contains(oriTxt, "timeout destino="+caido) {
		return fmt.Errorf("el origen no anotó el aviso sin respuesta de %s: %s", caido, oriTxt)
	}
	if !strings.Contains(oriTxt, "sin_respuesta=") || !strings.Contains(oriTxt, caido) {
		return fmt.Errorf("el origen no dejó %s en sin_respuesta=: %s", caido, oriTxt)
	}
	if !strings.Contains(oriTxt, "perdido=") || !strings.Contains(oriTxt, pierde) {
		return fmt.Errorf("el origen no dejó %s en perdido=: %s", pierde, oriTxt)
	}
	if strings.Contains(b1Txt, "invalidacion_perdida") {
		return fmt.Errorf("%s no tenía que anotar invalidacion_perdida: no recibió el POST: %s", caido, b1Txt)
	}
	if !strings.Contains(b2Txt, "invalidacion_perdida") {
		return fmt.Errorf("%s no anotó invalidacion_perdida: %s", pierde, b2Txt)
	}
	if !strings.Contains(b2Txt, "pierde_avisos=si") {
		return fmt.Errorf("%s no arrancó con -perder-avisos: %s", pierde, b2Txt)
	}
	if strings.Contains(b2Txt, "causa=invalidada") {
		return fmt.Errorf("%s aplicó el aviso: no tenía que marcar la copia: %s", pierde, b2Txt)
	}
	if !strings.Contains(b2Txt, "hit recurso="+recurso+" version=1") {
		return fmt.Errorf("%s no sirvió hit de %s versión 1 tras el aviso perdido: %s", pierde, recurso, b2Txt)
	}
	return nil
}
