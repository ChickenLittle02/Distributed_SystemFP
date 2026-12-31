// volumen.go vuelca y carga el mapa de la caché (F2-R24).
//
// Responsabilidad: escribir mapa.json en cada guarda, expulsión, aviso,
// hit y marca vencida, y leerlo al arrancar. Al cargar, el hash se
// recalcula sobre los bytes; si el JSON trae otro, esa copia no entra.
// Reconciliar recorre los nombres contra siguiente, un GET por nombre,
// un intento, sin X-Version-Local: siguiente manda el archivo y se
// compara el hash. Un 200 con X-Resultado=sirve_obsoleta no confirma
// la copia: se deja lo cargado. Si este nodo está pegado al origen y
// el primario calla, se prueba el respaldo. Si callan, se deja lo
// cargado y el pase termina.
//
// No hace: el volumen no atiende pedidos. La caché que sirve sigue en
// memoria. Sin volumen, el nodo arranca vacío.
package borde

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

const archivoMapa = "mapa.json"

type discoAviso struct {
	Version int  `json:"version"`
	Borrado bool `json:"borrado"`
}

type discoCopia struct {
	Version    int       `json:"version"`
	Hash       string    `json:"hash"`
	Bytes      []byte    `json:"bytes"`
	Expira     time.Time `json:"expira"`
	Invalidada bool      `json:"invalidada"`
	Ausente    bool      `json:"ausente"`
}

type discoMapa struct {
	Orden  []string              `json:"orden"`
	Copias map[string]discoCopia `json:"copias"`
	Avisos map[string]discoAviso `json:"avisos"`
}

// cargarVolumen lee mapa.json a memoria. Sin volumen, o sin archivo, no hace nada.
// Si el archivo no se puede leer, el nodo arranca vacío.
// El hash se recalcula sobre los bytes. Si el JSON trae un hash y no
// coincide, esa copia no se carga: los bytes y la huella no hablan
// del mismo archivo.
func (b *Borde) cargarVolumen() {
	if b.volumen == "" {
		return
	}
	ruta := filepath.Join(b.volumen, archivoMapa)
	datos, err := os.ReadFile(ruta)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			registro.Registrar(b.nombre, "arranque", "volumen_error",
				registro.D("causa", "lectura"), registro.D("ruta", ruta))
		}
		return
	}
	var disco discoMapa
	if err := json.Unmarshal(datos, &disco); err != nil {
		registro.Registrar(b.nombre, "arranque", "volumen_error",
			registro.D("causa", "formato"), registro.D("ruta", ruta))
		return
	}
	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	vistos := map[string]bool{}
	var hashMal []string
	poner := func(nombre string) {
		d, ok := disco.Copias[nombre]
		if !ok || vistos[nombre] {
			return
		}
		vistos[nombre] = true
		c := &copia{
			recurso: nombre, version: d.Version, bytes: clonar(d.Bytes),
			expira: d.Expira, invalidada: d.Invalidada, ausente: d.Ausente,
		}
		if !c.ausente {
			c.hash = sha256.Sum256(c.bytes)
			if h, err := hex.DecodeString(d.Hash); err == nil && len(h) == 32 {
				var escrito [32]byte
				copy(escrito[:], h)
				if escrito != c.hash {
					hashMal = append(hashMal, nombre)
					return
				}
			}
		}
		b.copias[nombre] = b.orden.PushBack(c)
	}
	for _, nombre := range disco.Orden {
		poner(nombre)
	}
	for nombre := range disco.Copias {
		poner(nombre)
	}
	for nombre, av := range disco.Avisos {
		b.avisos[nombre] = avisoVisto{version: av.Version, borrado: av.Borrado}
	}
	n := len(b.copias)
	b.mu.Unlock()
	suelto = true
	for _, nombre := range hashMal {
		registro.Registrar(b.nombre, "arranque", "volumen_error",
			registro.D("causa", "hash"), registro.D("recurso", nombre),
			registro.D("ruta", ruta))
	}
	registro.Registrar(b.nombre, "arranque", "carga_volumen",
		registro.D("copias", n), registro.D("ruta", ruta))
}

