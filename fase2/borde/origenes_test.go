// Pruebas del borde con el grupo `origenes` y con `salto_al_origen` (1 ene,
// «Dos fallos a la vez»). Los orígenes son *origen.Origen de verdad, en modo
// estático (sin directorios) y con latido de 0,1 s: la sucesión corre sola.
// El borde usa su reloj de prueba para el TTL y las ventanas. Corren con
// n = 2, 3 y 4 orígenes o bordes.
// No levantan procesos ni directorios: eso lo hace fase2/dosfallos.
package borde

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// grupoReal son n orígenes de verdad y un borde pegado a ellos.
type grupoReal struct {
	t       *testing.T
	base    string
	cfg     *config.Config
	mu      sync.Mutex
	nodos   []*origen.Origen
	oyentes []*transporte.Oyente
	fines   []chan struct{}
	hechos  []chan struct{} // se cierra cuando Sucesion de ese origen termina
	canales []string
	borde   *Borde
	reloj   time.Time
}

func nombreO(i int) string { return fmt.Sprintf("origen-%d", i+1) }

func montarGrupoReal(t *testing.T, n int) *grupoReal {
	t.Helper()
	g := &grupoReal{t: t, base: t.TempDir(), nodos: make([]*origen.Origen, n), oyentes: make([]*transporte.Oyente, n),
		fines: make([]chan struct{}, n), hechos: make([]chan struct{}, n), canales: make([]string, n), reloj: time.Date(2027, 1, 1, 13, 0, 0, 0, time.Local)}
	registro.Configurar(filepath.Join(g.base, "logs"))
	registro.Consola(nil)
	avisos, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { avisos.Cerrar() })
	g.cfg = &config.Config{TTL: 30, StaleLimit: 60, Timeout: 1, Latido: 0.1, VentanaPrimario: 5,
		Bordes: []config.Borde{{Nombre: "borde-1", Direccion: "x", Canal: avisos.Direccion()}}}
	for i := 0; i < n; i++ {
		l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		g.oyentes[i], g.canales[i] = l, l.Direccion()
		g.cfg.Origenes = append(g.cfg.Origenes, config.Origen{Nombre: nombreO(i), Canal: l.Direccion(), Contenido: filepath.Join(g.base, nombreO(i))})
	}
	g.cfg.OrigenCanal = g.canales[0]
	for i := 0; i < n; i++ {
		g.arrancar(i)
	}
	g.borde = Nuevo("borde-1", g.cfg.ParaBorde())
	g.borde.ahora = func() time.Time { g.mu.Lock(); defer g.mu.Unlock(); return g.reloj }
	g.borde.azar = func(int) int { return 0 } // el TTL vence justo a los 30 s
	go protocolo.Servir(avisos, g.borde.Avisos())
	t.Cleanup(func() {
		for i := range g.nodos {
			g.matar(i)
		}
	})
	g.esperarPrimario(0)
	return g
}

