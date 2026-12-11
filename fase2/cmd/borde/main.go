// Comando borde: arranca un borde nativo (F2-R03, F2-R05). El lector abre
// GET /<recurso> en la dirección de ese borde. La bajada al origen sale por
// protocolo.Pedir. El canal de los avisos se escucha aparte, con
// transporte.Escuchar y protocolo.Servir: ahí entra POST /_invalidar/<recurso>.
// La caché no abre esos sockets.
// Uso: go run ./fase2/cmd/borde -config fase2/config.json -nombre borde-1
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	nombre := flag.String("nombre", "borde-1", "nombre de este borde en la lista")
	flag.Parse()
	cfg, err := config.Cargar(*ruta)
	if err != nil {
		log.Fatal(err)
	}
	var yo config.Borde
	ok := false
	for _, b := range cfg.Bordes {
		if b.Nombre == *nombre {
			yo, ok = b, true
			break
		}
	}
	if !ok {
		log.Fatalf("no está %q en la lista de bordes", *nombre)
	}
	registro.Configurar(cfg.Logs)
	nodo := borde.Nuevo(yo.Nombre, cfg)
	canal, err := transporte.Escuchar(yo.Canal, cfg.Plazo())
	if err != nil {
		log.Fatal(err)
	}
	go protocolo.Servir(canal, nodo.Avisos())
	registro.Registrar(yo.Nombre, "arranque", "listo",
		registro.D("direccion", yo.Direccion), registro.D("canal", canal.Direccion()),
		registro.D("origen", cfg.OrigenCanal),
		registro.D("capacidad", cfg.Capacidad), registro.D("expulsion", cfg.Expulsion))
	srv := &http.Server{Addr: yo.Direccion, Handler: nodo.Handler()}
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
