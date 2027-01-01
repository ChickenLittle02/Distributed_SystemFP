// Comando dosfallos: corre la prueba de dos fallos a la vez con procesos de
// verdad (fase2/dosfallos). Levanta tres directorios, tres orígenes, la
// intermedia y tres bordes en 127.0.0.1, mata cada par de tipos de nodo,
// mira al lector y a quien publica, los revive e imprime la tabla.
//
// No hace: no usa Docker ni el DNS, y no corta la red entre nodos vivos.
// Uso: go run ./fase2/cmd/dosfallos [-latido 2] [-plazo 2] [-ttl 3] [-par primario+respaldo]
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/dosfallos"
)

// main corre la prueba.
//
// Entra: -latido, -plazo y -ttl en segundos, -dir (carpeta de trabajo) y
// -par (uno o varios pares separados por coma; vacío: todos).
// Sale: código 0 si todos los pares cumplen, 1 si no.
// Si el otro nodo no contesta: ese es el guion; queda en la tabla.
func main() {
	latido := flag.Float64("latido", 2, "latido_segundos")
	plazo := flag.Float64("plazo", 2, "timeout_segundos")
	ttl := flag.Float64("ttl", 3, "ttl_segundos")
	dir := flag.String("dir", "", "carpeta de trabajo; vacía crea una temporal")
	par := flag.String("par", "", "pares a probar, separados por coma; vacío: "+strings.Join(dosfallos.Pares, ","))
	flag.Parse()
	op := dosfallos.Opciones{Latido: *latido, Plazo: *plazo, TTL: *ttl, Dir: *dir}
	if *par != "" {
		op.Pares = strings.Split(*par, ",")
	}
	if err := dosfallos.Correr(op); err != nil {
		fmt.Fprintln(os.Stderr, "dosfallos:", err)
		os.Exit(1)
	}
}