// arrancar abre el origen i sobre su carpeta y lo deja atendiendo y
// corriendo la sucesión, como cmd/origen.
func (g *grupoReal) arrancar(i int) {
	g.t.Helper()
	o, err := origen.AbrirEnGrupo(g.cfg, nombreO(i))
	if err != nil {
		g.t.Fatal(err)
	}
	g.mu.Lock()
	l := g.oyentes[i]
	g.mu.Unlock()
	if l == nil {
		for intento := 0; intento < 50; intento++ {
			if l, err = transporte.Escuchar(g.canales[i], 2*time.Second); err == nil {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if err != nil {
			g.t.Fatal(err)
		}
	}
	fin := make(chan struct{})
	hecho := make(chan struct{})
	g.mu.Lock()
	g.nodos[i], g.oyentes[i], g.fines[i], g.hechos[i] = o, l, fin, hecho
	g.mu.Unlock()
	go protocolo.Servir(l, o.CanalHandler())
	go func() {
		defer close(hecho)
		o.Sucesion(fin)
	}()
}

func (g *grupoReal) matar(i int) {
	g.mu.Lock()
	l, fin, hecho := g.oyentes[i], g.fines[i], g.hechos[i]
	g.oyentes[i], g.fines[i], g.hechos[i] = nil, nil, nil
	g.mu.Unlock()
	if fin != nil {
		close(fin)
	}
	if l != nil {
		l.Cerrar()
	}
	// Sucesion puede estar a mitad de una ronda: hay que esperarla, o sigue
	// escribiendo el historial cuando t.TempDir ya está borrando la carpeta.
	if hecho != nil {
		<-hecho
	}
}

func (g *grupoReal) avanzar(d time.Duration) {
	g.mu.Lock()
	g.reloj = g.reloj.Add(d)
	g.mu.Unlock()
}

func (g *grupoReal) esperarPrimario(i int) {
	g.t.Helper()
	limite := time.Now().Add(5 * time.Second)
	for {
		g.mu.Lock()
		o := g.nodos[i]
		g.mu.Unlock()
		if o.Rol() == origen.RolPrimario {
			return
		}
		if time.Now().After(limite) {
			g.t.Fatalf("%s no llegó a primario\n%s", nombreO(i), g.historial(nombreO(i)))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (g *grupoReal) publicar(i int, nombre, cuerpo string) {
	g.t.Helper()
	r, err := protocolo.Pedir(g.canales[i], 2*time.Second, http.MethodPut, "/"+nombre, nil, []byte(cuerpo))
	if err != nil || r.Estado != http.StatusOK {
		g.t.Fatalf("PUT %s en %s: %v %+v", nombre, nombreO(i), err, r)
	}
}

func (g *grupoReal) historial(nodo string) string {
	return logDeNodo(g.t, &banco{logs: filepath.Join(g.base, "logs")}, nodo)
}

func (g *grupoReal) pedir(pedido, recurso, resultado, cuerpo string) {
	g.t.Helper()
	e := g.borde.Pedir(pedido, recurso)
	if e.Resultado != resultado || (cuerpo != "" && string(e.Bytes) != cuerpo) {
		g.t.Fatalf("pedido %s de %s: %s %q, esperaba %s %q\n%s", pedido, recurso, e.Resultado, e.Bytes, resultado, cuerpo, g.historial("borde-1"))
	}
}

func quiere(t *testing.T, log string, trozos ...string) {
	t.Helper()
	for _, x := range trozos {
		if !strings.Contains(log, x) {
			t.Fatalf("falta %q en el historial:\n%s", x, log)
		}
	}
}

// El borde pegado a un grupo de orígenes pide al primario. Si muere, el
// mismo pedido lo contesta otro origen y el lector no lo nota. Cuando el
// siguiente asume y publica, el aviso llega y el borde baja la versión
// nueva. Con n orígenes se matan n-1, de uno en uno: mientras quede uno, el
// borde sirve.
func TestBordeConVariosOrigenesSobreviveALaCaidaDelPrimario(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			g := montarGrupoReal(t, n)
			g.publicar(0, "a.txt", "v1")
			g.pedir("p1", "a.txt", protocolo.Miss, "v1")
			g.pedir("p2", "a.txt", protocolo.Hit, "v1")
			if log := g.historial("borde-1"); strings.Contains(log, "contesta_respaldo") {
				t.Fatalf("con el primario vivo contestó otro:\n%s", log)
			}
			for muerto := 0; muerto < n-1; muerto++ {
				g.matar(muerto)
				// Vence el TTL: el borde revalida. El primario no está; contesta
				// otro origen con la misma versión y la copia se renueva.
				g.avanzar(31 * time.Second)
				pedido := fmt.Sprintf("cae%d", muerto)
				g.pedir(pedido, "a.txt", protocolo.Hit, "")
				quiere(t, g.historial("borde-1"), "pedido="+pedido+" nodo_caido destino="+nombreO(muerto),
					"pedido="+pedido+" revalida recurso=a.txt")

				// El siguiente de la lista asume solo y publica: el aviso llega.
				g.esperarPrimario(muerto + 1)
				cuerpo := fmt.Sprintf("v%d", muerto+2)
				g.publicar(muerto+1, "a.txt", cuerpo)
				g.pedir(pedido+"-nuevo", "a.txt", protocolo.Miss, cuerpo)
				log := g.historial("borde-1")
				if strings.Contains(historialDe(log, pedido+"-nuevo"), "contesta_respaldo") {
					t.Fatalf("el nuevo primario contestó como respaldo:\n%s", historialDe(log, pedido+"-nuevo"))
				}
				// Dentro de la ventana no se vuelve a pagar el intento al caído.
				g.avanzar(31 * time.Second)
				g.pedir(pedido+"-apartado", "a.txt", protocolo.Hit, cuerpo)
				if h := historialDe(g.historial("borde-1"), pedido+"-apartado"); strings.Contains(h, "nodo_caido") {
					t.Fatalf("volvió a probar al origen apartado:\n%s", h)
				}
			}
			// Vuelve el primero: sigue al que escribe ahora y el borde lo usa
			// otra vez cuando haga falta.
			g.arrancar(0)
			g.avanzar(31 * time.Second)
			g.pedir("vuelta", "a.txt", protocolo.Hit, fmt.Sprintf("v%d", n))
		})
	}
}

// Mueren a la vez dos de los tres orígenes, incluido el primario. El borde
// sigue sirviendo con el tercero, que contesta como respaldo hasta que
// asume.
func TestBordeConDosOrigenesCaidosALaVez(t *testing.T) {
	g := montarGrupoReal(t, 3)
	g.publicar(0, "a.txt", "uno")
	g.publicar(0, "b.txt", "dos")
	g.pedir("p1", "a.txt", protocolo.Miss, "uno")
	g.matar(0)
	g.matar(1)
	g.pedir("p2", "b.txt", protocolo.Miss, "dos") // nunca lo había pedido
	g.avanzar(31 * time.Second)
	g.pedir("p3", "a.txt", protocolo.Hit, "uno")
	quiere(t, historialDe(g.historial("borde-1"), "p2"), "nodo_caido destino=origen-1", "nodo_caido destino=origen-2")
	g.esperarPrimario(2)
	g.publicar(2, "a.txt", "tres")
	g.pedir("p4", "a.txt", protocolo.Miss, "tres")
}

// Con todos los orígenes caídos el borde aplica STALE_LIMIT, como antes con
// primario y respaldo caídos: sirve la copia vencida dentro del límite.
func TestBordeSinNingunOrigenSirveObsoleta(t *testing.T) {
	g := montarGrupoReal(t, 3)
	g.publicar(0, "a.txt", "uno")
	g.pedir("p1", "a.txt", protocolo.Miss, "uno")
	for i := 0; i < 3; i++ {
		g.matar(i)
	}
	g.avanzar(31 * time.Second)
	g.pedir("p2", "a.txt", protocolo.SirveObsoleta, "uno")
	g.pedir("p3", "otro.txt", protocolo.Rechaza, "")
	quiere(t, historialDe(g.historial("borde-1"), "p2"), "nodo_caido destino=origen-1", "nodo_caido destino=origen-2",
		"nodo_caido destino=origen-3", "nodo_caido destino=origenes", "sirve_obsoleta")
	// Con los tres apartados, el pedido siguiente prueba uno solo.
	if h := historialDe(g.historial("borde-1"), "p3"); strings.Count(h, "nodo_caido destino=origen-") != 1 || !strings.Contains(h, "origen_apartado") {
		t.Fatalf("con todos apartados tenía que probar uno solo:\n%s", h)
	}
}

// La revalidación manda el hash de la copia. Si el origen tiene ese mismo
// número de versión con otro contenido (cambió el escritor y al anterior le
// quedó una línea sin entregar), el borde recibe el archivo y no un 304.
func TestRevalidaConOtroHashBajaElArchivo(t *testing.T) {
	g := montarGrupoReal(t, 2)
	g.publicar(0, "a.txt", "del primario viejo")
	g.pedir("p1", "a.txt", protocolo.Miss, "del primario viejo")

	// Otro grupo, aparte, con a.txt también en la versión 1 y otro contenido.
	h := montarGrupoRealEn(t, g.base+"-otro")
	h.publicar(0, "a.txt", "del primario nuevo")
	g.borde.cfg.Origenes = h.cfg.Origenes
	g.avanzar(31 * time.Second)
	g.pedir("p2", "a.txt", protocolo.Miss, "del primario nuevo")
	quiere(t, historialDe(g.historial("borde-1"), "p2"), "revalida recurso=a.txt version_local=1 version_origen=1 renovo=no")
}

// montarGrupoRealEn arma otro grupo de dos orígenes sin tocar los
// historiales del primero.
func montarGrupoRealEn(t *testing.T, base string) *grupoReal {
	t.Helper()
	g := &grupoReal{t: t, base: base, nodos: make([]*origen.Origen, 2), oyentes: make([]*transporte.Oyente, 2),
		fines: make([]chan struct{}, 2), hechos: make([]chan struct{}, 2), canales: make([]string, 2)}
	g.cfg = &config.Config{Timeout: 1, Latido: 0.1}
	for i := 0; i < 2; i++ {
		l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		g.oyentes[i], g.canales[i] = l, l.Direccion()
		g.cfg.Origenes = append(g.cfg.Origenes, config.Origen{Nombre: fmt.Sprintf("otro-%d", i+1), Canal: l.Direccion(),
			Contenido: filepath.Join(base, fmt.Sprintf("otro-%d", i+1))})
	}
	for i := 0; i < 2; i++ {
		o, err := origen.AbrirEnGrupo(g.cfg, g.cfg.Origenes[i].Nombre)
		if err != nil {
			t.Fatal(err)
		}
		fin := make(chan struct{})
		hecho := make(chan struct{})
		g.nodos[i], g.fines[i], g.hechos[i] = o, fin, hecho
		go protocolo.Servir(g.oyentes[i], o.CanalHandler())
		go func() {
			defer close(hecho)
			o.Sucesion(fin)
		}()
	}
	t.Cleanup(func() {
		for i := range g.nodos {
			g.matar(i)
		}
	})
	g.esperarPrimario(0)
	return g
}

// jerarquiaConSalto arma un origen falso, una intermedia de verdad y n
// bordes detrás de ella con salto_al_origen.
type jerarquiaConSalto struct {
	orig       *origenFalso
	intermedia *Borde
	oyeInter   *transporte.Oyente
	canalInter string
	bordes     []*Borde
	logs       string
	mu         sync.Mutex
	reloj      time.Time
}

func (j *jerarquiaConSalto) ahora() time.Time {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.reloj
}

func (j *jerarquiaConSalto) avanzar(d time.Duration) {
	j.mu.Lock()
	j.reloj = j.reloj.Add(d)
	j.mu.Unlock()
}

func montarJerarquiaConSalto(t *testing.T, n int, salto bool) *jerarquiaConSalto {
	t.Helper()
	j := &jerarquiaConSalto{orig: nuevoOrigen(), reloj: time.Date(2027, 1, 1, 13, 0, 0, 0, time.Local)}
	lo, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lo.Cerrar() })
	go protocolo.Servir(lo, j.orig)
	if j.oyeInter, err = transporte.Escuchar("127.0.0.1:0", 2*time.Second); err != nil {
		t.Fatal(err)
	}
	j.canalInter = j.oyeInter.Direccion()
	dir := t.TempDir()
	j.logs = filepath.Join(dir, "logs")
	registro.Configurar(j.logs)
	registro.Consola(nil)
	cfg := &config.Config{OrigenCanal: lo.Direccion(), Jerarquia: true, SaltoAlOrigen: salto,
		Intermedia: config.Intermedia{Nombre: "intermedia", Canal: j.canalInter},
		TTL:        30, StaleLimit: 60, Timeout: 1, VentanaPrimario: 5, Capacidad: 4096}
	j.intermedia = Nuevo("intermedia", cfg.ParaIntermedia())
	j.intermedia.ahora = j.ahora
	j.intermedia.azar = func(int) int { return 0 }
	go protocolo.Servir(j.oyeInter, j.intermedia.Canal())
	for i := 1; i <= n; i++ {
		b := Nuevo(fmt.Sprintf("borde-%d", i), cfg.ParaBorde())
		b.ahora = j.ahora
		b.azar = func(int) int { return 0 }
		j.bordes = append(j.bordes, b)
	}
	t.Cleanup(func() { j.oyeInter.Cerrar() })
	return j
}

