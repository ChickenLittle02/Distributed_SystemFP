// Pruebas de RenovarPlazo y de IPLocalHacia (añadidas a transporte el 26
// dic). Arman un oyente en 127.0.0.1. No hablan HTTP ni con ningún nodo.
package transporte_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

// Quien atiende tarda más que su plazo en decidir. Sin renovar, su Enviar
// falla con timeout; renovando, la respuesta sale. Con n = 2, 3 y 4
// llamadores a la vez y m = 4 pedidos cada uno.
func TestRenovarPlazoDejaResponderTrasDecidirTarde(t *testing.T) {
	const plazo, decide, m = 150 * time.Millisecond, 250 * time.Millisecond, 4
	for _, renovar := range []bool{false, true} {
		for _, n := range []int{2, 3, 4} {
			t.Run(fmt.Sprintf("renovar=%t/n=%d", renovar, n), func(t *testing.T) {
				oyente, err := transporte.Escuchar("127.0.0.1:0", plazo)
				if err != nil {
					t.Fatal(err)
				}
				defer oyente.Cerrar()
				envios := make(chan error, n*m)
				go func() {
					for {
						c, err := oyente.Aceptar()
						if err != nil {
							return
						}
						go func() {
							defer c.Cerrar()
							if _, err := c.Recibir(); err != nil {
								envios <- err
								return
							}
							time.Sleep(decide)
							if renovar {
								c.RenovarPlazo()
							}
							envios <- c.Enviar([]byte("tarde"))
						}()
					}
				}()
				var wg sync.WaitGroup
				respuestas := make(chan string, n*m)
				for i := 0; i < n; i++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						for j := 0; j < m; j++ {
							c, err := transporte.Marcar(oyente.Direccion(), 2*time.Second)
							if err != nil {
								respuestas <- err.Error()
								continue
							}
							_ = c.Enviar([]byte("pregunta"))
							msg, _ := c.Recibir()
							respuestas <- string(msg)
							c.Cerrar()
						}
					}()
				}
				wg.Wait()
				for k := 0; k < n*m; k++ {
					err, resp := <-envios, <-respuestas
					var f *transporte.Fallo
					switch {
					case renovar && (err != nil || resp != "tarde"):
						t.Fatalf("renovando tenía que salir la respuesta: err=%v resp=%q", err, resp)
					case !renovar && (!errors.As(err, &f) || f.Clase != transporte.Timeout):
						t.Fatalf("sin renovar esperaba timeout al enviar, vino %v", err)
					}
				}
			})
		}
	}
}

// La IP con la que se sale hacia un destino local es esa misma IP; un
// nombre no se resuelve; y preguntar no manda nada al destino.
func TestIPLocalHacia(t *testing.T) {
	oyente, err := transporte.Escuchar("127.0.0.1:0", 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer oyente.Cerrar()
	llego := make(chan struct{}, 1)
	go func() {
		if c, err := oyente.Aceptar(); err == nil {
			c.Cerrar()
			llego <- struct{}{}
		}
	}()
	ip, err := transporte.IPLocalHacia(oyente.Direccion())
	if err != nil || ip != "127.0.0.1" {
		t.Fatalf("hacia 127.0.0.1 esperaba 127.0.0.1, vino %q %v", ip, err)
	}
	select {
	case <-llego:
		t.Fatal("IPLocalHacia abrió una conexión con el destino")
	case <-time.After(100 * time.Millisecond):
	}
	if _, err := transporte.IPLocalHacia("directorio-1:8111"); !errors.Is(err, transporte.ErrDireccion) {
		t.Fatalf("un nombre tenía que dar ErrDireccion, vino %v", err)
	}
}
