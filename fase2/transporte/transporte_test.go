// Pruebas del transporte: un envío y una respuesta, nodo_caido, timeout,
// corte a medias, IP literal, un mensaje mayor que 16 MiB, un largo
// mayor que MaxMensaje y un Marcar cuyo plazo vence. No reintentan.
package transporte_test

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

func TestUnEnvioYUnaRespuesta(t *testing.T) {
	oyente := escuchar(t)
	defer oyente.Cerrar()
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		c, err := oyente.Aceptar()
		if err != nil {
			t.Error(err)
			return
		}
		defer c.Cerrar()
		msg, err := c.Recibir()
		if err != nil {
			t.Error(err)
			return
		}
		if string(msg) != "hola\x00borde" {
			t.Errorf("llegó %q", msg)
		}
		if err := c.Enviar([]byte("listo")); err != nil {
			t.Error(err)
		}
	}()

	c, err := transporte.Marcar(oyente.Direccion(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Cerrar()
	if err := c.Enviar([]byte("hola\x00borde")); err != nil {
		t.Fatal(err)
	}
	resp, err := c.Recibir()
	if err != nil {
		t.Fatal(err)
	}
	if string(resp) != "listo" {
		t.Fatalf("respuesta %q", resp)
	}
	<-hecho
}

func TestRechazadaEsNodoCaidoYNoReintenta(t *testing.T) {
	oyente := escuchar(t)
	dir := oyente.Direccion()
	oyente.Cerrar()

	inicio := time.Now()
	_, err := transporte.Marcar(dir, 2*time.Second)
	if time.Since(inicio) > 500*time.Millisecond {
		t.Fatalf("esperó %s: parece un reintento hasta el plazo", time.Since(inicio))
	}
	fallo := exigirFallo(t, err)
	if fallo.Clase != transporte.NodoCaido {
		t.Fatalf("clase %s, se esperaba nodo_caido", fallo.Clase)
	}
}

func TestSilencioEsTimeoutYUnSoloAceptar(t *testing.T) {
	oyente := escuchar(t)
	defer oyente.Cerrar()
	var aceptados atomic.Int32
	go func() {
		c, err := oyente.Aceptar()
		if err != nil {
			return
		}
		aceptados.Add(1)
		defer c.Cerrar()
		time.Sleep(time.Second)
	}()

	c, err := transporte.Marcar(oyente.Direccion(), 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Cerrar()
	_, err = c.Recibir()
	fallo := exigirFallo(t, err)
	if fallo.Clase != transporte.Timeout {
		t.Fatalf("clase %s, se esperaba timeout", fallo.Clase)
	}
	time.Sleep(50 * time.Millisecond)
	if n := aceptados.Load(); n != 1 {
		t.Fatalf("aceptó %d conexiones", n)
	}
}

func TestCortarNoReabre(t *testing.T) {
	oyente := escuchar(t)
	defer oyente.Cerrar()
	var aceptados atomic.Int32
	go func() {
		for {
			c, err := oyente.Aceptar()
			if err != nil {
				return
			}
			aceptados.Add(1)
			c.Cerrar()
		}
	}()
	c, err := transporte.Marcar(oyente.Direccion(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Cerrar()
	_, err = c.Recibir()
	fallo := exigirFallo(t, err)
	if fallo.Clase != transporte.NodoCaido {
		t.Fatalf("clase %s", fallo.Clase)
	}
	time.Sleep(50 * time.Millisecond)
	if n := aceptados.Load(); n != 1 {
		t.Fatalf("marcó %d veces", n)
	}
}

func TestMensajeMayorQue16MiBViajaEntero(t *testing.T) {
	oyente := escuchar(t)
	defer oyente.Cerrar()
	cuerpo := make([]byte, 17<<20)
	for i := range cuerpo {
		cuerpo[i] = byte(i)
	}
	cuerpo[0] = 0
	cuerpo[1] = 0xff
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		c, err := oyente.Aceptar()
		if err != nil {
			t.Error(err)
			return
		}
		defer c.Cerrar()
		msg, err := c.Recibir()
		if err != nil {
			t.Error(err)
			return
		}
		if len(msg) != len(cuerpo) || msg[0] != 0 || msg[1] != 0xff || msg[len(msg)-1] != cuerpo[len(cuerpo)-1] {
			t.Errorf("llegaron %d bytes, se esperaban %d", len(msg), len(cuerpo))
			return
		}
		if err := c.Enviar([]byte("listo")); err != nil {
			t.Error(err)
		}
	}()

	c, err := transporte.Marcar(oyente.Direccion(), 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Cerrar()
	if err := c.Enviar(cuerpo); err != nil {
		t.Fatal(err)
	}
	resp, err := c.Recibir()
	if err != nil {
		t.Fatal(err)
	}
	if string(resp) != "listo" {
		t.Fatalf("respuesta %q", resp)
	}
	<-hecho
}

func TestNoResuelveNombresNiPlazoCero(t *testing.T) {
	if _, err := transporte.Marcar("localhost:9", time.Second); !errors.Is(err, transporte.ErrDireccion) {
		t.Fatalf("localhost: %v", err)
	}
	if _, err := transporte.Marcar("127.0.0.1:9", 0); !errors.Is(err, transporte.ErrPlazo) {
		t.Fatalf("plazo 0: %v", err)
	}
}

// Recibir lee cuatro bytes de largo. Si ese largo pasa MaxMensaje,
// devuelve ErrGrande y no espera el cuerpo. El otro lado escribe esos
// cuatro bytes en claro: si pasaran por Enviar, Recibir leería el
// largo del marco y no el anuncio falso. n = 2, 3 y 4 conexiones a
// la vez: cada una anuncia el tope más uno.
func TestLargoMayorQueMaxMensajeEsErrGrande(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			var wg sync.WaitGroup
			for i := 0; i < n; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					c, err := ln.Accept()
					if err != nil {
						t.Error(err)
						return
					}
					defer c.Close()
					var hdr [4]byte
					binary.BigEndian.PutUint32(hdr[:], uint32(transporte.MaxMensaje)+1)
					if _, err := c.Write(hdr[:]); err != nil {
						t.Error(err)
					}
					time.Sleep(200 * time.Millisecond)
				}()
			}
			errs := make(chan error, n)
			for i := 0; i < n; i++ {
				go func() {
					c, err := transporte.Marcar(ln.Addr().String(), 2*time.Second)
					if err != nil {
						errs <- err
						return
					}
					defer c.Cerrar()
					_, err = c.Recibir()
					errs <- err
				}()
			}
			for i := 0; i < n; i++ {
				if err := <-errs; !errors.Is(err, transporte.ErrGrande) {
					t.Fatalf("Recibir: %v, se esperaba ErrGrande", err)
				}
			}
			wg.Wait()
		})
	}
}

