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
// Concurrencia (F2-J11, cerrada por los dos el 21 dic):
// varios pedidos entran a la vez; un cerrojo protege la tabla de versiones y
// cada lectura o escritura de disco con su versión. El cerrojo no se
// sostiene mientras se manda un archivo ni mientras se avisa a los bordes.
//
// Persistencia y respaldo (F2-S22, F2-S23, F2-S24): la versión, el hash y
// la bitácora viven en <contenido>/.estado.json (estado.go) y se recargan
// al arrancar. El mismo programa corre como primario o como respaldo
// (replica.go). Solo el primario publica; el respaldo rechaza PUT y DELETE
// y recibe las líneas del primario.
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
	"sync/atomic"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Nombre es el nodo del historial (logs/origen.log).
//
// Entra: no aplica. Sale: "origen".
// Si el otro nodo no contesta: no aplica.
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

// Origen guarda la tabla de versiones en memoria y la escribe en
// <contenido>/.estado.json en cada cambio (estado.go). Al arrancar la lee.
//
// Entra: no aplica; lo crea Abrir o Nuevo.
// Sale: Handler, CanalHandler, Rol y PonerseAlDia.
// Si el otro nodo no contesta: el aviso y la réplica anotan el fallo y
// no reintentan.
type Origen struct {
	cfg      *config.Config
	rol      string // primario o respaldo
	nombre   string // nodo del historial
	mu       sync.Mutex
	est      map[string]*estado
	seq      int         // última línea de la bitácora; en el respaldo, aplicado_hasta
	bitacora []Linea     // cada cambio, en orden de seq
	alDia    sync.Mutex  // una puesta al día a la vez
	miembros Miembros    // nil: direcciones de la configuración
	otraVez  atomic.Bool // llegó otro hueco mientras corría
}

// Nuevo crea el primario.
//
// Entra: la configuración. Sale: el origen.
// Si el archivo de estado no se puede leer, lo anota y arranca vacío.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func Nuevo(cfg *config.Config) *Origen {
	o, err := Abrir(cfg, RolPrimario)
	if err != nil {
		registro.Registrar(o.nombre, "arranque", "estado_ilegible", registro.D("error", err.Error()))
	}
	return o
}

// Abrir crea el origen con un rol y carga su estado del disco.
//
// Entra: la configuración (su Contenido es la carpeta de este nodo) y el
// rol, primario o respaldo. Sale: el origen y el error de lectura del
// estado, si hubo; con error el origen arranca vacío.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie. El
// respaldo se pone al día después, con PonerseAlDia.
func Abrir(cfg *config.Config, rol string) (*Origen, error) {
	o := &Origen{cfg: cfg, rol: rol, nombre: Nombre, est: map[string]*estado{}}
	if rol == RolRespaldo {
		o.nombre = NombreRespaldo
	}
	err := o.cargar()
	if err != nil {
		o.est, o.seq, o.bitacora = map[string]*estado{}, 0, nil
	}
	if rol == RolPrimario {
		o.escanear()
	}
	return o, err
}

// Miembros es la lista viva que da el directorio (fase2/miembros).
//
// Entra: no aplica. Sale: los bordes vivos y el canal de un rol.
// Si el otro nodo no contesta: es la última lista conocida.
type Miembros interface {
	Bordes() []config.Borde
	Canal(rol string) string
}

// SeguirMiembros hace que este origen busque a los demás en el directorio y
// no en la configuración. Se llama antes de atender.
//
// Entra: la lista viva. Sale: nada.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func (o *Origen) SeguirMiembros(m Miembros) { o.miembros = m }

// destinosAviso es a quién avisa este origen ahora mismo.
func (o *Origen) destinosAviso() []config.Borde {
	if o.miembros == nil {
		return o.cfg.DestinosAviso()
	}
	if !o.cfg.Jerarquia {
		return o.miembros.Bordes()
	}
	if canal := o.miembros.Canal(config.RolIntermedia); canal != "" {
		return []config.Borde{{Nombre: o.cfg.Intermedia.Nombre, Canal: canal}}
	}
	return nil
}

