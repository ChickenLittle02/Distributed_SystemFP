// Pruebas del grupo `origenes` y de la sucesión del escritor (1 ene, «Dos
// fallos a la vez: tres orígenes y sucesión del escritor»). Cada origen es
// un *Origen de verdad, con su carpeta y su canal por transporte. Lo que se
// reemplaza es el reloj (para no esperar la ventana) y los directorios: un
// directorio falso compartido hace de testigo. La ronda se llama a mano.
// Donde el mecanismo atiende a varios, corren con n = 2, 3 y 4 orígenes.
// No levantan procesos: eso lo hace fase2/dosfallos.
package origen

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// dirFalso es lo que los tres directorios, juntos, saben de los orígenes.
type dirFalso struct {
	mu    sync.Mutex
	nodos map[string]anuncio
}

type anuncio struct {
	rol     string
	mandato int
}

// caer quita a un origen de la lista: su concesión venció.
func (d *dirFalso) caer(nombre string) {
	d.mu.Lock()
	delete(d.nodos, nombre)
	d.mu.Unlock()
}

// testigo es la vista que un origen tiene del directorio falso. ve=false:
// ese origen no alcanza a ningún directorio.
type testigo struct {
	d      *dirFalso
	nombre string
	mu     sync.Mutex
	ve     bool
}

func (x *testigo) alcanza() bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.ve
}

func (x *testigo) poner(ve bool) {
	x.mu.Lock()
	x.ve = ve
	x.mu.Unlock()
}

func (x *testigo) Contestaron() int {
	if x.alcanza() {
		return 3
	}
	return 0
}

func (x *testigo) Primario() (string, string, int, bool) {
	if !x.alcanza() {
		return "", "", 0, false
	}
	x.d.mu.Lock()
	defer x.d.mu.Unlock()
	nombre, mandato, hay := "", 0, false
	for n, a := range x.d.nodos {
		if a.rol != RolPrimario || n == x.nombre {
			continue
		}
		if !hay || a.mandato > mandato {
			nombre, mandato, hay = n, a.mandato, true
		}
	}
	return nombre, "", mandato, hay
}

func (x *testigo) Origenes() []config.Origen { return nil }

func (x *testigo) Anunciar(rol string, mandato int) {
	if !x.alcanza() {
		return
	}
	x.d.mu.Lock()
	x.d.nodos[x.nombre] = anuncio{rol, mandato}
	x.d.mu.Unlock()
}

// grupoPrueba son n orígenes del mismo grupo.
type grupoPrueba struct {
	t       *testing.T
	base    string
	cfg     *config.Config
	dir     *dirFalso
	mu      sync.Mutex // cubre nodos, oyentes y reloj
	nodos   []*Origen
	oyentes []*transporte.Oyente
	ven     []*testigo
	reloj   time.Time
	canales []string
}

func (g *grupoPrueba) ahora() time.Time {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.reloj
}

// pasar adelanta el reloj de todos.
func (g *grupoPrueba) pasar(d time.Duration) {
	g.mu.Lock()
	g.reloj = g.reloj.Add(d)
	g.mu.Unlock()
}

func (g *grupoPrueba) nodo(i int) *Origen {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.nodos[i]
}

func nombreOrigen(i int) string { return "origen-" + strconv.Itoa(i+1) }

// montarGrupo reserva n canales, arma la configuración con ellos y abre los
// n orígenes. Todos arrancan como respaldo. conDirectorios=false: modo
// estático, sin testigos.
func montarGrupo(t *testing.T, n int, conDirectorios bool, bordes ...string) *grupoPrueba {
	t.Helper()
	g := &grupoPrueba{t: t, base: t.TempDir(), dir: &dirFalso{nodos: map[string]anuncio{}}, reloj: time.Unix(1_800_000_000, 0),
		nodos: make([]*Origen, n), oyentes: make([]*transporte.Oyente, n), ven: make([]*testigo, n), canales: make([]string, n)}
	registro.Configurar(filepath.Join(g.base, "logs"))
	registro.Consola(nil)
	g.cfg = &config.Config{Timeout: 1}
	for i, c := range bordes {
		g.cfg.Bordes = append(g.cfg.Bordes, config.Borde{Nombre: fmt.Sprintf("borde-%d", i+1), Direccion: "x", Canal: c})
	}
	for i := 0; i < n; i++ {
		l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		g.oyentes[i], g.canales[i] = l, l.Direccion()
		g.cfg.Origenes = append(g.cfg.Origenes, config.Origen{Nombre: nombreOrigen(i), Canal: l.Direccion(),
			HTTP: "127.0.0.1:" + strconv.Itoa(9000+i), Contenido: filepath.Join(g.base, nombreOrigen(i))})
	}
	for i := 0; i < n; i++ {
		if conDirectorios {
			g.ven[i] = &testigo{d: g.dir, nombre: nombreOrigen(i), ve: true}
		}
		g.abrir(i)
		g.servir(i)
	}
	t.Cleanup(func() {
		for i := range g.oyentes {
			g.apagar(i)
		}
	})
	return g
}

