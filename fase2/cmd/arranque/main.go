// Comando arranque: levanta origen, N bordes y M clientes (F2-J12).
//
// Responsabilidad: leer N y M de la configuración, lanzar un proceso por
// nodo y esperar el `listo` de cada uno. Con -una-vez para y sale; si no,
// se queda hasta Ctrl+C y entonces para a los hijos.
//
// No hace: no pide archivos, no arranca el respaldo, no implementa el DNS
// y no deja escrito cuántos bordes o clientes hay.
// Uso: go run ./fase2/cmd/arranque -config fase2/config.json
//
//	go run ./fase2/cmd/arranque -config fase2/config.json -una-vez
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque"
)

// main levanta la topología.
//
// Entra: -config y -una-vez. Sale: la topología en marcha, o el error.
// Si el otro nodo no contesta: si un `listo` no llega, para lo levantado
// y termina con error.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	unaVez := flag.Bool("una-vez", false, "levantar, comprobar listo y parar")
	flag.Parse()

	sis, err := arranque.Arrancar(arranque.Opciones{Config: *ruta})
	if err != nil {
		log.Fatal(err)
	}
	defer sis.Parar()
	if *unaVez {
		fmt.Printf("arranque una-vez: N=%d M=%d\n", sis.N, sis.M)
		return
	}
	fmt.Println("topología en marcha; Ctrl+C para parar")
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
