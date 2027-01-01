// Prueba de la página contra la red entera, con procesos de verdad
// (EXP-J02, EXP-R01, R02, R03, EXP-S01 a S05). Levanta tres directorios,
// tres orígenes, la intermedia, tres bordes y la página, y hace por la
// página lo que se hará en la exposición: leer los orígenes, publicar,
// pedir como lector, ver las copias y sus estados, ver los directorios,
// seguir un pedido_id por el historial, dar de alta 2, 3 y 4 bordes que no
// están en el JSON, tumbar la intermedia y tumbar al origen que escribe.
// Con -short se salta: compila binarios y tarda unos 30 s.
package expo

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/panel"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
)

type banco struct {
	t   *testing.T
	red *Red
	cli *http.Client
}

func (b *banco) api(metodo, ruta, cuerpo string, v any) {
	b.t.Helper()
	req, err := http.NewRequest(metodo, b.red.URL+ruta, strings.NewReader(cuerpo))
	if err != nil {
		b.t.Fatal(err)
	}
	resp, err := b.cli.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	datos, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(datos, v); err != nil {
		b.t.Fatalf("%s %s: %d %s", metodo, ruta, resp.StatusCode, datos)
	}
}

// esperar repite cond hasta que sea cierta o pase el tope.
func (b *banco) esperar(que string, tope time.Duration, cond func() bool) {
	b.t.Helper()
	fin := time.Now().Add(tope)
	for time.Now().Before(fin) {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	b.t.Fatalf("no pasó a tiempo (%v): %s", tope, que)
}

func (b *banco) origenes() []panel.FilaOrigen {
	var f []panel.FilaOrigen
	b.api(http.MethodGet, "/api/origenes", "", &f)
	return f
}

func (b *banco) caches() map[string]panel.FilaCache {
	var f []panel.FilaCache
	b.api(http.MethodGet, "/api/caches", "", &f)
	m := map[string]panel.FilaCache{}
	for _, x := range f {
		m[x.Nombre] = x
	}
	return m
}

// primario devuelve quién escribe, si es uno solo y todos los que contestan
// tienen la misma tabla.
func (b *banco) primario() string {
	var quien, tabla string
	for _, f := range b.origenes() {
		if !f.Contesta {
			continue
		}
		t, _ := json.Marshal(f.Estado.Recursos)
		if tabla != "" && tabla != string(t) {
			return ""
		}
		tabla = string(t)
		if f.Estado.Rol == config.RolPrimario {
			if quien != "" {
				return ""
			}
			quien = f.Nombre
		}
	}
	return quien
}

func (b *banco) publicar(metodo, recurso, cuerpo string) panel.Publicacion {
	b.t.Helper()
	var p panel.Publicacion
	b.api(metodo, "/api/archivo?recurso="+recurso, cuerpo, &p)
	return p
}

func (b *banco) leer(recurso string) panel.Lectura {
	b.t.Helper()
	var l panel.Lectura
	b.api(http.MethodGet, "/api/leer?recurso="+recurso, "", &l)
	return l
}

// estado dice en qué estado tiene ese nodo la copia de ese recurso ("" si no la tiene).
func estado(f panel.FilaCache, recurso string) string {
	if f.Vista == nil {
		return ""
	}
	for _, c := range f.Vista.Copias {
		if c.Recurso == recurso {
			return fmt.Sprintf("%s@v%d", c.Estado, c.Version)
		}
	}
	return ""
}

// pedirA pide el archivo a un borde concreto, por su puerto del lector.
func pedirA(t *testing.T, dir, recurso string) (resultado, cuerpo string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, "http://"+dir+"/"+recurso, nil)
	req.Header.Set(protocolo.CabPedidoID, protocolo.NuevoPedidoID())
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	datos, _ := io.ReadAll(resp.Body)
	return resp.Header.Get(protocolo.CabResultado), string(datos)
}

