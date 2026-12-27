// Package cliente: selector de fuente y cliente de la fase 2 (F2-S08).
//
// Selector (este archivo). Responsabilidad: dar el orden en que se prueban
// los bordes y recordar cuál no respondió para dejarlo al final un rato.
// Política (igual que fase 1, docs/decisiones.md «Política de selección»):
// orden fijo de la lista de configuración; el que no respondió va al final
// evitar segundos; nunca se descarta un borde. No hace: no llama a nadie, no
// decide hit/miss/obsoleto y no habla con el origen.
package cliente

import (
	"sync"
	"time"
)

// Selector es seguro para varias goroutines (varios pedidos del mismo cliente).
//
// Entra: no aplica; lo crea NuevoSelector.
// Sale: Orden, NoRespondio y Respondio.
// Si el otro nodo no contesta: no llama a nadie; NoRespondio solo recuerda
// el nombre.
type Selector struct {
	bordes  []string
	evitar  time.Duration
	ahora   func() time.Time
	mu      sync.Mutex
	evitado map[string]time.Time
}

// NuevoSelector arma el selector.
//
// Entra: los nombres de los bordes en orden de preferencia y cuánto se
// evita un borde que no respondió.
// Sale: el selector, sin ningún borde castigado.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func NuevoSelector(bordes []string, evitar time.Duration) *Selector {
	return &Selector{bordes: append([]string(nil), bordes...), evitar: evitar, ahora: time.Now, evitado: map[string]time.Time{}}
}

// Orden da el orden de este pedido.
//
// Entra: nada. Sale: los bordes sin castigo en el orden fijo, luego los
// castigados. Nunca descarta un borde.
// Si el otro nodo no contesta: no aplica; el castigo ya lo anotó NoRespondio.
func (s *Selector) Orden() []string { return s.OrdenDe(s.bordes) }

// OrdenDe es Orden sobre otra lista: la de bordes vivos del directorio.
//
// Entra: los nombres en orden de preferencia. Sale: esos mismos, con los
// castigados al final.
// Si el otro nodo no contesta: no aplica; el castigo ya lo anotó NoRespondio.
func (s *Selector) OrdenDe(bordes []string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ahora := s.ahora()
	var buenos, malos []string
	for _, b := range bordes {
		if s.evitado[b].After(ahora) {
			malos = append(malos, b)
		} else {
			buenos = append(buenos, b)
		}
	}
	return append(buenos, malos...)
}

// NoRespondio manda el borde al final durante el tiempo de evitar.
//
// Entra: el nombre del borde. Sale: nada.
// Si el otro nodo no contesta: esta función es ese camino; no llama a nadie.
func (s *Selector) NoRespondio(borde string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.evitado[borde] = s.ahora().Add(s.evitar)
}

// Respondio le devuelve su lugar al borde (aunque haya contestado rechaza).
//
// Entra: el nombre del borde. Sale: nada.
// Si el otro nodo no contesta: no aplica; este borde sí contestó.
func (s *Selector) Respondio(borde string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.evitado, borde)
}
