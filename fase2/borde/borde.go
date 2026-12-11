// Package borde es el borde nativo de la fase 2 (F2-R03, F2-R04, F2-R05).
//
// Responsabilidad: guardar copias en memoria y contestar GET /<recurso> al
// lector. Dentro del TTL, y si no está invalidada, la copia se entrega y no
// se llama al origen. Si no hay copia, o está invalidada, se baja el archivo
// entero del origen, sin X-Version-Local. Si está obsoleta y no invalidada,
// se revalida con esa versión. Si el borde está lleno y el nombre es nuevo,
// antes sale la copia menos usada recientemente.
//
// El aviso del origen entra por otro manejador, Avisos: POST
// /_invalidar/<recurso>. Aplicarlo marca la copia y no la borra. El
// interruptor PerderAvisos deja el aviso sin aplicar.
//
// La función de caché no ve el HTTP. Pedir recibe el nombre y devuelve
// resultado, versión y bytes. El manejador de net/http es el único que lee
// la petición del lector y escribe su respuesta, en la dirección del lector.
// El canal de los avisos lo abre el ejecutable, con transporte.Escuchar y
// protocolo.Servir. Este paquete no abre sockets.
//
// Concurrencia (F2-J11): varios pedidos pueden entrar a la vez. Un cerrojo
// protege el mapa, el orden LRU y la marca. No se sostiene mientras se baja
// el archivo del origen, ni mientras se escribe la respuesta al lector, ni
// mientras se escribe la respuesta del aviso.
//
// No hace: no sirve una copia vencida cuando el origen no contesta (eso es
// STALE_LIMIT, F2-R06), no abre sockets y no tiene una segunda política
// (FIFO no entra). No acepta PUT ni DELETE del lector.
package borde

import (
	"container/list"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Entrega es lo que devuelve la caché. No es una respuesta HTTP.
type Entrega struct {
	Resultado string
	Version   int
	Bytes     []byte
}

type copia struct {
	recurso    string
	version    int
	bytes      []byte
	expira     time.Time
	invalidada bool
}

// estado es fresca, obsoleta o invalidada. La marca gana al reloj.
func (c *copia) estado(ahora time.Time) string {
	if c.invalidada {
		return "invalidada"
	}
	if ahora.Before(c.expira) {
		return "fresca"
	}
	return "obsoleta"
}

// Borde guarda las copias de un nodo. Se pierden al reiniciar.
// orden va de la menos usada (frente) a la más usada (final).
type Borde struct {
	nombre       string
	cfg          *config.Config
	capacidad    int
	mu           sync.Mutex
	copias       map[string]*list.Element
	orden        *list.List
	ahora        func() time.Time
	pierdeAvisos bool // el aviso llega, no se aplica y se responde 202
}

// Nuevo crea un borde vacío.
//
// Entra: el nombre del nodo (logs/<nombre>.log) y la configuración (TTL,
// plazo, canal del origen y capacidad). Sale: el borde, sin copias.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
// Una capacidad de cero o menos queda en 2, el mismo tope de la fase 1.
func Nuevo(nombre string, cfg *config.Config) *Borde {
	capacidad := cfg.Capacidad
	if capacidad <= 0 {
		capacidad = 2
	}
	return &Borde{
		nombre:    nombre,
		cfg:       cfg,
		capacidad: capacidad,
		copias:    map[string]*list.Element{},
		orden:     list.New(),
		ahora:     time.Now,
	}
}

// MarcarInvalidada deja la copia de ese nombre marcada. No la borra.
//
// Entra: el nombre del recurso. Sale: true si había copia y quedó marcada.
// Si el otro nodo no contesta: no aplica; no llama a nadie.
// El POST /_invalidar hace este mismo efecto bajo el cerrojo, en Avisos.
// Una copia marcada no se sirve como hit y no se revalida.
func (b *Borde) MarcarInvalidada(recurso string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	el := b.copias[recurso]
	if el == nil {
		return false
	}
	el.Value.(*copia).invalidada = true
	return true
}

// PerderAvisos simula que el aviso llega y este borde no lo aplica.
//
// Entra: true para no aplicar los avisos que lleguen, false para volver a
// aplicarlos. Sale: el valor que quedó guardado.
// Si el otro nodo no contesta: no aplica; no llama a nadie. El aviso que sí
// llega se responde 202, la copia no se marca y no hay reintento. Si sigue
// fresca, el pedido siguiente es hit.
func (b *Borde) PerderAvisos(activo bool) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.pierdeAvisos = activo
	return b.pierdeAvisos
}

