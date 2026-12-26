// Comando j04: corrida de F2-J04. Un borde apagado no impide el pedido,
// y la invalidación perdida queda en el historial.
//
// Responsabilidad: leer la configuración, comprobar cifrado=false, y
// dejar en logs/ nodo_caido, sin_respuesta e invalidacion_perdida.
// Las direcciones salen del JSON.
//
// No hace: no parte el origen (F2-J05) y no corre las tres pautas (F2-J13).
// Uso: go run ./fase2/cmd/j04 -config fase2/config.json
package main

import (
	"flag"
	"log"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/j04"
)

// main corre F2-J04.
//
// Entra: -config y -recurso. Sale: 0 si el pedido se resolvió con el
// borde apagado y la invalidación perdida quedó en logs/.
// Si el otro nodo no contesta: termina con error.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	recurso := flag.String("recurso", j04.RecursoPorDefecto, "archivo de la invalidación")
	flag.Parse()
	if err := j04.Correr(j04.Opciones{Config: *ruta, Recurso: *recurso}); err != nil {
		log.Fatal(err)
	}
}
