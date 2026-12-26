// Comando j13: corrida de F2-J13. Las tres pautas con N y M de la
// configuración, procesos separados.
//
// Responsabilidad: leer la configuración, comprobar cifrado=false, y
// dejar en logs/ las dos pautas de pedidos a la vez, un pedido_id por
// pedido, sin cruce de archivos.
//
// No hace: no arranca el respaldo y no usa jerarquía.
// Uso: go run ./fase2/cmd/j13 -config fase2/config.json
package main

import (
	"flag"
	"log"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/j13"
)

// main corre F2-J13.
//
// Entra: -config. Sale: 0 si las tres pautas se cumplen y logs/ no
// cruza archivos.
// Si el otro nodo no contesta: termina con error.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	flag.Parse()
	if err := j13.Correr(j13.Opciones{Config: *ruta}); err != nil {
		log.Fatal(err)
	}
}
