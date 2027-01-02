// Pruebas abarcadoras del origen (decisión del 21 dic «Pruebas abarcadoras
// de origen, cliente e invalidación»; cierran las observaciones de Rubén en
// F2-S06, F2-S07, F2-S09, F2-S21, F2-S22 y F2-S23).
//
// Todo entra por el canal, con protocolo.Pedir sobre transporte, como lo
// hace un borde: ni httptest ni http.DefaultClient. Cada prueba corre con
// n = 2, 3 y 4 bordes a la vez y m = 4 pedidos cada uno.
//
// No levantan cmd/origen ni cmd/borde (eso es F2-J13), y los «bordes» son
// goroutines que piden y oyentes que contestan avisos.
package origen

import (
	"fmt"
	"net"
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
)

const mPedidos = 4 // el M de la entrega

// porCanal manda un pedido al canal del origen. No llama a t: se usa desde
// goroutines, que devuelven el error por un canal de Go.
func porCanal(dir, metodo, nombre, pedido, versionLocal string, cuerpo []byte) (*protocolo.Respuesta, error) {
	cab := map[string]string{protocolo.CabPedidoID: pedido, protocolo.CabVersionLocal: versionLocal}
	return protocolo.Pedir(dir, 2*time.Second, metodo, "/"+nombre, cab, cuerpo)
}

// debe es porCanal para el hilo de la prueba: un fallo de red la corta.
func debe(t *testing.T, dir, metodo, nombre, pedido, versionLocal string, cuerpo []byte) *protocolo.Respuesta {
	t.Helper()
	r, err := porCanal(dir, metodo, nombre, pedido, versionLocal, cuerpo)
	if err != nil {
		t.Fatalf("%s %s: %v", metodo, nombre, err)
	}
	return r
}

// montarCanal arma un primario con carpeta temporal, lo sirve por el canal
// y le pone esos canales como bordes. plazo es timeout_segundos.
func montarCanal(t *testing.T, plazo float64, canales ...string) (o *Origen, canal, dir string) {
	t.Helper()
	dir = t.TempDir()
	registro.Configurar(filepath.Join(dir, "logs"))
	registro.Consola(nil)
	cfg := &config.Config{Contenido: filepath.Join(dir, "contenido"), Timeout: plazo}
	for i, c := range canales {
		cfg.Bordes = append(cfg.Bordes, config.Borde{Nombre: fmt.Sprintf("borde-%d", i+1), Direccion: "x", Canal: c})
	}
	o = Nuevo(cfg)
	_, canal = escuchar(t, o.CanalHandler())
	return o, canal, dir
}

// bordeMudo acepta la conexión y no contesta nunca: el aviso es timeout.
func bordeMudo(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var abiertas []net.Conn
	t.Cleanup(func() {
		l.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range abiertas {
			c.Close()
		}
	})
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			abiertas = append(abiertas, c)
			mu.Unlock()
		}
	}()
	return l.Addr().String()
}

func historial(t *testing.T, dir, nodo string) string {
	t.Helper()
	b, _ := os.ReadFile(filepath.Join(dir, "logs", nodo+".log"))
	return string(b)
}

// lineaDe devuelve las líneas del historial con ese pedido_id.
func lineasDe(log, pedido string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, " pedido="+pedido+" ") {
			out = append(out, l)
		}
	}
	return out
}

