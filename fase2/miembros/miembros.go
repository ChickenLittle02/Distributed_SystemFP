// Package miembros es el lado del nodo frente a los directorios: late y
// guarda la lista de nodos vivos.
//
// Cada ronda manda, en paralelo, un latido (o una consulta, si este nodo no
// se anuncia) a todos los directorios, un intento por cada uno. Une las
// fotos que vuelven y, por nombre, se queda con la encarnación mayor. Los
// directorios no se hablan entre sí: basta con que conteste uno.
//
// Reglas de la lista:
//   - Un borde sale cuando ninguna foto lo trae y al menos una es completa.
//   - Con fotos incompletas (directorios recién arrancados) se suma, no se quita.
//   - Si no contesta ningún directorio, vale la última lista.
//   - Del primario, el respaldo y la intermedia se recuerda la última
//     dirección aunque salgan de la lista: el directorio puede no verlos y
//     este nodo sí. El intento, su plazo y el respaldo siguen decidiendo.
//   - Con el grupo `origenes` (1 ene) se recuerda cada origen por su nombre,
//     y el rol y el mandato que anuncia pueden cambiar con el proceso vivo
//     (Anunciar). La vista dice cuál es el primario vivo y cuántos
//     directorios contestaron; no decide quién escribe.
//
// No hace: no abre sockets, no elige primario y no levanta a nadie.
package miembros

import (
	"encoding/json"
	"net"
	"net/http"
	"net/netip"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Vista es la lista viva de un nodo. Segura para varias goroutines.
//
// Entra: no aplica; la crea Nueva.
// Sale: Consultar, Latir, Seguir, Bordes y Canal.
// Si el otro nodo no contesta: se queda la última lista.
type Vista struct {
	nombre string
	dirs   []config.Directorio
	cada   time.Duration

	ronda    sync.Mutex // una ronda a la vez; cubre yo, callados y negados
	yo       *directorio.Nodo
	callados map[string]bool
	negados  map[string]bool // directorios que rechazan el latido por encarnación

	mu          sync.Mutex
	vivos       map[string]directorio.Nodo
	ultimos     map[string]directorio.Nodo // rol → último visto
	origenes    map[string]directorio.Nodo // nombre → último origen visto (primario o respaldo)
	contestaron int                        // directorios que contestaron la última ronda
}

// Nueva crea la vista, sin llamar a nadie.
//
// Entra: el nombre para el historial, la configuración (directorios y
// latido) y lo que este nodo anuncia: rol, dirección y canal. yo nil: solo
// consulta, como el cliente. La encarnación es el instante de esta llamada.
// Sale: la vista vacía.
// Si el otro nodo no contesta: no aplica.
func Nueva(nombre string, cfg *config.Config, yo *directorio.Nodo) *Vista {
	v := &Vista{nombre: nombre, dirs: append([]config.Directorio(nil), cfg.Directorios...), cada: cfg.CadaLatido(), callados: map[string]bool{}, negados: map[string]bool{},
		vivos: map[string]directorio.Nodo{}, ultimos: map[string]directorio.Nodo{}, origenes: map[string]directorio.Nodo{}}
	if yo != nil {
		n := *yo
		n.Nombre, n.Encarnacion = nombre, time.Now().UnixNano()
		v.yo = &n
	}
	return v
}

// Consultar trae la lista sin anunciar este nodo. Un borde la llama antes de
// reconciliar, cuando todavía no puede atender.
//
// Entra: nada. Sale: cuántos directorios contestaron.
// Si el otro nodo no contesta: anota directorio_no_responde una vez por
// silencio y sigue con los demás. Si un directorio rechaza el latido porque
// otro proceso tomó el nombre, anota latido_rechazado una vez.
func (v *Vista) Consultar() int { return v.unaRonda(false) }

// Latir anuncia este nodo y trae la lista.
//
// Entra: nada. Sale: cuántos directorios contestaron.
// Si el otro nodo no contesta: igual que Consultar.
func (v *Vista) Latir() int { return v.unaRonda(true) }

// Seguir late cada latido_segundos.
//
// Entra: un canal que la termina al cerrarse. Sale: cuando se cierra.
// Si el otro nodo no contesta: la ronda siguiente es otro latido, no un
// reintento de este.
func (v *Vista) Seguir(fin <-chan struct{}) {
	tic := time.NewTicker(v.cada)
	defer tic.Stop()
	for {
		select {
		case <-fin:
			return
		case <-tic.C:
			v.Latir()
		}
	}
}

func (v *Vista) unaRonda(anunciar bool) int {
	v.ronda.Lock()
	defer v.ronda.Unlock()
	metodo, ruta := http.MethodGet, directorio.RutaNodos
	var cuerpo []byte
	if anunciar && v.yo != nil {
		v.ponerDirecciones()
		metodo, ruta = http.MethodPost, directorio.RutaLatido+v.yo.Nombre
		cuerpo, _ = json.Marshal(v.yo)
	}
	fotos := make([]*directorio.Foto, len(v.dirs))
	estados := make([]int, len(v.dirs))
	var wg sync.WaitGroup
	for i, d := range v.dirs {
		wg.Add(1)
		go func(i int, d config.Directorio) {
			defer wg.Done()
			// Medio latido: un directorio colgado no atrasa la ronda siguiente.
			r, err := protocolo.Pedir(d.Canal, v.cada/2, metodo, ruta, nil, cuerpo)
			if err != nil {
				return
			}
			estados[i] = r.Estado
			var f directorio.Foto
			if (r.Estado == http.StatusOK || r.Estado == http.StatusConflict) && json.Unmarshal(r.Cuerpo, &f) == nil {
				fotos[i] = &f
			}
		}(i, d)
	}
	wg.Wait()
	contestaron := 0
	for i, d := range v.dirs {
		if fotos[i] != nil {
			contestaron++
		}
		if callado := fotos[i] == nil; callado != v.callados[d.Nombre] {
			v.callados[d.Nombre] = callado
			op := "directorio_de_vuelta"
			if callado {
				op = "directorio_no_responde"
			}
			registro.Registrar(v.nombre, "miembros", op, registro.D("destino", d.Nombre), registro.D("estado", estados[i]))
		}
		// 409: otro proceso late con este nombre y una encarnación mayor.
		// Este nodo sigue atendiendo, pero nadie lo va a encontrar ni avisar.
		if negado := estados[i] == http.StatusConflict; fotos[i] != nil && negado != v.negados[d.Nombre] {
			v.negados[d.Nombre] = negado
			if negado {
				registro.Registrar(v.nombre, "miembros", "latido_rechazado", registro.D("destino", d.Nombre),
					registro.D("causa", "encarnacion_anterior"), registro.D("encarnacion", v.yo.Encarnacion))
			}
		}
	}
	v.mu.Lock()
	v.contestaron = contestaron
	v.mu.Unlock()
	v.aplicar(fotos)
	return contestaron
}

// Contestaron es cuántos directorios contestaron la última ronda.
//
// Entra: nada. Sale: el número; 0 si este nodo no ve a ninguno.
// Si el otro nodo no contesta: ese directorio no cuenta. Un origen que no
// ve ningún directorio no asume el papel de escritor (fase2/origen).
func (v *Vista) Contestaron() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.contestaron
}

