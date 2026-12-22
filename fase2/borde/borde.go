// Package borde es el borde nativo de la fase 2 (F2-R03, F2-R04, F2-R05, F2-R16, F2-R19, F2-R20, F2-R21, F2-R22, F2-R23, F2-R24).
//
// Responsabilidad: guardar copias en memoria y contestar GET /<recurso>.
// Dentro del TTL, y si no está invalidada, la copia se entrega y no se
// llama hacia arriba. Si no hay copia, o está invalidada, se baja el
// archivo entero de `siguiente`, sin X-Version-Local. Si está obsoleta y
// no invalidada, se revalida con esa versión. El mismo GET vale si
// `siguiente` es el origen o la intermedia: este paquete no mira qué hay
// del otro lado. Si `siguiente` calla, no hay otra dirección. La capacidad
// cuenta bytes del cuerpo. Si el nombre nuevo no cabe, salen las copias
// menos usadas hasta que quepa. Un cuerpo mayor que el tope se entrega y
// no se guarda: no_guarda causa=no_cabe, y no se expulsa nada. Un 404 se
// recuerda 10 s como marca sin bytes: ocupa 0 y no echa a una copia.
// Al guardar, y al volcar el volumen, se sacan las marcas de ausencia
// cuyo vencimiento ya pasó. Si nadie vuelve a pedir ese nombre, la marca
// no se queda para siempre.
// Si `volumen` está escrita, el mapa se vuelca ahí en cada guarda, cada
// expulsión, cada aviso, cada hit y cada marca de ausencia vencida que
// Pedir saca, y al arrancar se carga a memoria. Después se recorre
// contra `siguiente` con un GET sin X-Version-Local: misma versión y
// mismo hash dejan la copia; versión mayor, otro hash o un borrado la
// sacan. Un 304 no confirma la copia. Si `siguiente` calla en ese pase,
// se deja lo cargado. Sin volumen, el nodo arranca vacío. El volumen no
// atiende pedidos: la caché sigue en memoria.
//
// El aviso entra por otro manejador: POST /_invalidar/<recurso>.
// Aplicarlo marca la copia y no la borra. Anota la versión aunque no haya
// copia, y solo si esa versión es mayor que la ya anotada: un aviso de
// versión menor, o sin X-Version, no baja el número. Igual marca la copia.
// Un PUT o un DELETE borra la marca de ausencia. El interruptor
// PerderAvisos deja el aviso sin aplicar. En la intermedia, Canal atiende
// también el GET de los bordes: si X-Version-Local coincide, 304 sin
// cuerpo. Tras aplicar el aviso, la intermedia lo reenvía a los bordes
// de su paquete.
//
// La función de caché no ve el HTTP. Pedir recibe el nombre y devuelve
// resultado, versión y bytes. El manejador de net/http es el único que lee
// la petición del lector y escribe su respuesta, en la dirección del lector.
// El canal lo abre el ejecutable, con transporte.Escuchar y
// protocolo.Servir. Este paquete no abre sockets.
//
// Concurrencia (F2-J11, F2-R16): varios pedidos pueden entrar a la vez. Un
// cerrojo protege el mapa, el orden LRU y la marca. No se sostiene mientras
// se baja el archivo del origen, ni mientras se escribe la respuesta al
// lector, ni mientras se escribe la respuesta del aviso. Cada pedido lleva
// su pedido_id y recibe los bytes del recurso que pidió: un hit no se
// contesta con el cuerpo del miss de al lado. Si varios piden el mismo
// nombre mientras esa bajada no ha vuelto, un mapa enVuelo los junta
// (F2-R19): el primero baja, los demás esperan sin tomar el cerrojo, y
// hay una sola línea pide_origen. Archivos distintos no se juntan.
// Al aplicar un aviso, esa entrada sale de enVuelo: quien ya esperaba
// recibe la entrega de esa bajada, y un pedido posterior abre otra.
// Si el líder sale sin cerrar la bajada, un defer la cierra con rechaza
// y saca la entrada. El cerrojo se suelta con defer: un pánico no deja
// el nodo colgado.
//
// Al guardar, y cuando un 304 renueva la copia, el vencimiento suma un
// entero uniforme entre 0 y la décima parte del TTL, solo hacia adelante
// (F2-R21). Con TTL de 30 s cae entre 30 y 33. Con TTL de 3 s no se suma
// nada. La marca de ausencia no lleva ese azar.
//
// No hace: no sirve una copia vencida cuando `siguiente` no contesta (eso
// es STALE_LIMIT, F2-R06), no salta al origen si la intermedia calla, no
// lee `respaldo` (F2-R17), no abre sockets y no tiene una segunda política
// (FIFO no entra). No acepta PUT ni DELETE del lector. La intermedia no
// atiende lectores.
package borde

