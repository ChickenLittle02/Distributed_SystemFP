// Package protocolo es el HTTP de los dos canales de la fase 2 (F2-S02):
// los nombres que viajan (cabeceras, resultados, rutas) y cómo un mensaje
// HTTP completo viaja como bytes por fase2/transporte.
//
// Canales (docs/fase2/decisiones.md, «HTTP sobre enviar/recibir»):
//
//	lector  → borde    GET /<recurso>              net/http del borde (F2-R03)
//	borde   → origen   GET /<recurso>              Pedir → transporte; X-Version-Local revalida
//	publica → origen   PUT|DELETE /<recurso>       net/http del origen
//	origen  → borde    POST /_invalidar/<recurso>  Pedir → transporte
//
// Respuestas del origen a un GET: 200 con archivo y X-Version; 304 sin
// cuerpo con X-Misma=si si la versión local coincide; 404 con
// X-Resultado=file_doesnt_exist. Respuestas del borde al lector: 200 con
// X-Resultado hit|miss|sirve_obsoleta, 404 file_doesnt_exist, 503 rechaza.
// Respuesta del borde a un aviso: 200 si lo aplicó, 202 si lo recibió y no lo
// aplicó (aviso perdido simulado); sin respuesta es timeout o nodo_caido.
//
// Responsabilidad: Pedir (lado que llama) y Servir (lado que atiende) entre
// nodos. No hace: no abre sockets (lo hace transporte), no reintenta, no
// sigue redirecciones, no usa proxy y no decide caché, versión ni registro.
package protocolo

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Cabeceras del proyecto.
//
// Entra: no aplica. Sale: el nombre de cada cabecera HTTP.
// Si el otro nodo no contesta: no aplica; son solo nombres.
const (
	CabPedidoID     = "X-Pedido-Id"
	CabVersion      = "X-Version"
	CabVersionLocal = "X-Version-Local"
	CabMisma        = "X-Misma"
	CabResultado    = "X-Resultado"
	CabBordes       = "X-Bordes-Avisados"
	// CabHashLocal acompaña a X-Version-Local: el sha256 de la copia que se
	// revalida. Si viene, el 304 exige misma versión y mismo hash (1 ene).
	CabHashLocal = "X-Hash-Local"
	// Cabeceras del grupo `origenes` (1 ene). CabRol: primario o respaldo,
	// el rol de quien contesta. CabPrimario: el nombre del primario que ese
	// nodo sigue. CabPrimarioHTTP: dónde publica quien publica. CabMandato:
	// el turno de escritor que ese nodo conoce.
	CabRol          = "X-Rol"
	CabPrimario     = "X-Primario"
	CabPrimarioHTTP = "X-Primario-Http"
	CabMandato      = "X-Mandato"
)

// Resultados del contrato (docs/contrato.md).
//
// Entra: no aplica. Sale: la palabra de X-Resultado.
// Si el otro nodo no contesta: no aplica; son solo nombres.
const (
	Hit             = "hit"
	Miss            = "miss"
	SirveObsoleta   = "sirve_obsoleta"
	Rechaza         = "rechaza"
	FileDoesntExist = "file_doesnt_exist"
)

// RutaInvalidar es el prefijo de la ruta del aviso de invalidación.
//
// Entra: no aplica. Sale: "/_invalidar/".
// Si el otro nodo no contesta: no aplica.
const RutaInvalidar = "/_invalidar/"

// RecursoIndice es el nombre del recurso que lista los archivos que hay.
// Lo escribe el origen y nadie puede publicarlo ni borrarlo.
//
// Entra: no aplica. Sale: el nombre.
// Si el otro nodo no contesta: no aplica; es solo un nombre.
const RecursoIndice = "indice.txt"

// MaxCuerpo es el tope de un cuerpo HTTP. 2 GiB cubre el archivo de
// 1 GB o más de F2-J17. El mensaje entero, con cabeceras, cabe en
// transporte.MaxMensaje. Un cuerpo más grande no se recorta: Pedir
// devuelve error. Los bytes no se miran para ver si son texto.
//
// Entra: no aplica. Sale: el tope en bytes.
// Si el otro nodo no contesta: no aplica.
const MaxCuerpo = 2 << 30

// ErrCuerpoGrande: el cuerpo supera MaxCuerpo. No es un fallo de red.
//
// Entra: no aplica. Sale: el error que devuelve LeerCuerpo.
// Si el otro nodo no contesta: no aplica; este error no es timeout ni nodo_caido.
var ErrCuerpoGrande = errors.New("el cuerpo supera el tamaño de un envío")

// Respuesta es lo que volvió de un Pedir.
//
// Entra: no aplica; la arma Pedir.
// Sale: estado HTTP, cabeceras y cuerpo.
// Si el otro nodo no contesta: no hay Respuesta; Pedir devuelve el Fallo.
type Respuesta struct {
	Estado    int
	Cabeceras http.Header
	Cuerpo    []byte
}