// El plazo de Marcar cubre el Dial. Si nadie completa el saludo TCP,
// la llamada vuelve con timeout. Todo ocurre en 127.0.0.1: un oyente
// con cola de 1 que no acepta; se llena esa cola y el siguiente Dial
// espera. n = 2, 3 y 4 llamadas a la vez.
func TestMarcarSinAceptarEsTimeout(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			dir, cerrar := escucharColaCorta(t)
			defer cerrar()
			var llenas []net.Conn
			defer func() {
				for _, c := range llenas {
					c.Close()
				}
			}()
			lleno := false
			for i := 0; i < 32; i++ {
				c, err := net.DialTimeout("tcp", dir, 20*time.Millisecond)
				if err != nil {
					lleno = true
					break
				}
				llenas = append(llenas, c)
			}
			if !lleno {
				t.Fatal("la cola de aceptar no se llenó en 127.0.0.1")
			}
			inicio := time.Now()
			errs := make(chan error, n)
			for i := 0; i < n; i++ {
				go func() {
					_, err := transporte.Marcar(dir, 200*time.Millisecond)
					errs <- err
				}()
			}
			for i := 0; i < n; i++ {
				fallo := exigirFallo(t, <-errs)
				if fallo.Clase != transporte.Timeout {
					t.Fatalf("clase %s, se esperaba timeout", fallo.Clase)
				}
			}
			if time.Since(inicio) > 2*time.Second {
				t.Fatalf("Marcar tardó %s: el plazo de 200 ms no cortó el Dial", time.Since(inicio))
			}
		})
	}
}

// escucharColaCorta abre TCP en 127.0.0.1 con cola de aceptar 1 y no
// acepta. El puerto lo elige el sistema. Quien llama cierra el fd.
func escucharColaCorta(t *testing.T) (string, func()) {
	t.Helper()
	// CloseOnExec aparte: SOCK_CLOEXEC solo existe en Linux y en macOS no compila.
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	syscall.CloseOnExec(fd)
	cerrar := func() { _ = syscall.Close(fd) }
	if err := syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); err != nil {
		cerrar()
		t.Fatal(err)
	}
	if err := syscall.Bind(fd, &syscall.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}}); err != nil {
		cerrar()
		t.Fatal(err)
	}
	if err := syscall.Listen(fd, 1); err != nil {
		cerrar()
		t.Fatal(err)
	}
	sa, err := syscall.Getsockname(fd)
	if err != nil {
		cerrar()
		t.Fatal(err)
	}
	port := sa.(*syscall.SockaddrInet4).Port
	return fmt.Sprintf("127.0.0.1:%d", port), cerrar
}

func escuchar(t *testing.T) *transporte.Oyente {
	t.Helper()
	o, err := transporte.Escuchar("127.0.0.1:0", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func exigirFallo(t *testing.T, err error) *transporte.Fallo {
	t.Helper()
	var fallo *transporte.Fallo
	if !errors.As(err, &fallo) {
		t.Fatalf("no es Fallo: %v", err)
	}
	return fallo
}
