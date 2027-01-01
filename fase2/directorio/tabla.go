// Package directorio es el registro de nodos vivos: nombre → dirección, con
// una concesión que vence (conferencia 8, «Nombres y descubrimiento»).
//
// Este archivo es la tabla. Cada nodo escribe solo su propia entrada con un
// latido. Si deja de latir, la concesión vence y la entrada sale. Cada
// arranque de un nodo trae una encarnación mayor: un latido demorado de un
// arranque anterior no pisa al vigente.
//
// No hace: no llama a ningún nodo, no habla con los otros directorios, no
// decide si un nodo murió (caído e incomunicado se ven igual) y no elige
// primario.
package directorio

import (
	"sort"
	"sync"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
)

// Nodo es una entrada, tal como viaja en el latido y en la foto.
//
// Entra: no aplica; lo arma quien late.
// Sale: nombre, rol (config.RolBorde…), dirección del lector (vacía si no
// atiende lectores), canal y encarnación. Un origen del grupo `origenes`
// anuncia además su mandato: el número del turno de escritor que conoce.
// El directorio lo guarda y lo devuelve; no lo compara ni elige a nadie.
// Si el otro nodo no contesta: no aplica; este tipo no llama a nadie.
type Nodo struct {
	Nombre      string `json:"nombre"`
	Rol         string `json:"rol"`
	Direccion   string `json:"direccion"`
	Canal       string `json:"canal"`
	Encarnacion int64  `json:"encarnacion"`
	Mandato     int    `json:"mandato,omitempty"`
}

// Foto es lo que un directorio sabe en un instante. Completa es false
// mientras no haya pasado una concesión entera desde que arrancó: puede que
// falten nodos que todavía no latieron aquí. Quien la lee no quita a nadie
// por una foto incompleta.
//
// Entra: no aplica; la arma Tabla.Foto.
// Sale: los nodos con concesión vigente, por nombre.
// Si el otro nodo no contesta: no aplica.
type Foto struct {
	Completa bool   `json:"completa"`
	Nodos    []Nodo `json:"nodos"`
}

// Resultado de un latido.
//
// Entra: no aplica. Sale: la palabra que devuelve Tabla.Latido.
// Si el otro nodo no contesta: no aplica; son solo nombres.
const (
	Nuevo     = "nuevo"     // no estaba, o cambió de encarnación
	Renovado  = "renovado"  // la misma encarnación
	Rechazado = "rechazado" // encarnación anterior a la vigente
)

type entrada struct {
	nodo  Nodo
	vence time.Time
}

// Tabla es segura para varias goroutines.
//
// Entra: no aplica; la crea NuevaTabla.
// Sale: Latido, Foto y Barrer.
// Si el otro nodo no contesta: su concesión vence y Barrer lo devuelve.
type Tabla struct {
	mu        sync.Mutex
	concesion time.Duration
	ahora     func() time.Time
	desde     time.Time // desde cuándo escucha sin interrupción
	visto     time.Time // última vez que esta tabla corrió
	nodos     map[string]entrada
}

// NuevaTabla crea la tabla vacía.
//
// Entra: cuánto dura una concesión. Sale: la tabla.
// Si el otro nodo no contesta: no aplica.
func NuevaTabla(concesion time.Duration) *Tabla {
	t := &Tabla{concesion: concesion, ahora: time.Now, nodos: map[string]entrada{}}
	t.desde = t.ahora()
	t.visto = t.desde
	return t
}

// despertar mira si el proceso estuvo parado más de media concesión. Los
// latidos de ese rato no se pudieron leer: vencerlos culparía a los nodos.
// Todos reciben una concesión nueva y la foto vuelve a ser incompleta.
// Quien llama tiene el cerrojo.
func (t *Tabla) despertar(ahora time.Time) {
	if ahora.Sub(t.visto) > t.concesion/2 {
		t.desde = ahora
		for k, e := range t.nodos {
			e.vence = ahora.Add(t.concesion)
			t.nodos[k] = e
		}
	}
	t.visto = ahora
}

// Latido guarda o renueva la entrada de un nodo.
//
// Entra: el nodo, ya validado. Sale: Nuevo, Renovado o Rechazado.
// Si el otro nodo no contesta: no aplica; aquí ya habló.
func (t *Tabla) Latido(n Nodo) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	ahora := t.ahora()
	t.despertar(ahora)
	e, hay := t.nodos[n.Nombre]
	hay = hay && ahora.Before(e.vence)
	if hay && n.Encarnacion < e.nodo.Encarnacion {
		return Rechazado
	}
	t.nodos[n.Nombre] = entrada{nodo: n, vence: ahora.Add(t.concesion)}
	if hay && e.nodo.Encarnacion == n.Encarnacion {
		return Renovado
	}
	return Nuevo
}

// Foto copia los nodos vigentes. O(n log n) por el orden.
//
// Entra: nada. Sale: la foto.
// Si el otro nodo no contesta: no aplica; un vencido no sale aunque Barrer
// todavía no haya pasado.
func (t *Tabla) Foto() Foto {
	t.mu.Lock()
	defer t.mu.Unlock()
	ahora := t.ahora()
	t.despertar(ahora)
	f := Foto{Completa: ahora.Sub(t.desde) >= t.concesion, Nodos: []Nodo{}}
	for _, e := range t.nodos {
		if ahora.Before(e.vence) {
			f.Nodos = append(f.Nodos, e.nodo)
		}
	}
	sort.Slice(f.Nodos, func(i, j int) bool { return f.Nodos[i].Nombre < f.Nodos[j].Nombre })
	return f
}

// Bordes son los bordes vigentes, por nombre. Los lee el DNS.
//
// Entra: nada. Sale: la lista.
// Si el otro nodo no contesta: no aplica; un vencido no sale.
func (t *Tabla) Bordes() []config.Borde {
	var out []config.Borde
	for _, n := range t.Foto().Nodos {
		if n.Rol == config.RolBorde {
			out = append(out, config.Borde{Nombre: n.Nombre, Direccion: n.Direccion, Canal: n.Canal})
		}
	}
	return out
}

// Barrer saca las entradas vencidas. O(n).
//
// Entra: nada. Sale: los nodos retirados en esta pasada.
// Si el otro nodo no contesta: esta función es ese camino: dejó de latir.
func (t *Tabla) Barrer() []Nodo {
	t.mu.Lock()
	defer t.mu.Unlock()
	ahora := t.ahora()
	t.despertar(ahora)
	var fuera []Nodo
	for k, e := range t.nodos {
		if !ahora.Before(e.vence) {
			fuera = append(fuera, e.nodo)
			delete(t.nodos, k)
		}
	}
	return fuera
}
