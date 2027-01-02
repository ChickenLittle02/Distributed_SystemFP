// replica.go: primario y respaldo con un solo escritor (F2-S22, F2-S23,
// F2-S24; decisión del 21 dic «Un solo escritor: el respaldo no publica»).
//
// Responsabilidad: el mismo programa corre con rol primario o respaldo.
// Solo el primario acepta PUT y DELETE; el respaldo los rechaza siempre,
// conteste o no el primario. Así hay un solo dueño de la versión y un
// solo contador de líneas, también durante una partición.
//
//	Primario → respaldo  POST /_replica/<recurso>  una línea, con el cuerpo
//	                     si no es un borrado. Un intento, con el plazo. Si
//	                     el respaldo no contesta, la línea se queda en la
//	                     bitácora del primario y la publicación responde igual.
//	Respaldo → primario  GET /_bitacora  con X-Desde = su aplicado_hasta.
//	                     Al arrancar, y cuando una línea llega con un hueco.
//	                     Un intento; si el primario calla, atiende con lo cargado.
//	                     Un DELETE de esa cola se aplica aunque este nodo
//	                     todavía tenga el archivo con la misma versión o
//	                     una más alta: si no, al volver a escribir el
//	                     archivo reaparece.
//
// El respaldo sirve GET con el mismo contrato que el primario (200, 304,
// 404): es a quien le pide el nodo pegado al origen cuando el primario no
// contesta (F2-R17). Mientras la última línea no llegó, ese GET puede dar
// la versión anterior (F11, declarado).
//
// Estas dos rutas solo se atienden por el canal (CanalHandler), no por el
// puerto net/http de quien publica.
//
// No hace: no elige entre primario y respaldo (eso es de quien pide), no
// reintenta, no avisa a los bordes desde el respaldo (no publica) y no
// promueve al respaldo a primario. Con el grupo `origenes` (1 ene) eso
// último cambia: la sucesión está en sucesion.go, y aquí la línea viaja a
// todos los demás orígenes con el mandato de quien la escribe.
package origen

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Roles del origen.
//
// Entra: no aplica. Sale: "primario" o "respaldo".
// Si el otro nodo no contesta: no aplica.
const (
	RolPrimario = config.RolPrimario
	RolRespaldo = config.RolRespaldo
)

// NombreRespaldo es el nodo del historial del respaldo (logs/respaldo.log).
//
// Entra: no aplica. Sale: "respaldo".
// Si el otro nodo no contesta: no aplica.
const NombreRespaldo = "respaldo"

// Rutas internas entre primario y respaldo.
//
// Entra: no aplica. Sale: el prefijo de POST /_replica y la ruta de GET /_bitacora.
// Si el otro nodo no contesta: no aplica.
const (
	RutaReplica  = "/_replica/"
	RutaBitacora = "/_bitacora"
)

// Cabeceras de la réplica.
//
// Entra: no aplica. Sale: el nombre de cada cabecera interna.
// Si el otro nodo no contesta: no aplica; son solo nombres.
const (
	cabSeq     = "X-Seq"
	cabHash    = "X-Hash"
	cabBorrado = "X-Borrado"
	cabDesde   = "X-Desde"
	cabReplica = "X-Replica" // aplicado | duplicado | hueco
)

type respuestaBitacora struct {
	SeqActual int     `json:"seq_actual"`
	Lineas    []Linea `json:"lineas"`
}

// CanalHandler es el manejador del canal (transporte): el mismo GET, PUT y
// DELETE que Handler, más las rutas internas de la réplica y la oferta
// del que vuelve (`/_ofrecer/`).
//
// Entra: nada. Sale: el Handler del canal.
// Si el otro nodo no contesta: no aplica; este método solo elige la ruta.
// El fallo de una llamada saliente lo anotan replicar y PonerseAlDia.
func (o *Origen) CanalHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, RutaReplica):
			o.recibirLinea(w, r)
		case r.URL.Path == RutaBitacora:
			o.darBitacora(w, r)
		case r.URL.Path == RutaEstado:
			o.darEstado(w, r)
		case strings.HasPrefix(r.URL.Path, RutaOfrecer):
			o.recibirOferta(w, r)
		default:
			o.servir(w, r)
		}
	})
}

