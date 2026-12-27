// Comando demo: la demostración con fallos. Un lector que solo conoce
// cdn.ejemplo.com lista los archivos y los pide mientras el guion mata y
// revive un borde, el primario y dos directorios.
//
// Responsabilidad: correr fase2/demo e imprimir lo que ve el lector y la
// tabla final.
//
// No hace: no usa Docker ni fase2/config.json; arma su configuración en una
// carpeta temporal.
// Uso: go run ./fase2/cmd/demo
package main

import (
	"flag"
	"log"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/demo"
)

// main corre la demo.
//
// Entra: -dir, -latido, -ttl y -paso. Sale: 0 si todos los pasos cumplen y
// ningún pedido del lector falló.
// Si el otro nodo no contesta: es lo que la demo provoca; termina con error
// solo si el lector se quedó sin respuesta.
func main() {
	dir := flag.String("dir", "", "carpeta de trabajo; vacía crea una temporal")
	latido := flag.Float64("latido", 2, "segundos entre latidos")
	ttl := flag.Float64("ttl", 5, "TTL de las copias, en segundos")
	paso := flag.Duration("paso", time.Second, "cada cuánto pide el lector")
	flag.Parse()
	if err := demo.Correr(demo.Opciones{Dir: *dir, Latido: *latido, TTL: *ttl, Paso: *paso}); err != nil {
		log.Fatal(err)
	}
}
