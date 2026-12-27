// Pruebas de los tres fallos del 26 de diciembre: el cliente se iba antes
// de que el borde decidiera, un 404 del respaldo atrasado borraba la copia,
// y un 404 viejo borraba lo que otro pedido acababa de guardar.
package borde

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

func (o *origenFalso) borrar(nombre string, version int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.archivos, nombre)
	o.version[nombre] = version
}

// clientePara arma un cliente real con la misma configuración de plazos que
// los bordes, y las direcciones de esos bordes.
func clientePara(cfg config.Config, urls ...string) *cliente.Cliente {
	cfg.EvitarBorde = 10
	cfg.Bordes = nil
	for i, u := range urls {
		cfg.Bordes = append(cfg.Bordes, config.Borde{Nombre: fmt.Sprintf("borde-%d", i+1), Direccion: strings.TrimPrefix(u, "http://")})
	}
	return cliente.Nuevo("cliente", &cfg)
}

func exigirObsoleta(t *testing.T, c *cliente.Cliente, logs string, minimo, maximo time.Duration) {
	t.Helper()
	inicio := time.Now()
	r := c.Pedir("apunte.txt", "c1")
	tardo := time.Since(inicio)
	if r.Resultado != protocolo.SirveObsoleta {
		t.Fatalf("resultado %s en %s, se esperaba sirve_obsoleta", r.Resultado, tardo)
	}
	if tardo < minimo || tardo > maximo {
		t.Fatalf("tardó %s, se esperaba entre %s y %s", tardo, minimo, maximo)
	}
	if log := logDeNodo(t, &banco{logs: logs}, "cliente"); strings.Contains(log, "timeout") {
		t.Fatalf("el cliente se fue antes de la respuesta:\n%s", log)
	}
}

// Origen colgado y copia vencida: el cliente recibe sirve_obsoleta del
// primer borde, después de un intento.
func TestClienteEsperaSirveObsoletaConOrigenColgado(t *testing.T) {
	plazo := 600 * time.Millisecond
	b := montar(t, plazo)
	b.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, b.url+"/apunte.txt", "p1")
	b.avanzar(40 * time.Second)
	callarOrigen(t, b.orig)
	exigirObsoleta(t, clientePara(*b.borde.cfg, b.url, b.url), b.logs, plazo, plazo+plazo/4)
}

// Primario y respaldo colgados: son dos intentos, y el cliente los espera.
func TestClienteEsperaDosIntentosConRespaldoColgado(t *testing.T) {
	plazo := 600 * time.Millisecond
	br := montarConRespaldo(t, plazo)
	br.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, br.url+"/apunte.txt", "p1")
	br.avanzar(40 * time.Second)
	callarOrigen(t, br.orig)
	callarOrigen(t, br.resp)
	exigirObsoleta(t, clientePara(*br.borde.cfg, br.url, br.url), br.logs, 2*plazo, 2*plazo+plazo/4)
}

// Con intermedia, el borde la espera a ella y el cliente al borde. El
// plazo del oyente de la intermedia es el mismo que ella gasta esperando:
// sin renovarlo, su respuesta no saldría.
func TestClienteEsperaSirveObsoletaConIntermedia(t *testing.T) {
	for _, n := range nClientes {
		t.Run(fmt.Sprintf("%d", n), func(t *testing.T) {
			plazo := 2 * time.Second // el del oyente en montarJerarquia
			j := montarJerarquia(t, n, plazo, true)
			j.orig.poner("apunte.txt", []byte("hola"), 1)
			for i, b := range j.bordes {
				b.cfg.Intermedia.Canal = j.canalInter
				pedir(t, j.urls[i]+"/apunte.txt", fmt.Sprintf("p%d", i+1))
			}
			j.avanzarReloj(40 * time.Second)
			callarOrigen(t, j.orig)
			cfg := *j.bordes[0].cfg
			cfg.Jerarquia = true
			exigirObsoleta(t, clientePara(cfg, j.urls...), j.logs, plazo, plazo+plazo/2)
		})
	}
}

// El respaldo no conoce el archivo. No prueba que se haya borrado: la copia
// vencida se sirve y sigue ahí para el pedido siguiente.
func TestRespaldoVacioNoBorraLaCopia(t *testing.T) {
	br := montarConRespaldo(t, 300*time.Millisecond)
	br.orig.poner("apunte.txt", []byte("hola"), 1)
	pedir(t, br.url+"/apunte.txt", "p1")
	br.lOrig.Cerrar()
	br.avanzar(40 * time.Second)
	for m := 0; m < mPedidos; m++ {
		r, cuerpo := pedir(t, br.url+"/apunte.txt", fmt.Sprintf("s%d", m+1))
		if r.Header.Get(protocolo.CabResultado) != protocolo.SirveObsoleta || string(cuerpo) != "hola" {
			t.Fatalf("pedido %d: %s %q", m+1, r.Header.Get(protocolo.CabResultado), cuerpo)
		}
	}
	r, _ := pedir(t, br.url+"/otro.txt", "o1")
	if r.StatusCode != http.StatusServiceUnavailable || r.Header.Get(protocolo.CabResultado) != protocolo.Rechaza {
		t.Fatalf("sin copia: %d %s", r.StatusCode, r.Header.Get(protocolo.CabResultado))
	}
	log := logDe(t, br.banco)
	if !strings.Contains(log, "pedido=s1 respaldo_no_confirma recurso=apunte.txt version=0 version_conocida=1") {
		t.Fatalf("falta respaldo_no_confirma:\n%s", log)
	}
	if strings.Contains(log, "guarda_ausencia") || strings.Contains(log, " borra ") {
		t.Fatalf("no tenía que borrar ni recordar la ausencia:\n%s", log)
	}
}

