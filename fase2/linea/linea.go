// Package linea es el primer intercambio entre dos procesos (F2-J01).
//
// Responsabilidad: un proceso escucha en la dirección de la configuración,
// el otro le manda una línea por fase2/transporte, y los dos anotan esa
// misma línea en logs/. cifrado tiene que estar en false. Las direcciones
// salen del JSON: es el arranque estático, sin descubrimiento.
//
// No hace: no habla HTTP, no pide archivos, no decide caché y no cifra.
// El miss y el hit con origen, borde y cliente son F2-J02.
package linea

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Nombres fijos de la corrida F2-J01.
//
// Entra: no aplica. Sale: los dos nodos del historial, el pedido_id y la
// línea por defecto.
// Si el otro nodo no contesta: no aplica; son constantes.
const (
	// NombreEscucha es el nodo que espera la línea (logs/j01-escucha.log).
	NombreEscucha = "j01-escucha"
	// NombreEnvia es el nodo que manda la línea (logs/j01-envia.log).
	NombreEnvia = "j01-envia"
	// Pedido es el pedido_id de esta corrida en el historial.
	Pedido = "j01"
	// TextoPorDefecto es la línea que se manda si no se da otra.
	TextoPorDefecto = "hola-j01"
)

// EscucharYAnotar abre origen_canal, recibe una línea y la anota.
//
// Entra: la configuración (dirección, plazo, carpeta de logs, cifrado).
// Sale: nil si recibió la línea, la anotó y contestó.
// Si el otro nodo no contesta: timeout o nodo_caido; se anota y se
// devuelve el error. No se reintenta.
func EscucharYAnotar(cfg *config.Config) error {
	registro.Configurar(cfg.Logs)
	dir := config.DireccionEscucha(cfg.OrigenCanal)
	oyente, err := transporte.Escuchar(dir, cfg.Plazo())
	if err != nil {
		return err
	}
	defer oyente.Cerrar()
	registro.Registrar(NombreEscucha, "arranque", "listo",
		registro.D("cifrado", cfg.Cifrado),
		registro.D("escucha", oyente.Direccion()),
		registro.D("origen_canal", cfg.OrigenCanal))
	c, err := oyente.Aceptar()
	if err != nil {
		return err
	}
	defer c.Cerrar()
	msg, err := c.Recibir()
	if err != nil {
		anotarFallo(NombreEscucha, cfg.OrigenCanal, err)
		return err
	}
	texto := string(msg)
	registro.Registrar(NombreEscucha, Pedido, "recibe",
		registro.D("linea", texto),
		registro.D("cifrado", cfg.Cifrado),
		registro.D("destino", cfg.OrigenCanal))
	if err := c.Enviar([]byte("recibido " + texto)); err != nil {
		anotarFallo(NombreEscucha, cfg.OrigenCanal, err)
		return err
	}
	return nil
}

// EnviarYAnotar marca origen_canal, manda la línea y la anota.
//
// Entra: la configuración y el texto. Texto vacío usa TextoPorDefecto.
// Sale: nil si mandó, anotó y recibió la respuesta.
// Si el otro nodo no contesta: timeout o nodo_caido; se anota y se
// devuelve el error. Un solo intento: no se vuelve a marcar.
func EnviarYAnotar(cfg *config.Config, texto string) error {
	if texto == "" {
		texto = TextoPorDefecto
	}
	registro.Configurar(cfg.Logs)
	registro.Registrar(NombreEnvia, "arranque", "listo",
		registro.D("cifrado", cfg.Cifrado),
		registro.D("destino", cfg.OrigenCanal))
	c, err := transporte.Marcar(cfg.OrigenCanal, cfg.Plazo())
	if err != nil {
		anotarFallo(NombreEnvia, cfg.OrigenCanal, err)
		return err
	}
	defer c.Cerrar()
	registro.Registrar(NombreEnvia, Pedido, "envia",
		registro.D("linea", texto),
		registro.D("cifrado", cfg.Cifrado),
		registro.D("destino", cfg.OrigenCanal))
	if err := c.Enviar([]byte(texto)); err != nil {
		anotarFallo(NombreEnvia, cfg.OrigenCanal, err)
		return err
	}
	resp, err := c.Recibir()
	if err != nil {
		anotarFallo(NombreEnvia, cfg.OrigenCanal, err)
		return err
	}
	registro.Registrar(NombreEnvia, Pedido, "recibe",
		registro.D("linea", string(resp)),
		registro.D("cifrado", cfg.Cifrado),
		registro.D("destino", cfg.OrigenCanal))
	return nil
}

// Opciones de Correr.
//
// Entra: no aplica.
// Sale: no aplica.
// Si el otro nodo no contesta: no aplica.
type Opciones struct {
	Raiz   string
	BinDir string
	Config string
	Texto  string
	Plazo  time.Duration
	Salida io.Writer
}