// F2-S04, F2-S07, F2-S09 y F2-S21 por el canal. Cada borde pide su archivo,
// lo revalida, pide uno que no existe y pide uno que piden todos, m veces,
// mientras alguien publica otro nombre. Cada respuesta es la del pedido que
// la pidió, y cada pedido_id queda en el historial junto a su recurso.
func TestCanalVariosBordesRespuestaRevalidacionYMismoNombre(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			_, canal, dir := montarCanal(t, 1)
			for i := 0; i < n; i++ {
				debe(t, canal, http.MethodPut, fmt.Sprintf("f%d.txt", i), "pub", "", []byte(fmt.Sprintf("archivo-de-%d", i)))
			}
			debe(t, canal, http.MethodPut, "comun.txt", "pub", "", []byte("de-todos"))

			type esperado struct{ pedido, linea string }
			var mu sync.Mutex
			var quiero []esperado
			errs := make(chan string, 8*n*mPedidos)
			var wg sync.WaitGroup
			for i := 0; i < n; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					mio, cuerpoMio := fmt.Sprintf("f%d.txt", i), fmt.Sprintf("archivo-de-%d", i)
					for j := 0; j < mPedidos; j++ {
						id := fmt.Sprintf("b%d-%d", i, j)
						anotar := func(sufijo, linea string) {
							mu.Lock()
							quiero = append(quiero, esperado{id + sufijo, linea})
							mu.Unlock()
						}
						// Su archivo.
						r, err := porCanal(canal, http.MethodGet, mio, id+"-g", "", nil)
						if err != nil || r.Estado != 200 || string(r.Cuerpo) != cuerpoMio || r.Cabeceras.Get(protocolo.CabVersion) != "1" {
							errs <- fmt.Sprintf("%s GET: %v %+v", id, err, r)
							continue
						}
						anotar("-g", "responde recurso="+mio+" version=1")
						// Revalidación: misma versión, sin cuerpo, con X-Version.
						r, err = porCanal(canal, http.MethodGet, mio, id+"-r", "1", nil)
						if err != nil || r.Estado != 304 || len(r.Cuerpo) != 0 ||
							r.Cabeceras.Get(protocolo.CabVersion) != "1" || r.Cabeceras.Get(protocolo.CabMisma) != "si" {
							errs <- fmt.Sprintf("%s revalida: %v %+v", id, err, r)
						}
						anotar("-r", "responde recurso="+mio+" version=1 misma=si")
						// Un nombre que no existe.
						nada := fmt.Sprintf("nada-%d.txt", i)
						r, err = porCanal(canal, http.MethodGet, nada, id+"-n", "", nil)
						if err != nil || r.Estado != 404 || r.Cabeceras.Get(protocolo.CabResultado) != protocolo.FileDoesntExist ||
							r.Cabeceras.Get(protocolo.CabVersion) != "" {
							errs <- fmt.Sprintf("%s ausente: %v %+v", id, err, r)
						}
						anotar("-n", "responde recurso="+nada+" resultado="+protocolo.FileDoesntExist)
						// El mismo nombre que piden los demás a la vez.
						r, err = porCanal(canal, http.MethodGet, "comun.txt", id+"-c", "", nil)
						if err != nil || r.Estado != 200 || string(r.Cuerpo) != "de-todos" || r.Cabeceras.Get(protocolo.CabVersion) != "1" {
							errs <- fmt.Sprintf("%s mismo nombre: %v %+v", id, err, r)
						}
						anotar("-c", "responde recurso=comun.txt version=1")
					}
				}(i)
			}
			// En medio, se publica otro nombre: no mueve la versión de nadie.
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 1; j <= mPedidos; j++ {
					r, err := porCanal(canal, http.MethodPut, "otro.txt", fmt.Sprintf("pub-%d", j), "", []byte(fmt.Sprintf("otro-%d", j)))
					if err != nil || r.Estado != 200 || r.Cabeceras.Get(protocolo.CabVersion) != strconv.Itoa(j) {
						errs <- fmt.Sprintf("PUT otro.txt %d: %v %+v", j, err, r)
					}
				}
			}()
			wg.Wait()
			close(errs)
			for e := range errs {
				t.Error(e)
			}
			log := historial(t, dir, "origen")
			if len(quiero) != 4*n*mPedidos {
				t.Fatalf("pedidos hechos: %d, esperaba %d", len(quiero), 4*n*mPedidos)
			}
			for _, q := range quiero {
				ls := lineasDe(log, q.pedido)
				if len(ls) != 1 || !strings.HasSuffix(ls[0], " pedido="+q.pedido+" "+q.linea) {
					t.Fatalf("pedido %s: quería una línea %q, hay %q", q.pedido, q.linea, ls)
				}
			}
		})
	}
}

