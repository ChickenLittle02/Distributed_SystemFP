// Package transporte es el único sitio que abre un socket.
//
// Responsabilidad: una conexión TCP en claro entre dos direcciones ya
// escritas. Marcar hace un solo Dial. Enviar escribe el mensaje una vez.
// Recibir lee un mensaje. El plazo cubre ese intento entero. Si la
// conexión se corta o el plazo vence, se devuelve el fallo y no se vuelve
// a marcar ni se reenvía.
// Quien atiende puede volver a contar su plazo antes de responder
// (RenovarPlazo): lo que tardó en decidir no se le quita al envío.
// IPLocalHacia dice con qué IP sale este nodo hacia un destino, para
// anunciarla al directorio; abre un UDP y no manda nada.
//
// No hace: no cifra, no resuelve nombres, no sigue redirecciones, no lee
// HTTP_PROXY, no elige borde, no reintenta y no interpreta el mensaje. Los
// bytes son opacos: HTTP, la caché y el historial viven en otro paquete.
// cifrado sigue en false.
package transporte

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"time"
)

// MaxMensaje es el tope de un envío. Cabe un cuerpo de 1 GiB o más
// (F2-R15, F2-J17) y las cabeceras HTTP que lo envuelven. El largo
// delante del mensaje es uint32, así que el tope cabe en esos 4 bytes.
// Los bytes no se interpretan: un 0 o un 0xff viajan igual que una letra.
//
// Entra: no aplica. Sale: el tope en bytes.
// Si el otro nodo no contesta: no aplica.
const MaxMensaje = 2<<30 + 1<<20

// ErrPlazo: el plazo no es un fallo del otro nodo. Hay que dar un plazo mayor que cero.
//
// Entra: no aplica. Sale: el error de Marcar o Escuchar.
// Si el otro nodo no contesta: no aplica; este error ocurre antes de marcar.
var ErrPlazo = errors.New("el plazo tiene que ser mayor que cero")

// ErrDireccion: no se marcó. La dirección tiene que ser una IP literal y un puerto.
//
// Entra: no aplica. Sale: el error de Marcar o Escuchar.
// Si el otro nodo no contesta: no aplica; no se llegó a marcar.
var ErrDireccion = errors.New("la dirección tiene que ser una IP literal y un puerto")

// ErrGrande: el mensaje no entra en un envío. No es un fallo de red.
//
// Entra: no aplica. Sale: el error de Enviar o Recibir.
// Si el otro nodo no contesta: no aplica; este error no es timeout ni nodo_caido.
var ErrGrande = errors.New("el mensaje supera el tamaño de un envío")

// Clase es la etiqueta que el historial ya usa: timeout o nodo_caido.
//
// Entra: no aplica. Sale: la palabra del Fallo.
// Si el otro nodo no contesta: esta clase es esa respuesta.
type Clase string

const (
	// Timeout: el plazo venció. El otro lado puede estar vivo.
	//
	// Entra: no aplica. Sale: "timeout".
	// Si el otro nodo no contesta a tiempo: esta es la clase.
	Timeout Clase = "timeout"
	// NodoCaido: la conexión no abre o se corta.
	//
	// Entra: no aplica. Sale: "nodo_caido".
	// Si el otro nodo no contesta porque no hay conexión: esta es la clase.
	NodoCaido Clase = "nodo_caido"
)

// Fallo es un intento que no se completó. No esconde otro intento detrás.
//
// Entra: no aplica; lo arma clasificar.
// Sale: Clase, Destino y el error de debajo.
// Si el otro nodo no contesta: este es el valor que recibe quien llamó.
type Fallo struct {
	Clase   Clase
	Destino string
	Err     error
}

// Error arma el texto del fallo.
//
// Entra: nada. Sale: "timeout destino=..." o "nodo_caido destino=...".
// Si el otro nodo no contesta: este texto es el del fallo.
func (f *Fallo) Error() string {
	return string(f.Clase) + " destino=" + f.Destino
}

// Unwrap devuelve el error de debajo.
//
// Entra: nada. Sale: el error original del sistema.
// Si el otro nodo no contesta: no aplica.
func (f *Fallo) Unwrap() error { return f.Err }

