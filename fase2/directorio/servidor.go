// Servidor del directorio: el HTTP del canal sobre la tabla.
//
//	POST /_latido/<nombre>  cuerpo Nodo en JSON → 200, o 409 si es de un arranque anterior
//	GET  /_nodos                                → 200
//
// Las tres respuestas traen la foto en JSON: un latido ya devuelve la lista
// y no hace falta otro viaje.
//
// No hace: no llama a los nodos ni a los otros directorios. Confía en quien
// late, igual que el resto del canal en claro.
package directorio

import (
	"encoding/json"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

// Rutas del directorio.
//
// Entra: no aplica. Sale: la ruta HTTP.
// Si el otro nodo no contesta: no aplica; son solo nombres.
const (
	RutaLatido = "/_latido/"
	RutaNodos  = "/_nodos"
)

// maxLatido es de sobra para un Nodo en JSON.
const maxLatido = 4 << 10

// Servidor atiende latidos y consultas.
//
// Entra: no aplica; lo crea NuevoServidor.
// Sale: Handler y Vigilar.
// Si el otro nodo no contesta: Vigilar lo retira al vencer su concesión.
type Servidor struct {
	nombre string
	tabla  *Tabla
}

// NuevoServidor crea el directorio.
//
// Entra: el nombre para el historial y la tabla. Sale: el servidor.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func NuevoServidor(nombre string, t *Tabla) *Servidor { return &Servidor{nombre: nombre, tabla: t} }

// Handler atiende el canal.
//
// Entra: nada. Sale: 200 con la foto; 409 con la foto si el latido es de un
// arranque anterior; 400 si el latido está mal formado; 404 y 405 en lo demás.
// Si el otro nodo no contesta: no aplica; este lado es el que recibe.
func (s *Servidor) Handler() http.Handler { return http.HandlerFunc(s.servir) }

func (s *Servidor) servir(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == RutaNodos:
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
			return
		}
		s.responder(w, http.StatusOK)
	case strings.HasPrefix(r.URL.Path, RutaLatido):
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
			return
		}
		s.latido(w, r)
	default:
		http.Error(w, "ruta desconocida", http.StatusNotFound)
	}
}

func (s *Servidor) latido(w http.ResponseWriter, r *http.Request) {
	datos, err := protocolo.LeerCuerpo(r.Body, maxLatido)
	var n Nodo
	if err != nil || json.Unmarshal(datos, &n) != nil || !valido(n, strings.TrimPrefix(r.URL.Path, RutaLatido)) {
		http.Error(w, "latido mal formado", http.StatusBadRequest)
		return
	}
	estado := http.StatusOK
	switch s.tabla.Latido(n) {
	case Nuevo:
		registro.Registrar(s.nombre, "latido", "registra", registro.D("nodo", n.Nombre), registro.D("rol", n.Rol),
			registro.D("direccion", n.Direccion), registro.D("canal", n.Canal), registro.D("encarnacion", n.Encarnacion))
	case Rechazado:
		estado = http.StatusConflict
		registro.Registrar(s.nombre, "latido", "latido_rechazado", registro.D("nodo", n.Nombre),
			registro.D("causa", "encarnacion_anterior"), registro.D("encarnacion", n.Encarnacion))
	}
	s.responder(w, estado)
}

func (s *Servidor) responder(w http.ResponseWriter, estado int) {
	datos, err := json.Marshal(s.tabla.Foto())
	if err != nil {
		http.Error(w, "foto ilegible", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	_, _ = w.Write(datos)
}

// Vigilar barre la tabla cada sexto de concesión (1 s con 6 s).
//
// Entra: un canal que la termina al cerrarse. Sale: cuando se cierra.
// Si el otro nodo no contesta: anota nodo_retirado. No lo levanta.
func (s *Servidor) Vigilar(fin <-chan struct{}) {
	tic := time.NewTicker(s.tabla.concesion / 6)
	defer tic.Stop()
	for {
		select {
		case <-fin:
			return
		case <-tic.C:
			for _, n := range s.tabla.Barrer() {
				registro.Registrar(s.nombre, "vigila", "nodo_retirado", registro.D("nodo", n.Nombre),
					registro.D("rol", n.Rol), registro.D("canal", n.Canal), registro.D("causa", "sin_latido"))
			}
		}
	}
}

// valido: nombre igual al de la ruta, rol conocido, encarnación positiva y
// direcciones que otro nodo pueda marcar (IP literal concreta y puerto).
func valido(n Nodo, ruta string) bool {
	if n.Nombre == "" || n.Nombre != ruta || strings.ContainsAny(n.Nombre, "/ \t\n") || n.Encarnacion < 1 || !marcable(n.Canal) {
		return false
	}
	switch n.Rol {
	case config.RolBorde:
		return marcable(n.Direccion)
	case config.RolPrimario, config.RolRespaldo, config.RolIntermedia:
		return n.Direccion == "" || marcable(n.Direccion)
	}
	return false
}

func marcable(dir string) bool {
	ap, err := netip.ParseAddrPort(dir)
	return err == nil && ap.Port() != 0 && !ap.Addr().IsUnspecified()
}
