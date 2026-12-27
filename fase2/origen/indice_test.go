// Pruebas del índice de recursos (indice.txt).
package origen

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

func pedirIndice(t *testing.T, url string) (string, string) {
	t.Helper()
	r, cuerpo := peticion(t, http.MethodGet, url+"/"+protocolo.RecursoIndice, "", nil)
	if r.StatusCode != http.StatusOK {
		t.Fatalf("GET del índice: %d", r.StatusCode)
	}
	return cuerpo, r.Header.Get(protocolo.CabVersion)
}

// Con n archivos: la lista trae los n nombres ordenados. Crear y borrar
// suben su versión y avisan a los bordes; modificar no hace ninguna de las dos.
func TestIndiceSigueALosNombres(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			b := nuevoBordeFalso(t, http.StatusOK)
			_, srv, _ := montar(t, b.dir)
			var nombres []string
			for i := n; i >= 1; i-- { // al revés: el orden lo pone el índice
				nombre := fmt.Sprintf("apunte-%d.txt", i)
				nombres = append([]string{nombre}, nombres...)
				peticion(t, http.MethodPut, srv.URL+"/"+nombre, "v1", nil)
			}
			quiere := strings.Join(nombres, "\n") + "\n"
			if cuerpo, v := pedirIndice(t, srv.URL); cuerpo != quiere || v != fmt.Sprint(1+n) {
				t.Fatalf("tras crear %d: v=%s %q", n, v, cuerpo)
			}
			for m := 0; m < 4; m++ { // modificar no cambia la lista
				peticion(t, http.MethodPut, srv.URL+"/apunte-1.txt", fmt.Sprint("v", m+2), nil)
			}
			if cuerpo, v := pedirIndice(t, srv.URL); cuerpo != quiere || v != fmt.Sprint(1+n) {
				t.Fatalf("tras modificar: v=%s %q", v, cuerpo)
			}
			peticion(t, http.MethodDelete, srv.URL+"/apunte-1.txt", "", nil)
			quiere = strings.Join(nombres[1:], "\n") + "\n"
			if cuerpo, v := pedirIndice(t, srv.URL); cuerpo != quiere || v != fmt.Sprint(2+n) {
				t.Fatalf("tras borrar: v=%s %q", v, cuerpo)
			}
			resto, indice := separarIndice(b.recibidos())
			if len(indice) != n+1 || len(resto) != n+4+1 {
				t.Fatalf("avisos del índice: %d (se esperaban %d); de archivos: %d", len(indice), n+1, len(resto))
			}
		})
	}
}

// Sin archivos la lista existe y está vacía. Nadie puede publicarla ni borrarla.
func TestIndiceVacioYNombreReservado(t *testing.T) {
	b := nuevoBordeFalso(t, http.StatusOK)
	_, srv, dir := montar(t, b.dir)
	if cuerpo, v := pedirIndice(t, srv.URL); cuerpo != "" || v != "1" {
		t.Fatalf("origen vacío: v=%s %q", v, cuerpo)
	}
	for _, metodo := range []string{http.MethodPut, http.MethodDelete} {
		if r, _ := peticion(t, metodo, srv.URL+"/"+protocolo.RecursoIndice, "mi lista", nil); r.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s del índice: %d", metodo, r.StatusCode)
		}
	}
	if cuerpo, v := pedirIndice(t, srv.URL); cuerpo != "" || v != "1" || len(b.recibidos()) != 0 {
		t.Fatalf("el rechazo cambió algo: v=%s %q avisos=%v", v, cuerpo, b.recibidos())
	}
	if l := logs(t, dir); strings.Count(l, "rechaza_publicacion recurso=indice.txt") != 2 || !strings.Contains(l, "causa=nombre_reservado") {
		t.Fatalf("falta el rechazo en el historial:\n%s", l)
	}
}

// El respaldo tiene la misma lista y la misma versión que el primario, y la
// sirve sin él. No la genera: la recibe.
func TestIndiceLlegaAlRespaldo(t *testing.T) {
	p := montarPar(t, true)
	p.put("b.txt", "dos")
	p.put("a.txt", "uno")
	p.put("c.txt", "tres")
	p.del("b.txt")
	p.esperarIguales()
	cuerpo, v := pedirIndice(t, p.primHTTP.URL)
	p.primHTTP.Close()
	g := getCanal(t, p.respCan, protocolo.RecursoIndice, "")
	if cuerpo != "a.txt\nc.txt\n" || v != "5" || string(g.Cuerpo) != cuerpo || g.Cabeceras.Get(protocolo.CabVersion) != v {
		t.Fatalf("primario v=%s %q; respaldo v=%s %q", v, cuerpo, g.Cabeceras.Get(protocolo.CabVersion), g.Cuerpo)
	}
}

// Reiniciar no renumera el índice. Un archivo copiado a mano entra en el
// arranque siguiente.
func TestIndiceSobreviveAlReinicio(t *testing.T) {
	base := t.TempDir()
	registro.Configurar(filepath.Join(base, "logs"))
	registro.Consola(nil)
	cfg := &config.Config{Contenido: filepath.Join(base, "contenido"), Timeout: 1}
	version := func(o *Origen) (int, int, string) {
		o.mu.Lock()
		defer o.mu.Unlock()
		v, datos, _ := o.leer(protocolo.RecursoIndice)
		return v, o.seq, string(datos)
	}
	o := Nuevo(cfg)
	srvPut := func(nombre string) {
		o.mu.Lock()
		defer o.mu.Unlock()
		if err := os.WriteFile(o.ruta(nombre), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		o.leer(nombre)
		o.actualizarIndice()
	}
	srvPut("a.txt")
	srvPut("b.txt")
	v1, seq1, c1 := version(o)
	v2, seq2, c2 := version(Nuevo(cfg))
	if v1 != 3 || v2 != v1 || seq2 != seq1 || c1 != "a.txt\nb.txt\n" || c2 != c1 {
		t.Fatalf("antes v=%d seq=%d %q; después v=%d seq=%d %q", v1, seq1, c1, v2, seq2, c2)
	}
	if err := os.WriteFile(filepath.Join(cfg.Contenido, "c.txt"), []byte("a mano"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v, _, c := version(o); v != v1 || c != c1 {
		t.Fatalf("sin reiniciar no tenía que cambiar: v=%d %q", v, c)
	}
	if v, _, c := version(Nuevo(cfg)); v != v1+1 || c != "a.txt\nb.txt\nc.txt\n" {
		t.Fatalf("tras reiniciar con c.txt: v=%d %q", v, c)
	}
}