// Conexion es un TCP ya marcado, o uno aceptado. Una sola goroutine la usa.
//
// Entra: la conexión que devolvió Marcar o Aceptar.
// Sale: Enviar y Recibir de un mensaje cada vez.
// Si el otro nodo no contesta: Enviar o Recibir devuelven Fallo y no reenvían.
type Conexion struct {
	c       net.Conn
	destino string
	plazo   time.Duration
}

// Oyente espera conexiones en una IP literal. No elige a quién contestar.
//
// Entra: no aplica; lo crea Escuchar.
// Sale: Aceptar, Direccion y Cerrar.
// Si nadie marca: Aceptar sigue esperando; eso no es el plazo del otro nodo.
type Oyente struct {
	l     net.Listener
	plazo time.Duration
}

// Marcar abre un TCP hacia destino. Un solo intento.
//
// Entra: destino "ip:puerto" (IP literal) y un plazo mayor que cero.
// Sale: la conexión, con el plazo ya contando desde esta llamada.
// Si el otro nodo no contesta: conexión rechazada o inalcanzable es
// nodo_caido; el plazo vencido es timeout. No hay un segundo Dial.
func Marcar(destino string, plazo time.Duration) (*Conexion, error) {
	dir, err := direccionLiteral(destino)
	if err != nil {
		return nil, err
	}
	if plazo <= 0 {
		return nil, ErrPlazo
	}
	limite := time.Now().Add(plazo)
	// Deadline y FallbackDelay negativo: una sola dirección, sin un segundo
	// marcado en paralelo y sin esperar otra IP. No hay proxy: Dialer no lee
	// HTTP_PROXY. No hay redirección: aquí no se lee un código HTTP.
	marca := net.Dialer{Deadline: limite, FallbackDelay: -1}
	conn, err := marca.Dial("tcp", dir)
	if err != nil {
		return nil, clasificar(dir, err)
	}
	_ = conn.SetDeadline(limite)
	return &Conexion{c: conn, destino: dir, plazo: plazo}, nil
}

// Escuchar abre el puerto.
//
// Entra: "ip:puerto" literal; el puerto 0 lo elige el sistema.
// Sale: el oyente.
// Si el otro nodo no contesta: no aplica. Si el puerto no se puede abrir,
// el error no es de otro nodo: nadie llegó a contestar.
func Escuchar(direccion string, plazo time.Duration) (*Oyente, error) {
	dir, err := direccionLiteral(direccion)
	if err != nil {
		return nil, err
	}
	if plazo <= 0 {
		return nil, ErrPlazo
	}
	l, err := net.Listen("tcp", dir)
	if err != nil {
		return nil, err
	}
	return &Oyente{l: l, plazo: plazo}, nil
}

// IPLocalHacia dice con qué IP sale este nodo hacia destino. La usa un
// proceso que escucha en 0.0.0.0 para anunciar una dirección que otros
// puedan marcar. Abre un UDP y lo cierra: elegir la ruta no manda nada.
//
// Entra: "ip:puerto" literal. Sale: la IP local.
// Si el otro nodo no contesta: no se entera; el error es que no hay ruta.
func IPLocalHacia(destino string) (string, error) {
	dir, err := direccionLiteral(destino)
	if err != nil {
		return "", err
	}
	c, err := net.Dial("udp", dir)
	if err != nil {
		return "", err
	}
	defer c.Close()
	ip, _, err := net.SplitHostPort(c.LocalAddr().String())
	return ip, err
}

// IPsLocales son las IPv4 de las interfaces de esta máquina que están
// arriba, sin las de loopback. No abre ningún socket y no prueba nada: que
// una IP esté en la lista no dice que se pueda marcar desde aquí (la de un
// túnel de VPN se puede abrir para escuchar y no se puede marcar).
//
// Entra: nada. Sale: las IP, en el orden en que el sistema da las
// interfaces; vacía si no se pueden leer.
// Si el otro nodo no contesta: no aplica; no se llama a nadie.
func IPsLocales() []string {
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	for _, in := range ifs {
		if in.Flags&net.FlagUp == 0 || in.Flags&net.FlagLoopback != 0 {
			continue
		}
		dirs, err := in.Addrs()
		if err != nil {
			continue
		}
		for _, d := range dirs {
			red, ok := d.(*net.IPNet)
			if !ok {
				continue
			}
			if ip := red.IP.To4(); ip != nil && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
				out = append(out, ip.String())
			}
		}
	}
	return out
}

