// Package j10 publica sin pasar por la caché (F2-J10).
//
// Responsabilidad: levantar origen, los bordes de la configuración y un
// cliente, cada uno en su proceso. El PUT y el DELETE van a origen_http.
// El cliente pide por el borde: archivo nuevo es miss y guarda; otro
// contenido invalida y el GET siguiente trae la versión nueva; el DELETE
// deja de servir la copia vieja. Un PUT o un DELETE al borde responde
// 405 y no modifica el archivo. Las direcciones salen del JSON.
// cifrado tiene que estar en false.
//
// No hace: no corre las tres pautas de N=3 y M=4 a la vez (F2-J13), no
// congela el texto de invalidar (F2-J03), no simula un aviso perdido
// (F2-J04), no arranca el respaldo y no cifra.
package j10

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
	// RecursoPorDefecto es el archivo que se publica. No pisa los apuntes.
	//
	// Entra: no aplica. Sale: "j10.txt".
	// Si el otro nodo no contesta: no aplica.
	RecursoPorDefecto = "j10.txt"
	// NombreCliente es el nodo que pide (logs/cliente-1.log).
	//
	// Entra: no aplica. Sale: "cliente-1".
	// Si el otro nodo no contesta: no aplica.
	NombreCliente = "cliente-1"
	// MPedidos es cuántos hit siguen a cada miss. Es el M de la entrega.
	//
	// Entra: no aplica. Sale: 4.
	// Si el otro nodo no contesta: no aplica.
	MPedidos     = 4
	cuerpoV1     = "j10-v1"
	cuerpoV2     = "j10-v2"
	cuerpoAtaque = "j10-ataque"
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

// Correr levanta la topología, publica en el origen y comprueba en logs/
// el miss, la versión nueva, el DELETE y el 405 del borde.
//
// Entra: raíz del módulo, carpeta de binarios, ruta del JSON y el recurso.
// Sale: nil si publicar no pasó por la caché y el borde no modificó el
// archivo.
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
		return fmt.Errorf("cifrado=true: F2-J10 pide cifrado=false")
	}
	if len(cfg.Bordes) == 0 {
		return fmt.Errorf("hace falta al menos un borde")
	}
	contenido := cfg.Contenido
	if !filepath.IsAbs(contenido) {
		contenido = filepath.Join(raiz, contenido)
	}
	if err := os.MkdirAll(contenido, 0o755); err != nil {
		return err
	}
	// El archivo de esta corrida no tiene que estar de antes: el primer
	// PUT es el alta. Si quedó de una corrida cortada, se saca ahora.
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

	httpCli := clienteHTTP(cfg.Plazo())
	origenURL := "http://" + cfg.OrigenHTTP + "/" + op.Recurso
	bordeURL := "http://" + cfg.Bordes[0].Direccion + "/" + op.Recurso

	v1, avisados1, err := publicarPUT(httpCli, origenURL, []byte(cuerpoV1))
	if err != nil {
		return fmt.Errorf("PUT nuevo: %w", err)
	}
	if err := avisaronTodos(cfg, avisados1); err != nil {
		return fmt.Errorf("PUT nuevo: %w", err)
	}
	fmt.Fprintf(op.Salida, "put nuevo version=%d bordes=%s\n", v1, avisados1)
	if err := pedirCliente(sis, raiz, binDir, ruta, op.Recurso, 1+MPedidos, op.Plazo, op.Salida); err != nil {
		return err
	}

	v2, avisados2, err := publicarPUT(httpCli, origenURL, []byte(cuerpoV2))
	if err != nil {
		return fmt.Errorf("PUT nuevo contenido: %w", err)
	}
	if v2 <= v1 {
		return fmt.Errorf("el segundo PUT tenía que subir la versión: %d → %d", v1, v2)
	}
	if err := avisaronTodos(cfg, avisados2); err != nil {
		return fmt.Errorf("PUT nuevo contenido: %w", err)
	}
	fmt.Fprintf(op.Salida, "put reemplazo version=%d bordes=%s\n", v2, avisados2)
	if err := pedirCliente(sis, raiz, binDir, ruta, op.Recurso, 1+MPedidos, op.Plazo, op.Salida); err != nil {
		return err
	}

	if err := rechazaEnBorde(httpCli, bordeURL, []byte(cuerpoAtaque)); err != nil {
		return err
	}
	enDisco, err := os.ReadFile(filepath.Join(contenido, op.Recurso))
	if err != nil {
		return fmt.Errorf("tras el 405 el origen tenía que seguir teniendo %s: %w", op.Recurso, err)
	}
	if string(enDisco) != cuerpoV2 {
		return fmt.Errorf("el PUT al borde modificó el archivo: %q", enDisco)
	}
	fmt.Fprintf(op.Salida, "borde put=405 delete=405 archivo=%s\n", cuerpoV2)

	vDel, avisadosDel, err := publicarDELETE(httpCli, origenURL)
	if err != nil {
		return fmt.Errorf("DELETE: %w", err)
	}
	if err := avisaronTodos(cfg, avisadosDel); err != nil {
		return fmt.Errorf("DELETE: %w", err)
	}
	fmt.Fprintf(op.Salida, "delete version=%d bordes=%s\n", vDel, avisadosDel)
	if err := pedirCliente(sis, raiz, binDir, ruta, op.Recurso, 1+MPedidos, op.Plazo, op.Salida); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(contenido, op.Recurso)); !os.IsNotExist(err) {
		return fmt.Errorf("tras el DELETE el origen todavía tiene %s", op.Recurso)
	}

	if err := comprobar(logs, cfg, op.Recurso, v1, v2, sis.pids()); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "j10 recurso=%s version_nueva=%d version_reemplazo=%d cifrado=%v fuente=%s\n",
		op.Recurso, v1, v2, cfg.Cifrado, cfg.Bordes[0].Nombre)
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

