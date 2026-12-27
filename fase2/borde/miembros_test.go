// El borde y la intermedia toman las direcciones de la lista viva.
package borde

import (
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

type listaFalsa struct {
	mu     sync.Mutex
	canal  map[string]string
	bordes []config.Borde
}

func (l *listaFalsa) Bordes() []config.Borde {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.bordes
}

func (l *listaFalsa) Canal(rol string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.canal[rol]
}

func (l *listaFalsa) poner(rol, canal string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.canal[rol] = canal
}

func otroOrigen(t *testing.T) (*origenFalso, string) {
	t.Helper()
	o := nuevoOrigen()
	l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Cerrar() })
	go protocolo.Servir(l, o)
	return o, l.Direccion()
}

// Sin primario conocido es rechaza. Cuando aparece, se usa; si cambia de
// dirección, el pedido siguiente va a la nueva; y si muere, al respaldo que
// nadie escribió en la configuración.
func TestBordeSigueAlPrimarioYAlRespaldoVivos(t *testing.T) {
	b := montar(t, 300*time.Millisecond)
	viva := &listaFalsa{canal: map[string]string{}}
	b.borde.SeguirMiembros(viva, false)
	pide := func(nombre, quiere, cuerpo string) {
		t.Helper()
		r, c := pedir(t, b.url+"/"+nombre, "p-"+nombre)
		if r.Header.Get(protocolo.CabResultado) != quiere || string(c) != cuerpo {
			t.Fatalf("%s: %s %q", nombre, r.Header.Get(protocolo.CabResultado), c)
		}
	}
	pide("cero.txt", protocolo.Rechaza, "")
	if b.orig.cuantos() != 0 {
		t.Fatal("usó la dirección de la configuración")
	}
	viva.poner(config.RolPrimario, b.borde.cfg.OrigenCanal)
	b.orig.poner("uno.txt", []byte("1"), 1)
	pide("uno.txt", protocolo.Miss, "1")

	nuevo, dir := otroOrigen(t)
	nuevo.poner("dos.txt", []byte("2"), 1)
	viva.poner(config.RolPrimario, dir)
	pide("dos.txt", protocolo.Miss, "2")

	resp, dirResp := otroOrigen(t)
	resp.poner("tres.txt", []byte("3"), 1)
	viva.poner(config.RolPrimario, "127.0.0.1:1")
	viva.poner(config.RolRespaldo, dirResp)
	pide("tres.txt", protocolo.Miss, "3")
}

// La intermedia reenvía el aviso a los bordes vivos; un borde, a nadie.
func TestSoloLaIntermediaReenviaALosVivos(t *testing.T) {
	for _, intermedia := range []bool{true, false} {
		b := montar(t, 300*time.Millisecond)
		var mu sync.Mutex
		avisados := 0
		l, err := transporte.Escuchar("127.0.0.1:0", time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Cerrar() })
		go protocolo.Servir(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			defer mu.Unlock()
			if strings.HasPrefix(r.URL.Path, protocolo.RutaInvalidar) {
				avisados++
			}
		}))
		vivos := []config.Borde{{Nombre: "borde-7", Canal: l.Direccion()}, {Nombre: "borde-8", Canal: l.Direccion()}}
		b.borde.SeguirMiembros(&listaFalsa{canal: map[string]string{}, bordes: vivos}, intermedia)
		avisar(t, b, "a.txt", "put1", "2", false)
		quiere := 0
		if intermedia {
			quiere = 2
		}
		mu.Lock()
		if avisados != quiere {
			t.Fatalf("intermedia=%v: %d avisos, se esperaban %d", intermedia, avisados, quiere)
		}
		mu.Unlock()
	}
}

// Un borde detrás de la intermedia sigue a la intermedia y no ve el respaldo.
func TestBordeDetrasDeIntermediaSigueALaViva(t *testing.T) {
	b := montar(t, 300*time.Millisecond)
	b.borde.cfg.Intermedia.Canal = "127.0.0.1:2"
	b.borde.cfg.Siguiente = "127.0.0.1:2"
	viva := &listaFalsa{canal: map[string]string{config.RolPrimario: "127.0.0.1:3", config.RolRespaldo: "127.0.0.1:4", config.RolIntermedia: "127.0.0.1:5"}}
	b.borde.SeguirMiembros(viva, false)
	if s, r := b.borde.arriba(); s != "127.0.0.1:5" || r != "" {
		t.Fatalf("arriba: %q %q", s, r)
	}
}
