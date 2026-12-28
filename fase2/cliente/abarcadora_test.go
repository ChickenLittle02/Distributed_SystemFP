// Prueba abarcadora del cliente (F2-S08; decisión del 21 dic «Pruebas
// abarcadoras de origen, cliente e invalidación»): el origen real, tres
// bordes reales (fase2/borde, con su GET hacia arriba por transporte) y n
// clientes a la vez, con m = 4 pedidos cada uno y un borde apagado.
//
// No levanta procesos (eso es F2-J13) y no usa bordes falsos: las pruebas
// de un solo contrato siguen en cliente_test.go.
package cliente

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	nodoborde "github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Tres bordes y el primero apagado. Cada cliente pide los cuatro archivos.
// El primer pedido de cada cliente choca con borde-1 y lo resuelve borde-2;
// los tres siguientes ya no tocan a borde-1 (el selector recuerda). Todos
// reciben su archivo, y el origen ve un GET por archivo: los demás son hit
// o esperan la misma bajada. El cliente no tiene la dirección del origen.
func TestTresBordesUnoCaidoVariosClientes(t *testing.T) {
	const m = 4
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			dir := t.TempDir()
			registro.Configurar(filepath.Join(dir, "logs"))
			registro.Consola(nil)
			contenido := filepath.Join(dir, "contenido")
			os.MkdirAll(contenido, 0o755)
			for i := 0; i < m; i++ {
				os.WriteFile(filepath.Join(contenido, fmt.Sprintf("a%d.txt", i)), []byte(fmt.Sprintf("archivo-%d", i)), 0o644)
			}

			cfg := &config.Config{
				Contenido: contenido, Timeout: 1, TTL: 30, StaleLimit: 60, TTLAusencia: 10,
				Capacidad: 1 << 20, Expulsion: "LRU", EvitarBorde: 10,
			}
			// El origen, por el canal.
			o := origen.Nuevo(cfg)
			lo, err := transporte.Escuchar("127.0.0.1:0", cfg.Plazo())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { lo.Cerrar() })
			go protocolo.Servir(lo, o.CanalHandler())
			cfg.OrigenCanal, cfg.Siguiente = lo.Direccion(), lo.Direccion()

			// Tres bordes reales; cada uno atiende al lector por net/http.
			var servidores []*httptest.Server
			for i := 1; i <= 3; i++ {
				nombre := fmt.Sprintf("borde-%d", i)
				nodo := nodoborde.Nuevo(nombre, cfg.ParaBorde())
				s := httptest.NewServer(nodo.Handler())
				t.Cleanup(s.Close)
				servidores = append(servidores, s)
				cfg.Bordes = append(cfg.Bordes, config.Borde{Nombre: nombre, Direccion: strings.TrimPrefix(s.URL, "http://"), Canal: "127.0.0.1:1"})
			}
			servidores[0].Close() // borde-1 apagado

			errs := make(chan string, n*m)
			var wg sync.WaitGroup
			for c := 1; c <= n; c++ {
				wg.Add(1)
				go func(c int) {
					defer wg.Done()
					cli := Nuevo(fmt.Sprintf("cliente-%d", c), cfg)
					for j := 0; j < m; j++ {
						recurso := fmt.Sprintf("a%d.txt", (c+j)%m)
						r := cli.Pedir(recurso, fmt.Sprintf("c%d-%d", c, j))
						if string(r.Contenido) != fmt.Sprintf("archivo-%d", (c+j)%m) || r.Fuente != "borde-2" || r.Version != "1" ||
							(r.Resultado != protocolo.Hit && r.Resultado != protocolo.Miss) {
							errs <- fmt.Sprintf("cliente-%d pedido %d: %q de %s resultado=%s v=%s", c, j, r.Contenido, r.Fuente, r.Resultado, r.Version)
						}
					}
				}(c)
			}
			wg.Wait()
			close(errs)
			for e := range errs {
				t.Error(e)
			}

			leerLog := func(nodo string) string {
				b, _ := os.ReadFile(filepath.Join(dir, "logs", nodo+".log"))
				return string(b)
			}
			for c := 1; c <= n; c++ {
				log := leerLog(fmt.Sprintf("cliente-%d", c))
				// El selector recuerda: borde-1 se prueba una vez, no cuatro.
				if k := strings.Count(log, " nodo_caido destino=borde-1"); k != 1 {
					t.Fatalf("cliente-%d probó borde-1 caído %d veces, quería 1:\n%s", c, k, log)
				}
				if k := strings.Count(log, " solicitud "); k != m+1 {
					t.Fatalf("cliente-%d: %d líneas solicitud, quería %d", c, k, m+1)
				}
				if k := strings.Count(log, " respuesta "); k != m || strings.Count(log, "fuente=borde-2") != 2*m {
					t.Fatalf("cliente-%d: respuestas mal anotadas:\n%s", c, log)
				}
				if strings.Contains(log, "origen") {
					t.Fatalf("cliente-%d nombra al origen:\n%s", c, log)
				}
			}
			// El origen ve un GET por archivo y ninguno de borde-3 ni de un cliente.
			logO := leerLog("origen")
			if k := strings.Count(logO, " responde "); k != m {
				t.Fatalf("el origen respondió %d veces, quería %d (una por archivo):\n%s", k, m, logO)
			}
			if leerLog("borde-1") != "" || strings.Contains(leerLog("borde-3"), " pide_origen ") {
				t.Fatalf("borde-1 o borde-3 atendieron un pedido")
			}
		})
	}
}
