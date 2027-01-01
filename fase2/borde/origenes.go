// origenes.go: el GET hacia arriba cuando hay más de dos orígenes, y el
// salto al origen cuando la intermedia calla (1 ene, «Dos fallos a la vez»).
//
// Responsabilidad: con `origenes` en la configuración, el nodo pegado al
// origen ya no tiene un primario y un respaldo fijos. Tiene una lista y
// prueba uno por uno, un intento a cada uno, hasta que alguno contesta.
// Empieza por el último que dijo ser el primario. El que no contesta queda
// apartado ventana_primario_segundos, igual que antes el primario. Quien
// contesta dice su rol en X-Rol: si no es el primario, su respuesta se
// trata como la del respaldo de antes (puede ir atrasado).
//
// Con `salto_al_origen`, un borde detrás de la intermedia que no recibe
// respuesta de ella (silencio de transporte) la aparta y hace él mismo el
// GET a los orígenes. Un 503 rechaza de la intermedia es una respuesta, no
// un silencio: ahí no salta.
//
// No hace: no reintenta a un mismo origen, no elige al primario (eso lo
// deciden los orígenes) y no reparte la carga entre ellos.
package borde

import (
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// conOrigenes es la parte de la lista viva que conoce a los orígenes del
// grupo. La vista de fase2/miembros la cumple.
type conOrigenes interface {
	Origenes() []config.Origen
}

// hashDeCopia es el hash, en hexadecimal, de la copia de ese nombre si
// tiene esa versión. Vacío si no hay copia, es una marca de ausencia o la
// versión ya es otra.
func (b *Borde) hashDeCopia(recurso string, version int) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	el := b.copias[recurso]
	if el == nil {
		return ""
	}
	c := el.Value.(*copia)
	if c.ausente || c.version != version {
		return ""
	}
	return hex.EncodeToString(c.hash[:])
}

// candidatos es la lista de orígenes en el orden en que se prueban: el
// primario que este nodo recuerda, luego los que da el directorio (primario
// vivo, respaldos vivos, los que ya no laten) y al final los de la
// configuración que el directorio nunca vio.
func (b *Borde) candidatos() []config.Origen {
	b.mu.Lock()
	m, recordado := b.miembros, b.primarioVisto
	b.mu.Unlock()
	var lista []config.Origen
	visto := map[string]bool{}
	agregar := func(o config.Origen) {
		if o.Nombre == "" || o.Canal == "" || visto[o.Nombre] {
			return
		}
		visto[o.Nombre] = true
		lista = append(lista, o)
	}
	var vivos []config.Origen
	if c, ok := m.(conOrigenes); ok && m != nil {
		vivos = c.Origenes()
	}
	todos := append(append([]config.Origen(nil), vivos...), b.cfg.Origenes...)
	for _, o := range todos {
		if o.Nombre == recordado {
			agregar(o)
			break
		}
	}
	for _, o := range todos {
		agregar(o)
	}
	return lista
}

// origenApartado dice si ese origen está dentro de su ventana.
func (b *Borde) origenApartado(nombre string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	hasta, ok := b.origenHasta[nombre]
	return ok && b.ahora().Before(hasta)
}

func (b *Borde) apartarOrigen(nombre string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.origenHasta[nombre] = b.ahora().Add(b.cfg.ParaVentanaPrimario())
}

// origenContesto borra la ventana de ese origen. Devuelve true si estaba
// apartado: quien llama anota origen_de_vuelta.
func (b *Borde) origenContesto(nombre string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, estaba := b.origenHasta[nombre]
	delete(b.origenHasta, nombre)
	return estaba
}

// pedirOrigenes hace el GET a los orígenes del grupo, uno por uno.
//
// Entra: el pedido, el recurso y las cabeceras del GET.
// Sale: la respuesta del primero que contestó 200, 304 o 404; el destino,
// que es `siguiente` si quien contestó dijo ser el primario y `respaldo` si
// no; y el error del último intento si ninguno contestó.
// Si el otro nodo no contesta: anota timeout o nodo_caido con el nombre de
// ese origen, lo aparta y prueba el siguiente. Un intento por origen. Si
// todos están apartados se prueba solo el primero: así un pedido nunca se
// queda sin hacer al menos un intento ni paga un plazo por cada uno.
func (b *Borde) pedirOrigenes(pedido, recurso string, cab map[string]string) (*protocolo.Respuesta, string, error) {
	lista := b.candidatos()
	var probar []config.Origen
	var apartados []string
	for _, o := range lista {
		if b.origenApartado(o.Nombre) {
			apartados = append(apartados, o.Nombre)
			continue
		}
		probar = append(probar, o)
	}
	if len(probar) == 0 && len(lista) > 0 {
		probar = lista[:1]
		apartados = apartados[1:]
	}
	if len(apartados) > 0 {
		registro.Registrar(b.nombre, pedido, "origen_apartado", registro.D("recurso", recurso), registro.D("origenes", lista2(apartados)))
	}
	var resp *protocolo.Respuesta
	var err error = &transporte.Fallo{Clase: transporte.NodoCaido, Destino: "origenes"}
	for _, o := range probar {
		resp, err = protocolo.Pedir(o.Canal, b.cfg.Plazo(), http.MethodGet, "/"+recurso, cab, nil)
		if err == nil && contestoGET(resp) {
			if b.origenContesto(o.Nombre) {
				registro.Registrar(b.nombre, pedido, "origen_de_vuelta", registro.D("origen", o.Nombre))
			}
			rol := resp.Cabeceras.Get(protocolo.CabRol)
			b.recordarPrimario(o.Nombre, rol, resp.Cabeceras.Get(protocolo.CabPrimario))
			if rol == config.RolPrimario {
				return resp, "siguiente", nil
			}
			// No es el escritor: puede ir atrasado. Queda dicho quién contestó.
			registro.Registrar(b.nombre, pedido, "contesta_respaldo", registro.D("recurso", recurso),
				registro.D("origen", o.Nombre), registro.D("rol", rol))
			return resp, "respaldo", nil
		}
		b.anotarFalloDe(pedido, o.Nombre, resp, err)
		b.apartarOrigen(o.Nombre)
	}
	return resp, "origenes", err
}

