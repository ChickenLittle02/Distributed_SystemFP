// Package panel es la página de la exposición (EXP-J02, con EXP-R01, R02,
// R03, S01, S02, S03, S04 y S05).
//
// Responsabilidad: un servidor web que enseña y opera la red desde un
// navegador. Tiene seis pantallas: orígenes (la lectura de cada uno y
// agregar, modificar y eliminar archivos), cachés (las copias de cada borde
// y de la intermedia), directorios (los nodos vivos que ve cada uno),
// lector (pedir un archivo por el nombre de la CDN), historial (los logs de
// cada nodo, con el pedido_id de punta a punta) y nodos (dar de alta un
// borde y ver la intermedia). Cada pantalla llama a una operación que el
// nodo ya tiene:
//
//   - orígenes: GET /_estado por el canal de cada origen;
//   - publicar: el PUT o el DELETE que el origen ya atiende en su puerto
//     HTTP. El aviso a los bordes lo manda el origen, no la página;
//   - cachés: GET /_copias por el canal de cada borde y de la intermedia;
//   - directorios: GET /_nodos por el canal de cada directorio;
//   - lector: el mismo código de cmd/cliente (fase2/cliente). Con DNS,
//     pregunta el nombre de la CDN y pide a la IP que le dan;
//   - historial: lee los archivos logs/<nodo>.log.
//
// No hace: no es un proxy ni una caché: no guarda archivos, no contesta
// pedidos de lectores por los bordes y no está en el camino entre el lector
// y la CDN. No avisa a los bordes, no decide quién es el primario, no
// arranca ni para procesos y no escribe en el historial de ningún nodo. El
// lector de la página es un nodo lector como cmd/cliente: anota sus propias
// líneas, con su nombre, y nada más. No abre sockets de la caché: usa
// protocolo.Pedir para el canal y net/http para lo que ya era HTTP.
package panel

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/dns"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/miembros"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
)

//go:embed pagina.html
var pagina []byte

// Modos del lector de la página.
const (
	LectorDNS        = "dns"        // pregunta el nombre de la CDN, como un navegador
	LectorDirectorio = "directorio" // toma los bordes vivos del directorio (una sola IP local)
	LectorLista      = "lista"      // la lista de la configuración (sin directorios)
)

// topeCuerpo es lo más que la página acepta en un PUT y lo más que enseña
// de un archivo leído. Un archivo mayor se publica con curl contra el
// origen; el lector lo recibe entero y la página enseña el principio.
const (
	topeSubida  = 8 << 20
	topeMuestra = 4096
	topeLog     = 2 << 20 // bytes del final de cada .log que se leen
)

// Panel es la página. Es seguro para varias peticiones a la vez.
//
// Entra: no aplica; lo crea Nuevo.
// Sale: Handler.
// Si el otro nodo no contesta: cada lectura lo dice en su fila
// (`contesta: false` y el error) y las demás filas salen igual.
type Panel struct {
	cfg    *config.Config
	logs   string
	modo   string
	nombre string
	lector *cliente.Cliente
	vista  *miembros.Vista // solo en modo directorio
	http   *http.Client
}

// Nuevo crea la página.
//
// Entra: la configuración de la red, la carpeta de los .log y el modo del
// lector ("" elige: dns si algún directorio tiene DNS, directorio si hay
// directorios, lista si no).
// Sale: el panel.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func Nuevo(cfg *config.Config, carpetaLogs, modo string) *Panel {
	if carpetaLogs == "" {
		carpetaLogs = cfg.Logs
	}
	if modo == "" {
		modo = LectorLista
		for _, d := range cfg.Directorios {
			modo = LectorDirectorio
			if d.DNS != "" {
				modo = LectorDNS
				break
			}
		}
	}
	p := &Panel{cfg: cfg, logs: carpetaLogs, modo: modo, nombre: "lector-panel",
		http: &http.Client{Timeout: cfg.PlazoCliente() + 2*time.Second, Transport: &http.Transport{DisableKeepAlives: true}}}
	p.lector = cliente.Nuevo(p.nombre, cfg)
	switch modo {
	case LectorDNS:
		p.lector.SeguirBordes(dns.NuevoResolutor(p.nombre, cfg).Bordes)
	case LectorDirectorio:
		p.vista = miembros.Nueva(p.nombre, cfg, nil)
		p.lector.SeguirBordes(func() []config.Borde {
			p.vista.Consultar()
			return p.vista.Bordes()
		})
	}
	return p
}