// volcar escribe el mapa al volumen. Sin volumen, no hace nada.
// Antes de copiar, saca las marcas de ausencia cuyo expira ya pasó,
// para que mapa.json no las arrastre. El cerrojo del mapa se toma solo
// para purgar y copiar; el disco se escribe fuera. Lo llaman guardar,
// la expulsión, el aviso, noExiste, renovar, el hit y Pedir cuando saca
// una marca de ausencia vencida: así el disco queda con el mismo orden
// LRU y sin esa marca.
//
// Entra: nada. Sale: nada. Sin volumen, no escribe.
// Si el otro nodo no contesta: no aplica; esta función no llama a nadie.
func (b *Borde) volcar() {
	if b.volumen == "" {
		return
	}
	b.volMu.Lock()
	defer b.volMu.Unlock()

	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	b.purgarAusenciasVencidas()
	disco := discoMapa{
		Copias: map[string]discoCopia{},
		Avisos: map[string]discoAviso{},
	}
	for el := b.orden.Front(); el != nil; el = el.Next() {
		c := el.Value.(*copia)
		disco.Orden = append(disco.Orden, c.recurso)
		disco.Copias[c.recurso] = discoCopia{
			Version: c.version, Hash: hex.EncodeToString(c.hash[:]),
			Bytes: clonar(c.bytes), Expira: c.expira,
			Invalidada: c.invalidada, Ausente: c.ausente,
		}
	}
	for nombre, av := range b.avisos {
		disco.Avisos[nombre] = discoAviso{Version: av.version, Borrado: av.borrado}
	}
	b.mu.Unlock()
	suelto = true

	if err := os.MkdirAll(b.volumen, 0o755); err != nil {
		registro.Registrar(b.nombre, "volumen", "volumen_error",
			registro.D("causa", "carpeta"), registro.D("ruta", b.volumen))
		return
	}
	datos, err := json.Marshal(disco)
	if err != nil {
		registro.Registrar(b.nombre, "volumen", "volumen_error", registro.D("causa", "formato"))
		return
	}
	tmp := filepath.Join(b.volumen, archivoMapa+".tmp")
	ruta := filepath.Join(b.volumen, archivoMapa)
	if err := os.WriteFile(tmp, datos, 0o644); err != nil {
		registro.Registrar(b.nombre, "volumen", "volumen_error",
			registro.D("causa", "escritura"), registro.D("ruta", tmp))
		return
	}
	if err := os.Rename(tmp, ruta); err != nil {
		registro.Registrar(b.nombre, "volumen", "volumen_error",
			registro.D("causa", "rename"), registro.D("ruta", ruta))
	}
}

