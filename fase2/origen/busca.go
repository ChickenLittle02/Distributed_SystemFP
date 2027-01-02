// busca.go: si el origen no tiene un archivo, lo busca en las réplicas, y
// al volver ofrece al escritor actual lo que él todavía no tiene (1 ene,
// «El PUT espera a una réplica; si el origen no tiene el archivo, lo busca»).
//
// Responsabilidad: tres cosas que cierran la pérdida de un archivo que
// solo estaba en un disco.
//
//	PUT y DELETE     esperan a que una réplica haya guardado la línea
//	                 (aplicado, duplicado o hueco). Si todas las réplicas
//	                 callan, la publicación responde igual: EXP-J08 pide
//	                 que el primario siga publicando con el respaldo
//	                 apagado.
//	GET del primario si este nodo no conoce el nombre (no es un borrado
//	                 que él recuerde), pregunta a cada réplica con
//	                 X-Solo-Local. Si alguna lo tiene, lo adopta, lo anota
//	                 y lo replica. Si ninguna lo tiene, 404
//	                 file_doesnt_exist. Un borrado que este nodo conoce
//	                 no se busca: esa versión manda.
//	vuelta           antes de igualarCon, el que vuelve ofrece al
//	                 escritor los nombres que él tiene y el escritor no
//	                 cambió. El escritor los adopta. Después se iguala.
//
// El GET con X-Solo-Local no busca: es el que usan la búsqueda, la
// puesta al día y igualarCon, para no preguntarse en círculo y para
// copiar lo que el otro tiene, no lo de un tercero.
//
// No hace: no reintenta, no deja que una réplica publique, no resucita
// un nombre que el escritor actual borró, y no parte el núcleo.
package origen

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

// CabSoloLocal pide el archivo de este nodo, sin buscarlo en otro.
//
// Entra: no aplica. Sale: "X-Solo-Local".
// Si el otro nodo no contesta: no aplica; es solo un nombre.
const CabSoloLocal = "X-Solo-Local"

// RutaOfrecer es POST /_ofrecer/<recurso>: el que vuelve entrega al
// escritor un archivo que el escritor no tiene. Solo por el canal.
//
// Entra: no aplica. Sale: "/_ofrecer/".
// Si el otro nodo no contesta: no aplica.
const RutaOfrecer = "/_ofrecer/"

// hallazgo es un archivo que una réplica todavía tiene.
type hallazgo struct {
	version int
	cuerpo  []byte
	de      string
	ok      bool
}

// replicaGuardo dice si la publicación puede darse por buena.
// Una réplica que aplicó, que ya tenía la línea o que contestó hueco
// (está viva y se pone al día) cuenta como guardada. Si todas callan,
// también: el primario sigue publicando (EXP-J08).
func replicaGuardo(replica string) bool {
	if replica == "" || replica == "sin_respaldo" || replica == "sin_respuesta" {
		return true
	}
	if replica == "aplicado" || replica == "duplicado" || replica == "hueco" {
		return true
	}
	if !strings.Contains(replica, "=") {
		return false
	}
	guardo, contesto := false, false
	for _, p := range strings.Split(replica, ",") {
		_, res, ok := strings.Cut(p, "=")
		if !ok {
			continue
		}
		switch res {
		case "aplicado", "duplicado", "hueco":
			guardo, contesto = true, true
		case "sin_respuesta":
		default:
			contesto = true
		}
	}
	return guardo || !contesto
}

// exigeReplica contesta 503 si había una réplica viva y ninguna guardó
// la línea. Devuelve true si ya contestó.
func (o *Origen) exigeReplica(w http.ResponseWriter, pedido, recurso, replica string) bool {
	if replicaGuardo(replica) {
		return false
	}
	registro.Registrar(o.nombre, pedido, "replica_no_guardo", registro.D("recurso", recurso), registro.D("respaldo", replica))
	w.Header().Set(CabRespaldo, replica)
	http.Error(w, "ninguna réplica guardó la línea", http.StatusServiceUnavailable)
	return true
}