// Avisos es el POST /_invalidar/<recurso> del canal. No es el GET del lector.
//
// Entra: la petición HTTP que protocolo.Servir ya leyó del canal. Sale: 200
// si la copia quedó marcada (o no había copia y el aviso se aceptó), 202 si
// PerderAvisos está activo, 400 si el nombre no es un recurso y 405 si el
// método no es POST.
// Si el otro nodo no contesta: no aplica; esta llamada es la que recibe. Un
// POST que no llega no marca nada y no escribe invalidacion_perdida. No se
// reintenta. El cerrojo cubre la marca. No se sostiene mientras se anota ni
// mientras se escribe esta respuesta.
// Aunque el aviso traiga X-Resultado=file_doesnt_exist, la copia se marca y
// no se borra. La borra el GET siguiente, si el origen responde 404.
func (b *Borde) Avisos() http.Handler { return http.HandlerFunc(b.aviso) }

func (b *Borde) aviso(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if !strings.HasPrefix(r.URL.Path, protocolo.RutaInvalidar) {
		http.Error(w, "recurso no válido", http.StatusBadRequest)
		return
	}
	recurso := strings.TrimPrefix(r.URL.Path, protocolo.RutaInvalidar)
	if !recursoValido(recurso) {
		http.Error(w, "recurso no válido", http.StatusBadRequest)
		return
	}
	pedido := r.Header.Get(protocolo.CabPedidoID)
	version, _ := strconv.Atoi(r.Header.Get(protocolo.CabVersion))

	b.mu.Lock()
	el := b.copias[recurso]
	habia := el != nil
	versionLocal := 0
	if habia {
		versionLocal = el.Value.(*copia).version
	}
	pierde := b.pierdeAvisos
	if !pierde && habia {
		el.Value.(*copia).invalidada = true
	}
	b.mu.Unlock()

	datos := []registro.Dato{registro.D("recurso", recurso)}
	if habia {
		datos = append(datos, registro.D("version_local", versionLocal))
	}
	if version >= 1 {
		datos = append(datos, registro.D("version", version))
	}
	if pierde {
		registro.Registrar(b.nombre, pedido, "invalidacion_perdida", datos...)
		w.WriteHeader(http.StatusAccepted)
		return
	}
	habiaCopia := "no"
	if habia {
		habiaCopia = "si"
	}
	datos = append(datos, registro.D("habia_copia", habiaCopia))
	registro.Registrar(b.nombre, pedido, "invalidacion_recibida", datos...)
	w.WriteHeader(http.StatusOK)
}

// Handler es el GET del lector.
//
// Entra: la petición HTTP. Sale: 200 con hit o miss y el archivo, 404 con
// file_doesnt_exist, 503 con rechaza, 400 si el nombre no es un recurso y
// 405 si el método no es GET.
// Si el otro nodo no contesta: lo decide Pedir. Este método solo escribe
// ese resultado. PUT y DELETE no miran la caché ni el origen.
func (b *Borde) Handler() http.Handler { return http.HandlerFunc(b.servir) }