import (
	"container/list"
	"crypto/sha256"
	"errors"
	"math/rand"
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
	hash       [32]byte
	expira     time.Time
	invalidada bool
	ausente    bool // 404 recordado, sin bytes
}

// avisoVisto es la versión más alta que trajo un aviso aplicado de ese nombre.
// Un aviso posterior de versión menor, o sin X-Version, no baja ese número.
// Sirve aunque no hubiera copia: una bajada que vuelve más vieja no se guarda.
type avisoVisto struct {
	version int
	borrado bool
}

// estado es fresca, obsoleta, invalidada o ausente. La marca gana al reloj.
func (c *copia) estado(ahora time.Time) string {
	if c.ausente {
		return "ausente"
	}
	if c.invalidada {
		return "invalidada"
	}
	if ahora.Before(c.expira) {
		return "fresca"
	}
	return "obsoleta"
}

// Borde guarda las copias de un nodo. Sin volumen se pierden al reiniciar.
// Con volumen, el mapa se lee al arrancar y se vuelve a escribir al cambiar.
// orden va de la menos usada (frente) a la más usada (final).
type Borde struct {
	nombre       string
	cfg          *config.Config
	capacidad    int
	volumen      string
	mu           sync.Mutex
	volMu        sync.Mutex
	copias       map[string]*list.Element
	orden        *list.List
	ahora        func() time.Time
	pierdeAvisos bool // el aviso llega, no se aplica y se responde 202
	enVuelo      map[string]*bajada
	avisos       map[string]avisoVisto
	azar         func(n int) int // 0..n-1; nil usa math/rand
	paquete      []config.Borde  // si no está vacío, el aviso se reenvía aquí
}

// bajada es el GET al origen que ya salió por un nombre. Quien llega
// después, y antes de un aviso aplicado, espera listo y recibe la misma
// entrega. El aviso aplicado saca la entrada del mapa; esta bajada sigue
// y cierra listo igual. listo se cierra una sola vez.
type bajada struct {
	pedido  string
	listo   chan struct{}
	entrega Entrega
	una     sync.Once
}

// Nuevo crea un borde. Si `volumen` está escrita, carga el mapa a memoria.
//
// Entra: el nombre del nodo (logs/<nombre>.log) y la configuración (TTL,
// plazo, siguiente, capacidad y volumen). Sale: el borde. Sin volumen,
// o si el archivo todavía no existe, sale sin copias.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
// La reconciliación con `siguiente` es Reconciliar, no esta función.
// Una capacidad de cero o menos queda en 160 bytes.
// siguiente vacía usa origen_canal, para la corrida plana.
func Nuevo(nombre string, cfg *config.Config) *Borde {
	capacidad := cfg.Capacidad
	if capacidad <= 0 {
		capacidad = 160
	}
	b := &Borde{
		nombre:    nombre,
		cfg:       cfg,
		capacidad: capacidad,
		volumen:   cfg.Volumen,
		copias:    map[string]*list.Element{},
		orden:     list.New(),
		ahora:     time.Now,
		enVuelo:   map[string]*bajada{},
		avisos:    map[string]avisoVisto{},
		azar:      rand.Intn,
	}
	b.cargarVolumen()
	return b
}

// ReenviarAvisosA deja la lista a la que esta caché reenvía el aviso.
//
// Entra: los bordes del paquete. Sale: nada.
// Si el otro nodo no contesta: no aplica; el reenvío ocurre al recibir
// el aviso. Un borde deja la lista vacía: no reenvía.
func (b *Borde) ReenviarAvisosA(bordes []config.Borde) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.paquete = append([]config.Borde(nil), bordes...)
}