// Direccion es "ip:puerto" donde este oyente espera.
//
// Entra: nada. Sale: esa dirección.
// Si el otro nodo no contesta: no aplica.
func (o *Oyente) Direccion() string { return o.l.Addr().String() }

// Aceptar espera a un nodo que marque y le pone el plazo a esa conexión.
//
// Entra: nada. Sale: una Conexion para un Enviar o un Recibir.
// Si el otro nodo no contesta: si nadie marca, sigue esperando hasta Cerrar.
// Ese espera no es el plazo del otro nodo: el plazo cuenta desde que la
// conexión se acepta.
func (o *Oyente) Aceptar() (*Conexion, error) {
	conn, err := o.l.Accept()
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(o.plazo))
	return &Conexion{c: conn, destino: conn.RemoteAddr().String(), plazo: o.plazo}, nil
}

// RenovarPlazo vuelve a contar el plazo desde ahora. Lo usa quien atiende,
// justo antes de responder: lo que tardó en decidir no se le quita al
// envío. No abre otra conexión ni repite nada.
//
// Entra: nada. Sale: nada.
// Si el otro nodo no contesta: el Enviar siguiente da el fallo.
func (c *Conexion) RenovarPlazo() { _ = c.c.SetDeadline(time.Now().Add(c.plazo)) }

// Cerrar deja de aceptar. Las conexiones ya aceptadas no se cierran aquí.
//
// Entra: nada. Sale: el error de Close, si hubo.
// Si el otro nodo no contesta: no aplica.
func (o *Oyente) Cerrar() error { return o.l.Close() }

// Enviar escribe mensaje una vez, con su largo delante.
//
// Entra: los bytes del mensaje, como máximo MaxMensaje.
// Sale: nil si esos bytes quedaron escritos.
// Si el otro nodo no contesta o corta: Fallo, y no se reenvía.
func (c *Conexion) Enviar(mensaje []byte) error {
	if len(mensaje) > MaxMensaje {
		return ErrGrande
	}
	frame := make([]byte, 4+len(mensaje))
	binary.BigEndian.PutUint32(frame[:4], uint32(len(mensaje)))
	copy(frame[4:], mensaje)
	return c.escribir(frame)
}

// Recibir lee un mensaje. Entra: nada. Sale: los bytes, sin el largo.
//
// Si el otro nodo no contesta: timeout cuando vence el plazo. Si cierra a
// medias, nodo_caido. No se pide el mensaje otra vez.
func (c *Conexion) Recibir() ([]byte, error) {
	var hdr [4]byte
	if err := c.leer(hdr[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n > MaxMensaje {
		return nil, ErrGrande
	}
	buf := make([]byte, n)
	if err := c.leer(buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// Cerrar termina este intento. No abre otro.
//
// Entra: nada. Sale: el error de Close, si hubo.
// Si el otro nodo no contesta: no aplica; el intento ya terminó.
func (c *Conexion) Cerrar() error { return c.c.Close() }

func (c *Conexion) escribir(p []byte) error {
	for len(p) > 0 {
		n, err := c.c.Write(p)
		p = p[n:]
		if err != nil {
			return clasificar(c.destino, err)
		}
	}
	return nil
}

func (c *Conexion) leer(p []byte) error {
	if len(p) == 0 {
		return nil
	}
	_, err := io.ReadFull(c.c, p)
	if err != nil {
		return clasificar(c.destino, err)
	}
	return nil
}

func direccionLiteral(direccion string) (string, error) {
	host, port, err := net.SplitHostPort(direccion)
	if err != nil {
		return "", ErrDireccion
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.IsValid() {
		return "", ErrDireccion
	}
	if port == "" {
		return "", ErrDireccion
	}
	return net.JoinHostPort(ip.String(), port), nil
}

func clasificar(destino string, err error) error {
	clase := NodoCaido
	var ne net.Error
	if errors.Is(err, os.ErrDeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		clase = Timeout
	}
	return &Fallo{Clase: clase, Destino: destino, Err: err}
}
