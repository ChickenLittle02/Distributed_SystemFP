// sucesion.go: el grupo de orígenes y la sucesión del escritor (1 ene,
// «Dos fallos a la vez: tres orígenes y sucesión del escritor»).
//
// Responsabilidad: con `origenes` en la configuración hay tres (o más)
// procesos del mismo programa. Uno solo publica: el primario. Los demás son
// respaldos, reciben cada línea y atienden GET. Si el primario muere, asume
// el primero de la lista que siga vivo. Sigue habiendo un solo escritor a
// la vez; lo que cambia es que ya no es siempre el mismo proceso.
//
// Cada nodo guarda dos números:
//
//	mandato       el turno de escritor más alto que vio. Sube en uno cada
//	              vez que alguien asume. Una línea de un mandato menor se
//	              rechaza: un primario depuesto no puede pisar al nuevo.
//	sincronizado  el mandato con cuyo escritor coincide su estado. Si no es
//	              el del primario que ve, copia la tabla de ese primario
//	              antes de aceptar sus líneas (igualarCon).
//
// Cada latido_segundos hay una ronda. El nodo pregunta GET /_estado a los
// demás orígenes, un intento a cada uno, y mira qué dicen los directorios.
//
//	Soy respaldo y veo un primario        lo sigo; si hace falta me igualo.
//	Soy respaldo y nadie es primario      asumo si (1) no contesta ninguno
//	                                      de los que van antes que yo en la
//	                                      lista, (2) el silencio ya duró una
//	                                      concesión, (3) los directorios
//	                                      tampoco ven un primario vivo y
//	                                      (4) veo al menos un directorio.
//	Soy primario y veo otro que me gana   cedo: mandato mayor, o el mismo
//	                                      mandato y antes en la lista.
//	Soy primario y no veo a nadie         ni directorio ni otro origen
//	                                      durante una concesión: dejo de
//	                                      publicar (503) hasta ver a alguien.
//
// Los puntos (3) y (4) y la última fila responden a la objeción del 21 dic:
// desde un respaldo, «el primario no contesta» no distingue un primario
// muerto de uno incomunicado. Aquí no basta con que el respaldo no lo vea:
// tampoco lo ven los directorios, que son tres procesos aparte.
//
// Al arrancar, todo origen del grupo es respaldo. El rol no se guarda en
// disco: se gana otra vez en la primera ronda.
//
// No hace: no es consenso por mayoría. Con una partición que deje al
// primario con un directorio de un lado y a un respaldo con otro directorio
// del otro, puede haber dos escritores hasta que se vean; al verse gana el
// mandato mayor y lo que el otro publicó se descarta y queda anotado
// (descarta_divergente). Sin directorios no hay testigo: solo el sondeo
// entre orígenes. No reparte lecturas ni escrituras entre orígenes.
package origen

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// RutaEstado es la lectura de un origen: quién es, qué rol tiene y su tabla
// de archivos con versión y hash. No es un GET del lector: no baja ningún
// archivo, no sube versiones, no avisa y no deja línea en el historial.
//
// Entra: no aplica. Sale: "/_estado".
// Si el otro nodo no contesta: no aplica.
const RutaEstado = "/_estado"

// cabBreve pide /_estado sin la tabla: es lo que usa el sondeo de cada ronda.
const cabBreve = "X-Breve"

// RecursoEstado es una fila de la tabla de un origen.
//
// Entra: no aplica; la arma darEstado.
// Sale: nombre, versión, hash en hexadecimal (vacío si se borró) y si existe.
// Si el otro nodo no contesta: no aplica.
type RecursoEstado struct {
	Recurso string `json:"recurso"`
	Version int    `json:"version"`
	Hash    string `json:"hash"`
	Existe  bool   `json:"existe"`
}

