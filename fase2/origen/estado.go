// estado.go: la versión, el hash y la bitácora del origen sobreviven al
// proceso (F2-S24).
//
// Responsabilidad: guardar en <contenido>/.estado.json la tabla de
// versiones (versión, hash y si existe, por nombre), el número de la
// última línea (seq) y la bitácora de cambios, y volver a leerlos al
// arrancar. Cada PUT, cada DELETE y cada subida de versión porque el hash
// del disco cambió agrega una línea: seq, nombre, versión, hash y si se
// borró. En el respaldo, seq es además «aplicado_hasta»: la última línea
// del primario que ya aplicó.
//
// El archivo se reescribe entero en cada cambio: se escribe una copia
// temporal y se renombra encima, así un proceso que muere a mitad deja el
// archivo anterior y no uno cortado. Quien llama tiene el cerrojo del
// origen. El nombre empieza por punto: no es un recurso válido, así que
// nunca se sirve ni se publica encima.
//
// No hace: no recorta la bitácora (en esta entrega cabe entera) y no habla
// con otros nodos (eso es replica.go).
package origen

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// archivoEstado es el nombre del archivo de estado dentro de <contenido>.
const archivoEstado = ".estado.json"

// Linea es una línea de la bitácora.
//
// Entra: no aplica; la arma apuntar.
// Sale: seq, recurso, versión, hash y si se borró.
// Si el otro nodo no contesta: no aplica; este tipo no llama a nadie.
type Linea struct {
	Seq     int    `json:"seq"`
	Recurso string `json:"recurso"`
	Version int    `json:"version"`
	Hash    string `json:"hash"` // sha256 en hexadecimal; vacío si se borró
	Borrado bool   `json:"borrado"`
	Mandato int    `json:"mandato,omitempty"` // con `origenes`: el turno del escritor que la apuntó
}

type estadoGuardado struct {
	Recurso string `json:"recurso"`
	Version int    `json:"version"`
	Hash    string `json:"hash"`
	Existe  bool   `json:"existe"`
}

type archivoJSON struct {
	Seq      int              `json:"seq"`
	Recursos []estadoGuardado `json:"recursos"`
	Bitacora []Linea          `json:"bitacora"`
	// Con `origenes`: el turno de escritor más alto que este nodo vio, y el
	// turno con cuyo escritor coincide este estado (sucesion.go).
	Mandato      int `json:"mandato,omitempty"`
	Sincronizado int `json:"sincronizado,omitempty"`
}

func (o *Origen) rutaEstado() string { return filepath.Join(o.cfg.Contenido, archivoEstado) }

// cargar lee el archivo de estado. Si no está, el origen arranca vacío
// (seq 0) y el primer contacto con cada archivo le da la versión 1.
// Entra: nada (usa la carpeta de contenido). Sale: error si el archivo
// existe y no se puede leer o no es JSON válido.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func (o *Origen) cargar() error {
	b, err := os.ReadFile(o.rutaEstado())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var a archivoJSON
	if err := json.Unmarshal(b, &a); err != nil {
		return fmt.Errorf("%s no es válido: %w", archivoEstado, err)
	}
	for _, r := range a.Recursos {
		h, err := hashDeTexto(r.Hash)
		if err != nil {
			return fmt.Errorf("%s: hash de %q: %w", archivoEstado, r.Recurso, err)
		}
		o.est[r.Recurso] = &estado{version: r.Version, hash: h, existe: r.Existe}
	}
	o.seq = a.Seq
	o.bitacora = a.Bitacora
	o.mandato, o.sincronizado = a.Mandato, a.Sincronizado
	return nil
}

// persistir escribe la tabla, seq y la bitácora. Quien llama tiene el cerrojo.
// Entra: nada. Sale: error si no se pudo escribir o renombrar.
// Si el otro nodo no contesta: no aplica.
func (o *Origen) persistir() error {
	a := archivoJSON{Seq: o.seq, Bitacora: o.bitacora, Mandato: o.mandato, Sincronizado: o.sincronizado}
	for nombre, e := range o.est {
		a.Recursos = append(a.Recursos, estadoGuardado{Recurso: nombre, Version: e.version, Hash: hashATexto(e.hash, e.existe), Existe: e.existe})
	}
	sort.Slice(a.Recursos, func(i, j int) bool { return a.Recursos[i].Recurso < a.Recursos[j].Recurso })
	b, err := json.MarshalIndent(a, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(o.cfg.Contenido, 0o755); err != nil {
		return err
	}
	tmp := o.rutaEstado() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, o.rutaEstado())
}

// apuntar agrega la línea del estado actual de un nombre, sube seq y
// persiste. Quien llama tiene el cerrojo y ya cambió o.est[recurso].
// Entra: el nombre. Sale: la línea y el error de persistir, si hubo.
// Si el otro nodo no contesta: no aplica; la entrega al respaldo es aparte.
func (o *Origen) apuntar(recurso string) (Linea, error) {
	e := o.est[recurso]
	o.seq++
	l := Linea{Seq: o.seq, Recurso: recurso, Version: e.version, Hash: hashATexto(e.hash, e.existe), Borrado: !e.existe}
	if len(o.grupo) > 0 {
		l.Mandato = o.mandato
	}
	o.bitacora = append(o.bitacora, l)
	return l, o.persistir()
}

// escanear pasa una vez por cada archivo de <contenido> y por cada nombre
// de la tabla, como lo haría un GET: un archivo nuevo entra con versión 1,
// uno que cambió con el proceso caído sube la versión y uno que
// desapareció queda borrado. Cada subida es una línea de la bitácora, así
// el respaldo la recibe aunque nadie haya pedido ese archivo todavía.
// Solo en el primario. Quien llama no tiene el cerrojo.
func (o *Origen) escanear() {
	o.mu.Lock()
	defer o.mu.Unlock()
	nombres := map[string]bool{}
	for n := range o.est {
		nombres[n] = true
	}
	if ents, err := os.ReadDir(o.cfg.Contenido); err == nil {
		for _, e := range ents {
			if !e.IsDir() && recursoValido(e.Name()) {
				nombres[e.Name()] = true
			}
		}
	}
	lista := make([]string, 0, len(nombres))
	for n := range nombres {
		lista = append(lista, n)
	}
	sort.Strings(lista)
	for _, n := range lista {
		o.leer(n)
	}
	if l, _, cambio := o.actualizarIndice(); cambio {
		o.pendientes = append(o.pendientes, l)
	}
}

// lineasDesde devuelve las líneas con seq mayor que desde. Quien llama
// tiene el cerrojo. Se devuelve una copia.
func (o *Origen) lineasDesde(desde int) []Linea {
	var out []Linea
	for _, l := range o.bitacora {
		if l.Seq > desde {
			out = append(out, l)
		}
	}
	return out
}

func hashATexto(h [32]byte, existe bool) string {
	if !existe {
		return ""
	}
	return hex.EncodeToString(h[:])
}

func hashDeTexto(s string) ([32]byte, error) {
	var h [32]byte
	if s == "" {
		return h, nil
	}
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != len(h) {
		return h, fmt.Errorf("hash mal formado")
	}
	copy(h[:], b)
	return h, nil
}

func hashDe(datos []byte) [32]byte { return sha256.Sum256(datos) }
