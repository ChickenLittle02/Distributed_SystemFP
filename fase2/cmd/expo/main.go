// Ejecutable que levanta en esta máquina la red de la exposición, sin
// Docker, con la página abierta (fase2/expo).
//
// Responsabilidad: lanzar tres directorios, tres orígenes, la intermedia,
// tres bordes y la página, decir la dirección de la página, y atender por
// la entrada estándar: `matar <nodo>`, `lanzar <nodo>`, `borde <nombre>`
// (alta de un borde que no está en el JSON), `nodos` y `salir`.
//
// No hace: no es la red Docker de la exposición y no mide nada.
//
// Uso: go run ./fase2/cmd/expo        (página en http://127.0.0.1:8080)
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/expo"
)

func main() {
	dir := flag.String("dir", "", "carpeta de trabajo; vacía crea una temporal")
	panel := flag.String("panel", "127.0.0.1:8080", "dónde abre la página")
	latido := flag.Float64("latido", 2, "segundos entre latidos")
	ttl := flag.Float64("ttl", 30, "TTL de las copias, en segundos")
	capacidad := flag.Int("capacidad", 160, "bytes que caben en cada caché")
	plana := flag.Bool("plana", false, "sin intermedia: cada borde pide al origen")
	flag.Parse()
	red, err := expo.Levantar(expo.Opciones{Dir: *dir, Panel: *panel, Latido: *latido, TTL: *ttl, Capacidad: *capacidad, Jerarquia: !*plana, Salida: os.Stdout})
	if err != nil {
		log.Fatal(err)
	}
	defer red.Parar()
	fmt.Println("órdenes: matar <nodo> | lanzar <nodo> | borde <nombre> | nodos | salir")
	// Termina con `salir` o con Ctrl+C. Si la entrada estándar se cierra
	// (el proceso corre en segundo plano), la red sigue hasta la señal.
	fin := make(chan struct{})
	senal := make(chan os.Signal, 1)
	signal.Notify(senal, os.Interrupt, syscall.SIGTERM)
	go atender(red, fin)
	select {
	case <-fin:
	case <-senal:
	}
}

// atender lee las órdenes de la entrada estándar. Cierra fin con `salir`.
func atender(red *expo.Red, fin chan struct{}) {
	entrada := bufio.NewScanner(os.Stdin)
	for entrada.Scan() {
		campos := strings.Fields(entrada.Text())
		if len(campos) == 0 {
			continue
		}
		arg := ""
		if len(campos) > 1 {
			arg = campos[1]
		}
		switch campos[0] {
		case "salir":
			close(fin)
			return
		case "nodos":
			fmt.Println(strings.Join(red.Nodos(), " "))
		case "matar":
			red.Matar(arg)
			fmt.Println("muerto:", arg)
		case "lanzar":
			if err := red.Lanzar(arg); err != nil {
				fmt.Println("error:", err)
			} else {
				fmt.Println("listo:", arg)
			}
		case "borde":
			if b, err := red.AgregarBorde(arg); err != nil {
				fmt.Println("error:", err)
			} else {
				fmt.Printf("listo: %s lector=%s canal=%s\n", b.Nombre, b.Direccion, b.Canal)
			}
		default:
			fmt.Println("órdenes: matar <nodo> | lanzar <nodo> | borde <nombre> | nodos | salir")
		}
	}
}
