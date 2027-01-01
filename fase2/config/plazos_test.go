// Prueba de los plazos por nivel (F2-R22): la intermedia espera al origen
// un plazo, el borde espera a la intermedia ese plazo más el margen, y el
// cliente espera al borde más que los dos. No abre sockets.
package config

import (
	"testing"
	"time"
)

// Cada nivel espera más que el de abajo. Con 2 s por intento: 2,5 s sin
// respaldo, 4,5 s con él, y medio segundo más por la intermedia.
func TestPlazosPorNivel(t *testing.T) {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	for _, c := range []struct {
		nombre                 string
		respaldo               string
		jerarquia              bool
		arriba, cliente, aviso time.Duration
	}{
		{"plano", "", false, ms(2000), ms(2500), ms(2000)},
		{"respaldo", "127.0.0.1:8105", false, ms(2000), ms(4500), ms(2000)},
		{"intermedia", "", true, ms(2500), ms(3000), ms(2500)},
		{"intermedia_y_respaldo", "127.0.0.1:8105", true, ms(4500), ms(5000), ms(2500)},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			cfg := &Config{
				OrigenCanal: "127.0.0.1:8100", Siguiente: "127.0.0.1:8100", Respaldo: c.respaldo,
				Jerarquia:  c.jerarquia,
				Intermedia: Intermedia{Nombre: "intermedia", Canal: "127.0.0.1:8104", Siguiente: "127.0.0.1:8100"},
				Timeout:    2,
			}
			if got := cfg.ParaBorde().PlazoArriba(); got != c.arriba {
				t.Errorf("borde hacia arriba: %s, se esperaba %s", got, c.arriba)
			}
			if got := cfg.ParaIntermedia().PlazoArriba(); got != 2*time.Second {
				t.Errorf("intermedia hacia el origen: %s", got)
			}
			if got := cfg.PlazoCliente(); got != c.cliente {
				t.Errorf("cliente: %s, se esperaba %s", got, c.cliente)
			}
			if got := cfg.PlazoAviso(); got != c.aviso {
				t.Errorf("aviso: %s, se esperaba %s", got, c.aviso)
			}
		})
	}
}
