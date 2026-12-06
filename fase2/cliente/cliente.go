package cliente

// Cliente: quien quiere el archivo (F2-S08).
//
// Responsabilidad: crear el pedido_id, pedir GET /<recurso> al borde que diga
// el selector, pasar al siguiente si ese no responde (timeout o nodo_caido)
// o devuelve rechaza, y anotar solicitud y respuesta. El cambio de borde lo
// decide este código: no un 302, no un resolver, no un balanceador.
// No hace: no guarda caché, no numera versiones, no aplica STALE_LIMIT, no
// habla con el origen (docs/contrato.md) y no nombra el borde al pedir.
//
// El GET es un solo intento con plazo, sin proxy y sin redirecciones: se
// usa un http.Client propio, no el de por defecto, porque este puede seguir
// un 302 y reutilizar conexiones.

import (
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

// Respuesta es lo que ve quien pidió.
type Respuesta struct {
	Resultado string // hit, miss, sirve_obsoleta, rechaza, file_doesnt_exist
	Version   string // vacío si no hay archivo
	Contenido []byte
	Fuente    string // borde que entregó; vacío si rechaza
	PedidoID  string
}

// Cliente pide archivos. Es seguro para varias goroutines.
type Cliente struct {
	nombre string
	bordes map[string]config.Borde
	sel    *Selector
	http   *http.Client
}

// Nuevo crea el cliente. Entra: nombre del nodo (logs/<nombre>.log) y la
// configuración (lista de bordes, plazo, cuánto evitar un borde caído).
func Nuevo(nombre string, cfg *config.Config) *Cliente {
	m := map[string]config.Borde{}
	nombres := make([]string, 0, len(cfg.Bordes))
	for _, b := range cfg.Bordes {
		m[b.Nombre] = b
		nombres = append(nombres, b.Nombre)
	}
	return &Cliente{
		nombre: nombre,
		bordes: m,
		sel:    NuevoSelector(nombres, cfg.ParaEvitar()),
		http:   clienteHTTP(cfg.Plazo()),
	}
}

// clienteHTTP: un intento, con plazo, sin proxy, sin redirección, sin
// reutilizar conexiones (así la biblioteca no reintenta por su cuenta).
func clienteHTTP(plazo time.Duration) *http.Client {
	return &http.Client{
		Timeout: plazo,
		Transport: &http.Transport{
			Proxy:             nil,
			DisableKeepAlives: true,
			DialContext:       (&net.Dialer{Timeout: plazo, FallbackDelay: -1}).DialContext,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Pedir pide un recurso por su nombre.
//
// Entra: recurso y pedidoID opcional ("" crea uno; darlo sirve para repetir
// un pedido en las pruebas). Sale: la respuesta final.
// Si el otro nodo no contesta: lo anota, lo manda al final del selector y
// prueba el siguiente borde; si ninguno entrega, el resultado es rechaza
// (el rechaza de un borde no es final; el final lo anota este cliente).
func (c *Cliente) Pedir(recurso, pedidoID string) Respuesta {
	if pedidoID == "" {
		pedidoID = protocolo.NuevoPedidoID()
	}
	for _, nombre := range c.sel.Orden() {
		registro.Registrar(c.nombre, pedidoID, "solicitud", registro.D("recurso", recurso), registro.D("fuente", nombre))
		r, ok := c.llamar(pedidoID, c.bordes[nombre], recurso)
		if !ok {
			c.sel.NoRespondio(nombre)
			continue
		}
		c.sel.Respondio(nombre)
		if r.Resultado == protocolo.Rechaza {
			continue
		}
		r.Fuente, r.PedidoID = nombre, pedidoID
		datos := []registro.Dato{}
		if r.Version != "" {
			datos = append(datos, registro.D("version", r.Version))
		}
		datos = append(datos, registro.D("resultado", r.Resultado), registro.D("fuente", nombre))
		registro.Registrar(c.nombre, pedidoID, "respuesta", datos...)
		return r
	}
	registro.Registrar(c.nombre, pedidoID, "respuesta", registro.D("resultado", protocolo.Rechaza), registro.D("fuente", "ninguna"))
	return Respuesta{Resultado: protocolo.Rechaza, PedidoID: pedidoID}
}

// llamar hace un GET al borde. ok=false significa «no responde»: timeout,
// nodo_caido, una redirección o un estado que el protocolo no define.
func (c *Cliente) llamar(pedidoID string, b config.Borde, recurso string) (Respuesta, bool) {
	req, err := http.NewRequest(http.MethodGet, "http://"+b.Direccion+"/"+recurso, nil)
	if err != nil {
		registro.Registrar(c.nombre, pedidoID, "nodo_caido", registro.D("destino", b.Nombre), registro.D("causa", "pedido_invalido"))
		return Respuesta{}, false
	}
	req.Header.Set(protocolo.CabPedidoID, pedidoID)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
		var cuerpo []byte
		if cuerpo, err = io.ReadAll(resp.Body); err == nil {
			return c.leer(pedidoID, b, resp, cuerpo)
		}
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		registro.Registrar(c.nombre, pedidoID, "timeout", registro.D("destino", b.Nombre))
	} else {
		registro.Registrar(c.nombre, pedidoID, "nodo_caido", registro.D("destino", b.Nombre))
	}
	return Respuesta{}, false
}

func (c *Cliente) leer(pedidoID string, b config.Borde, resp *http.Response, cuerpo []byte) (Respuesta, bool) {
	res := resp.Header.Get(protocolo.CabResultado)
	switch {
	case resp.StatusCode == http.StatusOK && (res == protocolo.Hit || res == protocolo.Miss || res == protocolo.SirveObsoleta):
		return Respuesta{Resultado: res, Version: resp.Header.Get(protocolo.CabVersion), Contenido: cuerpo}, true
	case resp.StatusCode == http.StatusNotFound && res == protocolo.FileDoesntExist:
		return Respuesta{Resultado: protocolo.FileDoesntExist}, true
	case resp.StatusCode == http.StatusServiceUnavailable && res == protocolo.Rechaza:
		return Respuesta{Resultado: protocolo.Rechaza}, true
	}
	registro.Registrar(c.nombre, pedidoID, "nodo_caido", registro.D("destino", b.Nombre), registro.D("causa", "estado_"+strconv.Itoa(resp.StatusCode)))
	return Respuesta{}, false
}
