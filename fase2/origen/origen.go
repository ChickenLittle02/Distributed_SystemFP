// Package origen es el origen nativo de la fase 2 (F2-S04, S06, S07, S21).
//
// Responsabilidad: dueño de la versión de referencia de cada archivo de
// <contenido>/. Atiende por HTTP (un http.Handler):
//
//	GET /<recurso>     200 con archivo y X-Version; con X-Version-Local igual
//	                   a la actual, 304 sin cuerpo (revalidación); 404 si no existe.
//	PUT /<recurso>     crea o reemplaza, sube la versión e invalida a quien
//	                   tiene debajo: los bordes, o la intermedia si jerarquia.
//	DELETE /<recurso>  borra, sube la versión e invalida igual.
//
// El mismo manejador se sirve por net/http (quien publica) y por
// protocolo.Servir sobre transporte (los bordes).
//
// Concurrencia (F2-J11, propuesta de Samy, pendiente del cierre con Rubén):
// varios pedidos entran a la vez; un cerrojo protege la tabla de versiones y
// cada lectura o escritura de disco con su versión. El cerrojo no se
// sostiene mientras se manda un archivo ni mientras se avisa a los bordes.
//
// No hace: no guarda copias, no aplica TTL ni STALE_LIMIT, no abre sockets
// (avisa con protocolo.Pedir) y no reintenta un aviso.
package origen