func pedirCliente(sis *vivos, raiz, binDir, ruta, recurso string, veces int, plazo time.Duration, salida io.Writer) error {
	args := []string{"-config", ruta, "-nombre", NombreCliente}
	for i := 0; i < veces; i++ {
		args = append(args, recurso)
	}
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

// clienteHTTP: un intento, con plazo, sin proxy y sin redirección.
// Quien publica habla con origen_http; no usa el cliente por defecto.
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

func publicarDELETE(c *http.Client, url string) (int, string, error) {
	req, err := http.NewRequest(http.MethodDelete, url, nil)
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
		return 0, "", fmt.Errorf("DELETE %s: estado %d", url, resp.StatusCode)
	}
	var version int
	if _, err := fmt.Sscanf(resp.Header.Get(protocolo.CabVersion), "%d", &version); err != nil || version < 1 {
		return 0, "", fmt.Errorf("DELETE %s: falta X-Version", url)
	}
	return version, resp.Header.Get(protocolo.CabBordes), nil
}

func rechazaEnBorde(c *http.Client, url string, cuerpo []byte) error {
	put, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(cuerpo))
	if err != nil {
		return err
	}
	resp, err := c.Do(put)
	if err != nil {
		return fmt.Errorf("PUT al borde: %w", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		return fmt.Errorf("PUT al borde: estado %d; se esperaba 405", resp.StatusCode)
	}
	del, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	resp, err = c.Do(del)
	if err != nil {
		return fmt.Errorf("DELETE al borde: %w", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		return fmt.Errorf("DELETE al borde: estado %d; se esperaba 405", resp.StatusCode)
	}
	return nil
}

func avisaronTodos(cfg *config.Config, avisados string) error {
	for _, b := range cfg.Bordes {
		if !strings.Contains(avisados, b.Nombre) {
			return fmt.Errorf("el aviso no llegó a %s: X-Bordes-Avisados=%s", b.Nombre, avisados)
		}
	}
	return nil
}

func comprobar(logs string, cfg *config.Config, recurso string, v1, v2 int, pids []int) error {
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

	if strings.Count(oriTxt, " publica recurso="+recurso+" ") < 3 {
		return fmt.Errorf("el origen no anotó los dos PUT y el DELETE: %s", oriTxt)
	}
	if !strings.Contains(oriTxt, "metodo=PUT") || !strings.Contains(oriTxt, "metodo=DELETE") {
		return fmt.Errorf("el origen no anotó PUT y DELETE: %s", oriTxt)
	}

	if !strings.Contains(borTxt, " miss ") || !strings.Contains(borTxt, "causa=no_esta") {
		return fmt.Errorf("%s no anotó miss causa=no_esta del archivo nuevo: %s", borde.Nombre, borTxt)
	}
	if !strings.Contains(borTxt, " guarda ") {
		return fmt.Errorf("%s no anotó guarda: %s", borde.Nombre, borTxt)
	}
	if !strings.Contains(borTxt, "invalidacion_recibida") {
		return fmt.Errorf("%s no anotó invalidacion_recibida: %s", borde.Nombre, borTxt)
	}
	if !strings.Contains(borTxt, "causa=invalidada") {
		return fmt.Errorf("%s no anotó miss causa=invalidada: %s", borde.Nombre, borTxt)
	}
	if !strings.Contains(borTxt, fmt.Sprintf("version=%d", v2)) {
		return fmt.Errorf("%s no guardó la versión %d: %s", borde.Nombre, v2, borTxt)
	}
	if !strings.Contains(borTxt, " borra ") && !strings.Contains(borTxt, "file_doesnt_exist") {
		return fmt.Errorf("%s no dejó de servir la copia tras el DELETE: %s", borde.Nombre, borTxt)
	}

	respuestas := lineasCon(cliTxt, " respuesta ")
	quiere := 3 * (1 + MPedidos)
	if len(respuestas) != quiere {
		return fmt.Errorf("el cliente anotó %d respuestas; se esperaban %d", len(respuestas), quiere)
	}
	if !strings.Contains(respuestas[0], "resultado=miss") || !strings.Contains(respuestas[0], fmt.Sprintf("version=%d", v1)) {
		return fmt.Errorf("el GET del archivo nuevo tenía que ser miss version=%d: %s", v1, respuestas[0])
	}
	for i := 1; i <= MPedidos; i++ {
		if !strings.Contains(respuestas[i], "resultado=hit") || !strings.Contains(respuestas[i], fmt.Sprintf("version=%d", v1)) {
			return fmt.Errorf("el hit de la versión %d falló: %s", v1, respuestas[i])
		}
	}
	base := 1 + MPedidos
	if !strings.Contains(respuestas[base], "resultado=miss") || !strings.Contains(respuestas[base], fmt.Sprintf("version=%d", v2)) {
		return fmt.Errorf("el GET tras el reemplazo tenía que ser miss version=%d: %s", v2, respuestas[base])
	}
	for i := 1; i <= MPedidos; i++ {
		if !strings.Contains(respuestas[base+i], "resultado=hit") || !strings.Contains(respuestas[base+i], fmt.Sprintf("version=%d", v2)) {
			return fmt.Errorf("el hit de la versión %d falló: %s", v2, respuestas[base+i])
		}
	}
	base = 2 * (1 + MPedidos)
	for i := 0; i < 1+MPedidos; i++ {
		if !strings.Contains(respuestas[base+i], "resultado=file_doesnt_exist") {
			return fmt.Errorf("tras el DELETE el cliente tenía que ver file_doesnt_exist: %s", respuestas[base+i])
		}
	}
	for _, r := range respuestas {
		if !strings.Contains(r, "fuente="+borde.Nombre) {
			return fmt.Errorf("un GET no salió por %s: %s", borde.Nombre, r)
		}
	}

	for _, b := range cfg.Bordes {
		txt, err := os.ReadFile(filepath.Join(logs, b.Nombre+".log"))
		if err != nil {
			return err
		}
		if !strings.Contains(string(txt), "invalidacion_recibida") {
			return fmt.Errorf("%s no recibió el aviso: %s", b.Nombre, txt)
		}
		if !strings.Contains(string(txt), "direccion="+b.Direccion) {
			return fmt.Errorf("%s no anotó la dirección %s de la configuración", b.Nombre, b.Direccion)
		}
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