// abrir crea el *Origen i sobre su carpeta, como hace cmd/origen al arrancar.
func (g *grupoPrueba) abrir(i int) {
	g.t.Helper()
	o, err := AbrirEnGrupo(g.cfg, nombreOrigen(i))
	if err != nil {
		g.t.Fatal(err)
	}
	o.ahora = g.ahora
	if g.ven[i] != nil {
		o.SeguirTestigos(g.ven[i])
	}
	g.mu.Lock()
	g.nodos[i] = o
	g.mu.Unlock()
}

func (g *grupoPrueba) servir(i int) {
	g.mu.Lock()
	l := g.oyentes[i]
	g.mu.Unlock()
	go protocolo.Servir(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.nodo(i).CanalHandler().ServeHTTP(w, r)
	}))
}

// apagar mata el proceso i: nadie escucha en su canal.
func (g *grupoPrueba) apagar(i int) {
	g.mu.Lock()
	l := g.oyentes[i]
	g.oyentes[i] = nil
	g.mu.Unlock()
	if l != nil {
		l.Cerrar()
	}
}

// reiniciar vuelve a levantar el proceso i en la misma dirección y sobre
// su misma carpeta: arranca como respaldo y lee su estado del disco.
func (g *grupoPrueba) reiniciar(i int) {
	g.t.Helper()
	g.apagar(i)
	g.abrir(i)
	var l *transporte.Oyente
	var err error
	for intento := 0; intento < 50; intento++ {
		if l, err = transporte.Escuchar(g.canales[i], 2*time.Second); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		g.t.Fatal(err)
	}
	g.mu.Lock()
	g.oyentes[i] = l
	g.mu.Unlock()
	g.servir(i)
}

// aislar corta la red entre el nodo i y todos los demás orígenes, en los
// dos sentidos, y entre él y los directorios. El proceso sigue vivo.
func (g *grupoPrueba) aislar(i int) {
	g.t.Helper()
	muerta := dirMuerta(g.t)
	for j, o := range g.nodos {
		if j == i {
			for k := range o.grupo {
				if k != i {
					o.grupo[k].Canal = muerta
				}
			}
			continue
		}
		o.grupo[i].Canal = muerta
	}
	if g.ven[i] != nil {
		g.ven[i].poner(false)
	}
}

// unir deshace aislar.
func (g *grupoPrueba) unir(i int) {
	for _, o := range g.nodos {
		for k := range o.grupo {
			o.grupo[k].Canal = g.canales[k]
		}
	}
	if g.ven[i] != nil {
		g.ven[i].poner(true)
	}
}

// rondas corre una ronda en cada nodo vivo, en el orden de la lista.
func (g *grupoPrueba) rondas() {
	for i := range g.nodos {
		g.mu.Lock()
		vivo := g.oyentes[i] != nil
		g.mu.Unlock()
		if vivo {
			g.nodo(i).RondaSucesion()
		}
	}
}

func (g *grupoPrueba) roles() string {
	var b strings.Builder
	for i := range g.nodos {
		o := g.nodo(i)
		o.mu.Lock()
		fmt.Fprintf(&b, "%s=%s/m%d/s%d ", o.nombre, o.Rol(), o.mandato, o.sincronizado)
		o.mu.Unlock()
	}
	return strings.TrimSpace(b.String())
}

func (g *grupoPrueba) put(i int, nombre, cuerpo string) *protocolo.Respuesta {
	g.t.Helper()
	return debe(g.t, g.canales[i], http.MethodPut, nombre, protocolo.NuevoPedidoID(), "", []byte(cuerpo))
}

func (g *grupoPrueba) get(i int, nombre string) *protocolo.Respuesta {
	g.t.Helper()
	return debe(g.t, g.canales[i], http.MethodGet, nombre, protocolo.NuevoPedidoID(), "", nil)
}

func (g *grupoPrueba) delete(i int, nombre string) *protocolo.Respuesta {
	g.t.Helper()
	return debe(g.t, g.canales[i], http.MethodDelete, nombre, protocolo.NuevoPedidoID(), "", nil)
}

