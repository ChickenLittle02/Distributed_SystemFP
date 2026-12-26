// Comando j05: corrida de F2-J05. Partición de borde-1 contra el origen:
// dentro de STALE_LIMIT se sirve la copia; fuera se rechaza.
//
// Responsabilidad: leer la configuración, comprobar cifrado=false, y
// dejar en logs/ sirve_obsoleta y rechaza causa=supera_limite. Las
// direcciones salen del JSON.
//
// No hace: no apaga el origen, no corre las tres pautas (F2-J13) y no
// arranca el respaldo.
// Uso: go run ./fase2/cmd/j05 -config fase2/config.json
package main

import (
	"flag"
	"log"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/j05"
)

// main corre F2-J05.
//
// Entra: -config y -recurso. Sale: 0 si, con el camino cortado, se
// sirvió dentro de STALE_LIMIT y se rechazó fuera.
// Si el otro nodo no contesta: termina con error.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	recurso := flag.String("recurso", j05.RecursoPorDefecto, "archivo de la partición")
	flag.Parse()
	if err := j05.Correr(j05.Opciones{Config: *ruta, Recurso: *recurso}); err != nil {
		log.Fatal(err)
	}
}