// Estado es lo que contesta GET /_estado.
//
// Entra: no aplica; lo arma darEstado.
// Sale: nombre del nodo, rol, mandato, sincronizado, última línea (seq), a
// qué primario sigue, si está suspendido y la tabla (sin ella si se pidió breve).
// Si el otro nodo no contesta: no aplica.
type Estado struct {
	Nombre       string          `json:"nombre"`
	Rol          string          `json:"rol"`
	Mandato      int             `json:"mandato"`
	Sincronizado int             `json:"sincronizado"`
	Seq          int             `json:"seq"`
	Primario     string          `json:"primario"`
	Suspendido   bool            `json:"suspendido"`
	Recursos     []RecursoEstado `json:"recursos,omitempty"`
}

// Testigos es lo que un origen del grupo mira en los directorios
// (fase2/miembros). Son los testigos de que el primario dejó de latir.
//
// Entra: no aplica. Sale: cuántos directorios contestaron, el primario
// vivo que ellos ven, las direcciones de los orígenes, y cómo anunciar el
// rol propio.
// Si el otro nodo no contesta: es la última lista conocida.
type Testigos interface {
	Contestaron() int
	Primario() (nombre, canal string, mandato int, hay bool)
	Origenes() []config.Origen
	Anunciar(rol string, mandato int)
}

// AbrirEnGrupo crea un origen del grupo `origenes` y carga su estado.
// Arranca como respaldo; el papel de escritor lo decide RondaSucesion.
//
// Entra: la configuración completa y el nombre de este nodo en la lista.
// Sale: el origen y el error de configuración o de lectura del estado; con
// error de lectura el origen arranca vacío.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func AbrirEnGrupo(cfg *config.Config, nombre string) (*Origen, error) {
	cfgYo, fila, pos, err := cfg.ParaOrigen(nombre)
	if err != nil {
		return nil, err
	}
	o := &Origen{cfg: cfgYo, nombre: fila.Nombre, est: map[string]*estado{}, ahora: time.Now, avisado: map[string]bool{},
		grupo: append([]config.Origen(nil), cfg.Origenes...), yo: pos, ofrecerAlVolver: true}
	if err = o.cargar(); err != nil {
		o.est, o.seq, o.bitacora, o.mandato, o.sincronizado = map[string]*estado{}, 0, nil, 0, 0
	}
	return o, err
}

// SeguirTestigos conecta este origen con los directorios. Se llama antes de
// la primera ronda.
//
// Entra: la vista de los directorios. Sale: nada.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func (o *Origen) SeguirTestigos(t Testigos) { o.testigos = t }

// Sucesion corre una ronda ahora y otra cada latido_segundos.
//
// Entra: un canal que la termina al cerrarse. Sale: cuando se cierra.
// Si el otro nodo no contesta: la ronda siguiente vuelve a preguntar; no es
// un reintento de esta.
func (o *Origen) Sucesion(fin <-chan struct{}) {
	o.RondaSucesion()
	tic := time.NewTicker(o.cfg.CadaLatido())
	defer tic.Stop()
	for {
		select {
		case <-fin:
			return
		case <-tic.C:
			o.RondaSucesion()
		}
	}
}

// canalDeNombre es el canal de un origen del grupo: el que anuncia en el
// directorio, si lo hay, o el de la configuración.
func (o *Origen) canalDeNombre(nombre string) string {
	if o.testigos != nil {
		for _, n := range o.testigos.Origenes() {
			if n.Nombre == nombre && n.Canal != "" {
				return n.Canal
			}
		}
	}
	for _, n := range o.grupo {
		if n.Nombre == nombre {
			return n.Canal
		}
	}
	return ""
}

func (o *Origen) indiceDe(nombre string) int {
	for i, n := range o.grupo {
		if n.Nombre == nombre {
			return i
		}
	}
	return -1
}