import (
	"crypto/sha256"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Nombre es el nodo del historial (logs/origen.log).
const Nombre = "origen"

// maxCuerpo es el mismo tope que protocolo.MaxCuerpo: un PUT de 1 GB
// o más entra entero. Si pasa, se responde 413 y no se escribe un
// archivo recortado. El cuerpo no se mira para ver si es texto.
const maxCuerpo = protocolo.MaxCuerpo

type estado struct {
	version int
	hash    [32]byte
	existe  bool
}

// Origen guarda las versiones en memoria (se pierden al reiniciar, igual
// que en la fase 1: la versión es el hash al primer contacto).
type Origen struct {
	cfg *config.Config
	mu  sync.Mutex
	est map[string]*estado
}

// Nuevo crea el origen. Entra: la configuración. Sale: el origen.
func Nuevo(cfg *config.Config) *Origen {
	return &Origen{cfg: cfg, est: map[string]*estado{}}
}

// Handler devuelve el manejador HTTP del origen.
func (o *Origen) Handler() http.Handler { return http.HandlerFunc(o.servir) }

func (o *Origen) servir(w http.ResponseWriter, r *http.Request) {
	recurso := strings.TrimPrefix(r.URL.Path, "/")
	if recurso == "" || strings.ContainsAny(recurso, "/\\") || strings.HasPrefix(recurso, ".") || strings.HasPrefix(recurso, "_") {
		http.Error(w, "recurso no válido", http.StatusBadRequest)
		return
	}
	pedido := r.Header.Get(protocolo.CabPedidoID)
	if pedido == "" {
		pedido = protocolo.NuevoPedidoID()
	}
	switch r.Method {
	case http.MethodGet:
		o.get(w, r, pedido, recurso)
	case http.MethodPut:
		o.put(w, r, pedido, recurso)
	case http.MethodDelete:
		o.delete(w, pedido, recurso)
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
	}
}

func (o *Origen) ruta(recurso string) string { return filepath.Join(o.cfg.Contenido, recurso) }

// leer devuelve versión y bytes de un recurso, y detecta cambios hechos en
// disco por fuera (hash distinto: versión+1; desapareció: versión+1).
// Quien llama tiene el cerrojo.
func (o *Origen) leer(recurso string) (int, []byte, bool) {
	datos, err := os.ReadFile(o.ruta(recurso))
	e := o.est[recurso]
	if err != nil {
		if e != nil && e.existe {
			e.version++
			e.existe = false
			e.hash = [32]byte{}
		}
		if e == nil {
			return 0, nil, false
		}
		return e.version, nil, false
	}
	h := sha256.Sum256(datos)
	switch {
	case e == nil:
		e = &estado{version: 1, hash: h, existe: true}
		o.est[recurso] = e
	case !e.existe || e.hash != h:
		e.version++
		e.hash, e.existe = h, true
	}
	return e.version, datos, true
}

func (o *Origen) get(w http.ResponseWriter, r *http.Request, pedido, recurso string) {
	o.mu.Lock()
	version, datos, existe := o.leer(recurso)
	o.mu.Unlock()

	if !existe {
		registro.Registrar(Nombre, pedido, "responde", registro.D("recurso", recurso), registro.D("resultado", protocolo.FileDoesntExist))
		w.Header().Set(protocolo.CabResultado, protocolo.FileDoesntExist)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set(protocolo.CabVersion, strconv.Itoa(version))
	local := r.Header.Get(protocolo.CabVersionLocal)
	if local == strconv.Itoa(version) {
		registro.Registrar(Nombre, pedido, "responde", registro.D("recurso", recurso), registro.D("version", version), registro.D("misma", "si"))
		w.Header().Set(protocolo.CabMisma, "si")
		w.WriteHeader(http.StatusNotModified)
		return
	}
	datosLog := []registro.Dato{registro.D("recurso", recurso), registro.D("version", version)}
	if local != "" {
		datosLog = append(datosLog, registro.D("misma", "no"))
		w.Header().Set(protocolo.CabMisma, "no")
	}
	registro.Registrar(Nombre, pedido, "responde", datosLog...)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(datos)
}

func (o *Origen) put(w http.ResponseWriter, r *http.Request, pedido, recurso string) {
	cuerpo, err := protocolo.LeerCuerpo(r.Body, maxCuerpo)
	if err != nil {
		if errors.Is(err, protocolo.ErrCuerpoGrande) {
			http.Error(w, "cuerpo demasiado grande", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "cuerpo ilegible", http.StatusBadRequest)
		return
	}
	o.mu.Lock()
	_ = os.MkdirAll(o.cfg.Contenido, 0o755)
	if err := os.WriteFile(o.ruta(recurso), cuerpo, 0o644); err != nil {
		o.mu.Unlock()
		http.Error(w, "no se pudo escribir", http.StatusInternalServerError)
		return
	}
	// PUT siempre sube la versión, aunque el contenido sea igual (F2-S04);
	// un recurso nuevo empieza en 1. Se fija el hash aquí para que el
	// siguiente GET no cuente este mismo cambio otra vez.
	e := o.est[recurso]
	if e == nil {
		e = &estado{}
		o.est[recurso] = e
	}
	e.version++
	e.hash, e.existe = sha256.Sum256(cuerpo), true
	version := e.version
	o.mu.Unlock()

	registro.Registrar(Nombre, pedido, "publica", registro.D("recurso", recurso), registro.D("version", version), registro.D("metodo", "PUT"))
	avisados := o.invalidar(pedido, recurso, version, false)
	w.Header().Set(protocolo.CabVersion, strconv.Itoa(version))
	w.Header().Set(protocolo.CabBordes, lista(avisados))
	w.WriteHeader(http.StatusOK)
}

func (o *Origen) delete(w http.ResponseWriter, pedido, recurso string) {
	o.mu.Lock()
	_, _, existe := o.leer(recurso)
	if !existe {
		o.mu.Unlock()
		w.Header().Set(protocolo.CabResultado, protocolo.FileDoesntExist)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err := os.Remove(o.ruta(recurso)); err != nil && !errors.Is(err, os.ErrNotExist) {
		o.mu.Unlock()
		http.Error(w, "no se pudo borrar", http.StatusInternalServerError)
		return
	}
	e := o.est[recurso]
	e.version++
	e.existe = false
	e.hash = [32]byte{}
	version := e.version
	o.mu.Unlock()

	registro.Registrar(Nombre, pedido, "publica", registro.D("recurso", recurso), registro.D("version", version), registro.D("metodo", "DELETE"))
	avisados := o.invalidar(pedido, recurso, version, true)
	w.Header().Set(protocolo.CabVersion, strconv.Itoa(version))
	w.Header().Set(protocolo.CabBordes, lista(avisados))
	w.WriteHeader(http.StatusOK)
}

// invalidar avisa a quien tiene debajo: la lista de bordes, o la
// intermedia si jerarquia (F2-S06, F2-R22). Cada uno en su goroutine y
// con el plazo de la configuración.
//
// Entra: pedido, recurso, versión nueva y si el recurso se borró.
// Sale: los nodos que aplicaron el aviso (200), en orden de lista.
// Si el otro nodo no contesta: anota timeout o nodo_caido y ese nodo no
// entra en bordes=; si contesta 202 (recibió y no aplicó) entra en perdido=.
// No reintenta: un nodo que no se enteró lo averigua al revalidar.
func (o *Origen) invalidar(pedido, recurso string, version int, borrado bool) []string {
	type res struct {
		nombre, clase string // clase: aplicado | perdido | sin_respuesta
	}
	destinos := o.cfg.DestinosAviso()
	salida := make([]res, len(destinos))
	var wg sync.WaitGroup
	for i, b := range destinos {
		wg.Add(1)
		go func(i int, b config.Borde) {
			defer wg.Done()
			cab := map[string]string{
				protocolo.CabPedidoID: pedido,
				protocolo.CabVersion:  strconv.Itoa(version),
			}
			if borrado {
				cab[protocolo.CabResultado] = protocolo.FileDoesntExist
			}
			r, err := protocolo.Pedir(b.Canal, o.cfg.Plazo(), http.MethodPost, protocolo.RutaInvalidar+recurso, cab, nil)
			salida[i] = res{nombre: b.Nombre, clase: "sin_respuesta"}
			var f *transporte.Fallo
			switch {
			case errors.As(err, &f):
				registro.Registrar(Nombre, pedido, string(f.Clase), registro.D("destino", b.Nombre))
			case err != nil:
				registro.Registrar(Nombre, pedido, "nodo_caido", registro.D("destino", b.Nombre), registro.D("causa", "mensaje_ilegible"))
			case r.Estado == http.StatusOK:
				salida[i].clase = "aplicado"
			case r.Estado == http.StatusAccepted:
				salida[i].clase = "perdido"
			default:
				registro.Registrar(Nombre, pedido, "nodo_caido", registro.D("destino", b.Nombre), registro.D("causa", "estado_"+strconv.Itoa(r.Estado)))
			}
		}(i, b)
	}
	wg.Wait()

	var aplicados, perdidos, mudos []string
	for _, s := range salida {
		switch s.clase {
		case "aplicado":
			aplicados = append(aplicados, s.nombre)
		case "perdido":
			perdidos = append(perdidos, s.nombre)
		default:
			mudos = append(mudos, s.nombre)
		}
	}
	registro.Registrar(Nombre, pedido, "invalidar", registro.D("recurso", recurso), registro.D("version", version),
		registro.D("bordes", lista(aplicados)), registro.D("perdido", lista(perdidos)), registro.D("sin_respuesta", lista(mudos)))
	return aplicados
}

func lista(xs []string) string {
	if len(xs) == 0 {
		return "-"
	}
	sort.Strings(xs)
	return strings.Join(xs, ",")
}