// F2-S07, lo que la prueba chica no miraba: tras un PUT del mismo contenido
// la versión vieja ya no revalida; tras un DELETE la revalidación es 404 con
// la versión del borrado. Y F2-S04: borrar lo que no existe deja su línea.
func TestCanalRevalidaTrasPutIgualYTrasDelete(t *testing.T) {
	_, canal, dir := montarCanal(t, 1)
	debe(t, canal, http.MethodPut, "a.txt", "p1", "", []byte("igual"))
	r := debe(t, canal, http.MethodGet, "a.txt", "g1", "1", nil)
	if r.Estado != 304 || r.Cabeceras.Get(protocolo.CabVersion) != "1" || r.Cabeceras.Get(protocolo.CabMisma) != "si" {
		t.Fatalf("misma versión: %+v", r)
	}
	debe(t, canal, http.MethodPut, "a.txt", "p2", "", []byte("igual"))
	r = debe(t, canal, http.MethodGet, "a.txt", "g2", "1", nil)
	if r.Estado != 200 || string(r.Cuerpo) != "igual" || r.Cabeceras.Get(protocolo.CabVersion) != "2" || r.Cabeceras.Get(protocolo.CabMisma) != "no" {
		t.Fatalf("tras PUT del mismo contenido: %+v", r)
	}
	r = debe(t, canal, http.MethodDelete, "a.txt", "d1", "", nil)
	if r.Estado != 200 || r.Cabeceras.Get(protocolo.CabVersion) != "3" {
		t.Fatalf("DELETE: %+v", r)
	}
	r = debe(t, canal, http.MethodGet, "a.txt", "g3", "2", nil)
	if r.Estado != 404 || r.Cabeceras.Get(protocolo.CabVersion) != "3" || r.Cabeceras.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
		t.Fatalf("revalidar tras DELETE: %+v", r)
	}
	// Borrar otra vez lo ya borrado: 404 y una línea. No cambia nada.
	r = debe(t, canal, http.MethodDelete, "a.txt", "d2", "", nil)
	if r.Estado != 404 || r.Cabeceras.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
		t.Fatalf("DELETE de a.txt ya borrado: %+v", r)
	}
	ls := lineasDe(historial(t, dir, "origen"), "d2")
	quiero := "responde recurso=a.txt resultado=" + protocolo.FileDoesntExist + " metodo=DELETE"
	if len(ls) != 1 || !strings.HasSuffix(ls[0], quiero) {
		t.Fatalf("DELETE de a.txt ya borrado: quería %q, hay %q", quiero, ls)
	}
	// Borrar lo que nunca existió: 404, y el borrado queda anotado para
	// que una réplica que vuelva no lo resucite.
	r = debe(t, canal, http.MethodDelete, "jamas.txt", "d3", "", nil)
	if r.Estado != 404 || r.Cabeceras.Get(protocolo.CabResultado) != protocolo.FileDoesntExist || r.Cabeceras.Get(protocolo.CabVersion) != "1" {
		t.Fatalf("DELETE de jamas.txt: %+v", r)
	}
	r = debe(t, canal, http.MethodGet, "jamas.txt", "g4", "", nil)
	if r.Estado != 404 || r.Cabeceras.Get(protocolo.CabVersion) != "1" {
		t.Fatalf("GET de jamas.txt tras el DELETE: %+v", r)
	}
}