// canalDe es la dirección del otro origen: la del directorio si lo hay, o
// la de la configuración.
func (o *Origen) canalDe(rol string) string {
	switch {
	case o.miembros != nil:
		return o.miembros.Canal(rol)
	case rol == RolRespaldo:
		return o.cfg.Respaldo
	}
	return o.cfg.OrigenCanal
}

// Rol devuelve primario o respaldo.
//
// Entra: nada. Sale: el rol de este proceso.
// Si el otro nodo no contesta: no aplica.
func (o *Origen) Rol() string { return o.rol }

// Handler devuelve el manejador HTTP del origen.
//
// Entra: nada. Sale: el Handler de GET, PUT y DELETE.
// Si el otro nodo no contesta: el aviso y la réplica anotan timeout o
// nodo_caido; la publicación igual responde.
func (o *Origen) Handler() http.Handler { return http.HandlerFunc(o.servir) }

func (o *Origen) servir(w http.ResponseWriter, r *http.Request) {
	recurso := strings.TrimPrefix(r.URL.Path, "/")
	if !recursoValido(recurso) {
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
	case http.MethodPut, http.MethodDelete:
		if o.rol == RolRespaldo {
			// Un solo escritor: el respaldo no publica, conteste o no el primario.
			registro.Registrar(o.nombre, pedido, "rechaza_publicacion", registro.D("recurso", recurso),
				registro.D("metodo", r.Method), registro.D("causa", "respaldo_no_publica"))
			w.Header().Set(protocolo.CabResultado, protocolo.Rechaza)
			http.Error(w, "el respaldo no publica: publique en el primario", http.StatusForbidden)
			return
		}
		if recurso == protocolo.RecursoIndice {
			// La lista la escribe el origen; nadie la publica.
			registro.Registrar(o.nombre, pedido, "rechaza_publicacion", registro.D("recurso", recurso),
				registro.D("metodo", r.Method), registro.D("causa", "nombre_reservado"))
			http.Error(w, "nombre reservado: la lista la escribe el origen", http.StatusBadRequest)
			return
		}
		if r.Method == http.MethodPut {
			o.put(w, r, pedido, recurso)
		} else {
			o.delete(w, pedido, recurso)
		}
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
	}
}

func (o *Origen) ruta(recurso string) string { return filepath.Join(o.cfg.Contenido, recurso) }

