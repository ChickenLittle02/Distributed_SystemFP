// Package j13 corre las tres pautas con procesos separados (F2-J13).
//
// Responsabilidad: levantar la topología con el arranque de F2-J12 (N y
// M de la configuración). Parar los clientes en -esperar. Cada cliente
// pide contra la dirección de su borde. Pauta F2-S21: los N bordes piden
// al origen a la vez, cada uno un archivo distinto, y cada uno recibe el
// suyo. Pauta F2-R16: dos clientes van al mismo borde, piden archivos
// distintos a la vez y cada uno recibe el suyo. Después cada uno de los
// M clientes hace m=4 hit. La evidencia queda en logs/, un pedido_id por
// pedido, sin cruce de archivos. cifrado tiene que estar en false.
//
// No hace: no arranca el respaldo, no usa jerarquía, no parte el origen
// y no cifra.
package j13

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
)

const (
	// MPedidos es cuántos hit hace cada cliente al final.
	//
	// Entra: no aplica. Sale: 4.
	// Si el otro nodo no contesta: no aplica.
	MPedidos = 4
)

// RecursosPorDefecto son los tres apuntes de la corrida real.
//
// Entra: no aplica. Sale: apunte.txt, apunte-2.txt y apunte-3.txt.
// Si el otro nodo no contesta: no aplica.
var RecursosPorDefecto = []string{"apunte.txt", "apunte-2.txt", "apunte-3.txt"}

// Opciones de Correr.
//
// Entra: no aplica.
// Sale: no aplica.
// Si el otro nodo no contesta: no aplica.
type Opciones struct {
	Raiz     string
	BinDir   string
	Config   string
	Recursos []string
	Plazo    time.Duration
	Salida   io.Writer
}

type pedido struct {
	cliente string
	borde   string
	recurso string
	cuerpo  string
	id      string
	linea   string
}

// Correr levanta N bordes y M clientes, corre las dos pautas de pedidos
// a la vez y deja en logs/ un pedido_id por pedido.
//
// Entra: raíz del módulo, carpeta de binarios, ruta del JSON y recursos.
// Sale: nil si cada cliente recibió el archivo que pidió y el historial
// no cruza un pedido_id con el archivo de otro.
// Si el otro nodo no contesta: error, y se paran los hijos.
func Correr(op Opciones) error {
	if op.Plazo <= 0 {
		op.Plazo = 20 * time.Second
	}
	if op.Salida == nil {
		op.Salida = os.Stdout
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
		return fmt.Errorf("cifrado=true: F2-J13 pide cifrado=false")
	}
	if cfg.Jerarquia {
		return fmt.Errorf("jerarquia=true: F2-J13 corre plana")
	}
	n := len(cfg.Bordes)
	m := cfg.Clientes
	if n < 2 {
		return fmt.Errorf("hacen falta al menos dos bordes")
	}
	if m < 2 {
		return fmt.Errorf("hacen falta al menos dos clientes")
	}
	if m < n {
		return fmt.Errorf("hacen falta al menos tantos clientes como bordes: M=%d N=%d", m, n)
	}
	recursos := op.Recursos
	if len(recursos) == 0 {
		recursos = RecursosPorDefecto
	}
	if len(recursos) < n {
		return fmt.Errorf("hacen falta al menos %d archivos distintos", n)
	}
	contenido := cfg.Contenido
	if !filepath.IsAbs(contenido) {
		contenido = filepath.Join(raiz, contenido)
	}
	cuerpos := map[string]string{}
	for _, nombre := range recursos[:n] {
		b, err := os.ReadFile(filepath.Join(contenido, nombre))
		if err != nil {
			return fmt.Errorf("hace falta %s: %w", nombre, err)
		}
		cuerpos[nombre] = string(b)
	}
	if cuerpos[recursos[0]] == cuerpos[recursos[1]] {
		return fmt.Errorf("los dos primeros archivos tienen que ser distintos")
	}

	binDir := op.BinDir
	if binDir == "" {
		binDir = filepath.Join(raiz, "fase2", "bin")
	}
	sis, err := arranque.Arrancar(arranque.Opciones{
		Raiz:   raiz,
		BinDir: binDir,
		Config: ruta,
		Plazo:  op.Plazo,
		Salida: op.Salida,
	})
	if err != nil {
		return err
	}
	defer sis.Parar()
	fmt.Fprintf(op.Salida, "arranque N=%d M=%d\n", sis.N, sis.M)
	sis.PararClientes()

	logs := cfg.Logs
	if !filepath.IsAbs(logs) {
		logs = filepath.Join(raiz, logs)
	}

	// Pauta F2-S21: N clientes, cada uno a su borde, N archivos distintos, a la vez.
	pautaOrigen := make([]pedido, n)
	for i := 0; i < n; i++ {
		pautaOrigen[i] = pedido{
			cliente: fmt.Sprintf("cliente-%d", i+1),
			borde:   cfg.Bordes[i].Nombre,
			recurso: recursos[i],
			cuerpo:  cuerpos[recursos[i]],
		}
	}
	if err := pedirJuntos(raiz, binDir, ruta, pautaOrigen, op.Plazo, op.Salida); err != nil {
		return fmt.Errorf("pauta origen: %w", err)
	}

	// Pauta F2-R16: dos clientes al mismo borde, archivos distintos, a la vez.
	pautaBorde := []pedido{
		{cliente: "cliente-1", borde: cfg.Bordes[0].Nombre, recurso: recursos[0], cuerpo: cuerpos[recursos[0]]},
		{cliente: fmt.Sprintf("cliente-%d", m), borde: cfg.Bordes[0].Nombre, recurso: recursos[1], cuerpo: cuerpos[recursos[1]]},
	}
	if err := pedirJuntos(raiz, binDir, ruta, pautaBorde, op.Plazo, op.Salida); err != nil {
		return fmt.Errorf("pauta borde: %w", err)
	}

	// Cada uno de los M clientes hace m hit de su archivo, contra su borde.
	for v := 0; v < MPedidos; v++ {
		hits := make([]pedido, m)
		for i := 0; i < m; i++ {
			borde, recurso := asignar(cfg, i, m, recursos)
			hits[i] = pedido{
				cliente: fmt.Sprintf("cliente-%d", i+1),
				borde:   borde,
				recurso: recurso,
				cuerpo:  cuerpos[recurso],
			}
		}
		if err := pedirJuntos(raiz, binDir, ruta, hits, op.Plazo, op.Salida); err != nil {
			return fmt.Errorf("hit %d: %w", v+1, err)
		}
	}

	if err := comprobar(logs, cfg, pautaOrigen, pautaBorde); err != nil {
		return err
	}
	fmt.Fprintf(op.Salida, "j13 n=%d m=%d cifrado=%v pauta_origen=%s pauta_borde=%s,%s\n",
		n, m, cfg.Cifrado, ids(pautaOrigen), pautaBorde[0].id, pautaBorde[1].id)
	return nil
}