// Anunciar cambia el rol y el mandato que este nodo dice en su latido. Lo
// llama un origen del grupo cuando asume o cede el papel de escritor.
//
// Entra: el rol y el mandato. Sale: nada; viaja en el latido siguiente.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func (v *Vista) Anunciar(rol string, mandato int) {
	v.ronda.Lock()
	defer v.ronda.Unlock()
	if v.yo != nil {
		v.yo.Rol, v.yo.Mandato = rol, mandato
	}
}

// Primario es el origen vivo que se anuncia como escritor, sin contar a
// este nodo. Si hay más de uno, el de mandato mayor.
//
// Entra: nada. Sale: nombre, canal, mandato y si hay alguno.
// Si el otro nodo no contesta: es la última lista; un primario cuya
// concesión venció ya no sale.
func (v *Vista) Primario() (nombre, canal string, mandato int, hay bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, n := range v.vivos {
		if n.Rol != config.RolPrimario || n.Nombre == v.nombre {
			continue
		}
		if !hay || n.Mandato > mandato || (n.Mandato == mandato && n.Nombre < nombre) {
			nombre, canal, mandato, hay = n.Nombre, n.Canal, n.Mandato, true
		}
	}
	return nombre, canal, mandato, hay
}

// Origenes son los orígenes que este nodo conoce por el directorio: los
// vivos y, de los que salieron de la lista, su última dirección. Primero el
// primario vivo de mandato mayor, luego los demás vivos y al final los que
// ya no laten, cada grupo por nombre.
//
// Entra: nada. Sale: la lista; vacía si nunca se anunció ninguno.
// Si el otro nodo no contesta: es la última lista. El intento y su plazo
// siguen decidiendo: un origen que el directorio no ve puede contestar.
func (v *Vista) Origenes() []config.Origen {
	v.mu.Lock()
	defer v.mu.Unlock()
	type fila struct {
		n     directorio.Nodo
		clase int // 0 primario vivo, 1 respaldo vivo, 2 ya no late
	}
	var filas []fila
	for nombre, n := range v.origenes {
		clase := 2
		if vivo, ok := v.vivos[nombre]; ok && (vivo.Rol == config.RolPrimario || vivo.Rol == config.RolRespaldo) {
			n, clase = vivo, 1
			if vivo.Rol == config.RolPrimario {
				clase = 0
			}
		}
		filas = append(filas, fila{n, clase})
	}
	sort.Slice(filas, func(i, j int) bool {
		a, b := filas[i], filas[j]
		if a.clase != b.clase {
			return a.clase < b.clase
		}
		if a.clase == 0 && a.n.Mandato != b.n.Mandato {
			return a.n.Mandato > b.n.Mandato
		}
		return a.n.Nombre < b.n.Nombre
	})
	out := make([]config.Origen, 0, len(filas))
	for _, f := range filas {
		out = append(out, config.Origen{Nombre: f.n.Nombre, HTTP: f.n.Direccion, Canal: f.n.Canal})
	}
	return out
}