// ponerCabecerasDeGrupo dice, en una respuesta, el rol de este nodo, su
// mandato y quién es el primario que conoce. Sin grupo no pone nada.
func (o *Origen) ponerCabecerasDeGrupo(w http.ResponseWriter) {
	if len(o.grupo) == 0 {
		return
	}
	o.mu.Lock()
	mandato, jefe := o.mandato, o.jefe
	o.mu.Unlock()
	w.Header().Set(protocolo.CabRol, o.Rol())
	w.Header().Set(protocolo.CabMandato, strconv.Itoa(mandato))
	if i := o.indiceDe(jefe); i >= 0 {
		w.Header().Set(protocolo.CabPrimario, jefe)
		w.Header().Set(protocolo.CabPrimarioHTTP, o.grupo[i].HTTP)
	}
}

// darEstado es GET /_estado.
//
// Entra: la petición; con X-Breve no lleva la tabla. Sale: 200 con el
// Estado en JSON, o 405.
// Si el otro nodo no contesta: no aplica; esta llamada es la que recibe.
func (o *Origen) darEstado(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	b, _ := json.Marshal(o.estadoActual(r.Header.Get(cabBreve) == ""))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}

// estadoActual copia lo que este nodo sabe de sí mismo. O(n log n) con la tabla.
func (o *Origen) estadoActual(conTabla bool) Estado {
	o.mu.Lock()
	defer o.mu.Unlock()
	e := Estado{Nombre: o.nombre, Rol: o.Rol(), Mandato: o.mandato, Sincronizado: o.sincronizado, Seq: o.seq,
		Primario: o.jefe, Suspendido: o.suspendido.Load()}
	if len(o.grupo) == 0 && o.primario.Load() {
		e.Primario = o.nombre
	}
	if conTabla {
		for nombre, x := range o.est {
			e.Recursos = append(e.Recursos, RecursoEstado{Recurso: nombre, Version: x.version, Hash: hashATexto(x.hash, x.existe), Existe: x.existe})
		}
		ordenarRecursos(e.Recursos)
	}
	return e
}

func ordenarRecursos(rs []RecursoEstado) {
	for i := 1; i < len(rs); i++ {
		for j := i; j > 0 && rs[j].Recurso < rs[j-1].Recurso; j-- {
			rs[j], rs[j-1] = rs[j-1], rs[j]
		}
	}
}

// preguntarPares pide /_estado, sin tabla, a cada uno de los otros orígenes.
// Un intento por cada uno, a la vez, con medio latido de plazo.
// Sale: una entrada por posición de la lista; nil si ese no contestó.
func (o *Origen) preguntarPares() []*Estado {
	pares := make([]*Estado, len(o.grupo))
	plazo := o.cfg.CadaLatido() / 2
	if p := o.cfg.Plazo(); p > 0 && p < plazo {
		plazo = p
	}
	var wg sync.WaitGroup
	for i, par := range o.grupo {
		if i == o.yo {
			continue
		}
		wg.Add(1)
		go func(i int, nombre string) {
			defer wg.Done()
			r, err := protocolo.Pedir(o.canalDeNombre(nombre), plazo, http.MethodGet, RutaEstado, map[string]string{cabBreve: "si"}, nil)
			if err != nil || r.Estado != http.StatusOK {
				return
			}
			var e Estado
			if json.Unmarshal(r.Cuerpo, &e) == nil {
				pares[i] = &e
			}
		}(i, par.Nombre)
	}
	wg.Wait()
	return pares
}

// unaVez anota algo la primera vez que pasa y no lo repite en cada ronda.
// listo=false lo rearma. Quien llama no tiene el cerrojo.
func (o *Origen) unaVez(clave string, pasa bool) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	antes := o.avisado[clave]
	o.avisado[clave] = pasa
	return pasa && !antes
}

