// Comando origen: arranca el origen nativo (F2-S04, F2-R15, F2-S22) con dos
// oyentes: net/http para quien publica y transporte (el canal) para los
// bordes, la intermedia y el otro origen. Escucha en las IP literales de la
// configuración. En Docker P20_ESCUCHA=0.0.0.0 abre el puerto en todas las
// interfaces del contenedor; quien marca sigue usando la IP literal. Es un
// proceso por contenedor, en la red p20 y con la IP de la fila. El JSON
// es fase2/config.docker.json: se monta encima de /app/fase2/config.json
// o se pasa con -config. Sin eso, el proceso lee fase2/config.json
// (127.0.0.1). Receta: docs/fase2/codigo.md.
//
// -rol primario (por defecto): origen_http y origen_canal; publica, avisa y
// entrega cada línea al respaldo. -rol respaldo: respaldo_http (si no está
// vacía) y respaldo; no publica, recibe las líneas del primario y, al
// arrancar, le pide las que le faltan (un intento).
//
// Con `directorios` en la configuración, late en ellos y toma de ahí los
// bordes a los que avisa y la dirección del otro origen (fase2/miembros).
//
// Con `origenes` en la configuración (1 ene) no se usa -rol sino -nombre:
// el proceso es una de las filas de esa lista, arranca como respaldo y el
// papel de escritor lo decide la sucesión (fase2/origen/sucesion.go). Los
// directorios son además sus testigos.
//
// No hace: no guarda copias de caché, no aplica TTL ni STALE_LIMIT, no
// resuelve nombres y no reintenta un aviso ni una línea. El respaldo no
// publica.
// Uso: go run ./fase2/cmd/origen -config fase2/config.json [-rol respaldo]
//
//	go run ./fase2/cmd/origen -config fase2/config.dosfallos.json -nombre origen-2
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/miembros"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// main arranca el origen.
//
// Entra: -config y -rol, o -config y -nombre. Sale: el proceso queda escuchando.
// Si el otro nodo no contesta: el aviso y la réplica anotan el fallo;
// el origen sigue atendiendo.
func main() {
	ruta := flag.String("config", "fase2/config.json", "archivo de configuración")
	rol := flag.String("rol", origen.RolPrimario, "primario o respaldo")
	nombreGrupo := flag.String("nombre", "", "con `origenes` en la configuración: el nombre de este nodo en esa lista")
	flag.Parse()
	cfg, err := config.Cargar(*ruta)
	if err != nil {
		log.Fatal(err)
	}
	registro.Configurar(cfg.Logs)
	if cfg.VariosOrigenes() {
		enGrupo(cfg, *nombreGrupo)
		return
	}
	if *nombreGrupo != "" {
		log.Fatal("-nombre solo vale con `origenes` en la configuración")
	}

	canalDir, httpDir := cfg.OrigenCanal, cfg.OrigenHTTP
	switch *rol {
	case origen.RolPrimario:
	case origen.RolRespaldo:
		if cfg, err = cfg.ParaRespaldo(); err != nil {
			log.Fatal(err)
		}
		canalDir, httpDir = cfg.Respaldo, cfg.RespaldoHTTP
	default:
		log.Fatalf("rol %q: tiene que ser primario o respaldo", *rol)
	}

	o, err := origen.Abrir(cfg, *rol)
	if err != nil {
		log.Fatal(err)
	}
	nombre := origen.Nombre
	if *rol == origen.RolRespaldo {
		nombre = origen.NombreRespaldo
	}
	var vista *miembros.Vista
	if len(cfg.Directorios) > 0 {
		vista = miembros.Nueva(nombre, cfg, &directorio.Nodo{Rol: *rol, Direccion: httpDir, Canal: canalDir})
		vista.Consultar()
		o.SeguirMiembros(vista)
	}
	canal, err := transporte.Escuchar(config.DireccionEscucha(canalDir), cfg.Plazo())
	if err != nil {
		log.Fatal(err)
	}
	go protocolo.Servir(canal, o.CanalHandler())

	if vista != nil {
		vista.Latir() // ya escucha: los demás lo pueden marcar
		go vista.Seguir(nil)
	}
	registro.Registrar(nombre, "arranque", "listo", registro.D("rol", *rol), registro.D("http", httpDir),
		registro.D("canal", canal.Direccion()), registro.D("bordes", len(cfg.Bordes)), registro.D("respaldo", cfg.Respaldo))
	if *rol == origen.RolRespaldo {
		o.PonerseAlDia("arranque")
	} else {
		// Lo que cambió en la carpeta con el proceso caído se entrega ahora.
		go o.EntregarPendientes("arranque")
	}
	if httpDir == "" {
		select {} // el respaldo sin puerto net/http solo atiende el canal
	}
	srv := &http.Server{Addr: config.DireccionEscucha(httpDir), Handler: o.Handler()}
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

// enGrupo arranca un origen de la lista `origenes`. Todos arrancan igual,
// como respaldo; la primera ronda de la sucesión decide quién escribe.
//
// Entra: la configuración y el nombre de este nodo. Sale: el proceso queda
// escuchando.
// Si el otro nodo no contesta: la ronda lo cuenta como silencio; este nodo
// atiende GET con lo que tiene.
func enGrupo(cfg *config.Config, nombre string) {
	if nombre == "" {
		log.Fatal("con `origenes` en la configuración hay que decir -nombre")
	}
	o, err := origen.AbrirEnGrupo(cfg, nombre)
	if o == nil {
		log.Fatal(err)
	}
	if err != nil {
		log.Printf("estado ilegible, arranca vacío y se iguala con el primario: %v", err)
	}
	_, fila, _, _ := cfg.ParaOrigen(nombre)
	var vista *miembros.Vista
	if len(cfg.Directorios) > 0 {
		vista = miembros.Nueva(nombre, cfg, &directorio.Nodo{Rol: origen.RolRespaldo, Direccion: fila.HTTP, Canal: fila.Canal})
		vista.Consultar()
		o.SeguirMiembros(vista)
		o.SeguirTestigos(vista)
	}
	canal, err := transporte.Escuchar(config.DireccionEscucha(fila.Canal), cfg.Plazo())
	if err != nil {
		log.Fatal(err)
	}
	go protocolo.Servir(canal, o.CanalHandler())
	if vista != nil {
		vista.Latir()
		go vista.Seguir(nil)
	}
	registro.Registrar(nombre, "arranque", "listo", registro.D("rol", origen.RolRespaldo), registro.D("http", fila.HTTP),
		registro.D("canal", canal.Direccion()), registro.D("bordes", len(cfg.Bordes)), registro.D("origenes", len(cfg.Origenes)))
	go o.Sucesion(nil)
	if fila.HTTP == "" {
		select {}
	}
	srv := &http.Server{Addr: config.DireccionEscucha(fila.HTTP), Handler: o.Handler()}
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