// Handler atiende la página y sus lecturas.
//
// Entra: peticiones del navegador.
// Sale: la página en / y JSON en /api/….
// Si el otro nodo no contesta: la fila de ese nodo lo dice.
func (p *Panel) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(pagina)
	})
	mux.HandleFunc("/api/red", soloGET(p.red))
	mux.HandleFunc("/api/origenes", soloGET(p.origenes))
	mux.HandleFunc("/api/caches", soloGET(p.caches))
	mux.HandleFunc("/api/directorios", soloGET(p.directorios))
	mux.HandleFunc("/api/leer", soloGET(p.leer))
	mux.HandleFunc("/api/logs", soloGET(p.historial))
	mux.HandleFunc("/api/archivo", p.archivo)
	return mux
}

func soloGET(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func darJSON(w http.ResponseWriter, estado int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(estado)
	_ = json.NewEncoder(w).Encode(v)
}

// ---- la red ---------------------------------------------------------------

// Red es lo que la página necesita saber de la configuración.
type Red struct {
	NombreCDN     string              `json:"nombre_cdn"`
	PuertoLector  int                 `json:"puerto_lector"`
	Lector        string              `json:"lector"`
	TTL           float64             `json:"ttl_segundos"`
	StaleLimit    float64             `json:"stale_limit_segundos"`
	Capacidad     int                 `json:"capacidad"`
	Latido        float64             `json:"latido_segundos"`
	Concesion     float64             `json:"concesion_segundos"`
	Jerarquia     bool                `json:"jerarquia"`
	SaltoAlOrigen bool                `json:"salto_al_origen"`
	Intermedia    string              `json:"intermedia,omitempty"`
	Origenes      []config.Origen     `json:"origenes"`
	Bordes        []config.Borde      `json:"bordes"`
	Directorios   []config.Directorio `json:"directorios"`
}

func (p *Panel) red(w http.ResponseWriter, _ *http.Request) {
	r := Red{NombreCDN: p.cfg.NombreCDN(), PuertoLector: int(p.cfg.PuertoDelLector()), Lector: p.modo,
		TTL: p.cfg.TTL, StaleLimit: p.cfg.StaleLimit, Capacidad: p.cfg.Capacidad, Latido: p.cfg.Latido,
		Concesion: p.cfg.Concesion().Seconds(), Jerarquia: p.cfg.Jerarquia, SaltoAlOrigen: p.cfg.SaltoAlOrigen,
		Origenes: p.listaOrigenes(), Bordes: p.cfg.Bordes, Directorios: p.cfg.Directorios}
	if p.cfg.Jerarquia {
		r.Intermedia = p.cfg.Intermedia.Canal
	}
	darJSON(w, http.StatusOK, r)
}

// listaOrigenes da los orígenes de la configuración: la lista `origenes`,
// o el primario y el respaldo de las configuraciones de antes.
func (p *Panel) listaOrigenes() []config.Origen {
	if p.cfg.VariosOrigenes() {
		return p.cfg.Origenes
	}
	out := []config.Origen{{Nombre: "origen", HTTP: p.cfg.OrigenHTTP, Canal: p.cfg.OrigenCanal, Contenido: p.cfg.Contenido}}
	if p.cfg.Respaldo != "" {
		out = append(out, config.Origen{Nombre: "origen-respaldo", HTTP: p.cfg.RespaldoHTTP, Canal: p.cfg.Respaldo, Contenido: p.cfg.RespaldoContenido})
	}
	return out
}

// ---- orígenes (EXP-R01) ---------------------------------------------------

// FilaOrigen es la lectura de un origen.
type FilaOrigen struct {
	Nombre   string         `json:"nombre"`
	HTTP     string         `json:"http"`
	Canal    string         `json:"canal"`
	Contesta bool           `json:"contesta"`
	Error    string         `json:"error,omitempty"`
	Estado   *origen.Estado `json:"estado,omitempty"`
}

// leerOrigenes pide GET /_estado a cada origen, a la vez, un intento.
func (p *Panel) leerOrigenes() []FilaOrigen {
	lista := p.listaOrigenes()
	filas := make([]FilaOrigen, len(lista))
	var wg sync.WaitGroup
	for i, o := range lista {
		filas[i] = FilaOrigen{Nombre: o.Nombre, HTTP: o.HTTP, Canal: o.Canal}
		wg.Add(1)
		go func(f *FilaOrigen) {
			defer wg.Done()
			var e origen.Estado
			if err := p.leerCanal(f.Canal, origen.RutaEstado, &e); err != nil {
				f.Error = err.Error()
				return
			}
			f.Contesta, f.Estado = true, &e
		}(&filas[i])
	}
	wg.Wait()
	return filas
}

func (p *Panel) origenes(w http.ResponseWriter, _ *http.Request) {
	darJSON(w, http.StatusOK, p.leerOrigenes())
}

// leerCanal hace un GET por el canal y decodifica el JSON de la respuesta.
func (p *Panel) leerCanal(destino, ruta string, v any) error {
	if destino == "" {
		return fmt.Errorf("sin dirección")
	}
	r, err := protocolo.Pedir(destino, p.cfg.Plazo(), http.MethodGet, ruta, nil, nil)
	if err != nil {
		return err
	}
	if r.Estado != http.StatusOK {
		return fmt.Errorf("contestó %d", r.Estado)
	}
	return json.Unmarshal(r.Cuerpo, v)
}

// ---- publicar (EXP-R02) ---------------------------------------------------

// Publicacion es lo que contestó el origen a un PUT o a un DELETE.
type Publicacion struct {
	Origen    string `json:"origen"`
	Metodo    string `json:"metodo"`
	Recurso   string `json:"recurso"`
	Estado    int    `json:"estado"`
	PedidoID  string `json:"pedido_id"`
	Version   string `json:"version,omitempty"`
	Avisados  string `json:"bordes_avisados,omitempty"`
	Respaldo  string `json:"respaldo,omitempty"`
	Resultado string `json:"resultado,omitempty"`
	Primario  string `json:"primario,omitempty"`
	Cuerpo    string `json:"cuerpo,omitempty"`
	Error     string `json:"error,omitempty"`
}

// archivo publica o borra: manda al origen el PUT o el DELETE que llegó.
// Elige el origen que dice ser primario; si ninguno lo dice, el primero que
// contesta. Si ese origen contesta 403 y señala a otro, lo repite allí una
// vez. No avisa a nadie: eso lo hace el origen.
func (p *Panel) archivo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodDelete {
		w.Header().Set("Allow", "PUT, DELETE")
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	recurso := r.URL.Query().Get("recurso")
	if recurso == "" || strings.ContainsAny(recurso, "/\\ ") || strings.HasPrefix(recurso, "_") || strings.HasPrefix(recurso, ".") {
		darJSON(w, http.StatusBadRequest, Publicacion{Recurso: recurso, Error: "nombre de archivo no válido"})
		return
	}
	var cuerpo []byte
	if r.Method == http.MethodPut {
		var err error
		if cuerpo, err = io.ReadAll(io.LimitReader(r.Body, topeSubida+1)); err != nil || len(cuerpo) > topeSubida {
			darJSON(w, http.StatusRequestEntityTooLarge, Publicacion{Recurso: recurso, Error: "la página publica hasta 8 MB; un archivo mayor se publica con curl contra el origen"})
			return
		}
	}
	var destino FilaOrigen
	for _, f := range p.leerOrigenes() {
		if !f.Contesta {
			continue
		}
		if f.Estado.Rol == config.RolPrimario {
			destino = f
			break
		}
		if destino.Nombre == "" {
			destino = f
		}
	}
	if destino.Nombre == "" {
		darJSON(w, http.StatusBadGateway, Publicacion{Recurso: recurso, Metodo: r.Method, Error: "ningún origen contesta"})
		return
	}
	pedido := protocolo.NuevoPedidoID()
	pub := p.mandar(r.Method, destino.Nombre, destino.HTTP, recurso, pedido, cuerpo)
	if pub.Estado == http.StatusForbidden && pub.Primario != "" {
		pub = p.mandar(r.Method, "", pub.Primario, recurso, pedido, cuerpo)
	}
	darJSON(w, http.StatusOK, pub)
}

func (p *Panel) mandar(metodo, nombre, httpDir, recurso, pedido string, cuerpo []byte) Publicacion {
	pub := Publicacion{Origen: nombre, Metodo: metodo, Recurso: recurso, PedidoID: pedido}
	if pub.Origen == "" {
		pub.Origen = httpDir
		for _, o := range p.listaOrigenes() {
			if o.HTTP == httpDir {
				pub.Origen = o.Nombre
			}
		}
	}
	req, err := http.NewRequest(metodo, "http://"+httpDir+"/"+recurso, strings.NewReader(string(cuerpo)))
	if err != nil {
		pub.Error = err.Error()
		return pub
	}
	req.Header.Set(protocolo.CabPedidoID, pedido)
	resp, err := p.http.Do(req)
	if err != nil {
		pub.Error = err.Error()
		return pub
	}
	defer resp.Body.Close()
	texto, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	pub.Estado = resp.StatusCode
	pub.Version = resp.Header.Get(protocolo.CabVersion)
	pub.Avisados = resp.Header.Get(protocolo.CabBordes)
	pub.Respaldo = resp.Header.Get(origen.CabRespaldo)
	pub.Resultado = resp.Header.Get(protocolo.CabResultado)
	pub.Primario = resp.Header.Get(protocolo.CabPrimarioHTTP)
	pub.Cuerpo = strings.TrimSpace(string(texto))
	if id := resp.Header.Get(protocolo.CabPedidoID); id != "" {
		pub.PedidoID = id
	}
	return pub
}

// ---- cachés (EXP-R03) -----------------------------------------------------

// FilaCache es la lectura de un borde o de la intermedia.
type FilaCache struct {
	Nombre       string       `json:"nombre"`
	Rol          string       `json:"rol"`
	Direccion    string       `json:"direccion,omitempty"`
	Canal        string       `json:"canal"`
	EnDirectorio bool         `json:"en_directorio"`
	EnLista      bool         `json:"en_lista"`
	Contesta     bool         `json:"contesta"`
	Error        string       `json:"error,omitempty"`
	Vista        *borde.Vista `json:"vista,omitempty"`
}

// nodosCache junta los bordes y la intermedia de la configuración con los
// que late en algún directorio. Un borde dado de alta después sale por el
// directorio aunque no esté en el JSON.
func (p *Panel) nodosCache(fotos []FilaDirectorio) []FilaCache {
	porNombre := map[string]*FilaCache{}
	var orden []string
	poner := func(n, rol, dir, canal string) *FilaCache {
		f := porNombre[n]
		if f == nil {
			f = &FilaCache{Nombre: n, Rol: rol, Direccion: dir, Canal: canal}
			porNombre[n] = f
			orden = append(orden, n)
		}
		return f
	}
	if p.cfg.Jerarquia && p.cfg.Intermedia.Canal != "" {
		nombre := p.cfg.Intermedia.Nombre
		if nombre == "" {
			nombre = "intermedia"
		}
		poner(nombre, config.RolIntermedia, "", p.cfg.Intermedia.Canal).EnLista = true
	}
	for _, b := range p.cfg.Bordes {
		poner(b.Nombre, config.RolBorde, b.Direccion, b.Canal).EnLista = true
	}
	for _, d := range fotos {
		if d.Foto == nil {
			continue
		}
		for _, n := range d.Foto.Nodos {
			if n.Rol != config.RolBorde && n.Rol != config.RolIntermedia {
				continue
			}
			f := poner(n.Nombre, n.Rol, n.Direccion, n.Canal)
			f.EnDirectorio = true
			// El directorio manda: un borde de la lista puede haber
			// arrancado en otra dirección.
			f.Direccion, f.Canal = n.Direccion, n.Canal
		}
	}
	out := make([]FilaCache, 0, len(orden))
	for _, n := range orden {
		out = append(out, *porNombre[n])
	}
	return out
}

func (p *Panel) caches(w http.ResponseWriter, _ *http.Request) {
	filas := p.nodosCache(p.leerDirectorios())
	var wg sync.WaitGroup
	for i := range filas {
		wg.Add(1)
		go func(f *FilaCache) {
			defer wg.Done()
			var v borde.Vista
			if err := p.leerCanal(f.Canal, borde.RutaCopias, &v); err != nil {
				f.Error = err.Error()
				return
			}
			f.Contesta, f.Vista = true, &v
		}(&filas[i])
	}
	wg.Wait()
	darJSON(w, http.StatusOK, filas)
}

// ---- directorios (EXP-S01) ------------------------------------------------

// FilaDirectorio es lo que un directorio dice que ve.
type FilaDirectorio struct {
	Nombre   string           `json:"nombre"`
	Canal    string           `json:"canal"`
	DNS      string           `json:"dns,omitempty"`
	Contesta bool             `json:"contesta"`
	Error    string           `json:"error,omitempty"`
	Foto     *directorio.Foto `json:"foto,omitempty"`
}

func (p *Panel) leerDirectorios() []FilaDirectorio {
	filas := make([]FilaDirectorio, len(p.cfg.Directorios))
	var wg sync.WaitGroup
	for i, d := range p.cfg.Directorios {
		filas[i] = FilaDirectorio{Nombre: d.Nombre, Canal: d.Canal, DNS: d.DNS}
		wg.Add(1)
		go func(f *FilaDirectorio) {
			defer wg.Done()
			var foto directorio.Foto
			if err := p.leerCanal(f.Canal, directorio.RutaNodos, &foto); err != nil {
				f.Error = err.Error()
				return
			}
			f.Contesta, f.Foto = true, &foto
		}(&filas[i])
	}
	wg.Wait()
	return filas
}

func (p *Panel) directorios(w http.ResponseWriter, _ *http.Request) {
	darJSON(w, http.StatusOK, p.leerDirectorios())
}

// ---- lector (EXP-S02) -----------------------------------------------------

// Lectura es lo que recibió el lector de la página.
type Lectura struct {
	Recurso   string `json:"recurso"`
	URL       string `json:"url"`
	Modo      string `json:"modo"`
	Resultado string `json:"resultado"`
	Version   string `json:"version,omitempty"`
	Fuente    string `json:"fuente,omitempty"`
	PedidoID  string `json:"pedido_id"`
	Bytes     int    `json:"bytes"`
	Texto     bool   `json:"es_texto"`
	Muestra   string `json:"muestra,omitempty"`
	Cortado   bool   `json:"cortado,omitempty"`
}

// leer pide un archivo como lo pide un lector: por el nombre de la CDN. El
// lector no elige borde: con DNS pide a la IP que le contestan; sin DNS, a
// los bordes vivos del directorio.
func (p *Panel) leer(w http.ResponseWriter, r *http.Request) {
	recurso := r.URL.Query().Get("recurso")
	if recurso == "" || strings.ContainsAny(recurso, "/\\ ") {
		http.Error(w, "falta el nombre del archivo", http.StatusBadRequest)
		return
	}
	pedido := protocolo.NuevoPedidoID()
	resp := p.lector.Pedir(recurso, pedido)
	l := Lectura{Recurso: recurso, URL: "http://" + p.cfg.NombreCDN() + "/" + recurso, Modo: p.modo,
		Resultado: resp.Resultado, Version: resp.Version, Fuente: resp.Fuente, PedidoID: resp.PedidoID, Bytes: len(resp.Contenido)}
	if l.PedidoID == "" {
		l.PedidoID = pedido
	}
	muestra := resp.Contenido
	if len(muestra) > topeMuestra {
		muestra, l.Cortado = muestra[:topeMuestra], true
		for len(muestra) > 0 && !utf8.Valid(muestra) && len(muestra) > topeMuestra-4 {
			muestra = muestra[:len(muestra)-1]
		}
	}
	if utf8.Valid(muestra) {
		l.Texto, l.Muestra = true, string(muestra)
	}
	darJSON(w, http.StatusOK, l)
}

// ---- historial (EXP-S03) --------------------------------------------------

// LineaLog es una línea de logs/<nodo>.log.
type LineaLog struct {
	Hora      string `json:"hora"`
	Nodo      string `json:"nodo"`
	Pedido    string `json:"pedido"`
	Operacion string `json:"operacion"`
	Datos     string `json:"datos"`
}

// Historial es la respuesta de /api/logs.
type Historial struct {
	Carpeta string     `json:"carpeta"`
	Nodos   []string   `json:"nodos"`
	Lineas  []LineaLog `json:"lineas"`
	Total   int        `json:"total"`
}

// LeerHistorial lee los .log de la carpeta. Solo lee.
//
// Entra: la carpeta, el nodo ("" son todos), el pedido_id ("" son todos) y
// cuántas líneas devolver como mucho, las últimas.
// Sale: los nodos que tienen archivo y las líneas, por hora. La hora no
// lleva fecha: una corrida que cruza la medianoche sale desordenada.
// Si el otro nodo no contesta: no aplica; lee archivos.
func LeerHistorial(carpeta, nodo, pedido string, tope int) Historial {
	h := Historial{Carpeta: carpeta, Nodos: []string{}, Lineas: []LineaLog{}}
	archivos, _ := filepath.Glob(filepath.Join(carpeta, "*.log"))
	sort.Strings(archivos)
	for _, a := range archivos {
		n := strings.TrimSuffix(filepath.Base(a), ".log")
		h.Nodos = append(h.Nodos, n)
		if nodo != "" && nodo != n {
			continue
		}
		for _, linea := range strings.Split(finalDe(a), "\n") {
			l, ok := partirLinea(linea)
			if !ok || (pedido != "" && l.Pedido != pedido) {
				continue
			}
			h.Lineas = append(h.Lineas, l)
		}
	}
	sort.SliceStable(h.Lineas, func(i, j int) bool { return h.Lineas[i].Hora < h.Lineas[j].Hora })
	h.Total = len(h.Lineas)
	if tope > 0 && len(h.Lineas) > tope {
		h.Lineas = h.Lineas[len(h.Lineas)-tope:]
	}
	return h
}

// finalDe lee como mucho los últimos topeLog bytes del archivo.
func finalDe(ruta string) string {
	f, err := os.Open(ruta)
	if err != nil {
		return ""
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.Size() > topeLog {
		_, _ = f.Seek(info.Size()-topeLog, io.SeekStart)
	}
	datos, _ := io.ReadAll(f)
	return string(datos)
}

// partirLinea separa «hora nodo pedido=<id> operación datos…».
func partirLinea(linea string) (LineaLog, bool) {
	campos := strings.SplitN(strings.TrimSpace(linea), " ", 5)
	if len(campos) < 4 || !strings.HasPrefix(campos[2], "pedido=") {
		return LineaLog{}, false
	}
	l := LineaLog{Hora: campos[0], Nodo: campos[1], Pedido: strings.TrimPrefix(campos[2], "pedido="), Operacion: campos[3]}
	if len(campos) == 5 {
		l.Datos = campos[4]
	}
	return l, true
}

func (p *Panel) historial(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	tope := 300
	if n := q.Get("n"); n != "" {
		_, _ = fmt.Sscanf(n, "%d", &tope)
	}
	darJSON(w, http.StatusOK, LeerHistorial(p.logs, q.Get("nodo"), q.Get("pedido"), tope))
}

// Modo dice cómo pide el lector de la página: dns, directorio o lista.
//
// Entra: nada. Sale: el modo. Si el otro nodo no contesta: no aplica.
func (p *Panel) Modo() string { return p.modo }