// RondaSucesion es una ronda: pregunta a los demás orígenes, mira los
// directorios y decide si este nodo sigue, asume, cede o se suspende.
//
// Entra: nada. Sale: nada; cada cambio queda en el historial
// (sigue_primario, asume_primario, cede_primario, sin_testigos…).
// Si el otro nodo no contesta: cuenta como silencio de ese origen en esta
// ronda. Sin grupo `origenes` no hace nada.
func (o *Origen) RondaSucesion() {
	if len(o.grupo) == 0 {
		return
	}
	o.ronda.Lock()
	defer o.ronda.Unlock()
	v := o.mirar()
	if o.primario.Load() && !o.rondaPrimario(v) {
		return
	}
	o.rondaRespaldo(v)
}

// vistazo es lo que una ronda vio.
type vistazo struct {
	pares        []*Estado
	ahora        time.Time
	contestaron  int  // orígenes que contestaron
	delante      bool // contestó alguno que va antes en la lista
	mejor        int  // posición del primario que contestó con mandato mayor; -1 si ninguno
	mandatoVisto int  // el mandato más alto que dijo alguien
	dirs         int  // directorios que contestaron; -1 sin directorios
	dirNombre    string
	dirMandato   int
	dirHay       bool // los directorios ven un primario vivo que no soy yo
}

func (o *Origen) mirar() vistazo {
	v := vistazo{pares: o.preguntarPares(), ahora: o.ahora(), mejor: -1, dirs: -1}
	if o.testigos != nil {
		v.dirs = o.testigos.Contestaron()
		v.dirNombre, _, v.dirMandato, v.dirHay = o.testigos.Primario()
		if o.indiceDe(v.dirNombre) < 0 {
			v.dirHay = false // no es un origen de este grupo
		}
	}
	for i, p := range v.pares {
		if p == nil {
			continue
		}
		v.contestaron++
		if i < o.yo {
			v.delante = true
		}
		if p.Mandato > v.mandatoVisto {
			v.mandatoVisto = p.Mandato
		}
		// Al recorrer en orden, con el mismo mandato se queda el que va antes.
		if p.Rol == RolPrimario && (v.mejor < 0 || p.Mandato > v.pares[v.mejor].Mandato) {
			v.mejor = i
		}
	}
	if v.dirHay && v.dirMandato > v.mandatoVisto {
		v.mandatoVisto = v.dirMandato
	}
	return v
}

// rondaPrimario es la ronda de quien escribe. Devuelve true si cedió: la
// ronda sigue entonces como respaldo.
func (o *Origen) rondaPrimario(v vistazo) bool {
	o.mu.Lock()
	mio := o.mandato
	ante := ""
	switch {
	case v.mejor >= 0 && (v.pares[v.mejor].Mandato > mio || (v.pares[v.mejor].Mandato == mio && v.mejor < o.yo)):
		ante = o.grupo[v.mejor].Nombre
	case v.dirHay && (v.dirMandato > mio || (v.dirMandato == mio && o.indiceDe(v.dirNombre) < o.yo)):
		ante = v.dirNombre
	case v.mandatoVisto > mio:
		ante = "desconocido" // alguien vio un mandato mayor; todavía no sé de quién
	}
	if ante != "" {
		o.primario.Store(false)
		o.suspendido.Store(false)
		o.jefe, o.sinTestigos = "", time.Time{}
		if v.mandatoVisto > o.mandato {
			o.mandato = v.mandatoVisto
		}
		mandato := o.mandato
		_ = o.persistir()
		o.mu.Unlock()
		registro.Registrar(o.nombre, "sucesion", "cede_primario", registro.D("mandato", mio),
			registro.D("ante", ante), registro.D("mandato_visto", mandato))
		o.anunciar(RolRespaldo, mandato)
		return true
	}
	// Sigo siendo el escritor. ¿Alguien me ve?
	hay := o.testigos == nil || v.dirs > 0 || v.contestaron > 0
	anotar := ""
	switch {
	case hay:
		o.sinTestigos = time.Time{}
		if o.suspendido.Swap(false) {
			anotar = "testigos_de_vuelta"
		}
	case o.sinTestigos.IsZero():
		o.sinTestigos = v.ahora
	case v.ahora.Sub(o.sinTestigos) >= o.cfg.VentanaSucesion() && !o.suspendido.Swap(true):
		anotar = "sin_testigos"
	}
	o.mu.Unlock()
	if anotar != "" {
		registro.Registrar(o.nombre, "sucesion", anotar, registro.D("mandato", mio),
			registro.D("directorios", v.dirs), registro.D("origenes", v.contestaron))
	}
	o.anunciar(RolPrimario, mio)
	return false
}

