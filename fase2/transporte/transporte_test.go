// Pruebas del transporte: un envío y una respuesta, nodo_caido, timeout,
// corte a medias, IP literal y un mensaje mayor que 16 MiB. No reintentan.
package transporte_test

import (
	"errors"
	"sync/atomic"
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