// iguales espera hasta 3 s a que los nodos dados tengan la misma tabla.
func (g *grupoPrueba) iguales(idx ...int) {
	g.t.Helper()
	limite := time.Now().Add(3 * time.Second)
	for {
		f0, s0 := foto(g.nodo(idx[0]))
		ok := true
		for _, i := range idx[1:] {
			if f, s := foto(g.nodo(i)); f != f0 || s != s0 {
				ok = false
			}
		}
		if ok {
			return
		}
		if time.Now().After(limite) {
			var b strings.Builder
			for _, i := range idx {
				f, s := foto(g.nodo(i))
				fmt.Fprintf(&b, "%s seq=%d\n%s", nombreOrigen(i), s, f)
			}
			g.t.Fatalf("los almacenes no coinciden (%s)\n%s\n%s", g.roles(), b.String(), g.historiales())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (g *grupoPrueba) historiales() string {
	var out strings.Builder
	for i := range g.nodos {
		b, _ := os.ReadFile(filepath.Join(g.base, "logs", nombreOrigen(i)+".log"))
		out.Write(b)
	}
	return out.String()
}

func (g *grupoPrueba) quiereLog(nodo int, trozos ...string) {
	g.t.Helper()
	b, _ := os.ReadFile(filepath.Join(g.base, "logs", nombreOrigen(nodo)+".log"))
	for _, x := range trozos {
		if !strings.Contains(string(b), x) {
			g.t.Fatalf("en el historial de %s falta %q:\n%s", nombreOrigen(nodo), x, b)
		}
	}
}

func (g *grupoPrueba) quiereRol(i int, rol string) {
	g.t.Helper()
	if got := g.nodo(i).Rol(); got != rol {
		g.t.Fatalf("%s: rol %s, esperaba %s (%s)\n%s", nombreOrigen(i), got, rol, g.roles(), g.historiales())
	}
}

// esperarRol espera hasta 3 s a que el nodo tenga ese rol: la ronda que lo
// cambia la disparó otra goroutine.
func (g *grupoPrueba) esperarRol(i int, rol string) {
	g.t.Helper()
	limite := time.Now().Add(3 * time.Second)
	for g.nodo(i).Rol() != rol {
		if time.Now().After(limite) {
			g.t.Fatalf("%s no llegó a %s (%s)\n%s", nombreOrigen(i), rol, g.roles(), g.historiales())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func ventana(g *grupoPrueba) time.Duration { return g.cfg.VentanaSucesion() + time.Second }

// Al arrancar todos son respaldo. El primero de la lista asume cuando todos
// contestan y ninguno escribe; los demás lo siguen. Solo él publica, y la
// línea llega a todos. Un respaldo contesta 403 y dice quién es el primario.
func TestGrupoElPrimeroAsumeYLosDemasSiguen(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			g := montarGrupo(t, n, true)
			for i := 0; i < n; i++ {
				g.quiereRol(i, RolRespaldo)
			}
			g.rondas()
			g.rondas()
			g.quiereRol(0, RolPrimario)
			todos := []int{}
			for i := 0; i < n; i++ {
				todos = append(todos, i)
				if i > 0 {
					g.quiereRol(i, RolRespaldo)
				}
			}
			g.quiereLog(0, "asume_primario mandato=1", "causa=todos_contestaron")
			g.quiereLog(1, "sigue_primario primario=origen-1 mandato=1")

			for j := 1; j <= mPedidos; j++ {
				r := g.put(0, "a.txt", fmt.Sprintf("a-%d", j))
				if r.Estado != 200 || r.Cabeceras.Get(protocolo.CabVersion) != strconv.Itoa(j) {
					t.Fatalf("PUT %d en el primario: %+v", j, r)
				}
				for i := 1; i < n; i++ {
					if !strings.Contains(r.Cabeceras.Get(CabRespaldo), nombreOrigen(i)+"=aplicado") {
						t.Fatalf("PUT %d: X-Respaldo=%q, falta %s", j, r.Cabeceras.Get(CabRespaldo), nombreOrigen(i))
					}
				}
			}
			g.iguales(todos...)
			for i := 1; i < n; i++ {
				r := g.put(i, "b.txt", "no")
				if r.Estado != http.StatusForbidden || r.Cabeceras.Get(protocolo.CabPrimario) != "origen-1" ||
					r.Cabeceras.Get(protocolo.CabRol) != RolRespaldo || r.Cabeceras.Get(protocolo.CabPrimarioHTTP) != "127.0.0.1:9000" {
					t.Fatalf("PUT en %s: %d %v", nombreOrigen(i), r.Estado, r.Cabeceras)
				}
				if r := g.get(i, "a.txt"); r.Estado != 200 || string(r.Cuerpo) != fmt.Sprintf("a-%d", mPedidos) || r.Cabeceras.Get(protocolo.CabRol) != RolRespaldo {
					t.Fatalf("GET en %s: %+v", nombreOrigen(i), r)
				}
			}
		})
	}
}

// Muere el primario. El siguiente de la lista no asume mientras el
// directorio lo siga viendo ni antes de la ventana; después asume con el
// mandato siguiente, publica, y los demás lo siguen.
func TestCaeElPrimarioYAsumeElSiguiente(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			g := montarGrupo(t, n, true)
			g.rondas()
			g.rondas()
			g.put(0, "a.txt", "uno")
			g.apagar(0)

			// El directorio todavía lo tiene: su concesión no venció.
			g.rondas()
			g.pasar(ventana(g))
			g.rondas()
			g.quiereRol(1, RolRespaldo)
			g.quiereLog(1, "primario_inalcanzable primario=origen-1", "causa=el_directorio_lo_ve")
			if r := g.put(1, "b.txt", "x"); r.Estado != http.StatusForbidden {
				t.Fatalf("antes de asumir, el respaldo publicó: %d", r.Estado)
			}

			// Venció. El silencio se cuenta desde la primera ronda sin primario.
			g.dir.caer("origen-1")
			g.rondas()
			g.quiereRol(1, RolPrimario)
			g.quiereLog(1, "asume_primario mandato=2", "causa=primario_en_silencio")
			g.rondas()
			vivos := []int{}
			for i := 1; i < n; i++ {
				vivos = append(vivos, i)
				if i > 1 {
					g.quiereRol(i, RolRespaldo)
					g.quiereLog(i, "sigue_primario primario=origen-2 mandato=2")
				}
			}
			if r := g.put(1, "b.txt", "dos"); r.Estado != 200 {
				t.Fatalf("PUT en el nuevo primario: %+v", r)
			}
			g.iguales(vivos...)

			// Vuelve el anterior: arranca como respaldo, sigue al nuevo y se
			// iguala. No recupera el papel.
			g.reiniciar(0)
			g.rondas()
			g.quiereRol(0, RolRespaldo)
			g.quiereRol(1, RolPrimario)
			g.quiereLog(0, "sigue_primario primario=origen-2 mandato=2", "iguala con=origen-2")
			g.iguales(append(vivos, 0)...)
			if r := g.get(0, "b.txt"); r.Estado != 200 || string(r.Cuerpo) != "dos" {
				t.Fatalf("el que volvió no tiene lo publicado mientras tanto: %+v", r)
			}
		})
	}
}

