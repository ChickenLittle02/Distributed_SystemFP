// Comando origen: arranca el origen nativo (F2-S04, F2-R15) con dos oyentes
// y un mismo manejador: net/http para quien publica y transporte para los
// bordes. Escucha en las IP literales de la configuración. En Docker
// P20_ESCUCHA=0.0.0.0 abre el puerto en todas las interfaces del
// contenedor; quien marca sigue usando la IP literal. Es un proceso
// por contenedor: docker run IMAGEN origen -config ...
// Uso: go run ./fase2/cmd/origen -config fase2/config.json
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	flag.Parse()
	cfg, err := config.Cargar(*ruta)
	if err != nil {
		log.Fatal(err)
	}
	registro.Configurar(cfg.Logs)
	o := origen.Nuevo(cfg)

	canal, err := transporte.Escuchar(config.DireccionEscucha(cfg.OrigenCanal), cfg.Plazo())
	if err != nil {
		log.Fatal(err)
	}
	go protocolo.Servir(canal, o.Handler())

	httpEscucha := config.DireccionEscucha(cfg.OrigenHTTP)
	registro.Registrar(origen.Nombre, "arranque", "listo", registro.D("http", cfg.OrigenHTTP), registro.D("escucha", httpEscucha), registro.D("canal", canal.Direccion()), registro.D("bordes", len(cfg.Bordes)))
	srv := &http.Server{Addr: httpEscucha, Handler: o.Handler()}
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
