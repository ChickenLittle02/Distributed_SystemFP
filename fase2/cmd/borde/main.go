// Comando borde: arranca un borde nativo (F2-R03, F2-R05, F2-R06, F2-R15, F2-R17, F2-R22, F2-R24)
// o la intermedia (-nombre intermedia). El lector abre GET /<recurso> en la
// dirección de ese borde. La bajada sale por protocolo.Pedir hacia
// siguiente. Si este nodo está pegado al origen y el primario no
// contesta, el mismo GET sale una vez hacia respaldo. Si nadie
// contesta, STALE_LIMIT decide si se entrega la copia vencida. El canal se
// escucha aparte, con transporte.Escuchar y protocolo.Servir: ahí entra
// POST /_invalidar/<recurso>. En la intermedia el mismo canal atiende
// también el GET de los bordes, y no hay dirección de lector. La caché
// no abre esos sockets y no resuelve nombres: siguiente, respaldo y
// canal son IP literales. Si volumen está escrita, cada nodo usa
// volumen/<nombre>. Nuevo carga el mapa y Reconciliar lo recorre
// contra siguiente, sin X-Version-Local, antes de atender.
// En Docker es un proceso por contenedor:
// docker run IMAGEN borde -nombre borde-1 -config ...
// P20_ESCUCHA=0.0.0.0 abre el puerto en todas las interfaces del
// contenedor; siguiente y canal siguen siendo IP literales.
//
// No hace: no acepta PUT ni DELETE del lector, no salta al origen si la
// intermedia calla, no resuelve nombres y no habla con el origen desde
// un borde cuyo siguiente es la intermedia.
// Uso: go run ./fase2/cmd/borde -config fase2/config.json -nombre borde-1
//
//	go run ./fase2/cmd/borde -config fase2/config.json -nombre intermedia
//	go run ./fase2/cmd/borde -config fase2/config.json -nombre borde-2 -perder-avisos
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// main arranca un borde o la intermedia.
//
// Entra: -config, -nombre y -perder-avisos. Sale: el proceso queda escuchando.
// Si el otro nodo no contesta: lo decide el paquete borde (respaldo o
// STALE_LIMIT). Este ejecutable solo abre los oyentes.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	nombre := flag.String("nombre", "borde-1", "nombre de este borde en la lista")
	perder := flag.Bool("perder-avisos", false, "el aviso llega y no se aplica (F2-J04)")
	flag.Parse()
	cfg, err := config.Cargar(*ruta)
	if err != nil {
		log.Fatal(err)
	}
	registro.Configurar(cfg.Logs)
	if cfg.Intermedia.Nombre != "" && *nombre == cfg.Intermedia.Nombre {
		cfgInter := cfg.ParaIntermedia()
		cfgInter.Volumen = volumenDe(cfg.Volumen, cfg.Intermedia.Nombre)
		nodo := borde.Nuevo(cfg.Intermedia.Nombre, cfgInter)
		if *perder {
			nodo.PerderAvisos(true)
		}
		nodo.Reconciliar()
		nodo.ReenviarAvisosA(cfg.Bordes)
		canal, err := transporte.Escuchar(config.DireccionEscucha(cfg.Intermedia.Canal), cfg.Plazo())
		if err != nil {
			log.Fatal(err)
		}
		go protocolo.Servir(canal, nodo.Canal())
		registro.Registrar(cfg.Intermedia.Nombre, "arranque", "listo",
			registro.D("canal", cfg.Intermedia.Canal),
			registro.D("escucha", canal.Direccion()),
			registro.D("siguiente", cfg.SiguienteDeIntermedia()),
			registro.D("respaldo", cfg.Respaldo),
			registro.D("capacidad", cfg.Capacidad), registro.D("expulsion", cfg.Expulsion),
			registro.D("volumen", cfgInter.Volumen))
		select {}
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
	cfgBorde := cfg.ParaBorde()
	cfgBorde.Volumen = volumenDe(cfg.Volumen, yo.Nombre)
	nodo := borde.Nuevo(yo.Nombre, cfgBorde)
	if *perder {
		nodo.PerderAvisos(true)
	}
	nodo.Reconciliar()
	canal, err := transporte.Escuchar(config.DireccionEscucha(yo.Canal), cfg.Plazo())
	if err != nil {
		log.Fatal(err)
	}
	go protocolo.Servir(canal, nodo.Avisos())
	httpEscucha := config.DireccionEscucha(yo.Direccion)
	registro.Registrar(yo.Nombre, "arranque", "listo",
		registro.D("direccion", yo.Direccion), registro.D("escucha", httpEscucha),
		registro.D("canal", yo.Canal), registro.D("escucha_canal", canal.Direccion()),
		registro.D("siguiente", cfg.SiguienteDelBorde()),
		registro.D("respaldo", cfg.Respaldo),
		registro.D("capacidad", cfg.Capacidad), registro.D("expulsion", cfg.Expulsion),
		registro.D("volumen", cfgBorde.Volumen), registro.D("pierde_avisos", siNo(*perder)))
	srv := &http.Server{Addr: httpEscucha, Handler: nodo.Handler()}
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

// volumenDe es la carpeta de este nodo. Vacía: el nodo arranca sin copias.
//
// Entra: la carpeta de la configuración y el nombre del nodo.
// Sale: volumen/<nombre>, o vacío si no hay volumen.
// Si el otro nodo no contesta: no aplica.
func volumenDe(raiz, nombre string) string {
	if raiz == "" {
		return ""
	}
	return filepath.Join(raiz, nombre)
}

// siNo deja si o no para el historial.
//
// Entra: un booleano. Sale: "si" o "no".
// Si el otro nodo no contesta: no aplica.
func siNo(v bool) string {
	if v {
		return "si"
	}
	return "no"
}