// Sin la ventana cumplida, o sin ningún directorio a la vista, el respaldo
// no asume: desde él, un primario mudo puede estar muerto o incomunicado.
func TestSinVentanaOSinTestigosNoAsume(t *testing.T) {
	g := montarGrupo(t, 3, true)
	g.rondas()
	g.rondas()
	g.apagar(0)
	g.dir.caer("origen-1")

	g.rondas()
	g.pasar(g.cfg.VentanaSucesion() / 2)
	g.rondas()
	g.quiereRol(1, RolRespaldo) // todavía no pasó la ventana

	g.ven[1].poner(false)
	g.ven[2].poner(false)
	g.pasar(ventana(g))
	g.rondas()
	g.quiereRol(1, RolRespaldo)
	g.quiereRol(2, RolRespaldo)
	g.quiereLog(1, "no_asume causa=sin_testigos")

	g.ven[1].poner(true)
	g.ven[2].poner(true)
	g.rondas()
	g.quiereRol(1, RolPrimario)
	g.quiereRol(2, RolRespaldo)
}

// Dos fallos a la vez: mueren dos de los tres orígenes. El que queda sigue
// sirviendo lecturas en el momento, asume cuando pasa la ventana y publica.
// Cuando los otros vuelven, lo siguen y reciben lo que se publicó sin ellos.
// Se prueba con cada par.
func TestCaenDosOrigenesElTerceroSirveYPublica(t *testing.T) {
	for _, par := range [][2]int{{0, 1}, {0, 2}, {1, 2}} {
		t.Run(fmt.Sprintf("caen=%s+%s", nombreOrigen(par[0]), nombreOrigen(par[1])), func(t *testing.T) {
			g := montarGrupo(t, 3, true)
			g.rondas()
			g.rondas()
			g.put(0, "a.txt", "uno")
			queda := 3 - par[0] - par[1]
			g.apagar(par[0])
			g.apagar(par[1])
			g.dir.caer(nombreOrigen(par[0]))
			g.dir.caer(nombreOrigen(par[1]))

			if r := g.get(queda, "a.txt"); r.Estado != 200 || string(r.Cuerpo) != "uno" {
				t.Fatalf("el que queda no sirve la lectura: %+v", r)
			}
			g.rondas()
			g.pasar(ventana(g))
			g.rondas()
			g.quiereRol(queda, RolPrimario)
			if r := g.put(queda, "b.txt", "solo"); r.Estado != 200 {
				t.Fatalf("el que queda no publica: %+v", r)
			}

			g.reiniciar(par[0])
			g.reiniciar(par[1])
			g.rondas()
			g.rondas()
			g.quiereRol(queda, RolPrimario)
			g.quiereRol(par[0], RolRespaldo)
			g.quiereRol(par[1], RolRespaldo)
			g.iguales(0, 1, 2)
			for _, i := range par {
				if r := g.get(i, "b.txt"); r.Estado != 200 || string(r.Cuerpo) != "solo" {
					t.Fatalf("%s volvió sin b.txt: %+v", nombreOrigen(i), r)
				}
			}
			if r := g.put(queda, "c.txt", "tres"); r.Estado != 200 || strings.Count(r.Cabeceras.Get(CabRespaldo), "=aplicado") != 2 {
				t.Fatalf("PUT con los tres de vuelta: %d X-Respaldo=%q", r.Estado, r.Cabeceras.Get(CabRespaldo))
			}
		})
	}
}