// plazoFrescura es el TTL más un azar de 0 a ttl/10 segundos, solo hacia
// adelante. Con TTL de 3 s la décima parte es 0 y no se suma nada.
func (b *Borde) plazoFrescura() time.Duration {
	ttl := b.cfg.ParaTTL()
	maxSeg := int((ttl / 10) / time.Second)
	if maxSeg <= 0 {
		return ttl
	}
	n := maxSeg + 1
	elegir := b.azar
	if elegir == nil {
		elegir = rand.Intn
	}
	return ttl + time.Duration(elegir(n))*time.Second
}

// MarcarInvalidada deja la copia de ese nombre marcada. No la borra.
//
// Entra: el nombre del recurso. Sale: true si había copia y quedó marcada.
// Si el otro nodo no contesta: no aplica; no llama a nadie.
// El POST /_invalidar hace este mismo efecto bajo el cerrojo, en Avisos.
// Una copia marcada no se sirve como hit y no se revalida.
func (b *Borde) MarcarInvalidada(recurso string) bool {
	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	el := b.copias[recurso]
	if el == nil || el.Value.(*copia).ausente {
		b.mu.Unlock()
		suelto = true
		return false
	}
	el.Value.(*copia).invalidada = true
	b.mu.Unlock()
	suelto = true
	b.volcar()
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
// El aviso anota la versión aunque no haya copia (F2-R20). Solo sube el
// número: un aviso de versión menor, o sin X-Version, no pisa una anotación
// que ya tiene versión. Igual marca la copia. Si había marca de ausencia,
// el aviso la borra: el pedido siguiente vuelve a preguntar.
// Si aplica, saca de enVuelo la bajada de ese nombre. Quien ya esperaba
// sigue en esa bajada. Un pedido que llega después abre otra. Un aviso
// perdido (202) no saca la entrada.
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
	borrado := r.Header.Get(protocolo.CabResultado) == protocolo.FileDoesntExist

	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	el := b.copias[recurso]
	habia := el != nil && !el.Value.(*copia).ausente
	versionLocal := 0
	if habia {
		versionLocal = el.Value.(*copia).version
	}
	pierde := b.pierdeAvisos
	if !pierde {
		if el != nil && el.Value.(*copia).ausente {
			b.sacar(el)
		} else if habia {
			el.Value.(*copia).invalidada = true
		}
		if av, ok := b.avisos[recurso]; !ok || version > av.version {
			b.avisos[recurso] = avisoVisto{version: version, borrado: borrado}
		}
		delete(b.enVuelo, recurso)
	}
	b.mu.Unlock()
	suelto = true
	if !pierde {
		b.volcar()
	}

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
	b.reenviarAviso(pedido, recurso, version, borrado)
	w.WriteHeader(http.StatusOK)
}

// Canal es el oyente de la intermedia: GET de los bordes y POST del aviso.
//
// Entra: la petición HTTP que protocolo.Servir ya leyó. Sale: lo mismo
// que el origen en un GET (200 con cuerpo, 304 si X-Version-Local
// coincide, 404 si no está) y lo mismo que Avisos en un POST.
// Si el otro nodo no contesta: lo decide Pedir. El lector no entra aquí:
// el 304 no se usa en la dirección del lector.
func (b *Borde) Canal() http.Handler { return http.HandlerFunc(b.servirCanal) }

func (b *Borde) servirCanal(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, protocolo.RutaInvalidar) {
		b.aviso(w, r)
		return
	}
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
	local := r.Header.Get(protocolo.CabVersionLocal)
	switch e.Resultado {
	case protocolo.Hit, protocolo.Miss:
		w.Header().Set(protocolo.CabVersion, strconv.Itoa(e.Version))
		if local != "" && local == strconv.Itoa(e.Version) {
			w.Header().Set(protocolo.CabMisma, "si")
			w.WriteHeader(http.StatusNotModified)
			return
		}
		if local != "" {
			w.Header().Set(protocolo.CabMisma, "no")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(e.Bytes)
	case protocolo.FileDoesntExist:
		w.WriteHeader(http.StatusNotFound)
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
	}
}