// replicar entrega una línea al respaldo: un intento, con el plazo.
// Entra: el pedido que la causó, la línea y el cuerpo (nil si se borró).
// Sale: aplicado, duplicado, hueco, sin_respaldo o sin_respuesta.
// Si el otro nodo no contesta: anota timeout o nodo_caido y devuelve
// sin_respuesta. La línea se queda en la bitácora; el respaldo la pide al
// arrancar o cuando la siguiente llega con hueco. No se reintenta.
func (o *Origen) replicar(pedido string, l Linea, cuerpo []byte) string {
	if !o.primario.Load() {
		return "sin_respaldo"
	}
	if len(o.grupo) == 0 {
		respaldo := o.canalDe(RolRespaldo)
		if respaldo == "" {
			return "sin_respaldo"
		}
		return o.replicarA(pedido, l, cuerpo, NombreRespaldo, respaldo, "")
	}
	// Con el grupo `origenes` la línea va a todos los demás orígenes a la
	// vez, un intento a cada uno, con el mandato de quien escribe. El
	// resultado es «nombre=resultado» por cada uno, separados por comas. Si
	// alguno contesta mandato_viejo, este nodo ya no es el escritor: dispara
	// una ronda y cede.
	o.mu.Lock()
	mandato := strconv.Itoa(o.mandato)
	o.mu.Unlock()
	salida := make([]string, len(o.grupo))
	var wg sync.WaitGroup
	for i, par := range o.grupo {
		if i == o.yo {
			continue
		}
		wg.Add(1)
		go func(i int, nombre string) {
			defer wg.Done()
			salida[i] = nombre + "=" + o.replicarA(pedido, l, cuerpo, nombre, o.canalDeNombre(nombre), mandato)
		}(i, par.Nombre)
	}
	wg.Wait()
	var partes []string
	depuesto := false
	for _, s := range salida {
		if s != "" {
			partes = append(partes, s)
			depuesto = depuesto || strings.HasSuffix(s, "=mandato_viejo")
		}
	}
	if depuesto {
		go o.RondaSucesion()
	}
	if len(partes) == 0 {
		return "sin_respaldo"
	}
	return strings.Join(partes, ",")
}

// replicarA entrega la línea a un destino: un intento, con el plazo.
func (o *Origen) replicarA(pedido string, l Linea, cuerpo []byte, destino, canal, mandato string) string {
	cab := map[string]string{
		protocolo.CabPedidoID: pedido,
		protocolo.CabVersion:  strconv.Itoa(l.Version),
		protocolo.CabMandato:  mandato,
		cabSeq:                strconv.Itoa(l.Seq),
		cabHash:               l.Hash,
		cabBorrado:            strconv.FormatBool(l.Borrado),
	}
	r, err := protocolo.Pedir(canal, o.cfg.Plazo(), http.MethodPost, RutaReplica+l.Recurso, cab, cuerpo)
	resultado := "sin_respuesta"
	var f *transporte.Fallo
	switch {
	case errors.As(err, &f):
		registro.Registrar(o.nombre, pedido, string(f.Clase), registro.D("destino", destino))
	case err != nil:
		registro.Registrar(o.nombre, pedido, "nodo_caido", registro.D("destino", destino), registro.D("causa", "mensaje_ilegible"))
	case r.Estado == http.StatusOK && r.Cabeceras.Get(cabReplica) != "":
		resultado = r.Cabeceras.Get(cabReplica)
	case r.Estado == http.StatusConflict:
		resultado = "hueco"
		if r.Cabeceras.Get(cabReplica) == "mandato_viejo" {
			resultado = "mandato_viejo"
		}
	default:
		registro.Registrar(o.nombre, pedido, "nodo_caido", registro.D("destino", destino), registro.D("causa", "estado_"+strconv.Itoa(r.Estado)))
	}
	registro.Registrar(o.nombre, pedido, "replica", registro.D("recurso", l.Recurso), registro.D("seq", l.Seq),
		registro.D("version", l.Version), registro.D("destino", destino), registro.D("resultado", resultado))
	return resultado
}