// Un primario que quedó incomunicado no puede pisar al nuevo. Mientras está
// solo publica en su disco; al volver la red, su línea lleva un mandato
// viejo y los demás la rechazan. Él cede, se iguala con el nuevo primario y
// lo que había publicado solo se descarta y queda anotado. Uno de los
// archivos tiene el mismo número de versión en los dos lados y distinto
// contenido: tiene que quedar el del primario nuevo.
func TestPrimarioViejoNoPisaAlNuevo(t *testing.T) {
	g := montarGrupo(t, 3, true)
	g.rondas()
	g.rondas()
	g.put(0, "a.txt", "uno")
	g.iguales(0, 1, 2)

	g.aislar(0)
	g.dir.caer("origen-1")
	g.nodo(1).RondaSucesion()
	g.nodo(2).RondaSucesion()
	g.pasar(ventana(g))
	g.nodo(1).RondaSucesion()
	g.nodo(2).RondaSucesion()
	g.quiereRol(1, RolPrimario)
	g.quiereRol(0, RolPrimario) // todavía no lo sabe

	if r := g.put(1, "a.txt", "del nuevo"); r.Estado != 200 || r.Cabeceras.Get(protocolo.CabVersion) != "2" {
		t.Fatalf("PUT en el nuevo: %+v", r)
	}
	g.put(1, "b.txt", "b")
	if r := g.put(0, "a.txt", "del viejo"); r.Estado != 200 || r.Cabeceras.Get(protocolo.CabVersion) != "2" {
		t.Fatalf("PUT en el incomunicado: %+v", r)
	}
	g.put(0, "x.txt", "solo en el viejo")

	g.unir(0)
	r := g.put(0, "y.txt", "tarde")
	if r.Estado != http.StatusConflict || r.Cabeceras.Get(protocolo.CabResultado) != ResultadoRelevado ||
		!strings.Contains(r.Cabeceras.Get(CabRespaldo), "origen-2=mandato_viejo") {
		t.Fatalf("PUT en el relevado: %d %v", r.Estado, r.Cabeceras)
	}
	g.esperarRol(0, RolRespaldo)
	g.iguales(0, 1, 2)
	g.quiereLog(0, "cede_primario mandato=1", "descarta_divergente recurso=a.txt@v2", "descarta_divergente recurso=x.txt@v1",
		"descarta_divergente recurso=y.txt@v1", "publicacion_relevada recurso=y.txt")
	g.quiereLog(1, "resultado=mandato_viejo")
	if r := g.get(0, "a.txt"); string(r.Cuerpo) != "del nuevo" {
		t.Fatalf("a.txt en el que cedió: %q", r.Cuerpo)
	}
	if r := g.get(0, "x.txt"); r.Estado != http.StatusNotFound {
		t.Fatalf("x.txt sigue en el que cedió: %d", r.Estado)
	}
	if _, err := os.Stat(filepath.Join(g.base, "origen-1", "x.txt")); !os.IsNotExist(err) {
		t.Fatalf("x.txt sigue en el disco del que cedió: %v", err)
	}
	if r := g.put(0, "z.txt", "no"); r.Estado != http.StatusForbidden || r.Cabeceras.Get(protocolo.CabPrimario) != "origen-2" {
		t.Fatalf("el que cedió publica: %d %v", r.Estado, r.Cabeceras)
	}
}

// Un primario que no ve ningún directorio ni a otro origen durante la
// ventana deja de publicar: el incomunicado puede ser él. Sigue sirviendo
// lecturas. Cuando vuelve a ver a alguien, publica otra vez.
func TestPrimarioSinTestigosDejaDePublicar(t *testing.T) {
	g := montarGrupo(t, 3, true)
	g.rondas()
	g.rondas()
	g.put(0, "a.txt", "uno")
	g.apagar(1)
	g.apagar(2)
	g.ven[0].poner(false)

	g.nodo(0).RondaSucesion()
	if r := g.put(0, "b.txt", "todavia"); r.Estado != 200 {
		t.Fatalf("antes de la ventana tiene que publicar: %d", r.Estado)
	}
	g.pasar(ventana(g))
	g.nodo(0).RondaSucesion()
	r := g.put(0, "c.txt", "no")
	if r.Estado != http.StatusServiceUnavailable || r.Cabeceras.Get(protocolo.CabResultado) != protocolo.Rechaza {
		t.Fatalf("sin testigos publicó: %d %v", r.Estado, r.Cabeceras)
	}
	if r := g.get(0, "a.txt"); r.Estado != 200 {
		t.Fatalf("sin testigos no sirve la lectura: %d", r.Estado)
	}
	g.quiereLog(0, "sin_testigos mandato=1", "causa=sin_testigos")
	if e := g.nodo(0).estadoActual(false); !e.Suspendido || e.Rol != RolPrimario {
		t.Fatalf("/_estado: %+v", e)
	}

	g.ven[0].poner(true)
	g.nodo(0).RondaSucesion()
	g.quiereLog(0, "testigos_de_vuelta")
	if r := g.put(0, "c.txt", "ya"); r.Estado != 200 {
		t.Fatalf("con testigos de vuelta no publica: %d", r.Estado)
	}
}