// F2-S06 y F2-S09: la lista entera, con pedidos en vuelo. n bordes aplican
// el aviso; además uno lo recibe y no lo aplica (202), uno acepta y no
// contesta (timeout) y uno no está (nodo_caido). Cada uno queda fuera de
// bordes= con su causa, y la publicación tarda un plazo, no varios.
func TestInvalidacionListaEnteraConTimeout(t *testing.T) {
	const plazo = 0.4
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			var buenos []*bordeFalso
			var canales, nombres []string
			for i := 0; i < n; i++ {
				b := nuevoBordeFalso(t, 200)
				buenos = append(buenos, b)
				canales = append(canales, b.dir)
				nombres = append(nombres, fmt.Sprintf("borde-%d", i+1))
			}
			pierde := nuevoBordeFalso(t, 202)
			canales = append(canales, pierde.dir, bordeMudo(t), dirMuerta(t))
			perdido, mudo, caido := fmt.Sprintf("borde-%d", n+1), fmt.Sprintf("borde-%d", n+2), fmt.Sprintf("borde-%d", n+3)
			_, canal, dir := montarCanal(t, plazo, canales...)

			// Los n bordes piden mientras se publica y se borra. Lo que
			// reciben es el archivo entero con su versión, o que no existe.
			errs := make(chan string, n*mPedidos)
			parar := make(chan struct{})
			var wg sync.WaitGroup
			for i := 0; i < n; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					for j := 0; ; j++ {
						select {
						case <-parar:
							if j >= mPedidos {
								return
							}
						default:
						}
						r, err := porCanal(canal, http.MethodGet, "n.txt", fmt.Sprintf("l%d-%d", i, j), "", nil)
						switch {
						case err != nil:
							errs <- err.Error()
							return
						case r.Estado == 200 && string(r.Cuerpo) == "nuevo" && r.Cabeceras.Get(protocolo.CabVersion) == "1":
						case r.Estado == 404 && len(r.Cuerpo) == 0:
						default:
							errs <- fmt.Sprintf("lector %d: %d v=%s %q", i, r.Estado, r.Cabeceras.Get(protocolo.CabVersion), r.Cuerpo)
							return
						}
						time.Sleep(5 * time.Millisecond)
					}
				}(i)
			}

			tope := time.Duration(2 * plazo * float64(time.Second)) // dos avisos seguidos: n.txt e indice.txt
			for _, paso := range []struct {
				metodo, pedido, version, marca string
				cuerpo                         []byte
			}{
				{http.MethodPut, "pub", "1", "", []byte("nuevo")},
				{http.MethodDelete, "bor", "2", protocolo.FileDoesntExist, nil},
			} {
				antes := time.Now()
				r := debe(t, canal, paso.metodo, "n.txt", paso.pedido, "", paso.cuerpo)
				if tardo := time.Since(antes); tardo > tope+300*time.Millisecond {
					t.Fatalf("%s tardó %v: más de un intento por destino (tope %v)", paso.metodo, tardo, tope)
				}
				if r.Estado != 200 || r.Cabeceras.Get(protocolo.CabBordes) != strings.Join(nombres, ",") {
					t.Fatalf("%s: %d avisados=%q", paso.metodo, r.Estado, r.Cabeceras.Get(protocolo.CabBordes))
				}
				log := historial(t, dir, "origen")
				for _, quiero := range []string{
					"pedido=" + paso.pedido + " timeout destino=" + mudo,
					"pedido=" + paso.pedido + " nodo_caido destino=" + caido,
					"pedido=" + paso.pedido + " invalidar recurso=n.txt version=" + paso.version +
						" bordes=" + strings.Join(nombres, ",") + " perdido=" + perdido + " sin_respuesta=" + mudo + "," + caido,
				} {
					if !strings.Contains(log, quiero) {
						t.Fatalf("falta %q en:\n%s", quiero, log)
					}
				}
				aviso := "/_invalidar/n.txt v=" + paso.version + " " + paso.marca
				for i, b := range append(buenos, pierde) {
					resto, _ := separarIndice(b.recibidos())
					if len(resto) == 0 || resto[len(resto)-1] != aviso {
						t.Fatalf("borde %d: quería %q al final de %q", i+1, aviso, resto)
					}
				}
			}
			close(parar)
			wg.Wait()
			close(errs)
			for e := range errs {
				t.Error(e)
			}
		})
	}
}

