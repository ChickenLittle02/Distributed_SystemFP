// Pruebas de la lista viva con directorios de verdad en puertos libres. El
// latido es de 100 ms y la concesión de 300.
package miembros

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

type banco struct {
	t    *testing.T
	cfg  *config.Config
	para []func()
	logs string
}

func montar(t *testing.T, n int) *banco {
	t.Helper()
	b := &banco{t: t, cfg: &config.Config{Latido: 0.1, Timeout: 1}, logs: t.TempDir()}
	registro.Configurar(b.logs)
	registro.Consola(nil)
	for i := 0; i < n; i++ {
		b.cfg.Directorios = append(b.cfg.Directorios, config.Directorio{Nombre: fmt.Sprintf("directorio-%d", i+1), Canal: "127.0.0.1:0"})
		b.para = append(b.para, nil)
		b.levantar(i)
	}
	return b
}

// levantar arranca el directorio i, vacío, en su dirección de siempre.
func (b *banco) levantar(i int) {
	b.t.Helper()
	l, err := transporte.Escuchar(b.cfg.Directorios[i].Canal, time.Second)
	if err != nil {
		b.t.Fatal(err)
	}
	if b.para[i] == nil { // la primera vez el puerto lo elige el sistema
		b.cfg.Directorios[i].Canal = l.Direccion()
	}
	fin := make(chan struct{})
	s := directorio.NuevoServidor(b.cfg.Directorios[i].Nombre, directorio.NuevaTabla(b.cfg.Concesion()))
	go s.Vigilar(fin)
	go protocolo.Servir(l, s.Handler())
	vivo := true
	b.para[i] = func() {
		if vivo {
			vivo = false
			close(fin)
			l.Cerrar()
		}
	}
	b.t.Cleanup(b.para[i])
}

// nodo late solo hasta que se llama a la función que devuelve.
func (b *banco) nodo(nombre, rol string, puerto int) (*Vista, func()) {
	b.t.Helper()
	yo := &directorio.Nodo{Rol: rol, Canal: fmt.Sprintf("127.0.0.1:%d", puerto)}
	if rol == config.RolBorde {
		yo.Direccion = fmt.Sprintf("127.0.0.1:%d", puerto+1000)
	}
	v := Nueva(nombre, b.cfg, yo)
	v.Latir()
	fin := make(chan struct{})
	hecho := make(chan struct{})
	go func() { v.Seguir(fin); close(hecho) }()
	vivo := true
	callar := func() {
		if vivo {
			vivo = false
			close(fin)
			<-hecho
		}
	}
	b.t.Cleanup(callar)
	return v, callar
}

func lista(v *Vista) string {
	var xs []string
	for _, b := range v.Bordes() {
		xs = append(xs, b.Nombre+"@"+b.Canal[strings.LastIndex(b.Canal, ":")+1:])
	}
	return strings.Join(xs, ",")
}

func (b *banco) esperar(v *Vista, quiere string, plazo time.Duration) {
	b.t.Helper()
	fin := time.Now().Add(plazo)
	for lista(v) != quiere {
		if time.Now().After(fin) {
			b.t.Fatalf("lista %q, se esperaba %q", lista(v), quiere)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Entra un borde que nadie tenía escrito, otro cambia de dirección y otro
// muere. El origen se entera de los tres sin reiniciar.
func TestAltaCambioDeDireccionYBaja(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			b := montar(t, 3)
			origen, _ := b.nodo("origen", config.RolPrimario, 9100)
			var quiere []string
			var callar func()
			for i := 1; i <= n; i++ {
				_, callar = b.nodo(fmt.Sprintf("borde-%d", i), config.RolBorde, 9100+i)
				quiere = append(quiere, fmt.Sprintf("borde-%d@%d", i, 9100+i))
			}
			b.esperar(origen, strings.Join(quiere, ","), time.Second)

			callar()
			_, callar = b.nodo(fmt.Sprintf("borde-%d", n), config.RolBorde, 9200)
			quiere[n-1] = fmt.Sprintf("borde-%d@9200", n)
			b.esperar(origen, strings.Join(quiere, ","), time.Second)

			callar()
			b.esperar(origen, strings.Join(quiere[:n-1], ","), 2*time.Second)
			log, _ := os.ReadFile(filepath.Join(b.logs, "directorio-1.log"))
			if !strings.Contains(string(log), fmt.Sprintf("nodo_retirado nodo=borde-%d", n)) {
				t.Fatalf("falta nodo_retirado:\n%s", log)
			}
		})
	}
}

