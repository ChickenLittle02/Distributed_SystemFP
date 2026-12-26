// Comando j10: corrida de F2-J10. Publicar va al origen. El cliente pide
// por el borde. El borde rechaza PUT y DELETE.
//
// Responsabilidad: leer la configuración, comprobar cifrado=false, y
// dejar en logs/ el miss del archivo nuevo, la versión nueva tras el
// reemplazo, el file_doesnt_exist tras el DELETE y el 405 del borde.
// Las direcciones salen del JSON.
//
// No hace: no corre las tres pautas (F2-J13) y no simula un aviso
// perdido (F2-J04).
// Uso: go run ./fase2/cmd/j10 -config fase2/config.json
package main

import (
	"flag"
	"log"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/j10"
)

// main corre F2-J10.
//
// Entra: -config y -recurso. Sale: 0 si publicar no pasó por la caché.
// Si el otro nodo no contesta: termina con error.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	recurso := flag.String("recurso", j10.RecursoPorDefecto, "archivo que se publica")
	flag.Parse()
	if err := j10.Correr(j10.Opciones{Config: *ruta, Recurso: *recurso}); err != nil {
		log.Fatal(err)
	}
}
