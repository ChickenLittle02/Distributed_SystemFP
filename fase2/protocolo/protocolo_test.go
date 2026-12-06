package protocolo

import (
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

func servidor(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	o, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { o.Cerrar() })
	go Servir(o, h)
	return o.Direccion()
}

func TestIdaYVueltaConCuerpoYCabeceras(t *testing.T) {
	dir := servidor(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.Header().Set(CabVersion, "7")
		w.Header().Set(CabPedidoID, r.Header.Get(CabPedidoID))
		w.WriteHeader(201)
		w.Write(append([]byte(r.Method+" "+r.URL.Path+" "), b...))
	})
	r, err := Pedir(dir, time.Second, "PUT", "/a.txt", map[string]string{CabPedidoID: "abc"}, []byte("hola\x00mundo"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Estado != 201 || r.Cabeceras.Get(CabVersion) != "7" || r.Cabeceras.Get(CabPedidoID) != "abc" {
		t.Fatalf("respuesta: %+v", r)
	}
	if string(r.Cuerpo) != "PUT /a.txt hola\x00mundo" {
		t.Fatalf("cuerpo: %q", r.Cuerpo)
	}
}

func TestSinCuerpo304(t *testing.T) {
	dir := servidor(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(CabMisma, "si")
		w.WriteHeader(304)
	})
	r, err := Pedir(dir, time.Second, "GET", "/a.txt", map[string]string{CabVersionLocal: "3"}, nil)
	if err != nil || r.Estado != 304 || len(r.Cuerpo) != 0 || r.Cabeceras.Get(CabMisma) != "si" {
		t.Fatalf("304: %+v %v", r, err)
	}
}

func TestNodoCaidoNoReintenta(t *testing.T) {
	o, _ := transporte.Escuchar("127.0.0.1:0", time.Second)
	dir := o.Direccion()
	o.Cerrar()
	_, err := Pedir(dir, 2*time.Second, "GET", "/a", nil, nil)
	f, ok := err.(*transporte.Fallo)
	if !ok || f.Clase != transporte.NodoCaido {
		t.Fatalf("esperaba nodo_caido, vino %v", err)
	}
}
