// Package j02 es miss, bajada y hit con procesos separados (F2-J02).
//
// Responsabilidad: levantar origen, los bordes de la configuración y un
// cliente, cada uno en su proceso. El cliente pide el mismo nombre: el
// primero es miss y baja del origen; los m siguientes son hit y no
// vuelven al origen. El contrato observado es docs/contrato.md.
// Las direcciones salen del JSON. cifrado tiene que estar en false.
//
// No hace: no corre las tres pautas de N=3 y M=4 a la vez (F2-J13), no
// publica (F2-J10), no arranca el respaldo y no cifra.
package j02

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
)

const (
	// RecursoPorDefecto es el archivo que se pide.
	//
	// Entra: no aplica. Sale: "apunte.txt".
	// Si el otro nodo no contesta: no aplica.
	RecursoPorDefecto = "apunte.txt"
	// NombreCliente es el nodo que pide (logs/cliente-1.log).
	//
	// Entra: no aplica. Sale: "cliente-1".
	// Si el otro nodo no contesta: no aplica.
	NombreCliente = "cliente-1"
	// MPedidos es cuántos hit siguen al miss. Es el M de la entrega.
	//
	// Entra: no aplica. Sale: 4.
	// Si el otro nodo no contesta: no aplica.
	MPedidos = 4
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

// Correr levanta origen, los bordes y un cliente, pide el mismo nombre
// y comprueba miss, bajada y hit en logs/.
//
// Entra: raíz del módulo, carpeta de binarios, ruta del JSON y el recurso.
// Sale: nil si el primer GET es miss con pide_origen y los m siguientes
// son hit sin otro GET al origen.
// Si el otro nodo no contesta: error, y se paran los hijos.
func Correr(op Opciones) error {
	if op.Plazo <= 0 {
		op.Plazo = 15 * time.Second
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
		return fmt.Errorf("cifrado=true: F2-J02 pide cifrado=false")
	}
	if len(cfg.Bordes) == 0 {
		return fmt.Errorf("hace falta al menos un borde")
	}
	contenido := cfg.Contenido
	if !filepath.IsAbs(contenido) {
		contenido = filepath.Join(raiz, contenido)
	}
	cuerpo, err := os.ReadFile(filepath.Join(contenido, op.Recurso))
	if err != nil {
		return fmt.Errorf("el origen tiene que tener %s: %w", op.Recurso, err)
	}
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

	args := []string{"-config", ruta, "-nombre", NombreCliente, op.Recurso}
	for i := 0; i < MPedidos; i++ {
		args = append(args, op.Recurso)
	}
	var salidaCliente bytes.Buffer
	clienteOut := io.MultiWriter(op.Salida, &salidaCliente)
	if err := lanzar(sis, raiz, binDir, "cliente", args, clienteOut); err != nil {
		return err
	}
	if err := sis.esperarUltimo(op.Plazo); err != nil {
		return fmt.Errorf("%s: %w", NombreCliente, err)
	}

	if err := comprobar(logs, cfg, op.Recurso, cuerpo, salidaCliente.String(), sis.pids()); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "j02 recurso=%s miss=1 hit=%d origen_get=1 cifrado=%v fuente=%s\n",
		op.Recurso, MPedidos, cfg.Cifrado, cfg.Bordes[0].Nombre)
	return nil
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
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("arrancar %s: %w", bin, err)
	}
	sis.cmds = append(sis.cmds, cmd)
	return nil
}