// Sin directorios (modo estático) no hay testigos: la regla de suspenderse
// no aplica y el siguiente asume con la ventana sola. Es el límite declarado.
func TestSinDirectoriosLaSucesionUsaSoloElSondeo(t *testing.T) {
	g := montarGrupo(t, 3, false)
	g.rondas()
	g.rondas()
	g.quiereRol(0, RolPrimario)
	g.apagar(0)
	g.rondas()
	g.quiereRol(1, RolRespaldo)
	g.pasar(ventana(g))
	g.rondas()
	g.quiereRol(1, RolPrimario)
	g.quiereRol(2, RolRespaldo)
	g.apagar(2)
	g.pasar(ventana(g))
	g.nodo(1).RondaSucesion()
	g.pasar(ventana(g))
	g.nodo(1).RondaSucesion()
	if r := g.put(1, "a.txt", "solo"); r.Estado != 200 {
		t.Fatalf("en modo estático el primario solo tiene que publicar: %d", r.Estado)
	}
}

// Antes de asumir, el nuevo primario se iguala con el origen vivo que va
// más adelantado. Así no se pierde una línea que el primario anterior sí
// le entregó a otro y a él no.
func TestAntesDeAsumirSeIgualaConElMasAdelantado(t *testing.T) {
	g := montarGrupo(t, 3, true)
	g.rondas()
	g.rondas()
	g.put(0, "a.txt", "uno")
	g.apagar(1)
	if r := g.put(0, "b.txt", "solo llegó al tercero"); !strings.Contains(r.Cabeceras.Get(CabRespaldo), "origen-3=aplicado") {
		t.Fatalf("X-Respaldo=%q", r.Cabeceras.Get(CabRespaldo))
	}
	g.apagar(0)
	g.dir.caer("origen-1")
	g.reiniciar(1) // vuelve sin b.txt

	g.rondas()
	g.pasar(ventana(g))
	g.rondas()
	g.quiereRol(1, RolPrimario)
	g.quiereRol(2, RolRespaldo)
	g.quiereLog(1, "iguala con=origen-3", "asume_primario mandato=2")
	if r := g.get(1, "b.txt"); r.Estado != 200 || string(r.Cuerpo) != "solo llegó al tercero" {
		t.Fatalf("el nuevo primario perdió b.txt: %+v", r)
	}
	g.rondas()
	g.iguales(1, 2)
}

// Los tres orígenes se apagan y vuelven a arrancar: nadie recuerda su rol.
// Asume el primero de la lista, con un mandato nuevo, y no se pierde nada.
func TestReinicioDeTodosNoPierdeNada(t *testing.T) {
	g := montarGrupo(t, 3, true)
	g.rondas()
	g.rondas()
	g.put(0, "a.txt", "uno")
	g.put(0, "b.txt", "dos")
	for i := 0; i < 3; i++ {
		g.apagar(i)
		g.dir.caer(nombreOrigen(i))
	}
	for i := 2; i >= 0; i-- {
		g.reiniciar(i)
		g.quiereRol(i, RolRespaldo)
	}
	g.rondas()
	g.rondas()
	g.quiereRol(0, RolPrimario)
	g.quiereLog(0, "asume_primario mandato=2")
	g.iguales(0, 1, 2)
	if r := g.get(2, "b.txt"); r.Estado != 200 || string(r.Cuerpo) != "dos" {
		t.Fatalf("b.txt después del reinicio: %+v", r)
	}
}

// GET /_estado dice quién es cada uno y su tabla, por el canal y sin dejar
// línea en el historial ni subir versiones. No acepta otro método.
func TestEstadoDiceRolYTabla(t *testing.T) {
	g := montarGrupo(t, 3, true)
	g.rondas()
	g.rondas()
	g.put(0, "a.txt", "uno")
	antes := g.historiales()
	for i := 0; i < 3; i++ {
		r, err := protocolo.Pedir(g.canales[i], time.Second, http.MethodGet, RutaEstado, nil, nil)
		if err != nil || r.Estado != 200 {
			t.Fatalf("/_estado de %s: %v %+v", nombreOrigen(i), err, r)
		}
		cuerpo := string(r.Cuerpo)
		rol := RolRespaldo
		if i == 0 {
			rol = RolPrimario
		}
		for _, x := range []string{`"nombre":"` + nombreOrigen(i) + `"`, `"rol":"` + rol + `"`, `"mandato":1`, `"primario":"origen-1"`,
			`"recurso":"a.txt","version":1`, `"recurso":"indice.txt"`} {
			if !strings.Contains(cuerpo, x) {
				t.Fatalf("/_estado de %s sin %s: %s", nombreOrigen(i), x, cuerpo)
			}
		}
	}
	if g.historiales() != antes {
		t.Fatal("/_estado dejó líneas en el historial")
	}
	if r, _ := protocolo.Pedir(g.canales[0], time.Second, http.MethodPost, RutaEstado, nil, nil); r == nil || r.Estado != http.StatusMethodNotAllowed {
		t.Fatalf("POST /_estado: %+v", r)
	}
}