// rondaRespaldo es la ronda de quien no escribe: seguir al primario que ve,
// o asumir si le toca.
func (o *Origen) rondaRespaldo(v vistazo) {
	o.mu.Lock()
	if v.mandatoVisto > o.mandato {
		o.mandato = v.mandatoVisto
		_ = o.persistir()
	}
	mandato := o.mandato
	if v.mejor >= 0 && v.pares[v.mejor].Mandato < mandato {
		// Dice ser primario con un mandato menor que el que yo conozco: es un
		// escritor ya relevado que todavía no se enteró. No lo sigo; él cede
		// en su ronda al ver mi mandato.
		v.mejor = -1
	}
	if v.mejor >= 0 {
		p, nombre := v.pares[v.mejor], o.grupo[v.mejor].Nombre
		nuevo := o.jefe != nombre
		o.jefe, o.sinJefe = nombre, time.Time{}
		igualar, atrasado := o.sincronizado != p.Mandato, p.Seq > o.seq
		o.mu.Unlock()
		o.unaVez("inalcanzable", false)
		o.unaVez("no_asume", false)
		if nuevo {
			registro.Registrar(o.nombre, "sucesion", "sigue_primario", registro.D("primario", nombre), registro.D("mandato", p.Mandato))
		}
		o.anunciar(RolRespaldo, mandato)
		switch {
		case igualar:
			// Solo el que acaba de arrancar ofrece: un primario que cedió
			// publicó mientras otro ya escribía, y eso se descarta.
			if o.ofrecerAlVolver {
				o.ofrecerAlJefe(v.mejor, "sucesion")
				o.ofrecerAlVolver = false
			}
			o.igualarCon(v.mejor, "sucesion")
		case atrasado:
			o.PonerseAlDia("sucesion")
		}
		return
	}
	// Ningún primario me contestó. El silencio se cuenta desde aquí, lo vean
	// o no los directorios todavía.
	if o.sinJefe.IsZero() {
		o.sinJefe = v.ahora
	}
	desde := o.sinJefe
	if v.dirHay {
		// Los directorios ven un primario que yo no alcanzo: no asumo.
		o.jefe = v.dirNombre
		o.mu.Unlock()
		if o.unaVez("inalcanzable", true) {
			registro.Registrar(o.nombre, "sucesion", "primario_inalcanzable", registro.D("primario", v.dirNombre),
				registro.D("mandato", v.dirMandato), registro.D("causa", "el_directorio_lo_ve"))
		}
		o.anunciar(RolRespaldo, mandato)
		return
	}
	o.jefe = ""
	o.mu.Unlock()
	o.unaVez("inalcanzable", false)
	o.anunciar(RolRespaldo, mandato)
	if v.delante {
		return // le toca a uno que va antes en la lista y está vivo
	}
	causa := "todos_contestaron"
	if v.contestaron < len(o.grupo)-1 {
		// Alguno calla: puede ser el primario. Hay que esperar la ventana y
		// tener a los directorios de testigos.
		if v.ahora.Sub(desde) < o.cfg.VentanaSucesion() {
			return
		}
		if o.testigos != nil && v.dirs == 0 {
			if o.unaVez("no_asume", true) {
				registro.Registrar(o.nombre, "sucesion", "no_asume", registro.D("causa", "sin_testigos"), registro.D("mandato", mandato))
			}
			return
		}
		causa = "primario_en_silencio"
	}
	o.unaVez("no_asume", false)
	o.asumir(v, causa)
}