// recibirLinea es POST /_replica/<recurso> en el respaldo.
// Entra: la línea en cabeceras y el cuerpo. Sale: 200 con X-Replica
// aplicado o duplicado; 409 si la línea no es la siguiente (y arranca la
// puesta al día); 400 si el hash no coincide con el cuerpo o falta un dato;
// 403 si este nodo es el primario.
// Si el otro nodo no contesta: no aplica; esta llamada es la que recibe.
func (o *Origen) recibirLinea(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if len(o.grupo) == 0 && o.primario.Load() {
		http.Error(w, "el primario no recibe réplica", http.StatusForbidden)
		return
	}
	pedido := r.Header.Get(protocolo.CabPedidoID)
	recurso := strings.TrimPrefix(r.URL.Path, RutaReplica)
	seq, e1 := strconv.Atoi(r.Header.Get(cabSeq))
	version, e2 := strconv.Atoi(r.Header.Get(protocolo.CabVersion))
	borrado, e3 := strconv.ParseBool(r.Header.Get(cabBorrado))
	if !recursoValido(recurso) || e1 != nil || e2 != nil || e3 != nil || seq < 1 || version < 1 {
		http.Error(w, "línea mal formada", http.StatusBadRequest)
		return
	}
	cuerpo, err := protocolo.LeerCuerpo(r.Body, maxCuerpo)
	if err != nil {
		http.Error(w, "cuerpo ilegible", http.StatusBadRequest)
		return
	}
	l := Linea{Seq: seq, Recurso: recurso, Version: version, Hash: r.Header.Get(cabHash), Borrado: borrado}
	if !borrado && hashATexto(hashDe(cuerpo), true) != l.Hash {
		http.Error(w, "el hash no coincide con el cuerpo", http.StatusBadRequest)
		return
	}

	o.mu.Lock()
	if len(o.grupo) > 0 {
		// La línea trae el mandato de quien la escribió. De un mandato menor
		// que el que conozco no se aplica: ese escritor ya fue relevado. De
		// uno que no es el que sigo, tampoco: primero me igualo con él. Eso
		// se hace aquí mismo, con una ronda, antes de contestar: así la
		// primera línea de un primario nuevo no se queda solo en él.
		m, _ := strconv.Atoi(r.Header.Get(protocolo.CabMandato))
		l.Mandato = m
		for vuelta := 0; ; vuelta++ {
			mio, sinc := o.mandato, o.sincronizado
			if m < mio {
				o.mu.Unlock()
				registro.Registrar(o.nombre, pedido, "aplica_bitacora", registro.D("recurso", recurso), registro.D("seq", seq),
					registro.D("mandato", m), registro.D("mandato_local", mio), registro.D("resultado", "mandato_viejo"))
				w.Header().Set(cabReplica, "mandato_viejo")
				w.Header().Set(protocolo.CabMandato, strconv.Itoa(mio))
				w.WriteHeader(http.StatusConflict)
				return
			}
			if m == sinc && !o.primario.Load() {
				break
			}
			o.mu.Unlock()
			if vuelta > 0 {
				registro.Registrar(o.nombre, pedido, "aplica_bitacora", registro.D("recurso", recurso), registro.D("seq", seq),
					registro.D("mandato", m), registro.D("sincronizado", sinc), registro.D("resultado", "otro_mandato"))
				w.Header().Set(cabReplica, "hueco")
				w.WriteHeader(http.StatusConflict)
				return
			}
			o.RondaSucesion()
			o.mu.Lock()
		}
	}
	switch {
	case seq <= o.seq:
		o.mu.Unlock()
		registro.Registrar(o.nombre, pedido, "aplica_bitacora", registro.D("recurso", recurso), registro.D("seq", seq), registro.D("resultado", "duplicado"))
		w.Header().Set(cabReplica, "duplicado")
		w.WriteHeader(http.StatusOK)
		return
	case seq > o.seq+1:
		aplicado := o.seq
		o.mu.Unlock()
		registro.Registrar(o.nombre, pedido, "aplica_bitacora", registro.D("recurso", recurso), registro.D("seq", seq),
			registro.D("aplicado_hasta", aplicado), registro.D("resultado", "hueco"))
		go o.PonerseAlDia(pedido)
		w.Header().Set(cabReplica, "hueco")
		w.WriteHeader(http.StatusConflict)
		return
	}
	err = o.aplicar(l, cuerpo)
	if err == nil {
		o.seq = seq
		o.bitacora = append(o.bitacora, l)
		err = o.persistir()
	}
	o.mu.Unlock()
	if err != nil {
		registro.Registrar(o.nombre, pedido, "aplica_bitacora", registro.D("recurso", recurso), registro.D("seq", seq), registro.D("resultado", "error"))
		http.Error(w, "no se pudo aplicar", http.StatusInternalServerError)
		return
	}
	registro.Registrar(o.nombre, pedido, "aplica_bitacora", registro.D("recurso", recurso), registro.D("seq", seq),
		registro.D("version", version), registro.D("borrado", borrado), registro.D("resultado", "aplicado"))
	w.Header().Set(cabReplica, "aplicado")
	w.WriteHeader(http.StatusOK)
}

