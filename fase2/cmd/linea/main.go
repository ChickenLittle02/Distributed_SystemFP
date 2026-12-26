// Comando linea: un lado de F2-J01. -rol escucha espera una línea;
// -rol envia la manda a origen_canal de la configuración.
//
// Responsabilidad: leer -config, y o bien escuchar o bien enviar.
// Los dos anotan la misma línea. cifrado tiene que estar en false.
//
// No hace: no habla HTTP, no pide archivos y no cifra.
// Uso: go run ./fase2/cmd/linea -config fase2/config.json -rol escucha
//
//	go run ./fase2/cmd/linea -config fase2/config.json -rol envia -texto hola-j01
package main

import (
	"flag"
	"log"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/linea"
)

// main corre un lado del intercambio.
//
// Entra: -config, -rol y, si envia, -texto. Sale: 0 si anotó la línea.
// Si el otro nodo no contesta: termina con error; el historial lleva
// timeout o nodo_caido.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	rol := flag.String("rol", "", "escucha o envia")
	texto := flag.String("texto", linea.TextoPorDefecto, "línea que se manda")
	flag.Parse()
	cfg, err := config.Cargar(*ruta)
	if err != nil {
		log.Fatal(err)
	}
	switch *rol {
	case "escucha":
		err = linea.EscucharYAnotar(cfg)
	case "envia":
		err = linea.EnviarYAnotar(cfg, *texto)
	default:
		log.Fatal("rol tiene que ser escucha o envia")
	}
	if err != nil {
		log.Fatal(err)
	}
}