// anunciar dice el rol y el mandato en el latido siguiente.
func (o *Origen) anunciar(rol string, mandato int) {
	if o.testigos != nil {
		o.testigos.Anunciar(rol, mandato)
	}
}

// asumir convierte a este nodo en el escritor. Antes se iguala con el
// origen vivo que vaya más adelantado, para no perder una línea que el
// primario anterior sí le entregó a otro. Después sube el mandato.
//
// Entra: lo que vio la ronda y la causa. Sale: nada; anota asume_primario.
// Si el otro nodo no contesta: si no puede igualarse con el más adelantado,
// no asume en esta ronda y lo intenta en la siguiente.
func (o *Origen) asumir(v vistazo, causa string) {
	o.mu.Lock()
	sinc, seq := o.sincronizado, o.seq
	o.mu.Unlock()
	adelantado := -1
	for i, p := range v.pares {
		if p == nil {
			continue
		}
		if p.Sincronizado > sinc || (p.Sincronizado == sinc && p.Seq > seq) {
			adelantado, sinc, seq = i, p.Sincronizado, p.Seq
		}
	}
	if adelantado >= 0 && !o.igualarCon(adelantado, "sucesion") {
		return
	}
	o.mu.Lock()
	o.mandato++
	o.sincronizado = o.mandato
	o.jefe, o.sinJefe, o.sinTestigos = o.nombre, time.Time{}, time.Time{}
	o.primario.Store(true)
	o.suspendido.Store(false)
	o.ofrecerAlVolver = false
	err := o.persistir()
	mandato, seq := o.mandato, o.seq
	o.mu.Unlock()
	datos := []registro.Dato{registro.D("mandato", mandato), registro.D("seq", seq), registro.D("causa", causa)}
	if err != nil {
		datos = append(datos, registro.D("error", err.Error()))
	}
	registro.Registrar(o.nombre, "sucesion", "asume_primario", datos...)
	o.anunciar(RolPrimario, mandato)
	// Ya es el dueño: mira su carpeta como lo hace el primario al arrancar.
	o.escanear()
	go o.EntregarPendientes("sucesion")
}

