// Prueba de la corrida de dos fallos a la vez con tiempos cortos: latido
// 0,3 s, plazo 1 s y TTL 1 s. Levanta los diez procesos una vez y mata cada
// par de tipos de nodo. Cada par comprueba lo suyo; aquí basta que Correr
// no devuelva error y que estén todos los pares. La corrida con los tiempos
// de la entrega es `go run ./fase2/cmd/dosfallos`.
package dosfallos

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestCadaParDeFallosConTiemposCortos(t *testing.T) {
	if testing.Short() {
		t.Skip("levanta diez procesos")
	}
	var salida bytes.Buffer
	err := Correr(Opciones{Dir: t.TempDir(), Latido: 0.3, TTL: 1, Plazo: 1, Paso: 150 * time.Millisecond, Salida: &salida})
	if err != nil {
		t.Fatalf("%v\n%s", err, salida.String())
	}
	if n := strings.Count(salida.String(), "[cumple]"); n != len(Pares) {
		t.Fatalf("cumplen %d pares de %d:\n%s", n, len(Pares), salida.String())
	}
	t.Log("\n" + salida.String())
}