// Correr lanza los dos procesos, espera a que ambos anoten la línea y para.
//
// Entra: raíz del módulo, carpeta de binarios, ruta del JSON y el texto.
// Sale: nil si los dos logs tienen la misma línea y cifrado=false.
// Si el otro nodo no contesta: error, y se paran los hijos.
func Correr(op Opciones) error {
	if op.Plazo <= 0 {
		op.Plazo = 10 * time.Second
	}
	if op.Salida == nil {
		op.Salida = os.Stdout
	}
	if op.Texto == "" {
		op.Texto = TextoPorDefecto
	}
	raiz := op.Raiz
	if raiz == "" {
		var err error
		raiz, err = raizModulo("")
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
		return fmt.Errorf("cifrado=true: F2-J01 pide cifrado=false")
	}
	binDir := op.BinDir
	if binDir == "" {
		binDir = filepath.Join(raiz, "fase2", "bin")
	}
	if err := compilar(raiz, binDir); err != nil {
		return err
	}
	logs := cfg.Logs
	if !filepath.IsAbs(logs) {
		logs = filepath.Join(raiz, logs)
	}
	if err := os.MkdirAll(logs, 0o755); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(logs, NombreEscucha+".log"))
	_ = os.Remove(filepath.Join(logs, NombreEnvia+".log"))

	escucha := exec.Command(filepath.Join(binDir, "linea"), "-config", ruta, "-rol", "escucha")
	escucha.Dir = raiz
	escucha.Stdout = op.Salida
	escucha.Stderr = op.Salida
	escucha.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := escucha.Start(); err != nil {
		return err
	}
	defer parar(escucha)
	if err := esperarListo(filepath.Join(logs, NombreEscucha+".log"), op.Plazo); err != nil {
		return fmt.Errorf("%s: %w", NombreEscucha, err)
	}

	envia := exec.Command(filepath.Join(binDir, "linea"), "-config", ruta, "-rol", "envia", "-texto", op.Texto)
	envia.Dir = raiz
	envia.Stdout = op.Salida
	envia.Stderr = op.Salida
	envia.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := envia.Start(); err != nil {
		return err
	}
	defer parar(envia)

	if err := esperarFin(envia, op.Plazo); err != nil {
		return fmt.Errorf("%s: %w", NombreEnvia, err)
	}
	if err := esperarFin(escucha, op.Plazo); err != nil {
		return fmt.Errorf("%s: %w", NombreEscucha, err)
	}
	if err := comprobarLogs(logs, op.Texto, cfg.OrigenCanal); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "j01 linea=%s destino=%s cifrado=%v\n", op.Texto, cfg.OrigenCanal, cfg.Cifrado)
	return nil
}

func anotarFallo(nodo, destino string, err error) {
	clase := "nodo_caido"
	if f, ok := err.(*transporte.Fallo); ok {
		clase = string(f.Clase)
		destino = f.Destino
	}
	registro.Registrar(nodo, Pedido, clase, registro.D("destino", destino))
}

func comprobarLogs(logs, texto, destino string) error {
	for _, nombre := range []string{NombreEscucha, NombreEnvia} {
		b, err := os.ReadFile(filepath.Join(logs, nombre+".log"))
		if err != nil {
			return err
		}
		txt := string(b)
		if !strings.Contains(txt, "linea="+texto) {
			return fmt.Errorf("%s no anotó linea=%s", nombre, texto)
		}
		if !strings.Contains(txt, "cifrado=false") {
			return fmt.Errorf("%s no anotó cifrado=false", nombre)
		}
		if !strings.Contains(txt, "destino="+destino) && !strings.Contains(txt, "origen_canal="+destino) {
			return fmt.Errorf("%s no anotó la dirección %s de la configuración", nombre, destino)
		}
	}
	return nil
}

func esperarListo(ruta string, plazo time.Duration) error {
	fin := time.Now().Add(plazo)
	for time.Now().Before(fin) {
		b, err := os.ReadFile(ruta)
		if err == nil && strings.Contains(string(b), "pedido=arranque") && strings.Contains(string(b), " listo") {
			return nil
		}
		time.Sleep(40 * time.Millisecond)
	}
	return fmt.Errorf("no llegó listo en %s", ruta)
}

func esperarFin(cmd *exec.Cmd, plazo time.Duration) error {
	hecho := make(chan error, 1)
	go func() { hecho <- cmd.Wait() }()
	select {
	case err := <-hecho:
		return err
	case <-time.After(plazo):
		parar(cmd)
		return fmt.Errorf("no terminó a tiempo")
	}
}

func parar(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
}

func raizModulo(dir string) (string, error) {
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

func compilar(raiz, binDir string) error {
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-o", filepath.Join(binDir, "linea"), "./fase2/cmd/linea")
	cmd.Dir = raiz
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("compilar linea: %w", err)
	}
	return nil
}
