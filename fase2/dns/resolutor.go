// Resolutor: el lado de quien pregunta. Hace lo que haría el sistema del
// lector con varios servidores DNS configurados.
package dns

import (
	"encoding/binary"
	"math/rand"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Resolutor es seguro para varias goroutines.
//
// Entra: no aplica; lo crea NuevoResolutor.
// Sale: Bordes.
// Si el otro nodo no contesta: prueba el servidor siguiente.
type Resolutor struct {
	nodo    string
	cdn     string
	puerto  uint16
	plazo   time.Duration
	evitar  time.Duration
	servs   []config.Directorio
	mu      sync.Mutex
	callado map[string]time.Time
}

// NuevoResolutor crea el resolutor con los directorios que tienen `dns`.
//
// Entra: el nombre del nodo para el historial y la configuración.
// Sale: el resolutor. Cada intento dura medio timeout_segundos.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func NuevoResolutor(nodo string, cfg *config.Config) *Resolutor {
	r := &Resolutor{nodo: nodo, cdn: cfg.NombreCDN(), puerto: cfg.PuertoDelLector(), plazo: cfg.Plazo() / 2,
		evitar: cfg.ParaEvitar(), callado: map[string]time.Time{}}
	for _, d := range cfg.Directorios {
		if d.DNS != "" {
			r.servs = append(r.servs, d)
		}
	}
	return r
}

// Bordes pregunta el nombre y devuelve las IP en el orden del servidor. El
// nombre de cada borde es su IP: el lector no sabe cuál le tocó.
//
// Entra: nada. Sale: a quién pedir; vacía si nadie dio una IP.
// Si el otro nodo no contesta, o contesta sin IP: un intento con el servidor
// siguiente. El que calló queda al final evitar_borde_segundos.
func (r *Resolutor) Bordes() []config.Borde {
	for _, s := range r.orden() {
		ips, causa := r.preguntar(s.DNS)
		if causa == "" {
			registro.Registrar(r.nodo, "dns", "resuelve", registro.D("nombre", r.cdn),
				registro.D("servidor", s.Nombre), registro.D("ips", texto(ips)))
			var out []config.Borde
			for _, ip := range ips {
				out = append(out, config.Borde{Nombre: ip.String(), Direccion: netip.AddrPortFrom(ip, r.puerto).String()})
			}
			return out
		}
		registro.Registrar(r.nodo, "dns", "no_resuelve", registro.D("nombre", r.cdn),
			registro.D("servidor", s.Nombre), registro.D("causa", causa))
		r.mu.Lock()
		r.callado[s.Nombre] = time.Now().Add(r.evitar)
		r.mu.Unlock()
	}
	return nil
}

func (r *Resolutor) orden() []config.Directorio {
	r.mu.Lock()
	defer r.mu.Unlock()
	var buenos, malos []config.Directorio
	for _, s := range r.servs {
		if time.Now().Before(r.callado[s.Nombre]) {
			malos = append(malos, s)
		} else {
			buenos = append(buenos, s)
		}
	}
	return append(buenos, malos...)
}

// preguntar devuelve las IP, o la causa por la que no hay.
func (r *Resolutor) preguntar(servidor string) ([]netip.Addr, string) {
	id := uint16(rand.Intn(1 << 16))
	m, err := armarPregunta(id, r.cdn)
	if err != nil {
		return nil, "nombre_invalido"
	}
	resp, err := transporte.PreguntarUDP(servidor, r.plazo, m, func(b []byte) bool {
		return len(b) >= largoCab && binary.BigEndian.Uint16(b) == id && binary.BigEndian.Uint16(b[2:])&bitQR != 0
	})
	if f, ok := err.(*transporte.Fallo); ok {
		return nil, string(f.Clase)
	}
	if err != nil {
		return nil, "servidor_invalido"
	}
	codigo, ips, err := leerRespuesta(resp)
	switch {
	case err != nil:
		return nil, "respuesta_ilegible"
	case codigo != SinError:
		return nil, "rcode_" + strconv.Itoa(int(codigo))
	case len(ips) == 0:
		return nil, "sin_ips"
	}
	return ips, ""
}