// NuevoPedidoID crea un identificador de pedido.
//
// Entra: nada. Sale: seis dígitos hexadecimales.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func NuevoPedidoID() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Pedir manda un mensaje HTTP a otro nodo por transporte y lee su respuesta.
//
// Entra: destino "ip:puerto" literal, plazo (>0), método, ruta (con "/"),
// cabeceras (las vacías se omiten) y cuerpo (puede ser nil).
// Sale: la respuesta, o un error. Si el otro nodo no contesta, el error es
// *transporte.Fallo con clase timeout o nodo_caido; no se reintenta.
func Pedir(destino string, plazo time.Duration, metodo, ruta string, cab map[string]string, cuerpo []byte) (*Respuesta, error) {
	var lector io.Reader
	if cuerpo != nil {
		lector = bytes.NewReader(cuerpo)
	}
	req, err := http.NewRequest(metodo, "http://"+destino+ruta, lector)
	if err != nil {
		return nil, err
	}
	for k, v := range cab {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	var buf bytes.Buffer
	if err := req.Write(&buf); err != nil {
		return nil, err
	}
	con, err := transporte.Marcar(destino, plazo)
	if err != nil {
		return nil, err
	}
	defer con.Cerrar()
	if err := con.Enviar(buf.Bytes()); err != nil {
		return nil, err
	}
	datos, err := con.Recibir()
	if err != nil {
		return nil, err
	}
	resp, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(datos)), req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	c, err := LeerCuerpo(resp.Body, MaxCuerpo)
	if err != nil {
		return nil, err
	}
	return &Respuesta{Estado: resp.StatusCode, Cabeceras: resp.Header, Cuerpo: c}, nil
}

// LeerCuerpo lee un cuerpo HTTP como bytes, hasta tope.
//
// Entra: el lector del cuerpo y el tope en bytes.
// Sale: los bytes enteros, o error si no se pudieron leer o si pasan
// del tope. No recorta: un archivo de 1 GB o más llega entero o falla.
// Si el otro nodo no contesta: el error es de lectura, no un reintento.
func LeerCuerpo(r io.Reader, tope int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, tope+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > tope {
		return nil, ErrCuerpoGrande
	}
	return b, nil
}

// Servir atiende el oyente: por cada conexión aceptada (una goroutine cada
// una) lee un mensaje, lo pasa al manejador y devuelve su respuesta.
//
// Entra: el oyente de transporte y el http.Handler (el mismo que usa el
// servidor net/http del nodo). Sale: cuando el oyente se cierra.
// Si el otro nodo no contesta o manda basura: la conexión se cierra sin
// respuesta; el manejador no se llama.
func Servir(o *transporte.Oyente, h http.Handler) {
	for {
		con, err := o.Aceptar()
		if err != nil {
			return
		}
		go atender(con, h)
	}
}

func atender(con *transporte.Conexion, h http.Handler) {
	defer con.Cerrar()
	datos, err := con.Recibir()
	if err != nil {
		return
	}
	req, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(datos)))
	if err != nil {
		return
	}
	rec := &grabadora{cab: http.Header{}, estado: http.StatusOK}
	h.ServeHTTP(rec, req)
	resp := &http.Response{
		StatusCode:    rec.estado,
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        rec.cab,
		Body:          io.NopCloser(bytes.NewReader(rec.cuerpo.Bytes())),
		ContentLength: int64(rec.cuerpo.Len()),
	}
	var out bytes.Buffer
	if err := resp.Write(&out); err != nil {
		return
	}
	// El manejador puede haber esperado a otro nodo (la intermedia al
	// origen): el plazo del envío cuenta desde aquí.
	con.RenovarPlazo()
	_ = con.Enviar(out.Bytes())
}

// grabadora es un http.ResponseWriter que guarda la respuesta en memoria.
//
// Entra: no aplica; la usa Servir.
// Sale: Header, WriteHeader y Write, que llenan la respuesta.
// Si el otro nodo no contesta: no aplica; aquí no se envía nada.
type grabadora struct {
	cab    http.Header
	estado int
	cuerpo bytes.Buffer
}

// Header devuelve las cabeceras que el manejador va llenando.
//
// Entra: nada. Sale: el mapa de cabeceras.
// Si el otro nodo no contesta: no aplica.
func (g *grabadora) Header() http.Header { return g.cab }

// WriteHeader guarda el código de estado.
//
// Entra: el estado HTTP. Sale: nada.
// Si el otro nodo no contesta: no aplica.
func (g *grabadora) WriteHeader(estado int) { g.estado = estado }

// Write guarda el cuerpo.
//
// Entra: los bytes. Sale: cuántos se guardaron.
// Si el otro nodo no contesta: no aplica; el envío es de Servir.
func (g *grabadora) Write(p []byte) (int, error) { return g.cuerpo.Write(p) }