// ponerDirecciones cambia la IP anunciada por la que este nodo usa de
// verdad, si escucha en todas las interfaces (0.0.0.0, o P20_ESCUCHA en
// Docker). Si esa IP cambió con el proceso vivo, sube la encarnación: un
// directorio con la dirección vieja no puede ganar al unir las fotos.
func (v *Vista) ponerDirecciones() {
	n := *v.yo
	n.Direccion, n.Canal = v.real(n.Direccion), v.real(n.Canal)
	if n.Direccion != v.yo.Direccion || n.Canal != v.yo.Canal {
		n.Encarnacion = time.Now().UnixNano()
		*v.yo = n
	}
}

func (v *Vista) real(dir string) string {
	ap, err := netip.ParseAddrPort(dir)
	if err != nil || (!ap.Addr().IsUnspecified() && os.Getenv("P20_ESCUCHA") == "") {
		return dir
	}
	_, puerto, _ := net.SplitHostPort(dir)
	for _, d := range v.dirs {
		if ip, err := transporte.IPLocalHacia(d.Canal); err == nil {
			return net.JoinHostPort(ip, puerto)
		}
	}
	return dir
}

// aplicar une las fotos y cambia la lista.
func (v *Vista) aplicar(fotos []*directorio.Foto) {
	union := map[string]directorio.Nodo{}
	hay, completa := false, false
	sumar := func(n directorio.Nodo) {
		if u, ok := union[n.Nombre]; !ok || n.Encarnacion > u.Encarnacion {
			union[n.Nombre] = n
		}
	}
	for _, f := range fotos {
		if f == nil {
			continue
		}
		hay = true
		completa = completa || f.Completa
		for _, n := range f.Nodos {
			sumar(n)
		}
	}
	if !hay {
		return
	}
	v.mu.Lock()
	if !completa {
		for _, n := range v.vivos {
			sumar(n)
		}
	}
	antes := resumen(v.vivos)
	v.vivos = union
	masNuevo := map[string]directorio.Nodo{}
	for _, n := range union {
		if u, ok := masNuevo[n.Rol]; !ok || n.Encarnacion > u.Encarnacion {
			masNuevo[n.Rol] = n
		}
	}
	for rol, n := range masNuevo {
		v.ultimos[rol] = n
	}
	for _, n := range union {
		if n.Rol == config.RolPrimario || n.Rol == config.RolRespaldo {
			v.origenes[n.Nombre] = n
		}
	}
	ahora := resumen(v.vivos)
	v.mu.Unlock()
	if antes != ahora {
		registro.Registrar(v.nombre, "miembros", "lista_viva", registro.D("nodos", ahora))
	}
}

func resumen(m map[string]directorio.Nodo) string {
	if len(m) == 0 {
		return "-"
	}
	var xs []string
	for _, n := range m {
		xs = append(xs, n.Nombre+"@"+n.Canal)
	}
	sort.Strings(xs)
	return strings.Join(xs, ",")
}

// Bordes son los bordes vivos, por nombre.
//
// Entra: nada. Sale: una copia de la lista; vacía si no hay ninguno.
// Si el otro nodo no contesta: es la última lista; aquí no se llama a nadie.
func (v *Vista) Bordes() []config.Borde {
	v.mu.Lock()
	defer v.mu.Unlock()
	var out []config.Borde
	for _, n := range v.vivos {
		if n.Rol == config.RolBorde {
			out = append(out, config.Borde{Nombre: n.Nombre, Direccion: n.Direccion, Canal: n.Canal})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nombre < out[j].Nombre })
	return out
}

// Canal es la última dirección conocida del nodo con ese rol: primario,
// respaldo o intermedia.
//
// Entra: el rol. Sale: "ip:puerto", o vacío si nunca apareció.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func (v *Vista) Canal(rol string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.ultimos[rol].Canal
}
