// Pruebas de la lectura de la caché, GET /_copias (EXP-R03): dice cada
// copia con su estado y su puesto LRU, por el canal del borde y por el de
// la intermedia, y no es un pedido: no llama al origen, no mueve el orden,
// no cambia ningún estado y no escribe el historial.
package borde

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
)

func leerCopias(t *testing.T, canal string) Vista {
	t.Helper()
	r, err := protocolo.Pedir(canal, time.Second, http.MethodGet, RutaCopias, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Estado != http.StatusOK {
		t.Fatalf("GET %s: %d %s", RutaCopias, r.Estado, r.Cuerpo)
	}
	var v Vista
	if err := json.Unmarshal(r.Cuerpo, &v); err != nil {
		t.Fatalf("%v: %s", err, r.Cuerpo)
	}
	return v
}

func todoElHistorial(t *testing.T, carpeta string) string {
	t.Helper()
	archivos, _ := filepath.Glob(filepath.Join(carpeta, "*.log"))
	var s string
	for _, a := range archivos {
		datos, err := os.ReadFile(a)
		if err != nil {
			t.Fatal(err)
		}
		s += string(datos)
	}
	return s
}

func TestCopiasDiceCadaEstadoYNoEsUnPedido(t *testing.T) {
	b := montar(t, time.Second)
	b.borde.azar = func(int) int { return 0 }
	b.borde.capacidad = 100
	b.orig.poner("a.txt", []byte("AAAA"), 1)
	b.orig.poner("b.txt", []byte("BB"), 1)
	b.orig.poner("c.txt", []byte("CCCCCC"), 1)

	if v := leerCopias(t, b.canal); len(v.Copias) != 0 || v.Nodo != "borde-1" || v.Capacidad != 100 || v.Ocupados != 0 || v.Politica != "LRU" {
		t.Fatalf("caché vacía: %+v", v)
	}
	pedir(t, b.url+"/a.txt", "c1")
	pedir(t, b.url+"/b.txt", "c2")
	b.avanzar(20 * time.Second)
	pedir(t, b.url+"/c.txt", "c3")
	if r := avisar(t, b, "b.txt", "c4", "2", false); r.Estado != http.StatusOK {
		t.Fatalf("aviso: %d", r.Estado)
	}
	b.avanzar(15 * time.Second)
	if r, _ := pedir(t, b.url+"/no.txt", "c5"); r.Header.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
		t.Fatalf("no.txt: %s", r.Header.Get(protocolo.CabResultado))
	}

	antesLog, antesOrigen := todoElHistorial(t, b.logs), b.orig.cuantos()
	var v Vista
	for i := 0; i < 3; i++ {
		v = leerCopias(t, b.canal)
	}
	quiere := []CopiaVista{
		{Recurso: "a.txt", Version: 1, Bytes: 4, Estado: "obsoleta", VenceEn: -5, PuestoLR: 1},
		{Recurso: "b.txt", Version: 1, Bytes: 2, Estado: "invalidada", VenceEn: -5, PuestoLR: 2},
		{Recurso: "c.txt", Version: 1, Bytes: 6, Estado: "fresca", VenceEn: 15, PuestoLR: 3},
		{Recurso: "no.txt", Version: 0, Bytes: 0, Estado: "ausente", VenceEn: 10, PuestoLR: 4},
	}
	if len(v.Copias) != len(quiere) {
		t.Fatalf("copias: %+v", v.Copias)
	}
	for i, q := range quiere {
		g := v.Copias[i]
		if q.Estado != "ausente" {
			h := sha256.Sum256(map[string][]byte{"a.txt": []byte("AAAA"), "b.txt": []byte("BB"), "c.txt": []byte("CCCCCC")}[q.Recurso])
			q.Hash = hex.EncodeToString(h[:])
		}
		if g != q {
			t.Errorf("copia %d:\n tengo  %+v\n quiero %+v", i, g, q)
		}
	}
	if v.Ocupados != 12 {
		t.Errorf("ocupados: %d", v.Ocupados)
	}
	// No es un pedido: ni una línea más, ni una llamada más al origen.
	if todoElHistorial(t, b.logs) != antesLog {
		t.Error("la lectura escribió en el historial")
	}
	if b.orig.cuantos() != antesOrigen {
		t.Errorf("la lectura llamó al origen: %d → %d", antesOrigen, b.orig.cuantos())
	}
	// No movió nada: c.txt sigue siendo hit, y a.txt sigue primera en LRU.
	if r, _ := pedir(t, b.url+"/c.txt", "c6"); r.Header.Get(protocolo.CabResultado) != protocolo.Hit {
		t.Errorf("c.txt tras la lectura: %s", r.Header.Get(protocolo.CabResultado))
	}
	if v = leerCopias(t, b.canal); v.Copias[0].Recurso != "a.txt" || v.Copias[len(v.Copias)-1].Recurso != "c.txt" {
		t.Errorf("orden LRU tras el hit de c.txt: %+v", v.Copias)
	}

	// Solo GET, y solo por el canal.
	if r, err := protocolo.Pedir(b.canal, time.Second, http.MethodPost, RutaCopias, nil, nil); err != nil || r.Estado != http.StatusMethodNotAllowed {
		t.Errorf("POST %s: %v %v", RutaCopias, r, err)
	}
	if r, _ := pedir(t, b.url+RutaCopias, "c7"); r.StatusCode == http.StatusOK {
		t.Errorf("el puerto del lector no da la lectura: %d", r.StatusCode)
	}
}

func TestCopiasDeLaIntermediaYDeCadaBorde(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			j := montarJerarquia(t, n, time.Second, true)
			j.orig.poner("a.txt", []byte("hola"), 3)
			for i, url := range j.urls {
				if r, _ := pedir(t, url+"/a.txt", fmt.Sprintf("j%d", i)); r.Header.Get(protocolo.CabResultado) != protocolo.Miss {
					t.Fatalf("borde %d: %s", i, r.Header.Get(protocolo.CabResultado))
				}
			}
			v := leerCopias(t, j.canalInter)
			if len(v.Copias) != 1 || v.Copias[0].Recurso != "a.txt" || v.Copias[0].Version != 3 || v.Copias[0].Estado != "fresca" {
				t.Fatalf("intermedia: %+v", v)
			}
			nombres := map[string]bool{v.Nodo: true}
			for i, canal := range j.canales {
				v := leerCopias(t, canal)
				if len(v.Copias) != 1 || v.Copias[0].Version != 3 || v.Copias[0].Bytes != 4 || v.Copias[0].Estado != "fresca" {
					t.Fatalf("borde %d: %+v", i, v)
				}
				nombres[v.Nodo] = true
			}
			if len(nombres) != n+1 {
				t.Fatalf("cada nodo dice su nombre: %v", nombres)
			}
			if got := j.orig.cuantos(); got != 1 {
				t.Fatalf("el origen atendió %d pedidos; las lecturas no cuentan", got)
			}
		})
	}
}