// aplicar deja en disco y en la tabla lo que dice una línea. Quien llama
// tiene el cerrojo. Un PUT con versión menor o igual que la local no
// toca nada: ya se aplicó un estado igual o más nuevo (por la puesta al
// día). Un DELETE sí se aplica si este nodo todavía tiene el archivo:
// el escritor de ahora mandó borrar ese nombre, aunque el número coincida
// o sea menor (el DELETE sin copia viva deja versión 1). Si este nodo ya
// lo tiene borrado con versión igual o mayor, no cambia nada.
//
// Entra: la línea y el cuerpo (vacío si se borró). Sale: el error de disco.
// Si el otro nodo no contesta: no aplica; esta función no llama a nadie.
func (o *Origen) aplicar(l Linea, cuerpo []byte) error {
	e := o.est[l.Recurso]
	if l.Borrado {
		if e != nil && !e.existe && e.version >= l.Version {
			return nil
		}
		return o.imponer(l, cuerpo)
	}
	if e != nil && e.version >= l.Version {
		return nil
	}
	return o.imponer(l, cuerpo)
}

// imponer deja en disco y en la tabla lo que dice una línea, sin mirar la
// versión local. Lo usa aplicar, y igualarCon cuando este nodo tiene que
// quedar igual a otro aunque su número fuera mayor. Quien llama tiene el
// cerrojo.
func (o *Origen) imponer(l Linea, cuerpo []byte) error {
	e := o.est[l.Recurso]
	if e == nil {
		e = &estado{}
		o.est[l.Recurso] = e
	}
	if l.Borrado {
		if err := os.Remove(o.ruta(l.Recurso)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		e.version, e.existe, e.hash = l.Version, false, [32]byte{}
		return nil
	}
	if err := os.MkdirAll(o.cfg.Contenido, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(o.ruta(l.Recurso), cuerpo, 0o644); err != nil {
		return err
	}
	e.version, e.existe, e.hash = l.Version, true, hashDe(cuerpo)
	return nil
}

// darBitacora es GET /_bitacora: las líneas con seq mayor que X-Desde, en JSON.
func (o *Origen) darBitacora(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	desde, err := strconv.Atoi(r.Header.Get(cabDesde))
	if err != nil || desde < 0 {
		http.Error(w, "falta X-Desde", http.StatusBadRequest)
		return
	}
	o.mu.Lock()
	resp := respuestaBitacora{SeqActual: o.seq, Lineas: o.lineasDesde(desde)}
	o.mu.Unlock()
	b, _ := json.Marshal(resp)
	registro.Registrar(o.nombre, r.Header.Get(protocolo.CabPedidoID), "da_bitacora", registro.D("desde", desde),
		registro.D("lineas", len(resp.Lineas)), registro.D("seq_actual", resp.SeqActual))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}

// PonerseAlDia pide al primario las líneas desde aplicado_hasta y las
// aplica. Un intento para la bitácora y uno por archivo que cambió.
//
// Entra: el pedido que la dispara («arranque» al levantar el respaldo).
// Sale: nada; deja el resultado en el historial (pide_bitacora).
// Si el otro nodo no contesta: anota el fallo y el respaldo atiende con lo
// que ya tenía. Si falla un archivo, aplica los anteriores y no avanza el
// cursor: la próxima puesta al día vuelve a pedir desde el mismo punto.
// De cada nombre se aplica solo su última línea de la cola, así que un
// archivo que nadie tocó no viaja. Un DELETE de esa cola borra el
// archivo aunque la versión local no sea menor. Solo corre una a la
// vez; si llega otro hueco mientras corre, da otra pasada al terminar.
func (o *Origen) PonerseAlDia(pedido string) {
	if o.primario.Load() {
		return
	}
	o.otraVez.Store(true)
	if !o.alDia.TryLock() {
		return // la que está corriendo da otra pasada al terminar
	}
	defer o.alDia.Unlock()
	for o.otraVez.Swap(false) {
		o.unaPasada(pedido)
	}
}

// unaPasada es un pedido de bitácora y la aplicación de su cola.
func (o *Origen) unaPasada(pedido string) {
	o.mu.Lock()
	desde := o.seq
	o.mu.Unlock()
	cab := map[string]string{protocolo.CabPedidoID: pedido, cabDesde: strconv.Itoa(desde)}
	primario := o.canalDe(RolPrimario)
	if primario == "" {
		// Con `origenes`: este nodo todavía no sigue a ningún primario.
		registro.Registrar(o.nombre, pedido, "pide_bitacora", registro.D("desde", desde), registro.D("resultado", "sin_primario"))
		return
	}
	r, err := protocolo.Pedir(primario, o.cfg.Plazo(), http.MethodGet, RutaBitacora, cab, nil)
	if err != nil || r.Estado != http.StatusOK {
		clase := "nodo_caido"
		var f *transporte.Fallo
		if errors.As(err, &f) {
			clase = string(f.Clase)
		}
		registro.Registrar(o.nombre, pedido, "pide_bitacora", registro.D("desde", desde), registro.D("resultado", clase))
		return
	}
	var rb respuestaBitacora
	if err := json.Unmarshal(r.Cuerpo, &rb); err != nil {
		registro.Registrar(o.nombre, pedido, "pide_bitacora", registro.D("desde", desde), registro.D("resultado", "mensaje_ilegible"))
		return
	}
	// La última línea de cada nombre, en el orden en que aparece.
	ultima := map[string]Linea{}
	var orden []string
	for _, l := range rb.Lineas {
		if _, ok := ultima[l.Recurso]; !ok {
			orden = append(orden, l.Recurso)
		}
		ultima[l.Recurso] = l
	}
	bajados := 0
	for _, nombre := range orden {
		l := ultima[nombre]
		var cuerpo []byte
		if !l.Borrado {
			rg, err := protocolo.Pedir(primario, o.cfg.Plazo(), http.MethodGet, "/"+nombre, map[string]string{protocolo.CabPedidoID: pedido, CabSoloLocal: "si"}, nil)
			if err != nil {
				registro.Registrar(o.nombre, pedido, "pide_bitacora", registro.D("desde", desde), registro.D("recurso", nombre), registro.D("resultado", "sin_respuesta"))
				return
			}
			switch rg.Estado {
			case http.StatusOK:
				v, err := strconv.Atoi(rg.Cabeceras.Get(protocolo.CabVersion))
				if err != nil || v < 1 {
					return
				}
				// El primario puede ir ya por una versión más nueva que la línea.
				l = Linea{Seq: l.Seq, Recurso: nombre, Version: v, Hash: hashATexto(hashDe(rg.Cuerpo), true)}
				cuerpo = rg.Cuerpo
				bajados++
			case http.StatusNotFound:
				l.Borrado, l.Hash = true, ""
			default:
				return
			}
		}
		o.mu.Lock()
		err := o.aplicar(l, cuerpo)
		o.mu.Unlock()
		if err != nil {
			registro.Registrar(o.nombre, pedido, "pide_bitacora", registro.D("recurso", nombre), registro.D("resultado", "error"))
			return
		}
	}
	o.mu.Lock()
	// Una línea que entró por /_replica mientras tanto ya está apuntada.
	for _, l := range rb.Lineas {
		if l.Seq > o.seq {
			o.bitacora = append(o.bitacora, l)
		}
	}
	if rb.SeqActual > o.seq {
		o.seq = rb.SeqActual
	}
	err = o.persistir()
	o.mu.Unlock()
	resultado := "al_dia"
	if err != nil {
		resultado = "error"
	}
	registro.Registrar(o.nombre, pedido, "pide_bitacora", registro.D("desde", desde), registro.D("lineas", len(rb.Lineas)),
		registro.D("archivos", bajados), registro.D("aplicado_hasta", rb.SeqActual), registro.D("resultado", resultado))
}

func recursoValido(recurso string) bool {
	return recurso != "" && !strings.ContainsAny(recurso, "/\\") && !strings.HasPrefix(recurso, ".") && !strings.HasPrefix(recurso, "_")
}
