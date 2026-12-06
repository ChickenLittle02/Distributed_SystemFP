// Comando cliente: pide recursos a los bordes de la configuración (F2-S08).
// Uso: go run ./fase2/cmd/cliente -config fase2/config.json -nombre cliente-1 apunte.txt ...
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	nombre := flag.String("nombre", "cliente-1", "nombre del nodo en el historial")
	flag.Parse()
	cfg, err := config.Cargar(*ruta)
	if err != nil {
		log.Fatal(err)
	}
	registro.Configurar(cfg.Logs)
	c := cliente.Nuevo(*nombre, cfg)
	for _, recurso := range flag.Args() {
		r := c.Pedir(recurso, "")
		fmt.Printf("%s resultado=%s version=%s fuente=%s bytes=%d\n", r.PedidoID, r.Resultado, r.Version, r.Fuente, len(r.Contenido))
	}
}