func (b *Borde) servir(w http.ResponseWriter, r *http.Request) {
	recurso := strings.TrimPrefix(r.URL.Path, "/")
	if !recursoValido(recurso) {
		http.Error(w, "recurso no válido", http.StatusBadRequest)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	pedido := r.Header.Get(protocolo.CabPedidoID)
	if pedido == "" {
		pedido = protocolo.NuevoPedidoID()
	}
	e := b.Pedir(pedido, recurso)
	w.Header().Set(protocolo.CabPedidoID, pedido)
	w.Header().Set(protocolo.CabResultado, e.Resultado)
	switch e.Resultado {
	case protocolo.Hit, protocolo.Miss:
		w.Header().Set(protocolo.CabVersion, strconv.Itoa(e.Version))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(e.Bytes)
	case protocolo.FileDoesntExist:
		w.WriteHeader(http.StatusNotFound)
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
	}
}

func recursoValido(recurso string) bool {
	return recurso != "" &&
		!strings.ContainsAny(recurso, "/\\") &&
		!strings.HasPrefix(recurso, ".") &&
		!strings.HasPrefix(recurso, "_")
}

// Pedir es la función de caché. No ve el HTTP.
//
// Entra: el pedido_id (ya sacado de la cabecera, o creado por el manejador)
// y el nombre del recurso.
// Sale: resultado, versión y bytes. hit y miss traen versión y bytes.
// file_doesnt_exist y rechaza van sin versión y sin bytes. Una copia fresca
// es hit y no llama al origen. Una obsoleta, si no está invalidada, revalida:
// 304 con X-Misma=si devuelve hit con los bytes ya guardados; 200 devuelve
// miss con lo que mandó el origen. Una invalidada, o una que no está, baja
// el archivo entero y no manda X-Version-Local.
// Si el otro nodo no contesta: anota timeout o nodo_caido y devuelve rechaza.
// No borra la copia que ya estaba y no la sirve: ni vencida ni invalidada.
// Servirla vencida con el origen en silencio es F2-R06.
func (b *Borde) Pedir(pedido, recurso string) Entrega {
	b.mu.Lock()
	el := b.copias[recurso]
	ahora := b.ahora()
	var c *copia
	if el != nil {
		c = el.Value.(*copia)
	}
	if c != nil && !c.invalidada && ahora.Before(c.expira) {
		b.orden.MoveToBack(el)
		version, datos := c.version, clonar(c.bytes)
		b.mu.Unlock()
		registro.Registrar(b.nombre, pedido, "hit",
			registro.D("recurso", recurso), registro.D("version", version), registro.D("estado", "fresca"))
		return Entrega{Resultado: protocolo.Hit, Version: version, Bytes: datos}
	}
	datosMiss := []registro.Dato{registro.D("recurso", recurso), registro.D("causa", "no_esta")}
	revalidar := false
	versionLocal := 0
	if c != nil && c.invalidada {
		datosMiss = []registro.Dato{
			registro.D("recurso", recurso), registro.D("causa", "invalidada"),
			registro.D("version", c.version), registro.D("estado", "invalidada"),
		}
	} else if c != nil {
		revalidar = true
		versionLocal = c.version
		datosMiss = []registro.Dato{
			registro.D("recurso", recurso), registro.D("causa", "expirada"),
			registro.D("version", c.version), registro.D("expira", hora(c.expira)),
			registro.D("estado", "obsoleta"),
		}
	}
	b.mu.Unlock()

	registro.Registrar(b.nombre, pedido, "miss", datosMiss...)
	registro.Registrar(b.nombre, pedido, "pide_origen", registro.D("recurso", recurso))

	cab := map[string]string{protocolo.CabPedidoID: pedido}
	if revalidar {
		cab[protocolo.CabVersionLocal] = strconv.Itoa(versionLocal)
	}
	resp, err := protocolo.Pedir(b.cfg.OrigenCanal, b.cfg.Plazo(), http.MethodGet, "/"+recurso, cab, nil)
	if err != nil {
		return b.sinOrigen(pedido, recurso, err)
	}
	switch resp.Estado {
	case http.StatusNotFound:
		return b.noExiste(pedido, recurso)
	case http.StatusNotModified:
		if revalidar && resp.Cabeceras.Get(protocolo.CabMisma) == "si" {
			vorigen := versionLocal
			if v, mal := strconv.Atoi(resp.Cabeceras.Get(protocolo.CabVersion)); mal == nil && v >= 1 {
				vorigen = v
			}
			return b.renovar(pedido, recurso, versionLocal, vorigen)
		}
		registro.Registrar(b.nombre, pedido, "nodo_caido",
			registro.D("destino", "origen"), registro.D("causa", "estado_304"))
		registro.Registrar(b.nombre, pedido, "rechaza",
			registro.D("recurso", recurso), registro.D("causa", "estado_304"))
		return Entrega{Resultado: protocolo.Rechaza}
	case http.StatusOK:
		version, mal := strconv.Atoi(resp.Cabeceras.Get(protocolo.CabVersion))
		if mal != nil || version < 1 {
			registro.Registrar(b.nombre, pedido, "nodo_caido",
				registro.D("destino", "origen"), registro.D("causa", "sin_version"))
			registro.Registrar(b.nombre, pedido, "rechaza",
				registro.D("recurso", recurso), registro.D("causa", "sin_version"))
			return Entrega{Resultado: protocolo.Rechaza}
		}
		if revalidar {
			datos := []registro.Dato{
				registro.D("recurso", recurso), registro.D("version_local", versionLocal),
				registro.D("version_origen", version), registro.D("renovo", "no"),
			}
			if version != versionLocal {
				datos = append(datos, registro.D("bajo_otra", "si"))
			}
			registro.Registrar(b.nombre, pedido, "revalida", datos...)
		}
		return b.guardar(pedido, recurso, version, resp.Cuerpo)
	default:
		registro.Registrar(b.nombre, pedido, "nodo_caido",
			registro.D("destino", "origen"), registro.D("causa", "estado_"+strconv.Itoa(resp.Estado)))
		registro.Registrar(b.nombre, pedido, "rechaza",
			registro.D("recurso", recurso), registro.D("causa", "estado_"+strconv.Itoa(resp.Estado)))
		return Entrega{Resultado: protocolo.Rechaza}
	}
}

// renovar deja la misma copia: el TTL vuelve a contar desde ahora y pasa al
// final del orden. No guarda el archivo otra vez. El cerrojo no cubre el registro.
func (b *Borde) renovar(pedido, recurso string, versionLocal, versionOrigen int) Entrega {
	b.mu.Lock()
	el := b.copias[recurso]
	if el == nil {
		b.mu.Unlock()
		registro.Registrar(b.nombre, pedido, "rechaza",
			registro.D("recurso", recurso), registro.D("causa", "revalida_sin_copia"))
		return Entrega{Resultado: protocolo.Rechaza}
	}
	c := el.Value.(*copia)
	if c.invalidada || c.version != versionLocal {
		b.mu.Unlock()
		registro.Registrar(b.nombre, pedido, "rechaza",
			registro.D("recurso", recurso), registro.D("causa", "revalida_sin_copia"))
		return Entrega{Resultado: protocolo.Rechaza}
	}
	c.expira = b.ahora().Add(b.cfg.ParaTTL())
	b.orden.MoveToBack(el)
	expira := c.expira
	version, datos := c.version, clonar(c.bytes)
	b.mu.Unlock()
	registro.Registrar(b.nombre, pedido, "revalida",
		registro.D("recurso", recurso), registro.D("version_local", versionLocal),
		registro.D("version_origen", versionOrigen), registro.D("renovo", "si"),
		registro.D("expira", hora(expira)))
	registro.Registrar(b.nombre, pedido, "hit",
		registro.D("recurso", recurso), registro.D("version", version), registro.D("estado", "fresca"))
	return Entrega{Resultado: protocolo.Hit, Version: version, Bytes: datos}
}

// guardar mete la copia al final del orden (la más usada). Si el nombre ya
// estaba, lo reemplaza y no expulsa. Si es nuevo y no cabe, saca la del
// frente y anota expulsion antes de guarda. El cerrojo no cubre el registro.
func (b *Borde) guardar(pedido, recurso string, version int, datos []byte) Entrega {
	b.mu.Lock()
	expira := b.ahora().Add(b.cfg.ParaTTL())
	nueva := &copia{recurso: recurso, version: version, bytes: clonar(datos), expira: expira}
	var sale *copia
	if el, ok := b.copias[recurso]; ok {
		b.orden.Remove(el)
	} else if b.orden.Len() >= b.capacidad {
		frente := b.orden.Front()
		sale = frente.Value.(*copia)
		delete(b.copias, sale.recurso)
		b.orden.Remove(frente)
	}
	b.copias[recurso] = b.orden.PushBack(nueva)
	politica := b.politica()
	b.mu.Unlock()
	if sale != nil {
		registro.Registrar(b.nombre, pedido, "expulsion",
			registro.D("recurso", sale.recurso), registro.D("version", sale.version),
			registro.D("politica", politica), registro.D("entra", recurso))
	}
	registro.Registrar(b.nombre, pedido, "guarda",
		registro.D("recurso", recurso), registro.D("version", version),
		registro.D("bytes", len(datos)), registro.D("expira", hora(expira)))
	return Entrega{Resultado: protocolo.Miss, Version: version, Bytes: clonar(datos)}
}

func (b *Borde) politica() string {
	if b.cfg.Expulsion == "" {
		return "LRU"
	}
	return b.cfg.Expulsion
}

// noExiste no guarda. Si había una copia de ese nombre, la borra: el origen
// dijo que el archivo no está.
func (b *Borde) noExiste(pedido, recurso string) Entrega {
	b.mu.Lock()
	var vieja *copia
	if el, ok := b.copias[recurso]; ok {
		vieja = el.Value.(*copia)
		b.orden.Remove(el)
		delete(b.copias, recurso)
	}
	b.mu.Unlock()
	if vieja != nil {
		registro.Registrar(b.nombre, pedido, "borra",
			registro.D("recurso", recurso), registro.D("version", vieja.version),
			registro.D("causa", protocolo.FileDoesntExist))
	}
	return Entrega{Resultado: protocolo.FileDoesntExist}
}

// sinOrigen anota el fallo de transporte y rechaza. La copia, si la hay, se queda.
func (b *Borde) sinOrigen(pedido, recurso string, err error) Entrega {
	clase := string(transporte.NodoCaido)
	var f *transporte.Fallo
	if errors.As(err, &f) {
		clase = string(f.Clase)
	}
	registro.Registrar(b.nombre, pedido, clase, registro.D("destino", "origen"))
	registro.Registrar(b.nombre, pedido, "rechaza",
		registro.D("recurso", recurso), registro.D("causa", clase))
	return Entrega{Resultado: protocolo.Rechaza}
}

func clonar(b []byte) []byte {
	if b == nil {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

func hora(t time.Time) string { return t.Format("15:04:05") }