// reenviarAviso manda el mismo POST a cada borde del paquete. Un intento
// por borde, con el plazo. Si la lista está vacía, no llama a nadie.
// Si el otro nodo no contesta: anota timeout o nodo_caido y sigue con
// los demás. No reintenta.
func (b *Borde) reenviarAviso(pedido, recurso string, version int, borrado bool) {
	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	destinos := append([]config.Borde(nil), b.paquete...)
	plazo := b.cfg.Plazo()
	b.mu.Unlock()
	suelto = true
	if len(destinos) == 0 {
		return
	}
	var wg sync.WaitGroup
	for _, d := range destinos {
		wg.Add(1)
		go func(d config.Borde) {
			defer wg.Done()
			cab := map[string]string{
				protocolo.CabPedidoID: pedido,
				protocolo.CabVersion:  strconv.Itoa(version),
			}
			if borrado {
				cab[protocolo.CabResultado] = protocolo.FileDoesntExist
			}
			r, err := protocolo.Pedir(d.Canal, plazo, http.MethodPost, protocolo.RutaInvalidar+recurso, cab, nil)
			var f *transporte.Fallo
			switch {
			case errors.As(err, &f):
				registro.Registrar(b.nombre, pedido, string(f.Clase), registro.D("destino", d.Nombre))
			case err != nil:
				registro.Registrar(b.nombre, pedido, "nodo_caido", registro.D("destino", d.Nombre), registro.D("causa", "mensaje_ilegible"))
			case r.Estado != http.StatusOK && r.Estado != http.StatusAccepted:
				registro.Registrar(b.nombre, pedido, "nodo_caido", registro.D("destino", d.Nombre), registro.D("causa", "estado_"+strconv.Itoa(r.Estado)))
			}
		}(d)
	}
	wg.Wait()
	registro.Registrar(b.nombre, pedido, "invalidar",
		registro.D("recurso", recurso), registro.D("version", version),
		registro.D("bordes", strconv.Itoa(len(destinos))))
}

// Handler es el GET del lector.
//
// Entra: la petición HTTP. Sale: 200 con hit o miss y el archivo, 404 con
// file_doesnt_exist, 503 con rechaza, 400 si el nombre no es un recurso y
// 405 si el método no es GET.
// Si el otro nodo no contesta: lo decide Pedir. Este método solo escribe
// ese resultado. PUT y DELETE no miran la caché ni el origen.
// net/http llama a este manejador en una goroutine por conexión, así que
// varios lectores coinciden en el mismo borde (F2-R16).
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
// es hit y no llama a siguiente. Una marca de ausencia viva también es hit,
// con file_doesnt_exist, y no llama a siguiente. Una obsoleta, si no está invalidada, revalida:
// 304 con X-Misma=si devuelve hit con los bytes ya guardados, salvo que
// durante esa espera la copia se haya expulsado, marcado o cambiado de
// versión: entonces baja el archivo entero sin X-Version-Local y entrega
// miss. 200 devuelve miss con lo que mandó el origen. Una invalidada, o
// una que no está, baja el archivo entero y no manda X-Version-Local.
// Si el otro nodo no contesta: anota timeout o nodo_caido con
// destino=siguiente y devuelve rechaza. No hay otra dirección. No borra
// la copia que ya estaba y no la sirve: ni vencida ni invalidada.
// Servirla vencida con siguiente en silencio es F2-R06.
// Varios Pedir pueden correr a la vez (F2-R16). Cada uno usa su pedido_id y
// devuelve solo los bytes de su recurso. Si el otro nodo no contesta, ese
// pedido es rechaza; el de al lado no cambia de archivo.
// Si ya hay una bajada en curso de ese mismo nombre (F2-R19), este pedido
// anota miss y espera_bajada, suelta el cerrojo y espera esa entrega. No
// abre otro GET. Si quien disparó la bajada cierra el socket, la bajada
// termina igual: Pedir no mira el contexto del lector. Un aviso aplicado
// saca esa entrada: el pedido que llega después no se une a la bajada
// anterior. Quien disparó solo borra la entrada si sigue siendo la suya.
// Si el líder sale sin cerrar listo, el defer lo cierra con rechaza.
// Un hit, y la marca de ausencia vencida que este pedido saca, llaman a
// volcar: el disco queda con el mismo orden y sin esa marca.
func (b *Borde) Pedir(pedido, recurso string) Entrega {
	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	el := b.copias[recurso]
	ahora := b.ahora()
	var c *copia
	if el != nil {
		c = el.Value.(*copia)
	}
	sacoMarca := false
	if c != nil && c.ausente {
		if ahora.Before(c.expira) {
			b.orden.MoveToBack(el)
			b.mu.Unlock()
			suelto = true
			b.volcar()
			registro.Registrar(b.nombre, pedido, "hit",
				registro.D("recurso", recurso), registro.D("estado", "ausente"))
			return Entrega{Resultado: protocolo.FileDoesntExist}
		}
		b.sacar(el)
		sacoMarca = true
		c = nil
		el = nil
	}
	if c != nil && !c.invalidada && ahora.Before(c.expira) {
		b.orden.MoveToBack(el)
		version, datos := c.version, clonar(c.bytes)
		b.mu.Unlock()
		suelto = true
		b.volcar()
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
	if v := b.enVuelo[recurso]; v != nil {
		junto := v.pedido
		b.mu.Unlock()
		suelto = true
		if sacoMarca {
			b.volcar()
		}
		registro.Registrar(b.nombre, pedido, "miss", datosMiss...)
		registro.Registrar(b.nombre, pedido, "espera_bajada",
			registro.D("recurso", recurso), registro.D("junto", junto))
		<-v.listo
		e := clonarEntrega(v.entrega)
		b.anotarResultadoEspera(pedido, recurso, e)
		return e
	}
	v := &bajada{pedido: pedido, listo: make(chan struct{})}
	b.enVuelo[recurso] = v
	b.mu.Unlock()
	suelto = true
	if sacoMarca {
		b.volcar()
	}

	defer b.cerrarBajada(recurso, v, Entrega{})
	registro.Registrar(b.nombre, pedido, "miss", datosMiss...)
	registro.Registrar(b.nombre, pedido, "pide_origen", registro.D("recurso", recurso))
	e := b.traer(pedido, recurso, revalidar, versionLocal)
	b.cerrarBajada(recurso, v, e)
	return e
}

// cerrarBajada deja la entrega, saca la entrada si sigue siendo esta
// bajada y cierra listo. Se puede llamar dos veces: el líder la llama al
// volver, y el defer la llama si el líder sale antes. listo se cierra
// una sola vez. Si todavía no hay entrega, queda rechaza.
//
// Entra: el nombre, la bajada y la entrega. Una entrega vacía quiere
// decir que el líder no llegó a traer nada.
// Sale: nada. Quien esperaba despierta.
// Si el otro nodo no contesta: no aplica; esta función no llama a nadie.
func (b *Borde) cerrarBajada(recurso string, v *bajada, e Entrega) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if v.entrega.Resultado == "" {
		if e.Resultado == "" {
			e = Entrega{Resultado: protocolo.Rechaza}
		}
		v.entrega = e
	}
	if b.enVuelo[recurso] == v {
		delete(b.enVuelo, recurso)
	}
	v.una.Do(func() { close(v.listo) })
}