func pararCmd(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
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

func comprobar(logs string, cfg *config.Config, recurso string, cuerpo []byte, salidaCliente string, pids []int) error {
	if err := pidsDistintos(pids); err != nil {
		return err
	}
	borde := cfg.Bordes[0]
	cli, err := os.ReadFile(filepath.Join(logs, NombreCliente+".log"))
	if err != nil {
		return err
	}
	bor, err := os.ReadFile(filepath.Join(logs, borde.Nombre+".log"))
	if err != nil {
		return err
	}
	ori, err := os.ReadFile(filepath.Join(logs, "origen.log"))
	if err != nil {
		return err
	}
	cliTxt, borTxt, oriTxt := string(cli), string(bor), string(ori)

	respuestas := lineasCon(cliTxt, " respuesta ")
	if len(respuestas) != 1+MPedidos {
		return fmt.Errorf("el cliente anotó %d respuestas; se esperaban %d (1 miss + %d hit)", len(respuestas), 1+MPedidos, MPedidos)
	}
	if !strings.Contains(respuestas[0], "resultado=miss") {
		return fmt.Errorf("el primer GET tenía que ser miss: %s", respuestas[0])
	}
	if !strings.Contains(respuestas[0], "fuente="+borde.Nombre) {
		return fmt.Errorf("el primer GET no salió por %s: %s", borde.Nombre, respuestas[0])
	}
	for i := 1; i < len(respuestas); i++ {
		if !strings.Contains(respuestas[i], "resultado=hit") {
			return fmt.Errorf("el GET %d tenía que ser hit: %s", i+1, respuestas[i])
		}
		if !strings.Contains(respuestas[i], "fuente="+borde.Nombre) {
			return fmt.Errorf("el GET %d no salió por %s: %s", i+1, borde.Nombre, respuestas[i])
		}
	}

	if !strings.Contains(borTxt, " miss ") || !strings.Contains(borTxt, "causa=no_esta") {
		return fmt.Errorf("%s no anotó miss causa=no_esta: %s", borde.Nombre, borTxt)
	}
	if strings.Count(borTxt, " pide_origen ") != 1 {
		return fmt.Errorf("%s tenía que anotar un solo pide_origen: %s", borde.Nombre, borTxt)
	}
	if !strings.Contains(borTxt, "recurso="+recurso) {
		return fmt.Errorf("%s no nombró %s: %s", borde.Nombre, recurso, borTxt)
	}
	if !strings.Contains(borTxt, " guarda ") {
		return fmt.Errorf("%s no anotó guarda: %s", borde.Nombre, borTxt)
	}
	if strings.Count(borTxt, " hit ") < MPedidos {
		return fmt.Errorf("%s anotó menos de %d hit: %s", borde.Nombre, MPedidos, borTxt)
	}
	if !strings.Contains(borTxt, "direccion="+borde.Direccion) {
		return fmt.Errorf("%s no anotó la dirección %s de la configuración: %s", borde.Nombre, borde.Direccion, borTxt)
	}

	gets := 0
	for _, linea := range strings.Split(oriTxt, "\n") {
		if strings.Contains(linea, " responde ") && strings.Contains(linea, "recurso="+recurso) {
			gets++
		}
	}
	if gets != 1 {
		return fmt.Errorf("el origen vio %d GET de %s; el hit no tenía que bajar otra vez", gets, recurso)
	}

	impresasMiss, impresasHit := 0, 0
	quiereBytes := fmt.Sprintf("bytes=%d", len(cuerpo))
	for _, linea := range strings.Split(salidaCliente, "\n") {
		if !strings.Contains(linea, " bytes=") {
			continue
		}
		if !strings.Contains(linea, quiereBytes) {
			return fmt.Errorf("el cliente no recibió los %d bytes de %s: %s", len(cuerpo), recurso, linea)
		}
		if strings.Contains(linea, "resultado=miss") {
			impresasMiss++
		}
		if strings.Contains(linea, "resultado=hit") {
			impresasHit++
		}
	}
	if impresasMiss != 1 {
		return fmt.Errorf("la salida del cliente muestra %d miss; se esperaba 1: %s", impresasMiss, salidaCliente)
	}
	if impresasHit != MPedidos {
		return fmt.Errorf("la salida del cliente muestra %d hit; se esperaban %d: %s", impresasHit, MPedidos, salidaCliente)
	}
	return nil
}

func lineasCon(txt, trozo string) []string {
	var out []string
	for _, linea := range strings.Split(txt, "\n") {
		if strings.Contains(linea, trozo) {
			out = append(out, linea)
		}
	}
	return out
}

func pidsDistintos(pids []int) error {
	if len(pids) < 3 {
		return fmt.Errorf("hacen falta origen, borde y cliente: pids=%v", pids)
	}
	vistos := map[int]bool{}
	for _, pid := range pids {
		if pid <= 0 {
			return fmt.Errorf("pid inválido: %v", pids)
		}
		if vistos[pid] {
			return fmt.Errorf("pid %d repetido: no son procesos separados", pid)
		}
		vistos[pid] = true
	}
	return nil
}