// La intermedia deja de ser un punto único de fallo: si calla, el borde la
// aparta y pide él mismo al origen. Mientras está apartada no paga el
// intento. Cuando vuelve, la usa otra vez. Con n bordes.
func TestSaltoAlOrigenSiLaIntermediaCalla(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			j := montarJerarquiaConSalto(t, n, true)
			j.orig.poner("a.txt", []byte("uno"), 1)
			j.orig.poner("b.txt", []byte("dos"), 1)
			for i, b := range j.bordes {
				if e := b.Pedir(fmt.Sprintf("base-%d", i), "a.txt"); e.Resultado != protocolo.Miss {
					t.Fatalf("base: %+v", e)
				}
			}
			if j.orig.cuantos() != 1 {
				t.Fatalf("con la intermedia viva el origen recibe un solo GET, recibió %d", j.orig.cuantos())
			}
			j.oyeInter.Cerrar() // muere la intermedia

			for i, b := range j.bordes {
				nombre := fmt.Sprintf("borde-%d", i+1)
				pedido := fmt.Sprintf("salto-%d", i)
				if e := b.Pedir(pedido, "b.txt"); e.Resultado != protocolo.Miss || string(e.Bytes) != "dos" {
					t.Fatalf("%s con la intermedia caída: %+v", nombre, e)
				}
				h := historialDe(logDeNodo(t, &banco{logs: j.logs}, nombre), pedido)
				quiere(t, h, "nodo_caido destino=siguiente", "salta_al_origen recurso=b.txt causa=intermedia_no_responde", "guarda recurso=b.txt")

				// Dentro de la ventana el pedido siguiente salta sin pagar el intento.
				pedido = fmt.Sprintf("apartada-%d", i)
				if e := b.Pedir(pedido, "otro.txt"); e.Resultado != protocolo.FileDoesntExist {
					t.Fatalf("%s: %+v", nombre, e)
				}
				h = historialDe(logDeNodo(t, &banco{logs: j.logs}, nombre), pedido)
				quiere(t, h, "salta_al_origen recurso=otro.txt causa=intermedia_apartada")
				if strings.Contains(h, "nodo_caido") {
					t.Fatalf("%s volvió a probar la intermedia apartada:\n%s", nombre, h)
				}
			}

			// Vuelve la intermedia y pasa la ventana: el borde la usa otra vez.
			l, err := transporte.Escuchar(j.canalInter, 2*time.Second)
			if err != nil {
				t.Skipf("no se pudo reabrir %s: %v", j.canalInter, err)
			}
			t.Cleanup(func() { l.Cerrar() })
			go protocolo.Servir(l, j.intermedia.Canal())
			j.avanzar(31 * time.Second)
			antes := j.orig.cuantos()
			for i, b := range j.bordes {
				pedido := fmt.Sprintf("vuelta-%d", i)
				if e := b.Pedir(pedido, "a.txt"); e.Resultado != protocolo.Hit {
					t.Fatalf("borde-%d al volver la intermedia: %+v", i+1, e)
				}
				quiere(t, historialDe(logDeNodo(t, &banco{logs: j.logs}, fmt.Sprintf("borde-%d", i+1)), pedido), "intermedia_de_vuelta")
			}
			if got := j.orig.cuantos() - antes; got != 1 {
				t.Fatalf("de vuelta la intermedia, el origen tenía que recibir una sola revalidación y recibió %d", got)
			}
		})
	}
}