// F2-S06, observación 3: si no se puede guardar el estado, el archivo y la
// versión ya cambiaron. El aviso sale igual y quien publica recibe 500.
func TestSiElEstadoNoSeGuardaElAvisoSaleIgual(t *testing.T) {
	b := nuevoBordeFalso(t, 200)
	_, canal, dir := montarCanal(t, 1, b.dir)
	debe(t, canal, http.MethodPut, "a.txt", "p1", "", []byte("uno"))
	// Una carpeta con el nombre del temporal hace fallar persistir.
	if err := os.Mkdir(filepath.Join(dir, "contenido", ".estado.json.tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := debe(t, canal, http.MethodPut, "a.txt", "p2", "", []byte("dos"))
	if r.Estado != 500 || r.Cabeceras.Get(protocolo.CabVersion) != "2" || r.Cabeceras.Get(protocolo.CabBordes) != "borde-1" {
		t.Fatalf("PUT sin poder guardar: %d v=%s avisados=%q", r.Estado, r.Cabeceras.Get(protocolo.CabVersion), r.Cabeceras.Get(protocolo.CabBordes))
	}
	resto, _ := separarIndice(b.recibidos())
	if len(resto) != 2 || resto[1] != "/_invalidar/a.txt v=2 " {
		t.Fatalf("avisos: %q", resto)
	}
	if log := historial(t, dir, "origen"); !strings.Contains(log, "pedido=p2 no_persiste recurso=a.txt") {
		t.Fatalf("falta no_persiste en:\n%s", log)
	}
	if g := debe(t, canal, http.MethodGet, "a.txt", "g", "", nil); string(g.Cuerpo) != "dos" || g.Cabeceras.Get(protocolo.CabVersion) != "2" {
		t.Fatalf("GET después: %+v", g)
	}
}

// F2-S22 y F2-S23 con lectores: n publicadores hacen m cambios cada uno en
// el primario mientras n bordes le leen. El respaldo recibe todas las
// líneas, contesta el GET con el contrato del primario y no publica, tampoco
// por el canal.
func TestPrimarioYRespaldoConLectoresALaVez(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			p := montarPar(t, true)
			errs := make(chan string, 4*n*mPedidos)
			var wg sync.WaitGroup
			for i := 0; i < n; i++ {
				wg.Add(2)
				go func(i int) { // publicador i
					defer wg.Done()
					for j := 1; j <= mPedidos; j++ {
						r, err := porCanal(p.primCan, http.MethodPut, fmt.Sprintf("p%d.txt", i), fmt.Sprintf("pub%d-%d", i, j), "", []byte(fmt.Sprintf("p%d-v%d", i, j)))
						if err != nil || r.Estado != 200 || r.Cabeceras.Get(protocolo.CabVersion) != strconv.Itoa(j) {
							errs <- fmt.Sprintf("PUT p%d v%d: %v %+v", i, j, err, r)
						}
					}
				}(i)
				go func(i int) { // borde i, leyendo lo que publica el i
					defer wg.Done()
					for j := 0; j < mPedidos; j++ {
						r, err := porCanal(p.primCan, http.MethodGet, fmt.Sprintf("p%d.txt", i), fmt.Sprintf("lee%d-%d", i, j), "", nil)
						if err != nil {
							errs <- err.Error()
							continue
						}
						v := r.Cabeceras.Get(protocolo.CabVersion)
						if r.Estado == 200 && string(r.Cuerpo) != fmt.Sprintf("p%d-v%s", i, v) {
							errs <- fmt.Sprintf("lector %d: versión %s con cuerpo %q", i, v, r.Cuerpo)
						}
					}
				}(i)
			}
			wg.Wait()
			close(errs)
			for e := range errs {
				t.Error(e)
			}
			p.esperarIguales()

			ultima := strconv.Itoa(mPedidos)
			for i := 0; i < n; i++ {
				nombre := fmt.Sprintf("p%d.txt", i)
				r := debe(t, p.respCan, http.MethodGet, nombre, "rv", ultima, nil)
				if r.Estado != 304 || len(r.Cuerpo) != 0 || r.Cabeceras.Get(protocolo.CabVersion) != ultima || r.Cabeceras.Get(protocolo.CabMisma) != "si" {
					t.Fatalf("respaldo, misma versión de %s: %+v", nombre, r)
				}
				r = debe(t, p.respCan, http.MethodGet, nombre, "rv", "1", nil)
				if r.Estado != 200 || string(r.Cuerpo) != fmt.Sprintf("p%d-v%s", i, ultima) || r.Cabeceras.Get(protocolo.CabMisma) != "no" {
					t.Fatalf("respaldo, versión vieja de %s: %+v", nombre, r)
				}
			}
			// Un nombre que nunca existió: 404 sin X-Version («no lo conozco»).
			r := debe(t, p.respCan, http.MethodGet, "jamas.txt", "rn", "", nil)
			if r.Estado != 404 || r.Cabeceras.Get(protocolo.CabVersion) != "" {
				t.Fatalf("respaldo, nombre que nunca existió: %+v", r)
			}
			// El respaldo no publica, tampoco por el canal.
			for _, metodo := range []string{http.MethodPut, http.MethodDelete} {
				r := debe(t, p.respCan, metodo, "p0.txt", "rp", "", []byte("x"))
				if r.Estado != 403 || r.Cabeceras.Get(protocolo.CabResultado) != protocolo.Rechaza {
					t.Fatalf("%s al respaldo por el canal: %+v", metodo, r)
				}
			}
			if f, _ := foto(p.resp); !strings.Contains(f, "p0.txt v"+ultima+" true") {
				t.Fatalf("el respaldo cambió p0.txt:\n%s", f)
			}
		})
	}
}