// La revalidación compara también el hash si quien pregunta lo manda: con
// el mismo número de versión y otro contenido, el origen manda el archivo.
func TestRevalidacionComparaElHash(t *testing.T) {
	o, canal, _ := montarCanal(t, 1)
	_ = o
	debe(t, canal, http.MethodPut, "a.txt", "p1", "", []byte("uno"))
	pedir := func(hash string) *protocolo.Respuesta {
		cab := map[string]string{protocolo.CabVersionLocal: "1"}
		if hash != "" {
			cab[protocolo.CabHashLocal] = hash
		}
		r, err := protocolo.Pedir(canal, time.Second, http.MethodGet, "/a.txt", cab, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := pedir(""); r.Estado != http.StatusNotModified {
		t.Fatalf("sin hash y con la misma versión: %d", r.Estado)
	}
	if r := pedir(hashATexto(hashDe([]byte("uno")), true)); r.Estado != http.StatusNotModified {
		t.Fatalf("mismo hash: %d", r.Estado)
	}
	if r := pedir(hashATexto(hashDe([]byte("otro")), true)); r.Estado != 200 || string(r.Cuerpo) != "uno" {
		t.Fatalf("otro hash con la misma versión: %d %q", r.Estado, r.Cuerpo)
	}
}

// Con jerarquía y salto_al_origen, si la intermedia no recibe el aviso el
// origen avisa él mismo a los bordes. Sin salto_al_origen, no (17 dic).
func TestAvisoDirectoSiLaIntermediaNoContesta(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			var bordes []*bordeFalso
			var canales []string
			for i := 0; i < n; i++ {
				b := nuevoBordeFalso(t, http.StatusOK)
				bordes, canales = append(bordes, b), append(canales, b.dir)
			}
			o, srv, dir := montar(t, canales...)
			o.cfg.Jerarquia = true
			o.cfg.Intermedia = config.Intermedia{Nombre: "intermedia", Canal: dirMuerta(t)}

			peticion(t, http.MethodPut, srv.URL+"/a.txt", "uno", nil)
			for _, b := range bordes {
				if len(b.recibidos()) != 0 {
					t.Fatalf("sin salto_al_origen un borde recibió el aviso del origen: %v", b.recibidos())
				}
			}

			o.cfg.SaltoAlOrigen = true
			r, _ := peticion(t, http.MethodPut, srv.URL+"/a.txt", "dos", map[string]string{protocolo.CabPedidoID: "pd"})
			var quiere []string
			for i, b := range bordes {
				quiere = append(quiere, fmt.Sprintf("borde-%d", i+1))
				got, _ := separarIndice(b.recibidos())
				if len(got) != 1 || !strings.HasPrefix(got[0], protocolo.RutaInvalidar+"a.txt v=2") {
					t.Fatalf("borde-%d: avisos %v", i+1, got)
				}
			}
			if r.Header.Get(protocolo.CabBordes) != strings.Join(quiere, ",") {
				t.Fatalf("X-Bordes-Avisados=%q", r.Header.Get(protocolo.CabBordes))
			}
			log := historial(t, dir, "origen")
			for _, x := range []string{"pedido=pd nodo_caido destino=intermedia",
				fmt.Sprintf("pedido=pd aviso_directo recurso=a.txt version=2 causa=intermedia_no_responde bordes=%d", n),
				"pedido=pd invalidar recurso=a.txt version=2 bordes=" + strings.Join(quiere, ",") + " perdido=- sin_respuesta=intermedia"} {
				if !strings.Contains(log, x) {
					t.Fatalf("falta %q en el historial:\n%s", x, log)
				}
			}
		})
	}
}

