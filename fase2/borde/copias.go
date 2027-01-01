// Lectura de la caché de un nodo (EXP-R03, código de la exposición).
//
// Responsabilidad: contestar GET /_copias por el canal del borde o de la
// intermedia con lo que ese nodo tiene guardado: por cada copia el
// recurso, la versión, los bytes, el hash y el estado (fresca, obsoleta,
// invalidada o ausente), en el orden LRU, y además la capacidad, lo
// ocupado y a quién tiene apartado.
//
// No hace: no es un pedido. No baja nada de `siguiente`, no mueve el orden
// LRU, no renueva ni vence ninguna copia, no escribe el historial y no
// manda los bytes del archivo. No se atiende por el puerto del lector.
package borde

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sort"
	"time"
)

// RutaCopias es la lectura de la caché. Solo GET, por el canal.
const RutaCopias = "/_copias"

// CopiaVista es una copia tal como la enseña la lectura.
//
// Entra: no aplica; la arma Copias.
// Sale: recurso, versión, bytes, hash en hexadecimal (vacío en una marca de
// ausencia), estado, segundos que faltan para vencer (negativo si ya
// venció) y el puesto en el orden LRU (1 es la que saldría primero).
// Si el otro nodo no contesta: no aplica.
type CopiaVista struct {
	Recurso  string  `json:"recurso"`
	Version  int     `json:"version"`
	Bytes    int     `json:"bytes"`
	Hash     string  `json:"hash,omitempty"`
	Estado   string  `json:"estado"`
	VenceEn  float64 `json:"vence_en_segundos"`
	PuestoLR int     `json:"puesto_lru"`
}

// Vista es la respuesta de GET /_copias.
//
// Entra: no aplica. Sale: el nodo, su capacidad y lo ocupado en bytes, la
// política, las copias, los orígenes apartados y si la intermedia lo está.
// Si el otro nodo no contesta: no aplica.
type Vista struct {
	Nodo               string       `json:"nodo"`
	Capacidad          int          `json:"capacidad"`
	Ocupados           int          `json:"ocupados"`
	Politica           string       `json:"politica"`
	PierdeAvisos       bool         `json:"pierde_avisos"`
	Copias             []CopiaVista `json:"copias"`
	OrigenesApartados  []string     `json:"origenes_apartados,omitempty"`
	IntermediaApartada bool         `json:"intermedia_apartada,omitempty"`
	PrimarioVisto      string       `json:"primario_visto,omitempty"`
}

// Copias devuelve lo que el nodo tiene guardado en este instante.
//
// Entra: nada.
// Sale: la vista. Las copias van en el orden LRU, de la menos usada a la
// más usada.
// Si el otro nodo no contesta: no aplica; no llama a nadie.
func (b *Borde) Copias() Vista {
	b.mu.Lock()
	defer b.mu.Unlock()
	ahora := b.ahora()
	v := Vista{Nodo: b.nombre, Capacidad: b.capacidad, Ocupados: b.ocupados(), Politica: b.politica(),
		PierdeAvisos: b.pierdeAvisos, Copias: []CopiaVista{}, PrimarioVisto: b.primarioVisto}
	puesto := 0
	for el := b.orden.Front(); el != nil; el = el.Next() {
		c := el.Value.(*copia)
		puesto++
		cv := CopiaVista{Recurso: c.recurso, Version: c.version, Bytes: len(c.bytes), Estado: c.estado(ahora),
			VenceEn: redondear(c.expira.Sub(ahora)), PuestoLR: puesto}
		if !c.ausente {
			cv.Hash = hex.EncodeToString(c.hash[:])
		}
		v.Copias = append(v.Copias, cv)
	}
	for nombre, hasta := range b.origenHasta {
		if ahora.Before(hasta) {
			v.OrigenesApartados = append(v.OrigenesApartados, nombre)
		}
	}
	sort.Strings(v.OrigenesApartados)
	v.IntermediaApartada = ahora.Before(b.intermediaHasta)
	return v
}

func redondear(d time.Duration) float64 {
	return float64(d.Round(100*time.Millisecond)) / float64(time.Second)
}

// darCopias contesta GET /_copias. Otro método es 405.
func (b *Borde) darCopias(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	datos, err := json.Marshal(b.Copias())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(datos)
}
