// Comando cliente: pide recursos a los bordes de la configuración (F2-S08, F2-J12, F2-J13).
//
// Responsabilidad: leer la configuración, crear el cliente y pedir cada
// recurso de la línea de órdenes. Imprime pedido_id, resultado, versión,
// fuente y bytes. Con -esperar anota `listo` y se queda vivo: así el
// arranque de F2-J12 deja M procesos cliente, uno por cada M de la
// configuración. Con -borde ese nombre queda primero en el selector: el
// GET sale contra la dirección de ese borde (F2-J13).
//
// No hace: no habla con el origen, no guarda caché y no aplica STALE_LIMIT.
// Uso: go run ./fase2/cmd/cliente -config fase2/config.json -nombre cliente-1 apunte.txt ...
//
//	go run ./fase2/cmd/cliente -config fase2/config.json -nombre cliente-1 -esperar
//	go run ./fase2/cmd/cliente -config fase2/config.json -nombre cliente-2 -borde borde-2 apunte-2.txt
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

// main pide los recursos de la línea de órdenes, o espera si -esperar.
//
// Entra: -config, -nombre, -borde, -esperar y los nombres de archivo. Sale: una
// línea por pedido, o el proceso queda vivo hasta SIGINT o SIGTERM.
// Si el otro nodo no contesta: el cliente prueba el siguiente borde; si
// ninguno entrega, imprime rechaza.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	nombre := flag.String("nombre", "cliente-1", "nombre del nodo en el historial")
	borde := flag.String("borde", "", "borde que se prueba primero; vacío usa el orden del JSON")
	esperar := flag.Bool("esperar", false, "quedarse vivo sin pedir; lo usa el arranque")
	flag.Parse()
	cfg, err := config.Cargar(*ruta)
	if err != nil {
		log.Fatal(err)
	}
	if *borde != "" {
		ok := false
		for _, b := range cfg.Bordes {
			if b.Nombre == *borde {
				ok = true
				break
			}
		}
		if !ok {
			log.Fatalf("no está %q en la lista de bordes", *borde)
		}
	}
	registro.Configurar(cfg.Logs)
	c := cliente.NuevoPrimero(*nombre, cfg, *borde)
	registro.Registrar(*nombre, "arranque", "listo", registro.D("bordes", len(cfg.Bordes)), registro.D("clientes", cfg.Clientes))
	for _, recurso := range flag.Args() {
		r := c.Pedir(recurso, "")
		fmt.Printf("%s resultado=%s version=%s fuente=%s bytes=%d\n", r.PedidoID, r.Resultado, r.Version, r.Fuente, len(r.Contenido))
	}
	if !*esperar {
		return
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