// El respaldo dice en qué versión se borró. Mayor o igual que la conocida:
// es un borrado de verdad. Menor: va atrasado.
func TestBorradoDelRespaldoCuentaSegunSuVersion(t *testing.T) {
	for _, c := range []struct {
		copia, borrado int
		quiere         string
	}{{1, 2, protocolo.FileDoesntExist}, {3, 2, protocolo.SirveObsoleta}} {
		t.Run(fmt.Sprintf("copia%d_borrado%d", c.copia, c.borrado), func(t *testing.T) {
			br := montarConRespaldo(t, 300*time.Millisecond)
			br.orig.poner("apunte.txt", []byte("hola"), c.copia)
			br.resp.borrar("apunte.txt", c.borrado)
			pedir(t, br.url+"/apunte.txt", "p1")
			br.lOrig.Cerrar()
			br.avanzar(40 * time.Second)
			r, _ := pedir(t, br.url+"/apunte.txt", "p2")
			if got := r.Header.Get(protocolo.CabResultado); got != c.quiere {
				t.Fatalf("%s, se esperaba %s", got, c.quiere)
			}
			if r.StatusCode == http.StatusNotFound && r.Header.Get(protocolo.CabVersion) != "" {
				t.Fatal("la versión del borrado no va al lector")
			}
		})
	}
}

// Al rearrancar con volumen y el primario muerto, un respaldo que no
// conoce el archivo, o que tiene una versión menor, no tira lo cargado.
func TestReconciliarNoTiraPorRespaldoAtrasado(t *testing.T) {
	n := montarVolumen(t, 300*time.Millisecond, true)
	n.orig.poner("a.txt", []byte("aa"), 1)
	n.orig.poner("b.txt", []byte("b2"), 2)
	pedir(t, n.url+"/a.txt", "p1")
	pedir(t, n.url+"/b.txt", "p2")
	resp := nuevoOrigen()
	resp.poner("b.txt", []byte("b1"), 1)
	l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Cerrar() })
	go protocolo.Servir(l, resp)
	n.cfg.Respaldo = l.Direccion()
	n.oyente.Cerrar()
	n.rearrancar(t)
	for nombre, quiere := range map[string]string{"a.txt": "aa", "b.txt": "b2"} {
		r, cuerpo := pedir(t, n.url+"/"+nombre, "h-"+nombre)
		if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != quiere {
			t.Fatalf("%s: %s %q", nombre, r.Header.Get(protocolo.CabResultado), cuerpo)
		}
	}
}

// p1 pide algo que aún no existe y su 404 queda en camino. Llega el aviso
// de v1, p2 baja y guarda v1, y entonces llega el 404 de p1: no borra v1.
func Test404ViejoNoBorraLaCopiaNueva(t *testing.T) {
	b := montar(t, 2*time.Second)
	entro, soltar := frenarOrigen(t, b, "apunte.txt")
	fin := make(chan string, 1)
	go func() {
		_, resultado, _, err := pedirPlazo(b.url+"/apunte.txt", "p1", 3*time.Second)
		if err != nil {
			resultado = err.Error()
		}
		fin <- resultado
	}()
	<-entro
	b.orig.mu.Lock()
	b.orig.frenar = "" // solo p1 sigue retenido
	b.orig.mu.Unlock()
	b.orig.poner("apunte.txt", []byte("uno"), 1)
	avisar(t, b, "apunte.txt", "put1", "1", false)
	if r, cuerpo := pedir(t, b.url+"/apunte.txt", "p2"); r.Header.Get(protocolo.CabResultado) != protocolo.Miss || string(cuerpo) != "uno" {
		t.Fatalf("p2: %s %q", r.Header.Get(protocolo.CabResultado), cuerpo)
	}
	soltar()
	if got := <-fin; got != protocolo.FileDoesntExist {
		t.Fatalf("p1: %s", got)
	}
	for _, p := range []string{"p3", "p4"} {
		r, cuerpo := pedir(t, b.url+"/apunte.txt", p)
		if r.Header.Get(protocolo.CabResultado) != protocolo.Hit || string(cuerpo) != "uno" {
			t.Fatalf("%s: %s %q", p, r.Header.Get(protocolo.CabResultado), cuerpo)
		}
	}
	if b.orig.cuantos() != 2 {
		t.Fatalf("el origen vio %d GET, se esperaban 2", b.orig.cuantos())
	}
	if log := logDe(t, b); !strings.Contains(log, "pedido=p1 no_guarda recurso=apunte.txt causa=aviso_en_vuelo") {
		t.Fatalf("falta no_guarda de p1:\n%s", log)
	}
}