// Un cambio hecho a mano en la carpeta del primario llega al respaldo y a
// los bordes igual que un PUT (observación 4 de F2-S24). Se prueba un
// archivo cambiado, uno copiado y uno borrado, con n bordes.
func TestCambioAManoLlegaAlRespaldoYALosBordes(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			p := montarPar(t, true)
			var bordes []*bordeFalso
			p.prim.mu.Lock()
			for i := 0; i < n; i++ {
				b := nuevoBordeFalso(t, http.StatusOK)
				bordes = append(bordes, b)
				p.prim.cfg.Bordes = append(p.prim.cfg.Bordes, config.Borde{Nombre: fmt.Sprintf("borde-%d", i+1), Direccion: "x", Canal: b.dir})
			}
			p.prim.mu.Unlock()
			p.put("a.txt", "uno")
			p.put("b.txt", "be")
			p.esperarIguales()
			avisosDe := func(b *bordeFalso, nombre string) []string {
				var out []string
				for _, a := range b.recibidos() {
					if strings.HasPrefix(a, protocolo.RutaInvalidar+nombre+" ") {
						out = append(out, a)
					}
				}
				return out
			}
			esperar := func(que string, ok func() bool) {
				t.Helper()
				limite := time.Now().Add(3 * time.Second)
				for !ok() {
					if time.Now().After(limite) {
						t.Fatalf("no pasó: %s\n%s", que, logs(t, p.base))
					}
					time.Sleep(20 * time.Millisecond)
				}
			}
			carpeta := filepath.Join(p.base, "primario")

			// Cambiado a mano: el primer GET lo nota, sube a v2 y lo entrega.
			if err := os.WriteFile(filepath.Join(carpeta, "a.txt"), []byte("a mano"), 0o644); err != nil {
				t.Fatal(err)
			}
			if r := getCanal(t, p.primCan, "a.txt", ""); r.Cabeceras.Get(protocolo.CabVersion) != "2" || string(r.Cuerpo) != "a mano" {
				t.Fatalf("GET después del cambio: %+v", r)
			}
			p.esperarIguales()
			if r := getCanal(t, p.respCan, "a.txt", ""); r.Cabeceras.Get(protocolo.CabVersion) != "2" || string(r.Cuerpo) != "a mano" {
				t.Fatalf("el respaldo no tiene el cambio: %+v", r)
			}
			for i, b := range bordes {
				b := b
				esperar(fmt.Sprintf("aviso de a.txt v2 a borde-%d", i+1), func() bool {
					got := avisosDe(b, "a.txt")
					return len(got) == 2 && strings.Contains(got[1], "v=2")
				})
			}

			// Copiado a mano: es la versión 1, nadie tiene copia; va al
			// respaldo y la lista de nombres cambia para todos.
			if err := os.WriteFile(filepath.Join(carpeta, "nuevo.txt"), []byte("copiado"), 0o644); err != nil {
				t.Fatal(err)
			}
			getCanal(t, p.primCan, "nuevo.txt", "")
			p.esperarIguales()
			if r := getCanal(t, p.respCan, "nuevo.txt", ""); r.Estado != 200 || string(r.Cuerpo) != "copiado" {
				t.Fatalf("el respaldo no tiene el archivo copiado: %+v", r)
			}
			if r := getCanal(t, p.respCan, protocolo.RecursoIndice, ""); string(r.Cuerpo) != "a.txt\nb.txt\nnuevo.txt\n" {
				t.Fatalf("la lista en el respaldo: %q", r.Cuerpo)
			}
			for _, b := range bordes {
				if len(avisosDe(b, "nuevo.txt")) != 0 {
					t.Fatalf("un archivo nuevo no se avisa: %v", b.recibidos())
				}
			}

			// Borrado a mano: el GET contesta 404 con la versión del borrado.
			if err := os.Remove(filepath.Join(carpeta, "b.txt")); err != nil {
				t.Fatal(err)
			}
			if r := getCanal(t, p.primCan, "b.txt", ""); r.Estado != 404 || r.Cabeceras.Get(protocolo.CabVersion) != "2" {
				t.Fatalf("GET del borrado: %+v", r)
			}
			p.esperarIguales()
			if r := getCanal(t, p.respCan, "b.txt", ""); r.Estado != 404 || r.Cabeceras.Get(protocolo.CabVersion) != "2" {
				t.Fatalf("el respaldo no sabe del borrado: %+v", r)
			}
			for i, b := range bordes {
				b := b
				esperar(fmt.Sprintf("aviso del borrado a borde-%d", i+1), func() bool {
					got := avisosDe(b, "b.txt")
					return len(got) == 2 && strings.Contains(got[1], "v=2 "+protocolo.FileDoesntExist)
				})
			}
			if log := logs(t, p.base); !strings.Contains(log, "cambio_de_disco recurso=a.txt") || !strings.Contains(log, "visto_en=") {
				t.Fatalf("falta cambio_de_disco en el historial:\n%s", log)
			}
		})
	}
}

// Lo que cambió en la carpeta con el proceso caído se entrega al arrancar,
// sin esperar a que alguien pida ese nombre.
func TestCambioConElProcesoCaidoSeEntregaAlArrancar(t *testing.T) {
	p := montarPar(t, true)
	borde := nuevoBordeFalso(t, http.StatusOK)
	p.put("a.txt", "uno")
	p.esperarIguales()
	carpeta := filepath.Join(p.base, "primario")
	if err := os.WriteFile(filepath.Join(carpeta, "a.txt"), []byte("con el proceso caído"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Contenido: carpeta, Timeout: 1, Respaldo: p.respCan,
		Bordes: []config.Borde{{Nombre: "borde-1", Direccion: "x", Canal: borde.dir}}}
	nuevo, err := Abrir(cfg, RolPrimario)
	if err != nil {
		t.Fatal(err)
	}
	if got := nuevo.EntregarPendientes("arranque"); got != 1 {
		t.Fatalf("líneas entregadas al arrancar: %d", got)
	}
	if r := getCanal(t, p.respCan, "a.txt", ""); r.Cabeceras.Get(protocolo.CabVersion) != "2" || string(r.Cuerpo) != "con el proceso caído" {
		t.Fatalf("el respaldo no recibió el cambio: %+v", r)
	}
	got, _ := separarIndice(borde.recibidos())
	if len(got) != 1 || !strings.Contains(got[0], "a.txt v=2") {
		t.Fatalf("avisos al borde: %v", got)
	}
	if nuevo.EntregarPendientes("otra") != 0 {
		t.Fatal("entregó dos veces lo mismo")
	}
}
