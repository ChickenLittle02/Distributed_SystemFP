// Comando j01: corrida de F2-J01. Lanza dos procesos, uno manda una
// línea al otro, y los dos la anotan.
//
// Responsabilidad: leer la configuración, comprobar cifrado=false, y
// dejar en logs/j01-escucha.log y logs/j01-envia.log la misma línea.
// La dirección es origen_canal del JSON: arranque estático.
//
// No hace: no pide archivos (F2-J02) y no levanta la topología de N y M
// (F2-J12).
// Uso: go run ./fase2/cmd/j01 -config fase2/config.json
package main

import (
	"flag"
	"log"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/linea"
)

// main corre F2-J01.
//
// Entra: -config y -texto. Sale: 0 si los dos procesos anotaron la línea.
// Si el otro nodo no contesta: termina con error.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	texto := flag.String("texto", linea.TextoPorDefecto, "línea que un proceso manda al otro")
	flag.Parse()
	if err := linea.Correr(linea.Opciones{Config: *ruta, Texto: *texto}); err != nil {
		log.Fatal(err)
	}
}
