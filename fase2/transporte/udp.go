// UDP del transporte: un datagrama va y otro vuelve. Lo usa solo el DNS
// (fase2/dns); los nodos se hablan por TCP.
//
// No hace: no reintenta, no parte mensajes y no interpreta los bytes.
package transporte

import (
	"net"
	"net/netip"
	"time"
)

// MaxDatagrama es el tope de un mensaje DNS por UDP sin extensiones.
//
// Entra: no aplica. Sale: el tope en bytes.
// Si el otro nodo no contesta: no aplica.
const MaxDatagrama = 512

// OyenteUDP espera datagramas en una IP literal.
//
// Entra: no aplica; lo crea EscucharUDP.
// Sale: Recibir, Responder, Direccion y Cerrar.
// Si nadie pregunta: Recibir sigue esperando.
type OyenteUDP struct{ c *net.UDPConn }

// EscucharUDP abre el puerto.
//
// Entra: "ip:puerto" literal; el puerto 0 lo elige el sistema.
// Sale: el oyente, o el error de abrir el puerto.
// Si el otro nodo no contesta: no aplica.
func EscucharUDP(direccion string) (*OyenteUDP, error) {
	dir, err := direccionLiteral(direccion)
	if err != nil {
		return nil, err
	}
	ap, err := netip.ParseAddrPort(dir)
	if err != nil {
		return nil, ErrDireccion
	}
	c, err := net.ListenUDP("udp", net.UDPAddrFromAddrPort(ap))
	if err != nil {
		return nil, err
	}
	return &OyenteUDP{c: c}, nil
}

// Direccion es "ip:puerto" donde espera.
//
// Entra: nada. Sale: esa dirección.
// Si el otro nodo no contesta: no aplica.
func (o *OyenteUDP) Direccion() string { return o.c.LocalAddr().String() }

// Recibir espera un datagrama.
//
// Entra: nada. Sale: los bytes y quién los mandó. Error al cerrar el oyente.
// Lo que pase de MaxDatagrama se pierde.
// Si el otro nodo no contesta: no aplica; si nadie pregunta, sigue esperando.
func (o *OyenteUDP) Recibir() ([]byte, netip.AddrPort, error) {
	buf := make([]byte, MaxDatagrama)
	n, de, err := o.c.ReadFromUDPAddrPort(buf)
	return buf[:n], netip.AddrPortFrom(de.Addr().Unmap(), de.Port()), err
}

// Responder manda un datagrama a quien preguntó, una vez.
//
// Entra: los bytes y el destino que dio Recibir. Sale: el error de envío.
// Si el otro nodo no contesta: no se entera; UDP no confirma.
func (o *OyenteUDP) Responder(datos []byte, a netip.AddrPort) error {
	_, err := o.c.WriteToUDPAddrPort(datos, a)
	return err
}

// Cerrar deja de escuchar.
//
// Entra: nada. Sale: el error de Close, si hubo.
// Si el otro nodo no contesta: no aplica.
func (o *OyenteUDP) Cerrar() error { return o.c.Close() }

// PreguntarUDP manda un datagrama y espera la respuesta. Un solo envío.
//
// Entra: destino literal, plazo mayor que cero, los bytes y quién decide si
// un datagrama es la respuesta: uno ajeno o atrasado se ignora.
// Sale: los bytes de la respuesta.
// Si el otro nodo no contesta: timeout al vencer el plazo, o nodo_caido si
// el sistema avisa de que el puerto está cerrado.
func PreguntarUDP(destino string, plazo time.Duration, datos []byte, esRespuesta func([]byte) bool) ([]byte, error) {
	dir, err := direccionLiteral(destino)
	if err != nil {
		return nil, err
	}
	if plazo <= 0 {
		return nil, ErrPlazo
	}
	c, err := net.Dial("udp", dir) // conectado: solo entra lo que viene de destino
	if err != nil {
		return nil, clasificar(dir, err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(plazo))
	if _, err := c.Write(datos); err != nil {
		return nil, clasificar(dir, err)
	}
	buf := make([]byte, MaxDatagrama)
	for {
		n, err := c.Read(buf)
		if err != nil {
			return nil, clasificar(dir, err)
		}
		if esRespuesta(buf[:n]) {
			return buf[:n], nil
		}
	}
}