func asignar(cfg *config.Config, i, m int, recursos []string) (borde, recurso string) {
	if i == m-1 {
		return cfg.Bordes[0].Nombre, recursos[1]
	}
	if i < len(cfg.Bordes) {
		return cfg.Bordes[i].Nombre, recursos[i]
	}
	return cfg.Bordes[0].Nombre, recursos[0]
}

func pedirJuntos(raiz, binDir, ruta string, pedidos []pedido, plazo time.Duration, salida io.Writer) error {
	var wg sync.WaitGroup
	errs := make(chan error, len(pedidos))
	var mu sync.Mutex
	for i := range pedidos {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			linea, id, err := pedirUno(raiz, binDir, ruta, pedidos[i], plazo)
			if err != nil {
				errs <- err
				return
			}
			mu.Lock()
			pedidos[i].linea = linea
			pedidos[i].id = id
			mu.Unlock()
			fmt.Fprintln(salida, linea)
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			return err
		}
	}
	for _, p := range pedidos {
		if p.id == "" {
			return fmt.Errorf("%s no dejó pedido_id", p.cliente)
		}
		if !strings.Contains(p.linea, "fuente="+p.borde) {
			return fmt.Errorf("%s no habló con %s: %s", p.cliente, p.borde, p.linea)
		}
		if strings.Contains(p.linea, "resultado=rechaza") || strings.Contains(p.linea, "file_doesnt_exist") {
			return fmt.Errorf("%s no recibió el archivo: %s", p.cliente, p.linea)
		}
		if !strings.Contains(p.linea, fmt.Sprintf("bytes=%d", len(p.cuerpo))) {
			return fmt.Errorf("%s no recibió los bytes de %s: %s", p.cliente, p.recurso, p.linea)
		}
	}
	return nil
}