// Sin salto_al_origen sigue valiendo la decisión del 17 dic: si la
// intermedia calla, el borde no va al origen.
func TestSinSaltoLaIntermediaCaidaEsRechaza(t *testing.T) {
	j := montarJerarquiaConSalto(t, 2, false)
	j.orig.poner("a.txt", []byte("uno"), 1)
	j.oyeInter.Cerrar()
	if e := j.bordes[0].Pedir("p1", "a.txt"); e.Resultado != protocolo.Rechaza {
		t.Fatalf("sin salto_al_origen: %+v", e)
	}
	if j.orig.cuantos() != 0 {
		t.Fatal("sin salto_al_origen el borde fue al origen")
	}
}

// Un 503 rechaza de la intermedia es una respuesta, no un silencio: el
// borde no salta y aplica STALE_LIMIT con su copia.
func TestLaIntermediaQueRechazaNoDisparaElSalto(t *testing.T) {
	j := montarJerarquiaConSalto(t, 2, true)
	callarOrigen(t, j.orig)
	defer despertarOrigen(j.orig)
	if e := j.bordes[0].Pedir("p1", "a.txt"); e.Resultado != protocolo.Rechaza {
		t.Fatalf("la intermedia rechazó y el borde entregó: %+v", e)
	}
	h := historialDe(logDeNodo(t, &banco{logs: j.logs}, "borde-1"), "p1")
	quiere(t, h, "siguiente_rechaza")
	if strings.Contains(h, "salta_al_origen") {
		t.Fatalf("saltó con un rechaza:\n%s", h)
	}
}
