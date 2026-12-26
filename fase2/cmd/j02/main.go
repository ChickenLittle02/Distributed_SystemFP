// Comando j02: corrida de F2-J02. Origen, bordes y un cliente, cada uno
// en su proceso. El primer GET es miss y baja; los siguientes son hit.
//
// Responsabilidad: leer la configuración, comprobar cifrado=false, y
// dejar en logs/ el miss, el pide_origen y el hit sin otro GET al origen.
// Las direcciones salen del JSON.
//
// No hace: no corre las tres pautas de N=3 y M=4 a la vez (F2-J13) y no
// publica (F2-J10).
// Uso: go run ./fase2/cmd/j02 -config fase2/config.json
package main

import (
	"flag"
	"log"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/j02"
)

// main corre F2-J02.
//
// Entra: -config y -recurso. Sale: 0 si el miss bajó y el hit no volvió
// al origen. Si el otro nodo no contesta: termina con error.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	recurso := flag.String("recurso", j02.RecursoPorDefecto, "archivo que se pide")
	flag.Parse()
	if err := j02.Correr(j02.Opciones{Config: *ruta, Recurso: *recurso}); err != nil {
		log.Fatal(err)
	}
}