// Reconciliar recorre las copias cargadas contra siguiente.
//
// Entra: nada. Sale: nada. Sin volumen, no llama a nadie.
// El GET no lleva X-Version-Local: siguiente manda el archivo (200) o
// dice que no está (404). Un 304 no confirma la copia: sin cuerpo no
// hay hash que comparar. Misma versión y mismo hash: la copia se queda;
// el vencimiento guardado decide si está fresca. Versión mayor, otro
// hash o un borrado: se tira. Un 200 con X-Resultado=sirve_obsoleta
// no es autoridad: esa copia no está confirmada. Se deja lo cargado.
// Si quien contesta es el respaldo y trae menos versión que la copia, o un
// 404 sin versión, la copia se queda: el respaldo va atrasado.
// Si el otro nodo no contesta: si este nodo está pegado al origen y el
// primario calla, pedirArriba prueba el respaldo (F2-R17). Si siguiente
// calla y no hay respaldo, o si callan los dos: anota timeout o
// nodo_caido, deja lo que queda y no reintenta. El próximo miss lo
// vuelve a intentar.
func (b *Borde) Reconciliar() {
	if b.volumen == "" {
		return
	}
	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	nombres := make([]string, 0, len(b.copias))
	type vista struct {
		version int
		hash    [32]byte
		ausente bool
	}
	vistas := map[string]vista{}
	for nombre, el := range b.copias {
		c := el.Value.(*copia)
		nombres = append(nombres, nombre)
		vistas[nombre] = vista{version: c.version, hash: c.hash, ausente: c.ausente}
	}
	b.mu.Unlock()
	suelto = true

	cambio := false
pase:
	for _, nombre := range nombres {
		v := vistas[nombre]
		cab := map[string]string{protocolo.CabPedidoID: "arranque"}
		resp, destino, err := b.pedirArriba("arranque", nombre, cab)
		if err != nil {
			registro.Registrar(b.nombre, "arranque", claseFallo(err), registro.D("destino", destino))
			registro.Registrar(b.nombre, "arranque", "reconcilia",
				registro.D("recurso", nombre), registro.D("resultado", "calla"))
			break pase
		}
		switch resp.Estado {
		case http.StatusOK:
			if resp.Cabeceras.Get(protocolo.CabResultado) == protocolo.SirveObsoleta {
				registro.Registrar(b.nombre, "arranque", "reconcilia",
					registro.D("recurso", nombre), registro.D("resultado", "sirve_obsoleta"),
					registro.D("version", v.version))
				continue
			}
			version, mal := strconv.Atoi(resp.Cabeceras.Get(protocolo.CabVersion))
			hash := sha256.Sum256(resp.Cuerpo)
			if mal == nil && version == v.version && hash == v.hash && !v.ausente {
				registro.Registrar(b.nombre, "arranque", "reconcilia",
					registro.D("recurso", nombre), registro.D("resultado", "misma"),
					registro.D("version", v.version))
				continue
			}
			if destino == "respaldo" && mal == nil && version < v.version {
				b.respaldoAtrasado(nombre, version, v.version)
				continue
			}
			causa := "otra"
			if v.ausente {
				causa = "aparecio"
			}
			b.tirarCargada(nombre, causa)
			cambio = true
		case http.StatusNotFound:
			if v.ausente {
				registro.Registrar(b.nombre, "arranque", "reconcilia",
					registro.D("recurso", nombre), registro.D("resultado", "ausente"))
				continue
			}
			if version := versionDe(resp); destino == "respaldo" && (version < 1 || version < v.version) {
				b.respaldoAtrasado(nombre, version, v.version)
				continue
			}
			b.tirarCargada(nombre, "borrado")
			cambio = true
		default:
			registro.Registrar(b.nombre, "arranque", "nodo_caido",
				registro.D("destino", destino), registro.D("causa", "estado_"+strconv.Itoa(resp.Estado)))
			registro.Registrar(b.nombre, "arranque", "reconcilia",
				registro.D("recurso", nombre), registro.D("resultado", "calla"))
			break pase
		}
	}
	if cambio {
		b.volcar()
	}
}

// respaldoAtrasado anota que el respaldo contestó con menos de lo que esta
// copia ya sabe. La copia cargada se queda; mandan el TTL y STALE_LIMIT.
func (b *Borde) respaldoAtrasado(nombre string, version, conocida int) {
	registro.Registrar(b.nombre, "arranque", "reconcilia",
		registro.D("recurso", nombre), registro.D("resultado", "respaldo_no_confirma"),
		registro.D("version", version), registro.D("version_conocida", conocida))
}

// tirarCargada saca una copia que siguiente ya no confirma.
func (b *Borde) tirarCargada(nombre, causa string) {
	b.mu.Lock()
	suelto := false
	defer func() {
		if !suelto {
			b.mu.Unlock()
		}
	}()
	if el, ok := b.copias[nombre]; ok {
		b.sacar(el)
	}
	b.mu.Unlock()
	suelto = true
	registro.Registrar(b.nombre, "arranque", "reconcilia",
		registro.D("recurso", nombre), registro.D("resultado", "tira"),
		registro.D("causa", causa))
}
