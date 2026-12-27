// Package arranque levanta la topología nativa de la fase 2 (F2-J12).
//
// Responsabilidad: leer N (largo de la lista de bordes) y M (clientes) de
// la configuración, armar un proceso por nodo y esperar a que cada uno
// anote `listo`. El origen, cada borde y cada cliente son procesos
// separados: no hay memoria compartida. La lista de bordes de este
// arranque es la misma que recorren la invalidación (F2-S06) y, cuando
// exista, el DNS (F2-S19).
//
// No hace: no pide archivos (eso es F2-J02 y F2-J13), no arranca el
// respaldo (F2-J16), no implementa el DNS y no deja escrito que la red
// es de dos bordes y un cliente.
package arranque

import (
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen"
)

// Nodo es un proceso de la topología.
//
// Entra: no aplica; lo arma Plan.
// Sale: nombre del historial, binario, argumentos y direcciones que
// tienen que aceptar una conexión cuando el nodo ya escucha.
// Si el otro nodo no contesta: no aplica; este tipo no llama a nadie.
type Nodo struct {
	Nombre   string
	Bin      string
	Args     []string
	Escuchas []string
}

// Sistema es la topología ya levantada.
//
// Entra: no aplica; lo arma Arrancar.
// Sale: N, M, la lista de nodos y Parar.
// Si el otro nodo no contesta: Arrancar falla si un `listo` no llega.
type Sistema struct {
	N     int
	M     int
	Nodos []Nodo
	cmds  []*exec.Cmd
}

// Plan arma la lista de procesos a partir de la configuración.
//
// Entra: la configuración ya cargada y la ruta del JSON (se la pasa a
// cada hijo en -config).
// Sale: los directorios si los hay, un origen, la intermedia si jerarquia, un proceso por cada
// borde de la lista, y M clientes (`cliente-1` … `cliente-M`).
// Si el otro nodo no contesta: no aplica. Error si M < 1: sin clientes
// no hay topología de esta entrega.
func Plan(cfg *config.Config, rutaConfig string) ([]Nodo, error) {
	if cfg.Clientes < 1 {
		return nil, fmt.Errorf("clientes tiene que ser al menos 1; la configuración dice %d", cfg.Clientes)
	}
	var nodos []Nodo
	for _, d := range cfg.Directorios {
		nodos = append(nodos, Nodo{
			Nombre:   d.Nombre,
			Bin:      "directorio",
			Args:     []string{"-config", rutaConfig, "-nombre", d.Nombre},
			Escuchas: []string{d.Canal},
		})
	}
	nodos = append(nodos, Nodo{
		Nombre:   origen.Nombre,
		Bin:      "origen",
		Args:     []string{"-config", rutaConfig, "-rol", origen.RolPrimario},
		Escuchas: []string{cfg.OrigenHTTP, cfg.OrigenCanal},
	})
	if cfg.Jerarquia {
		nodos = append(nodos, Nodo{
			Nombre:   cfg.Intermedia.Nombre,
			Bin:      "borde",
			Args:     []string{"-config", rutaConfig, "-nombre", cfg.Intermedia.Nombre},
			Escuchas: []string{cfg.Intermedia.Canal},
		})
	}
	for _, b := range cfg.Bordes {
		nodos = append(nodos, Nodo{
			Nombre:   b.Nombre,
			Bin:      "borde",
			Args:     []string{"-config", rutaConfig, "-nombre", b.Nombre},
			Escuchas: []string{b.Direccion, b.Canal},
		})
	}
	for i := 1; i <= cfg.Clientes; i++ {
		nombre := fmt.Sprintf("cliente-%d", i)
		nodos = append(nodos, Nodo{
			Nombre: nombre,
			Bin:    "cliente",
			Args:   []string{"-config", rutaConfig, "-nombre", nombre, "-esperar"},
		})
	}
	return nodos, nil
}

// Raiz es la carpeta del módulo: desde dir hacia arriba hasta go.mod.
//
// Entra: una carpeta de partida (vacía usa el directorio de trabajo).
// Sale: la ruta absoluta de la raíz.
// Si el otro nodo no contesta: no aplica.
func Raiz(dir string) (string, error) {
	if dir == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return "", err
		}
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		padre := filepath.Dir(dir)
		if padre == dir {
			return "", fmt.Errorf("no está go.mod desde %s", dir)
		}
		dir = padre
	}
}

// Compilar deja origen, borde, cliente y directorio en binDir.
//
// Entra: la raíz del módulo y la carpeta de destino.
// Sale: los cuatro binarios, o el error de `go build`.
// Si el otro nodo no contesta: no aplica.
func Compilar(raiz, binDir string) error {
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return err
	}
	for _, bin := range []string{"origen", "borde", "cliente", "directorio"} {
		cmd := exec.Command("go", "build", "-o", filepath.Join(binDir, bin), "./fase2/cmd/"+bin)
		cmd.Dir = raiz
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("compilar %s: %w", bin, err)
		}
	}
	return nil
}

// Opciones de Arrancar.
//
// Entra: no aplica.
// Sale: no aplica.
// Si el otro nodo no contesta: no aplica.
type Opciones struct {
	Raiz   string
	BinDir string
	Config string
	Plazo  time.Duration
	Salida io.Writer
}

