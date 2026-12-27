// Servidor DNS del nombre de la CDN. Corre dentro de cada directorio.
package dns

import (
	"errors"
	"net"
	"net/netip"
	"strings"
	"sync/atomic"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// ttlRespuesta es cuánto puede guardar la respuesta quien preguntó: 1 s.
// Un borde que sale de la lista deja de darse enseguida.
const ttlRespuesta = 1

// Servidor contesta con los bordes vivos.
//
// Entra: no aplica; lo crea NuevoServidor.
// Sale: Contestar y Servir.
// Si el otro nodo no contesta: no llama a nadie; la lista ya viene sin los
// bordes retirados.
type Servidor struct {
	nodo   string
	cdn    string
	puerto uint16
	bits   int
	vivos  func() []config.Borde
	turno  atomic.Uint32
}

// NuevoServidor crea el servidor.
//
// Entra: el nombre del nodo para el historial, la configuración (nombre de
// la CDN, puerto del lector y tamaño de una red) y la lista viva.
// Sale: el servidor.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func NuevoServidor(nodo string, cfg *config.Config, vivos func() []config.Borde) *Servidor {
	return &Servidor{nodo: nodo, cdn: cfg.NombreCDN(), puerto: cfg.PuertoDelLector(), bits: cfg.BitsDeRed(), vivos: vivos}
}

// Contestar arma la respuesta de un datagrama.
//
// Entra: los bytes y la IP de quien pregunta. Sale: la respuesta, o nil si
// no hay que contestar (no es un mensaje, o ya era una respuesta).
// A: los bordes vivos, primero los de la red de quien pregunta. Otro tipo:
// sin error y sin registros. Otro nombre: NXDOMAIN. Sin bordes: SERVFAIL.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func (s *Servidor) Contestar(m []byte, de netip.Addr) []byte {
	p, err := leerPregunta(m)
	if p.fin == 0 || p.flags&bitQR != 0 {
		return nil
	}
	switch {
	case p.flags>>11&0xF != 0:
		return armarRespuesta(m, p, NoImplementa, nil, 0)
	case err != nil:
		return armarRespuesta(m, p, MalFormada, nil, 0)
	case p.nombre != s.cdn || p.clase != claseIN:
		return armarRespuesta(m, p, NoExiste, nil, 0)
	case p.tipo != tipoA && p.tipo != tipoTodos:
		return armarRespuesta(m, p, SinError, nil, 0)
	}
	ips := s.elegir(de)
	codigo := uint16(SinError)
	if len(ips) == 0 {
		codigo = FalloServid
	}
	registro.Registrar(s.nodo, "dns", "contesta_dns", registro.D("nombre", p.nombre), registro.D("de", de),
		registro.D("ips", texto(ips)))
	return armarRespuesta(m, p, codigo, ips, ttlRespuesta)
}

// elegir ordena los bordes vivos: primero los de la red de quien pregunta,
// luego los demás. Dentro de cada grupo rota, para repartir. Un borde que
// atiende en otro puerto no entra: un registro A no puede decir el puerto.
func (s *Servidor) elegir(de netip.Addr) []netip.Addr {
	red, _ := de.Prefix(s.bits)
	var cerca, lejos []netip.Addr
	vistas := map[netip.Addr]bool{}
	for _, b := range s.vivos() {
		ap, err := netip.ParseAddrPort(b.Direccion)
		if err != nil || !ap.Addr().Is4() || ap.Port() != s.puerto || vistas[ap.Addr()] {
			continue
		}
		vistas[ap.Addr()] = true
		if red.Contains(ap.Addr()) {
			cerca = append(cerca, ap.Addr())
		} else {
			lejos = append(lejos, ap.Addr())
		}
	}
	turno := s.turno.Add(1) - 1
	return append(rotar(cerca, turno), rotar(lejos, turno)...)
}

func rotar(xs []netip.Addr, turno uint32) []netip.Addr {
	if len(xs) < 2 {
		return xs
	}
	k := int(turno % uint32(len(xs)))
	return append(append([]netip.Addr{}, xs[k:]...), xs[:k]...)
}

// Servir atiende el oyente hasta que se cierra. Contestar no espera a nadie,
// así que las preguntas se atienden de una en una.
//
// Entra: el oyente. Sale: cuando se cierra.
// Si el otro nodo no contesta: la respuesta sale una vez; si se pierde, quien
// preguntó prueba otro servidor.
func (s *Servidor) Servir(o *transporte.OyenteUDP) {
	for {
		m, de, err := o.Recibir()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			continue // un datagrama que no se pudo leer no apaga el servicio
		}
		if r := s.Contestar(m, de.Addr()); r != nil {
			_ = o.Responder(r, de)
		}
	}
}

func texto(ips []netip.Addr) string {
	if len(ips) == 0 {
		return "-"
	}
	var xs []string
	for _, ip := range ips {
		xs = append(xs, ip.String())
	}
	return strings.Join(xs, ",")
}