func pedirUno(raiz, binDir, ruta string, p pedido, plazo time.Duration) (string, string, error) {
	args := []string{"-config", ruta, "-nombre", p.cliente, "-borde", p.borde, p.recurso}
	cmd := exec.Command(filepath.Join(binDir, "cliente"), args...)
	cmd.Dir = raiz
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return "", "", fmt.Errorf("arrancar %s: %w", p.cliente, err)
	}
	hecho := make(chan error, 1)
	go func() { hecho <- cmd.Wait() }()
	select {
	case err := <-hecho:
		if err != nil {
			return "", "", fmt.Errorf("%s: %w; salida=%q", p.cliente, err, buf.String())
		}
	case <-time.After(plazo):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		return "", "", fmt.Errorf("%s no terminó a tiempo", p.cliente)
	}
	var linea string
	for _, l := range strings.Split(buf.String(), "\n") {
		if strings.Contains(l, " resultado=") {
			linea = strings.TrimSpace(l)
		}
	}
	campos := strings.Fields(linea)
	if len(campos) == 0 {
		return "", "", fmt.Errorf("%s no imprimió el pedido: %q", p.cliente, buf.String())
	}
	return linea, campos[0], nil
}

func ids(ps []pedido) string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.id
	}
	return strings.Join(out, ",")
}

func comprobar(logs string, cfg *config.Config, pautaOrigen, pautaBorde []pedido) error {
	vistos := map[string]string{}
	todos := append(append([]pedido{}, pautaOrigen...), pautaBorde...)
	for _, p := range todos {
		if prev, ok := vistos[p.id]; ok {
			return fmt.Errorf("pedido_id repetido %s (%s y %s)", p.id, prev, p.cliente)
		}
		vistos[p.id] = p.cliente
	}

	ori, err := os.ReadFile(filepath.Join(logs, "origen.log"))
	if err != nil {
		return err
	}
	oriTxt := string(ori)
	for _, p := range pautaOrigen {
		if !strings.Contains(oriTxt, "pedido="+p.id+" responde recurso="+p.recurso) {
			return fmt.Errorf("el origen no devolvió %s a %s: %s", p.recurso, p.id, oriTxt)
		}
		for _, otro := range pautaOrigen {
			if otro.recurso != p.recurso && strings.Contains(historialDe(oriTxt, p.id), "recurso="+otro.recurso) {
				return fmt.Errorf("el origen cruzó %s con %s", p.id, otro.recurso)
			}
		}
		cli, err := os.ReadFile(filepath.Join(logs, p.cliente+".log"))
		if err != nil {
			return err
		}
		if !strings.Contains(string(cli), "pedido="+p.id+" solicitud recurso="+p.recurso+" fuente="+p.borde) {
			return fmt.Errorf("%s no pidió %s a %s: %s", p.cliente, p.recurso, p.borde, cli)
		}
		b, err := os.ReadFile(filepath.Join(logs, p.borde+".log"))
		if err != nil {
			return err
		}
		h := historialDe(string(b), p.id)
		if !strings.Contains(h, "recurso="+p.recurso) {
			return fmt.Errorf("%s no anotó %s en %s: %s", p.borde, p.recurso, p.id, h)
		}
		for _, otro := range pautaOrigen {
			if otro.recurso != p.recurso && strings.Contains(h, "recurso="+otro.recurso) {
				return fmt.Errorf("%s cruzó %s con %s", p.borde, p.id, otro.recurso)
			}
		}
	}

	b1 := cfg.Bordes[0].Nombre
	logB1, err := os.ReadFile(filepath.Join(logs, b1+".log"))
	if err != nil {
		return err
	}
	for _, p := range pautaBorde {
		h := historialDe(string(logB1), p.id)
		if !strings.Contains(h, "recurso="+p.recurso) {
			return fmt.Errorf("%s no anotó %s en %s: %s", b1, p.recurso, p.id, h)
		}
		otro := pautaBorde[0].recurso
		if p.recurso == otro {
			otro = pautaBorde[1].recurso
		}
		if strings.Contains(h, "recurso="+otro) {
			return fmt.Errorf("%s cruzó %s con %s", b1, p.id, otro)
		}
		cli, err := os.ReadFile(filepath.Join(logs, p.cliente+".log"))
		if err != nil {
			return err
		}
		if !strings.Contains(string(cli), "pedido="+p.id+" solicitud recurso="+p.recurso+" fuente="+b1) {
			return fmt.Errorf("%s no pidió %s a %s: %s", p.cliente, p.recurso, b1, cli)
		}
	}
	return nil
}

func historialDe(log, pedido string) string {
	var b strings.Builder
	for _, linea := range strings.Split(log, "\n") {
		if strings.Contains(linea, "pedido="+pedido+" ") {
			b.WriteString(linea)
			b.WriteByte('\n')
		}
	}
	return b.String()
}