// Con dos directorios caídos sigue entrando gente. Con los tres, vale la
// última lista. Si vuelven vacíos, nadie desaparece mientras se llenan.
func TestCaidaDeDirectorios(t *testing.T) {
	b := montar(t, 3)
	origen, _ := b.nodo("origen", config.RolPrimario, 9100)
	_, callar1 := b.nodo("borde-1", config.RolBorde, 9101)
	b.para[0]()
	b.para[1]()
	b.nodo("borde-2", config.RolBorde, 9102)
	b.esperar(origen, "borde-1@9101,borde-2@9102", time.Second)

	b.para[2]()
	time.Sleep(2 * b.cfg.Concesion())
	if got := lista(origen); got != "borde-1@9101,borde-2@9102" {
		t.Fatalf("sin directorios: %s", got)
	}

	callar1() // muere mientras no hay directorios
	for i := range b.para {
		b.levantar(i)
	}
	origen.Latir()
	if got := lista(origen); !strings.Contains(got, "borde-2@9102") {
		t.Fatalf("un directorio recién arrancado vació la lista: %q", got)
	}
	b.esperar(origen, "borde-2@9102", 2*time.Second)
	log, _ := os.ReadFile(filepath.Join(b.logs, "origen.log"))
	if n := strings.Count(string(log), "directorio_no_responde destino=directorio-1"); n != 1 {
		t.Fatalf("directorio_no_responde salió %d veces:\n%s", n, log)
	}
}

// Del primario se recuerda la última dirección aunque el directorio lo
// retire; si vuelve en otra, se usa la nueva.
func TestSeRecuerdaLaDireccionDelPrimario(t *testing.T) {
	b := montar(t, 2)
	borde, _ := b.nodo("borde-1", config.RolBorde, 9101)
	if got := borde.Canal(config.RolPrimario); got != "" {
		t.Fatalf("sin primario: %q", got)
	}
	testigo, callarTestigo := b.nodo("borde-2", config.RolBorde, 9102)
	_, callar := b.nodo("origen", config.RolPrimario, 9100)
	borde.Latir()
	callar()
	callarTestigo()
	_ = testigo
	b.esperar(borde, "borde-1@9101", 2*time.Second) // ya pasó una concesión
	if got := borde.Canal(config.RolPrimario); got != "127.0.0.1:9100" {
		t.Fatalf("primario retirado: %q", got)
	}
	b.nodo("origen", config.RolPrimario, 9300)
	borde.Latir()
	if got := borde.Canal(config.RolPrimario); got != "127.0.0.1:9300" {
		t.Fatalf("primario de vuelta: %q", got)
	}
}

// Un directorio que acepta y calla no frena al que sí contesta más de
// medio latido.
func TestDirectorioColgado(t *testing.T) {
	b := montar(t, 1)
	l, err := transporte.Escuchar("127.0.0.1:0", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Cerrar() })
	go protocolo.Servir(l, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { time.Sleep(time.Second) }))
	b.cfg.Directorios = append(b.cfg.Directorios, config.Directorio{Nombre: "colgado", Canal: l.Direccion()})
	b.cfg.Latido = 0.4
	inicio := time.Now()
	v := Nueva("borde-1", b.cfg, &directorio.Nodo{Rol: config.RolBorde, Direccion: "127.0.0.1:9001", Canal: "127.0.0.1:9101"})
	if n := v.Latir(); n != 1 || lista(v) != "borde-1@9101" {
		t.Fatalf("contestaron %d, lista %q", n, lista(v))
	}
	if d := time.Since(inicio); d > 350*time.Millisecond {
		t.Fatalf("la ronda tardó %s", d)
	}
}

// Quien escucha en 0.0.0.0 anuncia la IP con la que llega al directorio.
func TestAnunciaSuIPReal(t *testing.T) {
	b := montar(t, 1)
	v := Nueva("borde-1", b.cfg, &directorio.Nodo{Rol: config.RolBorde, Direccion: "0.0.0.0:9001", Canal: "0.0.0.0:9101"})
	v.Latir()
	bs := v.Bordes()
	if len(bs) != 1 || bs[0].Canal != net.JoinHostPort("127.0.0.1", "9101") || bs[0].Direccion != "127.0.0.1:9001" {
		t.Fatalf("anunció %+v", bs)
	}
	t.Setenv("P20_ESCUCHA", "0.0.0.0")
	w := Nueva("borde-2", b.cfg, &directorio.Nodo{Rol: config.RolBorde, Direccion: "10.9.9.9:9002", Canal: "10.9.9.9:9102"})
	w.Latir()
	if bs := w.Bordes(); len(bs) != 2 || bs[1].Canal != "127.0.0.1:9102" {
		t.Fatalf("en contenedor anunció %+v", bs)
	}
}

// Otro proceso toma el nombre con una encarnación mayor: el viejo lo anota
// una sola vez y la lista da la dirección del nuevo.
func TestElDesplazadoLoAnota(t *testing.T) {
	b := montar(t, 2)
	viejo, _ := b.nodo("borde-1", config.RolBorde, 9101)
	b.nodo("borde-1", config.RolBorde, 9201)
	viejo.Latir()
	viejo.Latir()
	if got := lista(viejo); got != "borde-1@9201" {
		t.Fatalf("lista del viejo: %s", got)
	}
	log, _ := os.ReadFile(filepath.Join(b.logs, "borde-1.log"))
	if n := strings.Count(string(log), "latido_rechazado destino=directorio-1"); n != 1 {
		t.Fatalf("latido_rechazado salió %d veces:\n%s", n, log)
	}
}