// recordarPrimario guarda quién es el primario según la última respuesta:
// el que contestó, si dijo serlo, o el que él señaló.
func (b *Borde) recordarPrimario(nombre, rol, senalado string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case rol == config.RolPrimario:
		b.primarioVisto = nombre
	case senalado != "":
		b.primarioVisto = senalado
	}
}

// anotarFalloDe deja timeout, nodo_caido o respuesta_invalida con el nombre
// del nodo que falló.
func (b *Borde) anotarFalloDe(pedido, destino string, resp *protocolo.Respuesta, err error) {
	if err != nil {
		if !silencioDeTransporte(err) {
			registro.Registrar(b.nombre, pedido, "respuesta_invalida", registro.D("destino", destino),
				registro.D("causa", causaIlegible(err)), registro.D("detalle", detalleError(err)))
			return
		}
		registro.Registrar(b.nombre, pedido, claseFallo(err), registro.D("destino", destino))
		return
	}
	causa := "sin_respuesta"
	if resp != nil {
		causa = "estado_" + strconv.Itoa(resp.Estado)
	}
	registro.Registrar(b.nombre, pedido, "nodo_caido", registro.D("destino", destino), registro.D("causa", causa))
}

func lista2(xs []string) string {
	out := ""
	for i, x := range xs {
		if i > 0 {
			out += ","
		}
		out += x
	}
	return out
}

// intermediaApartada: la ventana de la intermedia todavía no venció.
func (b *Borde) intermediaApartada() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return !b.intermediaHasta.IsZero() && b.ahora().Before(b.intermediaHasta)
}

func (b *Borde) apartarIntermedia() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.intermediaHasta = b.ahora().Add(b.cfg.ParaVentanaPrimario())
}

// intermediaContesto devuelve true una vez si la intermedia estaba apartada.
func (b *Borde) intermediaContesto() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	estaba := !b.intermediaHasta.IsZero()
	b.intermediaHasta = time.Time{}
	return estaba
}

// pedirConSalto es el GET de un borde detrás de la intermedia cuando la
// configuración dice salto_al_origen.
//
// Entra: el pedido, el recurso y las cabeceras del GET.
// Sale: la respuesta de la intermedia, o la de un origen si ella calló.
// Si el otro nodo no contesta: si la intermedia calla (timeout o
// nodo_caido) se anota, queda apartada una ventana y el GET va a los
// orígenes (salta_al_origen). Mientras está apartada no se le pide: el
// pedido va directo. Pasada la ventana se la prueba otra vez
// (intermedia_de_vuelta). Si los orígenes tampoco contestan, el error es
// el del último y quien llama aplica STALE_LIMIT.
func (b *Borde) pedirConSalto(pedido, recurso string, cab map[string]string) (*protocolo.Respuesta, string, error) {
	hacia, _ := b.arriba()
	causa := "intermedia_apartada"
	if hacia == "" {
		causa = "sin_intermedia" // con directorios: ninguna se anunció todavía
	} else if !b.intermediaApartada() {
		resp, err := protocolo.Pedir(hacia, b.cfg.PlazoArriba(), http.MethodGet, "/"+recurso, cab, nil)
		if err == nil || !silencioDeTransporte(err) {
			if b.intermediaContesto() {
				registro.Registrar(b.nombre, pedido, "intermedia_de_vuelta", registro.D("recurso", recurso))
			}
			return resp, "siguiente", err
		}
		registro.Registrar(b.nombre, pedido, claseFallo(err), registro.D("destino", "siguiente"))
		b.apartarIntermedia()
		causa = "intermedia_no_responde"
	}
	registro.Registrar(b.nombre, pedido, "salta_al_origen", registro.D("recurso", recurso), registro.D("causa", causa))
	if b.cfg.VariosOrigenes() {
		return b.pedirOrigenes(pedido, recurso, cab)
	}
	b.mu.Lock()
	m := b.miembros
	b.mu.Unlock()
	primario, respaldo := b.cfg.OrigenCanal, b.cfg.Respaldo
	if m != nil {
		primario, respaldo = m.Canal(config.RolPrimario), m.Canal(config.RolRespaldo)
	}
	return b.pedirPrimarioORespaldo(pedido, recurso, cab, primario, respaldo, b.cfg.Plazo())
}
