// Comando j03: corrida de F2-J03. Congela invalidar y revalidar, y deja
// ver la expulsión en el log.
//
// Responsabilidad: leer la configuración, comprobar cifrado=false, y
// dejar en logs/ invalidacion_recibida, revalida y expulsion.
// Las direcciones salen del JSON. P20_TTL=3 acorta la revalidación.
//
// No hace: no simula un aviso perdido (F2-J04) y no corre las tres
// pautas (F2-J13).
// Uso: go run ./fase2/cmd/j03 -config fase2/config.json
package main

import (
	"flag"
	"log"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/j03"
)

// main corre F2-J03.
//
// Entra: -config y -recurso. Sale: 0 si invalidar, revalidar y la
// expulsión quedaron en logs/. Si el otro nodo no contesta: termina
// con error.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	recurso := flag.String("recurso", j03.RecursoPorDefecto, "archivo de invalidar y revalidar")
	flag.Parse()
	if err := j03.Correr(j03.Opciones{Config: *ruta, Recurso: *recurso}); err != nil {
		log.Fatal(err)
	}
}