// paresDeBusqueda son los otros orígenes a los que este nodo pregunta
// cuando no tiene el archivo.
func (o *Origen) paresDeBusqueda() []struct{ nombre, canal string } {
	var pares []struct{ nombre, canal string }
	if len(o.grupo) > 0 {
		for i, n := range o.grupo {
			if i == o.yo {
				continue
			}
			if c := o.canalDeNombre(n.Nombre); c != "" {
				pares = append(pares, struct{ nombre, canal string }{n.Nombre, c})
			}
		}
		return pares
	}
	if o.primario.Load() {
		if c := o.canalDe(RolRespaldo); c != "" {
			pares = append(pares, struct{ nombre, canal string }{NombreRespaldo, c})
		}
		return pares
	}
	if c := o.canalDe(RolPrimario); c != "" {
		pares = append(pares, struct{ nombre, canal string }{Nombre, c})
	}
	return pares
}

// buscarEnReplicas pregunta a cada par, un intento, con X-Solo-Local.
// Se queda con la versión más alta que haya llegado con cuerpo.
//
// Entra: el pedido y el nombre. Sale: el hallazgo; ok=false si nadie lo tiene.
// Si el otro nodo no contesta: ese par no cuenta; se mira a los demás.
func (o *Origen) buscarEnReplicas(pedido, recurso string) hallazgo {
	pares := o.paresDeBusqueda()
	if len(pares) == 0 {
		return hallazgo{}
	}
	type uno struct {
		h hallazgo
	}
	salida := make([]uno, len(pares))
	var wg sync.WaitGroup
	cab := map[string]string{protocolo.CabPedidoID: pedido, CabSoloLocal: "si"}
	for i, p := range pares {
		wg.Add(1)
		go func(i int, nombre, canal string) {
			defer wg.Done()
			r, err := protocolo.Pedir(canal, o.cfg.Plazo(), http.MethodGet, "/"+recurso, cab, nil)
			if err != nil || r.Estado != http.StatusOK {
				return
			}
			v, err := strconv.Atoi(r.Cabeceras.Get(protocolo.CabVersion))
			if err != nil || v < 1 {
				return
			}
			salida[i].h = hallazgo{version: v, cuerpo: r.Cuerpo, de: nombre, ok: true}
		}(i, p.nombre, p.canal)
	}
	wg.Wait()
	mejor := hallazgo{}
	for _, u := range salida {
		if u.h.ok && u.h.version >= mejor.version {
			mejor = u.h
		}
	}
	if mejor.ok {
		registro.Registrar(o.nombre, pedido, "busca_replica", registro.D("recurso", recurso),
			registro.D("de", mejor.de), registro.D("version", mejor.version), registro.D("resultado", "hallado"))
	} else {
		registro.Registrar(o.nombre, pedido, "busca_replica", registro.D("recurso", recurso), registro.D("resultado", "nadie"))
	}
	return mejor
}