// traer hace el único GET a siguiente de esa bajada. Un intento, con el plazo
// de la configuración. Si revalidar, lleva X-Version-Local. No mira si
// del otro lado hay otra caché o el origen.
// Si el otro nodo no contesta: timeout o nodo_caido y rechaza.
func (b *Borde) traer(pedido, recurso string, revalidar bool, versionLocal int) Entrega {
	cab := map[string]string{protocolo.CabPedidoID: pedido}
	if revalidar {
		cab[protocolo.CabVersionLocal] = strconv.Itoa(versionLocal)
	}
	resp, err := protocolo.Pedir(b.cfg.HaciaArriba(), b.cfg.Plazo(), http.MethodGet, "/"+recurso, cab, nil)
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
			registro.D("destino", "siguiente"), registro.D("causa", "estado_304"))
		registro.Registrar(b.nombre, pedido, "rechaza",
			registro.D("recurso", recurso), registro.D("causa", "estado_304"))
		return Entrega{Resultado: protocolo.Rechaza}
	case http.StatusOK:
		version, mal := strconv.Atoi(resp.Cabeceras.Get(protocolo.CabVersion))
		if mal != nil || version < 1 {
			registro.Registrar(b.nombre, pedido, "nodo_caido",
				registro.D("destino", "siguiente"), registro.D("causa", "sin_version"))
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
			registro.D("destino", "siguiente"), registro.D("causa", "estado_"+strconv.Itoa(resp.Estado)))
		registro.Registrar(b.nombre, pedido, "rechaza",
			registro.D("recurso", recurso), registro.D("causa", "estado_"+strconv.Itoa(resp.Estado)))
		return Entrega{Resultado: protocolo.Rechaza}
	}
}