func TestLaPaginaContraLaRedEntera(t *testing.T) {
	if testing.Short() {
		t.Skip("levanta once procesos")
	}
	red, err := Levantar(Opciones{Latido: 0.3, TTL: 2, Plazo: 1, Capacidad: 4096, Jerarquia: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(red.Parar)
	b := &banco{t: t, red: red, cli: &http.Client{Timeout: 20 * time.Second}}
	concesion := red.Cfg.Concesion()

	// --- la red y los orígenes (EXP-R01) ---
	var r panel.Red
	b.api(http.MethodGet, "/api/red", "", &r)
	if len(r.Origenes) != 3 || len(r.Directorios) != 3 || !r.Jerarquia || !r.SaltoAlOrigen || r.Lector != panel.LectorDirectorio {
		t.Fatalf("red: %+v", r)
	}
	b.esperar("un solo primario y las tres tablas iguales", 10*concesion, func() bool {
		fs := b.origenes()
		return b.primario() != "" && fs[0].Contesta && fs[1].Contesta && fs[2].Contesta && len(fs[2].Estado.Recursos) == 3
	})
	if p := b.primario(); p != "origen-1" {
		t.Fatalf("escribe %s", p)
	}

	// --- directorios (EXP-S01) ---
	b.esperar("los tres directorios ven los siete nodos", 10*concesion, func() bool {
		var ds []panel.FilaDirectorio
		b.api(http.MethodGet, "/api/directorios", "", &ds)
		for _, d := range ds {
			if !d.Contesta || len(d.Foto.Nodos) != 7 {
				return false
			}
			primarios := 0
			for _, n := range d.Foto.Nodos {
				if n.Rol == config.RolPrimario {
					primarios++
				}
			}
			if primarios != 1 {
				return false
			}
		}
		return len(ds) == 3
	})

	// --- publicar, leer y seguir el pedido (EXP-R02, S02, S03) ---
	pub := b.publicar(http.MethodPut, "nuevo.txt", "version uno")
	if pub.Estado != 200 || pub.Origen != "origen-1" || pub.Version != "1" || !strings.Contains(pub.Respaldo, "origen-2=aplicado") || !strings.Contains(pub.Respaldo, "origen-3=aplicado") {
		t.Fatalf("PUT: %+v", pub)
	}
	l1 := b.leer("nuevo.txt")
	if l1.Resultado != protocolo.Miss || l1.Muestra != "version uno" || l1.Version != "1" || l1.Fuente == "" || l1.PedidoID == "" || !l1.Texto {
		t.Fatalf("primera lectura: %+v", l1)
	}
	var h panel.Historial
	b.api(http.MethodGet, "/api/logs?pedido="+l1.PedidoID, "", &h)
	nodos := map[string]bool{}
	for _, l := range h.Lineas {
		nodos[l.Nodo] = true
	}
	if !nodos["lector-panel"] || !nodos[l1.Fuente] || !nodos["intermedia"] || !nodos["origen-1"] {
		t.Fatalf("el pedido %s tenía que verse en el lector, %s, la intermedia y origen-1: %v\n%+v", l1.PedidoID, l1.Fuente, nodos, h.Lineas)
	}
	// El PUT también se sigue: origen, intermedia (el aviso) y los respaldos.
	b.api(http.MethodGet, "/api/logs?pedido="+pub.PedidoID, "", &h)
	nodos = map[string]bool{}
	for _, l := range h.Lineas {
		nodos[l.Nodo] = true
	}
	if !nodos["origen-1"] || !nodos["origen-2"] || !nodos["origen-3"] {
		t.Fatalf("el PUT %s tenía que verse en los tres orígenes: %v", pub.PedidoID, nodos)
	}

	// --- cachés y estados (EXP-R03) ---
	cs := b.caches()
	if len(cs) != 4 || cs["intermedia"].Rol != config.RolIntermedia || estado(cs["intermedia"], "nuevo.txt") != "fresca@v1" || estado(cs[l1.Fuente], "nuevo.txt") != "fresca@v1" {
		t.Fatalf("cachés tras el miss: intermedia=%q %s=%q (%d filas)", estado(cs["intermedia"], "nuevo.txt"), l1.Fuente, estado(cs[l1.Fuente], "nuevo.txt"), len(cs))
	}
	for n, f := range cs {
		if !f.Contesta || !f.EnDirectorio || !f.EnLista {
			t.Fatalf("%s: %+v", n, f)
		}
	}
	// Todos los bordes con copia, para ver el aviso en los tres.
	for _, bd := range red.Cfg.Bordes {
		pedirA(t, bd.Direccion, "nuevo.txt")
	}
	pub = b.publicar(http.MethodPut, "nuevo.txt", "version dos")
	if pub.Version != "2" || pub.Avisados != "intermedia" {
		t.Fatalf("segundo PUT: %+v", pub)
	}
	b.esperar("el aviso marca la copia en la intermedia y en los tres bordes", 5*time.Second, func() bool {
		cs := b.caches()
		for _, n := range []string{"intermedia", "borde-1", "borde-2", "borde-3"} {
			if estado(cs[n], "nuevo.txt") != "invalidada@v1" {
				return false
			}
		}
		return true
	})
	if l := b.leer("nuevo.txt"); l.Resultado != protocolo.Miss || l.Muestra != "version dos" {
		t.Fatalf("lectura tras el aviso: %+v", l)
	}
	b.esperar("pasado el TTL la copia sale obsoleta", 6*time.Second, func() bool {
		for _, f := range b.caches() {
			if estado(f, "nuevo.txt") == "obsoleta@v2" {
				return true
			}
		}
		return false
	})
	if pub = b.publicar(http.MethodDelete, "nuevo.txt", ""); pub.Estado != 200 {
		t.Fatalf("DELETE: %+v", pub)
	}
	l := b.leer("nuevo.txt")
	if l.Resultado != protocolo.FileDoesntExist {
		t.Fatalf("lectura tras el DELETE: %+v", l)
	}
	if e := estado(b.caches()[l.Fuente], "nuevo.txt"); !strings.HasPrefix(e, "ausente") {
		t.Fatalf("%s tenía que recordar la ausencia: %q", l.Fuente, e)
	}
	if lista := b.leer("indice.txt"); !strings.Contains(lista.Muestra, "uno.txt") || strings.Contains(lista.Muestra, "nuevo.txt") {
		t.Fatalf("indice.txt: %+v", lista)
	}

	// --- alta de bordes que no están en el JSON (EXP-S04) ---
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("alta de %d bordes", n), func(t *testing.T) {
			b := &banco{t: t, red: red, cli: b.cli}
			var altas []config.Borde
			for i := 1; i <= n; i++ {
				bd, err := red.AgregarBorde(fmt.Sprintf("alta-%d-%d", n, i))
				if err != nil {
					t.Fatal(err)
				}
				altas = append(altas, bd)
				t.Cleanup(func() { red.Matar(bd.Nombre) })
			}
			b.esperar("los bordes nuevos laten y la página los enseña", 10*concesion, func() bool {
				cs := b.caches()
				for _, bd := range altas {
					if f := cs[bd.Nombre]; !f.Contesta || !f.EnDirectorio || f.EnLista {
						return false
					}
				}
				return true
			})
			// La intermedia se entera de un borde nuevo en su siguiente
			// consulta al directorio: hasta un latido después. Un aviso que
			// salga antes no le llega a ese borde (límite declarado: lo
			// cubre el TTL). Se espera esos latidos antes de publicar.
			time.Sleep(3 * red.Cfg.CadaLatido())
			archivo := fmt.Sprintf("alta-%d.txt", n)
			if p := b.publicar(http.MethodPut, archivo, "uno"); p.Estado != 200 {
				t.Fatalf("PUT: %+v", p)
			}
			for _, bd := range altas {
				if res, cuerpo := pedirA(t, bd.Direccion, archivo); res != protocolo.Miss || cuerpo != "uno" {
					t.Fatalf("%s: %s %q", bd.Nombre, res, cuerpo)
				}
			}
			// El lector de la página también llega a los nuevos: en 4·(3+n)
			// lecturas tiene que tocarle alguno.
			tocado := false
			for i := 0; i < 4*(3+n) && !tocado; i++ {
				tocado = strings.HasPrefix(b.leer(archivo).Fuente, "alta-")
			}
			if !tocado {
				t.Error("el lector nunca pidió a un borde nuevo")
			}
			// El aviso llega a los nuevos, por la intermedia.
			if p := b.publicar(http.MethodPut, archivo, "dos"); p.Version != "2" {
				t.Fatalf("segundo PUT: %+v", p)
			}
			b.esperar("el aviso marca la copia en cada borde nuevo", 5*time.Second, func() bool {
				cs := b.caches()
				for _, bd := range altas {
					if estado(cs[bd.Nombre], archivo) != "invalidada@v1" {
						return false
					}
				}
				return true
			})
			for _, bd := range altas {
				if res, cuerpo := pedirA(t, bd.Direccion, archivo); res != protocolo.Miss || cuerpo != "dos" {
					t.Fatalf("%s tras el aviso: %s %q", bd.Nombre, res, cuerpo)
				}
			}
			// Se quitan: dejan de latir y salen de la lista viva.
			for _, bd := range altas {
				red.Matar(bd.Nombre)
			}
			b.esperar("los bordes quitados salen de la lista", 10*concesion, func() bool {
				for nombre := range b.caches() {
					if strings.HasPrefix(nombre, "alta-") {
						return false
					}
				}
				return true
			})
			if l := b.leer(archivo); l.Resultado != protocolo.Hit && l.Resultado != protocolo.Miss {
				t.Fatalf("lectura después de quitar los bordes: %+v", l)
			}
		})
	}

	// --- la intermedia cae y vuelve (EXP-S05) ---
	red.Matar("intermedia")
	pub = b.publicar(http.MethodPut, "sin-intermedia.txt", "directo")
	if pub.Estado != 200 || !strings.Contains(pub.Avisados, "borde-1") || !strings.Contains(pub.Avisados, "borde-3") {
		t.Fatalf("PUT con la intermedia caída: %+v", pub)
	}
	l = b.leer("sin-intermedia.txt")
	if l.Resultado != protocolo.Miss || l.Muestra != "directo" {
		t.Fatalf("lectura con la intermedia caída: %+v", l)
	}
	cs = b.caches()
	if cs["intermedia"].Contesta || !cs[l.Fuente].Vista.IntermediaApartada {
		t.Fatalf("la página tenía que enseñar la intermedia caída y a %s saltando: %+v", l.Fuente, cs[l.Fuente].Vista)
	}
	if err := red.Lanzar("intermedia"); err != nil {
		t.Fatal(err)
	}
	b.esperar("la intermedia vuelve a latir y los bordes vuelven a pedirle", 10*concesion+3*time.Second, func() bool {
		cs := b.caches()
		if !cs["intermedia"].Contesta || !cs["intermedia"].EnDirectorio {
			return false
		}
		b.leer("uno.txt")
		b.leer("dos.txt")
		return len(cs["intermedia"].Vista.Copias) > 0
	})

	// --- cae el origen que escribe: la página publica en el que asume ---
	red.Matar("origen-1")
	b.esperar("asume otro origen", 20*concesion, func() bool { p := b.primario(); return p != "" && p != "origen-1" })
	fs := b.origenes()
	if fs[0].Contesta || fs[0].Error == "" {
		t.Fatalf("origen-1 tenía que salir como caído: %+v", fs[0])
	}
	pub = b.publicar(http.MethodPut, "tras-la-caida.txt", "sigue")
	if pub.Estado != 200 || pub.Origen != "origen-2" {
		t.Fatalf("PUT tras la caída del primario: %+v", pub)
	}
	if l := b.leer("tras-la-caida.txt"); l.Resultado != protocolo.Miss || l.Muestra != "sigue" {
		t.Fatalf("lectura tras la caída del primario: %+v", l)
	}
}