// adoptarDeReplica deja en este primario un archivo que una réplica tenía
// y él no. Conserva la versión hallada: no es un PUT nuevo. Si este nodo
// ya borró el nombre, no lo resucita. Si ya lo tiene con esa versión o
// una mayor, no toca nada.
//
// Entra: el pedido, el nombre, de quién vino, la versión y el cuerpo.
// Sale: true si después de esto el archivo existe aquí.
// Si el otro nodo no contesta: no aplica; la réplica a los demás es aparte.
func (o *Origen) adoptarDeReplica(pedido, recurso, de string, version int, cuerpo []byte, replicaAhora bool) bool {
	if !o.primario.Load() || version < 1 {
		return false
	}
	o.mu.Lock()
	if e := o.est[recurso]; e != nil && !e.existe {
		o.mu.Unlock()
		return false
	}
	if e := o.est[recurso]; e != nil && e.existe && e.version >= version {
		o.mu.Unlock()
		return true
	}
	if err := os.MkdirAll(o.cfg.Contenido, 0o755); err != nil {
		o.mu.Unlock()
		return false
	}
	if err := os.WriteFile(o.ruta(recurso), cuerpo, 0o644); err != nil {
		o.mu.Unlock()
		return false
	}
	e := o.est[recurso]
	if e == nil {
		e = &estado{}
		o.est[recurso] = e
	}
	e.version, e.hash, e.existe = version, hashDe(cuerpo), true
	linea, err := o.apuntar(recurso)
	lineaIndice, cuerpoIndice, cambioIndice := o.actualizarIndice()
	o.mu.Unlock()
	if err != nil {
		registro.Registrar(o.nombre, pedido, "no_persiste", registro.D("recurso", recurso), registro.D("seq", linea.Seq), registro.D("error", err.Error()))
	}
	registro.Registrar(o.nombre, pedido, "recupera_de_replica", registro.D("recurso", recurso),
		registro.D("version", version), registro.D("de", de), registro.D("seq", linea.Seq))
	entregar := func() {
		o.avisarYReplicar(pedido, linea, cuerpo)
		if cambioIndice {
			o.avisarYReplicar(pedido, lineaIndice, cuerpoIndice)
		}
	}
	if replicaAhora {
		entregar()
	} else {
		// Quien ofreció está esperando esta respuesta: si se le replica
		// ahora, los dos se esperan hasta el plazo.
		go entregar()
	}
	return true
}

// recuperarSiFalta busca el nombre en las réplicas y, si alguna lo tiene,
// lo adopta. Solo el primario. Un borrado conocido no se busca.
func (o *Origen) recuperarSiFalta(pedido, recurso string) bool {
	if !o.primario.Load() {
		return false
	}
	h := o.buscarEnReplicas(pedido, recurso)
	if !h.ok {
		return false
	}
	return o.adoptarDeReplica(pedido, recurso, h.de, h.version, h.cuerpo, true)
}

// recibirOferta es POST /_ofrecer/<recurso> en el escritor: el que vuelve
// entrega un archivo que este nodo no tiene, o tiene con versión menor.
//
// Entra: el cuerpo, X-Version y X-Hash. Sale: 200 si lo adoptó o ya lo
// tenía igual o más nuevo; 409 si este nodo lo borró o no es el escritor;
// 400 si falta un dato o el hash no coincide.
// Si el otro nodo no contesta: no aplica; esta llamada es la que recibe.
func (o *Origen) recibirOferta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if !o.primario.Load() {
		http.Error(w, "solo el escritor adopta una oferta", http.StatusConflict)
		return
	}
	pedido := r.Header.Get(protocolo.CabPedidoID)
	recurso := strings.TrimPrefix(r.URL.Path, RutaOfrecer)
	version, err := strconv.Atoi(r.Header.Get(protocolo.CabVersion))
	if !recursoValido(recurso) || err != nil || version < 1 || recurso == protocolo.RecursoIndice {
		http.Error(w, "oferta mal formada", http.StatusBadRequest)
		return
	}
	cuerpo, err := protocolo.LeerCuerpo(r.Body, maxCuerpo)
	if err != nil {
		http.Error(w, "cuerpo ilegible", http.StatusBadRequest)
		return
	}
	if hashATexto(hashDe(cuerpo), true) != r.Header.Get(cabHash) {
		http.Error(w, "el hash no coincide con el cuerpo", http.StatusBadRequest)
		return
	}
	o.mu.Lock()
	e := o.est[recurso]
	borrado := e != nil && !e.existe
	ya := e != nil && e.existe && e.version >= version
	o.mu.Unlock()
	if borrado {
		registro.Registrar(o.nombre, pedido, "oferta", registro.D("recurso", recurso), registro.D("resultado", "borrado"))
		http.Error(w, "este nombre está borrado", http.StatusConflict)
		return
	}
	if ya {
		w.WriteHeader(http.StatusOK)
		return
	}
	de := r.Header.Get(protocolo.CabRol)
	if de == "" {
		de = "vuelta"
	}
	if !o.adoptarDeReplica(pedido, recurso, de, version, cuerpo, false) {
		http.Error(w, "no se pudo adoptar", http.StatusInternalServerError)
		return
	}
	registro.Registrar(o.nombre, pedido, "oferta", registro.D("recurso", recurso), registro.D("version", version), registro.D("resultado", "adoptado"))
	w.WriteHeader(http.StatusOK)
}