// anotarResultadoEspera deja en el historial el resultado de quien esperó
// la bajada de otro. El miss y el espera_bajada ya quedaron escritos.
func (b *Borde) anotarResultadoEspera(pedido, recurso string, e Entrega) {
	switch e.Resultado {
	case protocolo.Hit:
		registro.Registrar(b.nombre, pedido, "hit",
			registro.D("recurso", recurso), registro.D("version", e.Version), registro.D("estado", "fresca"))
	case protocolo.Rechaza:
		registro.Registrar(b.nombre, pedido, "rechaza",
			registro.D("recurso", recurso), registro.D("causa", "espera_bajada"))
	case protocolo.FileDoesntExist:
		registro.Registrar(b.nombre, pedido, "hit",
			registro.D("recurso", recurso), registro.D("estado", "ausente"))
	}
}

func clonarEntrega(e Entrega) Entrega {
	e.Bytes = clonar(e.Bytes)
	return e
}

// renovar deja la misma copia: el TTL, con el mismo azar que al guardar,
// vuelve a contar desde ahora y pasa al final del orden. No guarda el
// archivo otra vez. El cerrojo no cubre el registro. Si hay pánico con
// el cerrojo tomado, el defer lo suelta.
//
// Entra: el pedido, el recurso, la versión que se mandó y la que confirmó el
// origen. Sale: hit con los bytes ya guardados si esa copia sigue usable.
// Si durante la espera la copia se expulsó, se marcó o cambió de versión, el
// 304 no trae cuerpo: se anota revalida renovo=no causa=revalida_sin_copia,
// se baja el archivo entero sin X-Version-Local y el lector ve miss.
// Si el otro nodo no contesta en esa segunda bajada: timeout o nodo_caido y
// rechaza. El origen ya había contestado el 304; el rechaza es de la bajada
// que faltaba, no de la revalidación.
func (b *Borde) renovar(pedido, recurso string, versionLocal, versionOrigen int) Entrega {
	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	el := b.copias[recurso]
	if el == nil || el.Value.(*copia).ausente {
		b.mu.Unlock()
		suelto = true
		return b.bajarTrasRevalidaSinCopia(pedido, recurso, versionLocal, versionOrigen)
	}
	c := el.Value.(*copia)
	if c.invalidada || c.version != versionLocal {
		b.mu.Unlock()
		suelto = true
		return b.bajarTrasRevalidaSinCopia(pedido, recurso, versionLocal, versionOrigen)
	}
	c.expira = b.ahora().Add(b.plazoFrescura())
	b.orden.MoveToBack(el)
	expira := c.expira
	version, datos := c.version, clonar(c.bytes)
	b.mu.Unlock()
	suelto = true
	b.volcar()
	registro.Registrar(b.nombre, pedido, "revalida",
		registro.D("recurso", recurso), registro.D("version_local", versionLocal),
		registro.D("version_origen", versionOrigen), registro.D("renovo", "si"),
		registro.D("expira", hora(expira)))
	registro.Registrar(b.nombre, pedido, "hit",
		registro.D("recurso", recurso), registro.D("version", version), registro.D("estado", "fresca"))
	return Entrega{Resultado: protocolo.Hit, Version: version, Bytes: datos}
}

// bajarTrasRevalidaSinCopia pide el archivo entero porque el 304 no trajo
// bytes y la copia ya no se puede renovar. Un intento, sin X-Version-Local.
// Si el otro nodo no contesta: timeout o nodo_caido y rechaza.
func (b *Borde) bajarTrasRevalidaSinCopia(pedido, recurso string, versionLocal, versionOrigen int) Entrega {
	registro.Registrar(b.nombre, pedido, "revalida",
		registro.D("recurso", recurso), registro.D("version_local", versionLocal),
		registro.D("version_origen", versionOrigen), registro.D("renovo", "no"),
		registro.D("causa", "revalida_sin_copia"))
	registro.Registrar(b.nombre, pedido, "pide_origen", registro.D("recurso", recurso))
	cab := map[string]string{protocolo.CabPedidoID: pedido}
	resp, err := protocolo.Pedir(b.cfg.HaciaArriba(), b.cfg.Plazo(), http.MethodGet, "/"+recurso, cab, nil)
	if err != nil {
		return b.sinOrigen(pedido, recurso, err)
	}
	switch resp.Estado {
	case http.StatusNotFound:
		return b.noExiste(pedido, recurso)
	case http.StatusOK:
		version, mal := strconv.Atoi(resp.Cabeceras.Get(protocolo.CabVersion))
		if mal != nil || version < 1 {
			registro.Registrar(b.nombre, pedido, "nodo_caido",
				registro.D("destino", "siguiente"), registro.D("causa", "sin_version"))
			registro.Registrar(b.nombre, pedido, "rechaza",
				registro.D("recurso", recurso), registro.D("causa", "sin_version"))
			return Entrega{Resultado: protocolo.Rechaza}
		}
		return b.guardar(pedido, recurso, version, resp.Cuerpo)
	default:
		registro.Registrar(b.nombre, pedido, "nodo_caido",
			registro.D("destino", "siguiente"), registro.D("causa", "estado_"+strconv.Itoa(resp.Estado)))
		registro.Registrar(b.nombre, pedido, "rechaza",
			registro.D("recurso", recurso), registro.D("causa", "estado_"+strconv.Itoa(resp.Estado)))
		return Entrega{Resultado: protocolo.Rechaza}
	}
}