// igualarCon deja el estado de este nodo igual al de otro origen: su tabla,
// sus archivos, su bitácora y su seq. Se usa al empezar a seguir a un
// primario de otro mandato, y antes de asumir si otro va más adelantado.
// Lo que este nodo tenía y el otro no, se descarta y queda anotado.
//
// Entra: la posición del otro en la lista y el pedido para el historial.
// Sale: true si quedó igual.
// Si el otro nodo no contesta: anota el fallo, no cambia sincronizado y
// devuelve false; la ronda siguiente lo intenta otra vez. Los archivos que
// alcanzó a bajar se quedan: bajarlos dos veces no cambia nada.
func (o *Origen) igualarCon(idx int, pedido string) bool {
	nombre := o.grupo[idx].Nombre
	canal := o.canalDeNombre(nombre)
	falla := func(paso string, err error) bool {
		clase := "nodo_caido"
		var f *transporte.Fallo
		if errors.As(err, &f) {
			clase = string(f.Clase)
		}
		registro.Registrar(o.nombre, pedido, "iguala", registro.D("con", nombre), registro.D("paso", paso), registro.D("resultado", clase))
		return false
	}
	cab := map[string]string{protocolo.CabPedidoID: pedido}
	r, err := protocolo.Pedir(canal, o.cfg.Plazo(), http.MethodGet, RutaEstado, cab, nil)
	var remoto Estado
	if err != nil || r.Estado != http.StatusOK || json.Unmarshal(r.Cuerpo, &remoto) != nil {
		return falla("estado", err)
	}
	rb, err := protocolo.Pedir(canal, o.cfg.Plazo(), http.MethodGet, RutaBitacora,
		map[string]string{protocolo.CabPedidoID: pedido, cabDesde: "0"}, nil)
	var cola respuestaBitacora
	if err != nil || rb.Estado != http.StatusOK || json.Unmarshal(rb.Cuerpo, &cola) != nil {
		return falla("bitacora", err)
	}
	bajados := 0
	var descartados []string
	conocidos := map[string]bool{}
	for _, re := range remoto.Recursos {
		conocidos[re.Recurso] = true
		o.mu.Lock()
		e := o.est[re.Recurso]
		igual := e != nil && e.version == re.Version && e.existe == re.Existe && hashATexto(e.hash, e.existe) == re.Hash
		// Yo tenía ese número, o uno mayor, con otro contenido: es algo que
		// el escritor de ahora nunca vio.
		diverge := e != nil && !igual && e.version >= re.Version
		local := 0
		if e != nil {
			local = e.version
		}
		o.mu.Unlock()
		if igual {
			continue
		}
		if diverge {
			descartados = append(descartados, re.Recurso+"@v"+strconv.Itoa(local))
		}
		l := Linea{Recurso: re.Recurso, Version: re.Version, Hash: re.Hash, Borrado: !re.Existe}
		var cuerpo []byte
		if re.Existe {
			rg, err := protocolo.Pedir(canal, o.cfg.Plazo(), http.MethodGet, "/"+re.Recurso,
				map[string]string{protocolo.CabPedidoID: pedido, CabSoloLocal: "si"}, nil)
			if err != nil {
				return falla("archivo", err)
			}
			ver, _ := strconv.Atoi(rg.Cabeceras.Get(protocolo.CabVersion))
			switch {
			case rg.Estado == http.StatusOK && ver >= 1:
				// El otro puede ir ya por una versión más nueva que su tabla.
				l.Version, l.Hash, cuerpo = ver, hashATexto(hashDe(rg.Cuerpo), true), rg.Cuerpo
				bajados++
			case rg.Estado == http.StatusNotFound:
				l.Borrado, l.Hash = true, ""
				if ver >= 1 {
					l.Version = ver
				}
			default:
				return falla("archivo", nil)
			}
		}
		o.mu.Lock()
		err := o.imponer(l, cuerpo)
		o.mu.Unlock()
		if err != nil {
			return falla("disco", nil)
		}
	}
	o.mu.Lock()
	for n, e := range o.est {
		if conocidos[n] {
			continue
		}
		// Un nombre que el otro no conoce: lo publicó un escritor anterior y
		// no llegó a nadie más.
		_ = os.Remove(o.ruta(n))
		descartados = append(descartados, n+"@v"+strconv.Itoa(e.version))
		delete(o.est, n)
	}
	o.seq = remoto.Seq
	o.bitacora = o.bitacora[:0]
	for _, l := range cola.Lineas {
		if l.Seq <= remoto.Seq {
			o.bitacora = append(o.bitacora, l)
		}
	}
	o.sincronizado = remoto.Sincronizado
	if remoto.Mandato > o.mandato {
		o.mandato = remoto.Mandato
	}
	err = o.persistir()
	o.mu.Unlock()
	for _, d := range descartados {
		registro.Registrar(o.nombre, pedido, "descarta_divergente", registro.D("recurso", d), registro.D("ante", nombre),
			registro.D("mandato", remoto.Mandato))
	}
	resultado := "al_dia"
	if err != nil {
		resultado = "error"
	}
	registro.Registrar(o.nombre, pedido, "iguala", registro.D("con", nombre), registro.D("mandato", remoto.Sincronizado),
		registro.D("seq", remoto.Seq), registro.D("archivos", bajados), registro.D("descartados", len(descartados)),
		registro.D("resultado", resultado))
	return err == nil
}
