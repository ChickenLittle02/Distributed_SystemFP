// Ejecutable de la página de la exposición (EXP-J02).
//
// Responsabilidad: leer la configuración de la red y abrir la página de
// fase2/panel en un puerto HTTP. En Docker es un contenedor más de la red
// p20: P20_ESCUCHA=0.0.0.0 abre el puerto en todas las interfaces.
//
// No hace: no es un nodo de la caché. No late, no está en la lista de
// nadie, no guarda archivos y no escribe en el historial de otro nodo. El
// lector de la página anota sus líneas como `lector-panel`.
//
// Uso: go run ./fase2/cmd/panel -config fase2/config.dosfallos.json
// y abrir http://127.0.0.1:8080.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/panel"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración de la red")
	escucha := flag.String("escucha", "127.0.0.1:8080", "dónde abre la página")
	logs := flag.String("logs", "", "carpeta de los .log; vacía usa la de la configuración")
	lector := flag.String("lector", "", "cómo pide el lector de la página: dns, directorio o lista; vacío elige")
	flag.Parse()
	cfg, err := config.Cargar(*ruta)
	if err != nil {
		log.Fatal(err)
	}
	switch *lector {
	case "", panel.LectorDNS, panel.LectorDirectorio, panel.LectorLista:
	default:
		log.Fatalf("-lector %q: vale dns, directorio o lista", *lector)
	}
	registro.Configurar(cfg.Logs)
	p := panel.Nuevo(cfg, *logs, *lector)
	dir := config.DireccionEscucha(*escucha)
	log.Printf("panel: http://%s (lector: %s)", dir, p.Modo())
	log.Fatal((&http.Server{Addr: dir, Handler: p.Handler()}).ListenAndServe())
}