// guardar mete la copia al final del orden (la más usada). La capacidad
// cuenta bytes. Si el cuerpo es mayor que el tope, el cliente recibe los
// bytes, se anota no_guarda causa=no_cabe y no se expulsa nada; si era un
// reemplazo, la copia vieja tampoco se queda. Si cabe, se resta lo que
// ocupaba el mismo nombre y se expulsan las menos usadas hasta que quepa.
// Una marca de ausencia ocupa 0. Si un aviso anotó una versión mayor que
// la bajada, el cliente recibe los bytes y no se guarda: no_guarda
// causa=aviso_en_vuelo. Si ya hay una copia de versión mayor, tampoco se
// reemplaza: la bajada anterior puede volver después de que otra guardó
// la versión nueva. Al guardar se sacan las marcas de ausencia cuyo
// vencimiento ya pasó. El cerrojo no cubre el registro. Si hay pánico con
// el cerrojo tomado, el defer lo suelta.
//
// Entra: pedido, recurso, versión y bytes. Sale: miss con esos bytes.
// Si el otro nodo no contesta: no aplica; esta función no llama a nadie.
func (b *Borde) guardar(pedido, recurso string, version int, datos []byte) Entrega {
	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	b.purgarAusenciasVencidas()
	if av, ok := b.avisos[recurso]; ok && av.version >= 1 && version < av.version {
		b.mu.Unlock()
		suelto = true
		registro.Registrar(b.nombre, pedido, "no_guarda",
			registro.D("recurso", recurso), registro.D("causa", "aviso_en_vuelo"),
			registro.D("version", version), registro.D("version_aviso", av.version))
		return Entrega{Resultado: protocolo.Miss, Version: version, Bytes: clonar(datos)}
	}
	if el, ok := b.copias[recurso]; ok {
		c := el.Value.(*copia)
		if !c.ausente && c.version > version {
			guardada := c.version
			b.mu.Unlock()
			suelto = true
			registro.Registrar(b.nombre, pedido, "no_guarda",
				registro.D("recurso", recurso), registro.D("causa", "version_menor"),
				registro.D("version", version), registro.D("version_guardada", guardada))
			return Entrega{Resultado: protocolo.Miss, Version: version, Bytes: clonar(datos)}
		}
	}
	if len(datos) > b.capacidad {
		var vieja *copia
		if el, ok := b.copias[recurso]; ok {
			c := el.Value.(*copia)
			if !c.ausente {
				vieja = c
			}
			b.sacar(el)
		}
		b.mu.Unlock()
		suelto = true
		if vieja != nil {
			b.volcar()
			registro.Registrar(b.nombre, pedido, "borra",
				registro.D("recurso", recurso), registro.D("version", vieja.version),
				registro.D("causa", "no_cabe"))
		}
		registro.Registrar(b.nombre, pedido, "no_guarda",
			registro.D("recurso", recurso), registro.D("causa", "no_cabe"),
			registro.D("bytes", len(datos)), registro.D("capacidad", b.capacidad))
		return Entrega{Resultado: protocolo.Miss, Version: version, Bytes: clonar(datos)}
	}
	if av, ok := b.avisos[recurso]; !ok || version >= av.version {
		delete(b.avisos, recurso)
	}
	expira := b.ahora().Add(b.plazoFrescura())
	nueva := &copia{recurso: recurso, version: version, bytes: clonar(datos), hash: sha256.Sum256(datos), expira: expira}
	if el, ok := b.copias[recurso]; ok {
		b.sacar(el)
	}
	var salen []*copia
	for b.ocupados()+len(datos) > b.capacidad {
		sale := b.expulsarCuerpo()
		if sale == nil {
			break
		}
		salen = append(salen, sale)
	}
	b.copias[recurso] = b.orden.PushBack(nueva)
	politica := b.politica()
	b.mu.Unlock()
	suelto = true
	b.volcar()
	for _, sale := range salen {
		registro.Registrar(b.nombre, pedido, "expulsion",
			registro.D("recurso", sale.recurso), registro.D("version", sale.version),
			registro.D("politica", politica), registro.D("entra", recurso),
			registro.D("bytes", len(sale.bytes)), registro.D("entra_bytes", len(datos)))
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

// noExiste borra la copia, si había, y deja una marca de ausencia sin bytes
// durante ttl_ausencia_segundos. Si un PUT avisó mientras bajaba, no deja
// la marca: el archivo puede estar ya en el origen. Si hay pánico con el
// cerrojo tomado, el defer lo suelta.
func (b *Borde) noExiste(pedido, recurso string) Entrega {
	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	var vieja *copia
	if el, ok := b.copias[recurso]; ok {
		c := el.Value.(*copia)
		if !c.ausente {
			vieja = c
		}
		b.sacar(el)
	}
	av, huboAviso := b.avisos[recurso]
	dejaMarca := !huboAviso || av.borrado
	var expira time.Time
	if dejaMarca {
		expira = b.ahora().Add(b.cfg.ParaTTLAusencia())
		b.copias[recurso] = b.orden.PushBack(&copia{
			recurso: recurso, ausente: true, expira: expira,
		})
		delete(b.avisos, recurso)
	}
	b.mu.Unlock()
	suelto = true
	b.volcar()
	if vieja != nil {
		registro.Registrar(b.nombre, pedido, "borra",
			registro.D("recurso", recurso), registro.D("version", vieja.version),
			registro.D("causa", protocolo.FileDoesntExist))
	}
	if dejaMarca {
		registro.Registrar(b.nombre, pedido, "guarda_ausencia",
			registro.D("recurso", recurso), registro.D("expira", hora(expira)))
	}
	return Entrega{Resultado: protocolo.FileDoesntExist}
}

func (b *Borde) sacar(el *list.Element) {
	c := el.Value.(*copia)
	b.orden.Remove(el)
	delete(b.copias, c.recurso)
}

// purgarAusenciasVencidas saca las marcas de ausencia cuyo expira ya pasó.
// Una marca viva se queda. Una copia con cuerpo no sale por este camino.
// Quien llama tiene el cerrojo.
func (b *Borde) purgarAusenciasVencidas() {
	ahora := b.ahora()
	var vencidas []*list.Element
	for el := b.orden.Front(); el != nil; el = el.Next() {
		c := el.Value.(*copia)
		if c.ausente && !ahora.Before(c.expira) {
			vencidas = append(vencidas, el)
		}
	}
	for _, el := range vencidas {
		b.sacar(el)
	}
}

// ocupados suma los bytes de las copias con cuerpo. La marca de ausencia
// ocupa 0. Quien llama tiene el cerrojo.
func (b *Borde) ocupados() int {
	n := 0
	for _, el := range b.copias {
		c := el.Value.(*copia)
		if !c.ausente {
			n += len(c.bytes)
		}
	}
	return n
}

// expulsarCuerpo saca la copia con cuerpo menos usada. Las marcas de
// ausencia ocupan 0 y no salen por este camino.
func (b *Borde) expulsarCuerpo() *copia {
	for el := b.orden.Front(); el != nil; el = el.Next() {
		c := el.Value.(*copia)
		if c.ausente {
			continue
		}
		b.sacar(el)
		return c
	}
	return nil
}

// sinOrigen anota el fallo de transporte hacia siguiente y rechaza.
// La copia, si la hay, se queda. No se prueba otra dirección.
func (b *Borde) sinOrigen(pedido, recurso string, err error) Entrega {
	clase := string(transporte.NodoCaido)
	var f *transporte.Fallo
	if errors.As(err, &f) {
		clase = string(f.Clase)
	}
	registro.Registrar(b.nombre, pedido, clase, registro.D("destino", "siguiente"))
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