// ofrecerAlJefe entrega al escritor actual los nombres que este nodo
// tiene y el escritor no conoce, o conoce con versión menor. No ofrece
// un nombre que el escritor borró. Se llama antes de igualarCon.
//
// Entra: la posición del escritor y el pedido. Sale: nada.
// Si el otro nodo no contesta: ese nombre no se ofrece; igualarCon
// dirá si el escritor sigue mudo.
func (o *Origen) ofrecerAlJefe(idx int, pedido string) {
	if len(o.grupo) == 0 || idx < 0 || idx >= len(o.grupo) {
		return
	}
	nombre := o.grupo[idx].Nombre
	canal := o.canalDeNombre(nombre)
	if canal == "" {
		return
	}
	o.mu.Lock()
	type local struct {
		nombre  string
		version int
		hash    string
	}
	var lista []local
	for n, e := range o.est {
		if e.existe && n != protocolo.RecursoIndice && recursoValido(n) {
			lista = append(lista, local{n, e.version, hashATexto(e.hash, true)})
		}
	}
	o.mu.Unlock()
	cabLocal := map[string]string{protocolo.CabPedidoID: pedido, CabSoloLocal: "si"}
	for _, loc := range lista {
		rg, err := protocolo.Pedir(canal, o.cfg.Plazo(), http.MethodGet, "/"+loc.nombre, cabLocal, nil)
		if err != nil {
			registro.Registrar(o.nombre, pedido, "ofrece", registro.D("recurso", loc.nombre), registro.D("hacia", nombre), registro.D("resultado", "sin_respuesta"))
			continue
		}
		ver, _ := strconv.Atoi(rg.Cabeceras.Get(protocolo.CabVersion))
		switch {
		case rg.Estado == http.StatusOK && ver >= loc.version:
			continue
		case rg.Estado == http.StatusNotFound && ver >= 1:
			// El escritor recuerda el borrado: no se resucita.
			continue
		case rg.Estado == http.StatusOK && ver >= 1 && ver < loc.version:
			// El que vuelve tiene una versión más alta: con un solo
			// escritor, esa es la que el escritor actual no vio.
		case rg.Estado == http.StatusNotFound:
			// El escritor no conoce el nombre.
		default:
			continue
		}
		cuerpo, err := os.ReadFile(o.ruta(loc.nombre))
		if err != nil || hashATexto(hashDe(cuerpo), true) != loc.hash {
			continue
		}
		cab := map[string]string{
			protocolo.CabPedidoID: pedido,
			protocolo.CabVersion:  strconv.Itoa(loc.version),
			cabHash:               loc.hash,
			protocolo.CabRol:      o.nombre,
		}
		rp, err := protocolo.Pedir(canal, o.cfg.Plazo(), http.MethodPost, RutaOfrecer+loc.nombre, cab, cuerpo)
		resultado := "sin_respuesta"
		if err == nil {
			resultado = "estado_" + strconv.Itoa(rp.Estado)
			if rp.Estado == http.StatusOK {
				resultado = "adoptado"
			}
		}
		registro.Registrar(o.nombre, pedido, "ofrece", registro.D("recurso", loc.nombre), registro.D("hacia", nombre),
			registro.D("version", loc.version), registro.D("resultado", resultado))
	}
}

// quitarLocal borra el archivo y su fila, para las pruebas que simulan
// un origen que perdió un nombre que la réplica sí tiene.
func (o *Origen) quitarLocal(recurso string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	_ = os.Remove(o.ruta(recurso))
	delete(o.est, recurso)
	_ = o.persistir()
}