// Arrancar compila si hace falta, lanza cada nodo en su proceso y espera
// el `listo` de cada uno. El orden es origen, intermedia si hay,
// bordes y clientes: el borde reconcilia con `siguiente` al arrancar.
//
// Entra: opciones con raíz, carpeta de binarios, ruta del JSON y plazo
// de espera de cada `listo`.
// Sale: el sistema vivo. Hay que llamar a Parar.
// Si el otro nodo no contesta: si un proceso no anota `listo` o no
// acepta conexión, Arrancar para lo ya levantado y devuelve error.
func Arrancar(op Opciones) (*Sistema, error) {
	if op.Plazo <= 0 {
		op.Plazo = 15 * time.Second
	}
	if op.Salida == nil {
		op.Salida = os.Stdout
	}
	raiz := op.Raiz
	if raiz == "" {
		var err error
		raiz, err = Raiz("")
		if err != nil {
			return nil, err
		}
	}
	rutaConfig := op.Config
	if rutaConfig == "" {
		rutaConfig = "fase2/config.json"
	}
	if !filepath.IsAbs(rutaConfig) {
		rutaConfig = filepath.Join(raiz, rutaConfig)
	}
	cfg, err := config.Cargar(rutaConfig)
	if err != nil {
		return nil, err
	}
	nodos, err := Plan(cfg, rutaConfig)
	if err != nil {
		return nil, err
	}
	binDir := op.BinDir
	if binDir == "" {
		binDir = filepath.Join(raiz, "fase2", "bin")
	}
	if err := Compilar(raiz, binDir); err != nil {
		return nil, err
	}
	logs := cfg.Logs
	if !filepath.IsAbs(logs) {
		logs = filepath.Join(raiz, logs)
	}
	if err := os.MkdirAll(logs, 0o755); err != nil {
		return nil, err
	}

	sis := &Sistema{N: len(cfg.Bordes), M: cfg.Clientes, Nodos: nodos}
	for _, n := range nodos {
		_ = os.Remove(filepath.Join(logs, n.Nombre+".log"))
		cmd := exec.Command(filepath.Join(binDir, n.Bin), n.Args...)
		cmd.Dir = raiz
		cmd.Stdout = op.Salida
		cmd.Stderr = op.Salida
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := cmd.Start(); err != nil {
			sis.Parar()
			return nil, fmt.Errorf("arrancar %s: %w", n.Nombre, err)
		}
		sis.cmds = append(sis.cmds, cmd)
		rutaLog := filepath.Join(logs, n.Nombre+".log")
		if err := esperarListo(rutaLog, op.Plazo); err != nil {
			sis.Parar()
			extra, _ := os.ReadFile(rutaLog)
			return nil, fmt.Errorf("%s: %w; log=%q", n.Nombre, err, extra)
		}
		for _, dir := range n.Escuchas {
			if err := esperarEscucha(dir, op.Plazo); err != nil {
				sis.Parar()
				return nil, fmt.Errorf("%s no escucha en %s: %w", n.Nombre, dir, err)
			}
		}
		fmt.Fprintf(op.Salida, "%s listo\n", n.Nombre)
	}
	fmt.Fprintf(op.Salida, "topologia origen=1 bordes=%d clientes=%d cifrado=%v\n", sis.N, sis.M, cfg.Cifrado)
	return sis, nil
}

// PararClientes para los M procesos cliente y deja origen y bordes.
//
// Entra: nada. Sale: nada.
// Si el otro nodo no contesta: si un cliente no sale, se le manda SIGKILL.
// Lo usa F2-J13: el arranque deja los clientes en -esperar; después cada
// uno pide contra la dirección de su borde.
func (s *Sistema) PararClientes() {
	if s == nil || s.M <= 0 || len(s.cmds) < s.M {
		return
	}
	corte := len(s.cmds) - s.M
	clientes := s.cmds[corte:]
	s.cmds = s.cmds[:corte]
	pararGrupo(clientes)
}

// Parar manda SIGTERM a cada hijo y espera a que salgan.
//
// Entra: nada. Sale: nada.
// Si el otro nodo no contesta: si un hijo no sale, se le manda SIGKILL.
func (s *Sistema) Parar() {
	if s == nil {
		return
	}
	pararGrupo(s.cmds)
	s.cmds = nil
}

func pararGrupo(cmds []*exec.Cmd) {
	for i := len(cmds) - 1; i >= 0; i-- {
		cmd := cmds[i]
		if cmd.Process == nil {
			continue
		}
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
	hecho := make(chan struct{})
	go func() {
		for _, cmd := range cmds {
			_ = cmd.Wait()
		}
		close(hecho)
	}()
	select {
	case <-hecho:
	case <-time.After(3 * time.Second):
		for _, cmd := range cmds {
			if cmd.Process != nil {
				_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
				_ = cmd.Wait()
			}
		}
	}
}

// esperarListo espera a que el log de ese nodo tenga `arranque` y `listo`.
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

// esperarEscucha comprueba que alguien acepta TCP en esa IP literal.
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