// leer devuelve versión y bytes de un recurso, y detecta cambios hechos en
// disco por fuera (hash distinto: versión+1; desapareció: versión+1). Cada
// subida de versión agrega una línea a la bitácora y se persiste (F2-S24).
// En el respaldo no sube nada: su disco solo cambia por la réplica.
// Quien llama tiene el cerrojo.
func (o *Origen) leer(recurso string) (int, []byte, bool) {
	if o.rol == RolRespaldo {
		return o.leerRespaldo(recurso)
	}
	datos, err := os.ReadFile(o.ruta(recurso))
	e := o.est[recurso]
	if err != nil {
		if e != nil && e.existe {
			e.version++
			e.existe = false
			e.hash = [32]byte{}
			o.apuntarCambioDeDisco(recurso)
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
		o.apuntarCambioDeDisco(recurso)
	case !e.existe || e.hash != h:
		e.version++
		e.hash, e.existe = h, true
		o.apuntarCambioDeDisco(recurso)
	}
	return e.version, datos, true
}

// apuntarCambioDeDisco agrega la línea de una versión que subió porque el
// disco cambió. Si no se puede persistir, lo anota y sigue atendiendo.
func (o *Origen) apuntarCambioDeDisco(recurso string) {
	if l, err := o.apuntar(recurso); err != nil {
		registro.Registrar(o.nombre, "disco", "no_persiste", registro.D("recurso", recurso), registro.D("seq", l.Seq), registro.D("error", err.Error()))
	}
}

// leerRespaldo sirve lo que la réplica dejó: la versión de la tabla y los
// bytes del disco. Si el disco no coincide con el hash, no lo sirve.
func (o *Origen) leerRespaldo(recurso string) (int, []byte, bool) {
	e := o.est[recurso]
	if e == nil {
		return 0, nil, false
	}
	if !e.existe {
		return e.version, nil, false
	}
	datos, err := os.ReadFile(o.ruta(recurso))
	if err != nil || sha256.Sum256(datos) != e.hash {
		return e.version, nil, false
	}
	return e.version, datos, true
}

// get atiende GET /<recurso>.
//
// Entra: la petición, el pedido_id y el nombre. Sale: 200 con el archivo y
// X-Version; 304 sin cuerpo si X-Version-Local coincide; 404 si no está.
// El 404 lleva X-Version solo si este nodo sabe que se borró, y en qué
// versión. Sin X-Version quiere decir «no lo conozco», o que el disco del
// respaldo no coincide con su hash: eso no prueba un borrado.
// Si el otro nodo no contesta: no aplica; esta función solo responde.
func (o *Origen) get(w http.ResponseWriter, r *http.Request, pedido, recurso string) {
	o.mu.Lock()
	version, datos, existe := o.leer(recurso)
	e := o.est[recurso]
	borrado := e != nil && !e.existe
	o.mu.Unlock()

	if !existe {
		registro.Registrar(o.nombre, pedido, "responde", registro.D("recurso", recurso), registro.D("resultado", protocolo.FileDoesntExist))
		w.Header().Set(protocolo.CabResultado, protocolo.FileDoesntExist)
		if borrado {
			w.Header().Set(protocolo.CabVersion, strconv.Itoa(version))
		}
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set(protocolo.CabVersion, strconv.Itoa(version))
	local := r.Header.Get(protocolo.CabVersionLocal)
	if local == strconv.Itoa(version) {
		registro.Registrar(o.nombre, pedido, "responde", registro.D("recurso", recurso), registro.D("version", version), registro.D("misma", "si"))
		w.Header().Set(protocolo.CabMisma, "si")
		w.WriteHeader(http.StatusNotModified)
		return
	}
	datosLog := []registro.Dato{registro.D("recurso", recurso), registro.D("version", version)}
	if local != "" {
		datosLog = append(datosLog, registro.D("misma", "no"))
		w.Header().Set(protocolo.CabMisma, "no")
	}
	registro.Registrar(o.nombre, pedido, "responde", datosLog...)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(datos)
}

// put atiende PUT /<recurso> en el primario.
//
// Entra: la petición con el cuerpo, el pedido_id y el nombre. Sale: 200 con
// X-Version, X-Bordes-Avisados y X-Respaldo; 413 si el cuerpo pasa el tope;
// 500 si no se pudo escribir el archivo (nada cambió) o el estado (cambió y
// se avisó, pero no sobrevive a un reinicio).
// Si el otro nodo no contesta: el aviso y la réplica lo anotan y la
// publicación responde igual.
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
	linea, err := o.apuntar(recurso)
	lineaIndice, cuerpoIndice, cambioIndice := o.actualizarIndice()
	o.mu.Unlock()
	if err != nil {
		// El archivo y la versión en memoria ya cambiaron: el aviso sale
		// igual, para que ningún borde siga dando la copia anterior como
		// fresca. Quien publicó recibe 500 porque el cambio no sobrevive a
		// un reinicio.
		registro.Registrar(o.nombre, pedido, "no_persiste", registro.D("recurso", recurso), registro.D("seq", linea.Seq), registro.D("error", err.Error()))
	}

	registro.Registrar(o.nombre, pedido, "publica", registro.D("recurso", recurso), registro.D("version", version), registro.D("metodo", "PUT"), registro.D("seq", linea.Seq))
	avisados, replica := o.avisarYReplicar(pedido, linea, cuerpo)
	if cambioIndice { // después, para que el respaldo reciba las líneas en orden de seq
		o.avisarYReplicar(pedido, lineaIndice, cuerpoIndice)
	}
	w.Header().Set(protocolo.CabVersion, strconv.Itoa(version))
	w.Header().Set(protocolo.CabBordes, lista(avisados))
	w.Header().Set(CabRespaldo, replica)
	if err != nil {
		http.Error(w, "no se pudo guardar el estado", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// delete atiende DELETE /<recurso> en el primario.
//
// Entra: el pedido_id y el nombre. Sale: 200 con la versión del borrado, o
// 404 file_doesnt_exist si no estaba (anota responde y no avisa).
// Si el otro nodo no contesta: igual que put.
func (o *Origen) delete(w http.ResponseWriter, pedido, recurso string) {
	o.mu.Lock()
	_, _, existe := o.leer(recurso)
	if !existe {
		o.mu.Unlock()
		// Mismo historial que un GET de un nombre ausente: no cambia nada y
		// no avisa a nadie, pero el pedido deja su línea.
		registro.Registrar(o.nombre, pedido, "responde", registro.D("recurso", recurso),
			registro.D("resultado", protocolo.FileDoesntExist), registro.D("metodo", "DELETE"))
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
	linea, err := o.apuntar(recurso)
	lineaIndice, cuerpoIndice, cambioIndice := o.actualizarIndice()
	o.mu.Unlock()
	if err != nil {
		// El archivo y la versión en memoria ya cambiaron: el aviso sale
		// igual, para que ningún borde siga dando la copia anterior como
		// fresca. Quien publicó recibe 500 porque el cambio no sobrevive a
		// un reinicio.
		registro.Registrar(o.nombre, pedido, "no_persiste", registro.D("recurso", recurso), registro.D("seq", linea.Seq), registro.D("error", err.Error()))
	}

	registro.Registrar(o.nombre, pedido, "publica", registro.D("recurso", recurso), registro.D("version", version), registro.D("metodo", "DELETE"), registro.D("seq", linea.Seq))
	avisados, replica := o.avisarYReplicar(pedido, linea, nil)
	if cambioIndice {
		o.avisarYReplicar(pedido, lineaIndice, cuerpoIndice)
	}
	w.Header().Set(protocolo.CabVersion, strconv.Itoa(version))
	w.Header().Set(protocolo.CabBordes, lista(avisados))
	w.Header().Set(CabRespaldo, replica)
	if err != nil {
		http.Error(w, "no se pudo guardar el estado", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// CabRespaldo dice, en la respuesta de PUT y DELETE, qué pasó con la línea
// en el respaldo: aplicado, duplicado, hueco, sin_respuesta o sin_respaldo.
//
// Entra: no aplica. Sale: "X-Respaldo".
// Si el otro nodo no contesta: no aplica; el valor sin_respuesta lo pone
// replicar cuando el respaldo calla.
const CabRespaldo = "X-Respaldo"

// avisarYReplicar manda a la vez el aviso a los bordes (o a la intermedia)
// y la línea al respaldo, y espera a los dos. Cada uno es un intento con el
// plazo, así que la publicación tarda como mucho un plazo más.
func (o *Origen) avisarYReplicar(pedido string, l Linea, cuerpo []byte) ([]string, string) {
	var replica string
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		replica = o.replicar(pedido, l, cuerpo)
	}()
	avisados := o.invalidar(pedido, l.Recurso, l.Version, l.Borrado)
	wg.Wait()
	return avisados, replica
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
	destinos := o.destinosAviso()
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
			r, err := protocolo.Pedir(b.Canal, o.cfg.PlazoAviso(), http.MethodPost, protocolo.RutaInvalidar+recurso, cab, nil)
			salida[i] = res{nombre: b.Nombre, clase: "sin_respuesta"}
			var f *transporte.Fallo
			switch {
			case errors.As(err, &f):
				registro.Registrar(o.nombre, pedido, string(f.Clase), registro.D("destino", b.Nombre))
			case err != nil:
				registro.Registrar(o.nombre, pedido, "nodo_caido", registro.D("destino", b.Nombre), registro.D("causa", "mensaje_ilegible"))
			case r.Estado == http.StatusOK:
				salida[i].clase = "aplicado"
			case r.Estado == http.StatusAccepted:
				salida[i].clase = "perdido"
			default:
				registro.Registrar(o.nombre, pedido, "nodo_caido", registro.D("destino", b.Nombre), registro.D("causa", "estado_"+strconv.Itoa(r.Estado)))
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
	registro.Registrar(o.nombre, pedido, "invalidar", registro.D("recurso", recurso), registro.D("version", version),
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
