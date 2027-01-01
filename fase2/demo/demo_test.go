// Prueba del guion de la demostración con fallos (fase2/demo): la demo
// entera con tiempos cortos, y cada uno de sus siete pasos tiene que decir
// `cumple`. Lanza procesos de verdad. Se salta si la máquina tiene una
// sola IP local que se pueda marcar, porque un registro A no lleva puerto.
package demo

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

// La demo entera con tiempos cortos: latido de 0,3 s, TTL de 1 s y un
// pedido cada 150 ms. Cada paso comprueba lo suyo; aquí basta que Correr no
// devuelva error y que estén los siete pasos.
func TestDemoConTiemposCortos(t *testing.T) {
	var salida bytes.Buffer
	err := Correr(Opciones{Dir: t.TempDir(), Latido: 0.3, TTL: 1, Plazo: 1, Evitar: 1, Paso: 150 * time.Millisecond, Salida: &salida})
	if errors.Is(err, ErrUnaSolaIP) {
		t.Skip("esta máquina tiene una sola IP local: la demo no puede correr")
	}
	if err != nil {
		t.Fatalf("%v\n%s", err, salida.String())
	}
	if n := strings.Count(salida.String(), "[cumple]"); n != 7 {
		t.Fatalf("cumplen %d pasos de 7:\n%s", n, salida.String())
	}
}
