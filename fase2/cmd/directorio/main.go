// Comando directorio: un registro de nodos vivos. Se arrancan varios, cada
// uno con su fila de `directorios` en la configuración. No se hablan entre sí.
//
// Con `dns` en su fila, contesta además el nombre de la CDN con los bordes
// vivos (F2-S19).
//
// No hace: no levanta nodos caídos y no guarda la tabla en
// disco: se rehace con los latidos.
// En Docker es un proceso por contenedor, en la red p20 y con la IP
// de la fila. El JSON de esa corrida se monta encima de
// /app/fase2/config.json o se pasa con -config. Receta: docs/fase2/codigo.md.
// Uso: go run ./fase2/cmd/directorio -config fase2/config.directorio.json -nombre directorio-1
package main

import (
	"flag"
	"log"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/dns"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// main arranca un directorio.
//
// Entra: -config y -nombre. Sale: el proceso queda escuchando.
// Si el otro nodo no contesta: su concesión vence y se anota nodo_retirado.
func main() {
	ruta := flag.String("config", "fase2/config.directorio.json", "archivo de configuración")
	nombre := flag.String("nombre", "directorio-1", "nombre de este directorio en la lista")
	flag.Parse()
	cfg, err := config.Cargar(*ruta)
	if err != nil {
		log.Fatal(err)
	}
	registro.Configurar(cfg.Logs)
	canalDir, dnsDir := "", ""
	for _, d := range cfg.Directorios {
		if d.Nombre == *nombre {
			canalDir, dnsDir = d.Canal, d.DNS
		}
	}
	if canalDir == "" {
		log.Fatalf("no está %q en la lista de directorios", *nombre)
	}
	canal, err := transporte.Escuchar(config.DireccionEscucha(canalDir), cfg.Plazo())
	if err != nil {
		log.Fatal(err)
	}
	tabla := directorio.NuevaTabla(cfg.Concesion())
	s := directorio.NuevoServidor(*nombre, tabla)
	if dnsDir != "" {
		oyente, err := transporte.EscucharUDP(config.DireccionEscucha(dnsDir))
		if err != nil {
			log.Fatal(err)
		}
		go dns.NuevoServidor(*nombre, cfg, tabla.Bordes).Servir(oyente)
		dnsDir = oyente.Direccion()
	}
	go s.Vigilar(nil)
	registro.Registrar(*nombre, "arranque", "listo", registro.D("canal", canal.Direccion()),
		registro.D("dns", dnsDir),
		registro.D("latido", cfg.CadaLatido()), registro.D("concesion", cfg.Concesion()))
	protocolo.Servir(canal, s.Handler())
}
