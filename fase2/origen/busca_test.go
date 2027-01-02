// Pruebas del 1 ene: el PUT espera a una réplica cuando alguna está viva,
// y si el origen no tiene un archivo lo busca en las réplicas. Donde el
// mecanismo atiende a varios, corren con n = 2, 3 y 4 orígenes.
package origen

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
)

func TestReplicaGuardo(t *testing.T) {
	casos := []struct {
		in   string
		want bool
	}{
		{"aplicado", true},
		{"duplicado", true},
		{"hueco", true},
		{"sin_respuesta", true},
		{"sin_respaldo", true},
		{"origen-2=aplicado,origen-3=sin_respuesta", true},
		{"origen-2=sin_respuesta,origen-3=sin_respuesta", true},
		{"origen-2=hueco,origen-3=sin_respuesta", true},
		{"origen-2=mandato_viejo,origen-3=sin_respuesta", false},
		{"raro", false},
	}
	for _, c := range casos {
		if got := replicaGuardo(c.in); got != c.want {
			t.Errorf("replicaGuardo(%q)=%v, quería %v", c.in, got, c.want)
		}
	}
}

// El primario perdió el nombre; la réplica todavía lo tiene. El GET lo
// recupera y lo sirve. Un nombre que nadie tiene sigue en 404.
func TestOrigenBuscaEnReplicaSiNoTieneElArchivo(t *testing.T) {
	p := montarPar(t, true)
	if r := p.put("a.txt", "uno"); r.StatusCode != 200 {
		t.Fatalf("PUT: %d", r.StatusCode)
	}
	p.esperarIguales()
	p.prim.quitarLocal("a.txt")

	g := getCanal(t, p.primCan, "a.txt", "")
	if g.Estado != 200 || string(g.Cuerpo) != "uno" || g.Cabeceras.Get(protocolo.CabVersion) != "1" {
		t.Fatalf("tenía que recuperar a.txt de la réplica: %d %q v=%s", g.Estado, g.Cuerpo, g.Cabeceras.Get(protocolo.CabVersion))
	}
	l := logs(t, p.base)
	if !strings.Contains(l, "busca_replica recurso=a.txt") || !strings.Contains(l, "recupera_de_replica recurso=a.txt") {
		t.Fatalf("faltó la búsqueda o la recuperación:\n%s", l)
	}

	g = getCanal(t, p.primCan, "nadie.txt", "")
	if g.Estado != 404 || g.Cabeceras.Get(protocolo.CabResultado) != protocolo.FileDoesntExist {
		t.Fatalf("nadie.txt: %d %s", g.Estado, g.Cabeceras.Get(protocolo.CabResultado))
	}
	if g.Cabeceras.Get(protocolo.CabVersion) != "" {
		t.Fatalf("un nombre que nadie tiene no lleva X-Version: %q", g.Cabeceras.Get(protocolo.CabVersion))
	}
}

// Un borrado que el primario recuerda no se resucita aunque la réplica
// todavía tenga el archivo (réplica apagada durante el DELETE).
func TestBorradoNoSeRecuperaDeReplicaAtrasada(t *testing.T) {
	p := montarPar(t, true)
	p.put("a.txt", "uno")
	p.esperarIguales()
	p.apagarRespaldo()
	if r := p.del("a.txt"); r.StatusCode != 200 {
		t.Fatalf("DELETE: %d", r.StatusCode)
	}
	p.levantarRespaldo(false) // la réplica sigue con a.txt
	g := getCanal(t, p.primCan, "a.txt", "")
	if g.Estado != 404 || g.Cabeceras.Get(protocolo.CabVersion) != "2" {
		t.Fatalf("el borrado tenía que mandar: %d v=%s cuerpo=%q", g.Estado, g.Cabeceras.Get(protocolo.CabVersion), g.Cuerpo)
	}
}

// DELETE de un nombre que el primario perdió y la réplica tiene: primero
// lo recupera y después lo borra.
func TestDeleteBuscaEnReplicaSiNoTieneElArchivo(t *testing.T) {
	p := montarPar(t, true)
	p.put("a.txt", "uno")
	p.esperarIguales()
	p.prim.quitarLocal("a.txt")
	if r := p.del("a.txt"); r.StatusCode != 200 {
		t.Fatalf("DELETE: %d", r.StatusCode)
	}
	g := getCanal(t, p.primCan, "a.txt", "")
	if g.Estado != 404 {
		t.Fatalf("después del DELETE: %d", g.Estado)
	}
}

// Con n orígenes, el escritor perdió el archivo y otro todavía lo tiene.
func TestGrupoBuscaEnReplicaSiElEscritorNoTieneElArchivo(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			g := montarGrupo(t, n, true)
			g.rondas()
			g.rondas()
			if r := g.put(0, "a.txt", "uno"); r.Estado != 200 {
				t.Fatalf("PUT: %d", r.Estado)
			}
			idx := make([]int, n)
			for i := 0; i < n; i++ {
				idx[i] = i
			}
			g.iguales(idx...)
			g.nodo(0).quitarLocal("a.txt")
			if n > 2 {
				g.nodo(1).quitarLocal("a.txt")
			}
			r := g.get(0, "a.txt")
			if r.Estado != 200 || string(r.Cuerpo) != "uno" {
				t.Fatalf("el escritor tenía que recuperar a.txt: %d %q\n%s", r.Estado, r.Cuerpo, g.historiales())
			}
			g.quiereLog(0, "recupera_de_replica recurso=a.txt")
			if r := g.get(0, "nadie.txt"); r.Estado != 404 {
				t.Fatalf("nadie.txt: %d", r.Estado)
			}
		})
	}
}

// El origen publicó con las réplicas apagadas, cayó, otra asumió, y al
// volver ofrece el archivo. Sin la oferta, igualarCon lo descartaría.
func TestVuelveYOfreceLoQueElEscritorNoTiene(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			g := montarGrupo(t, n, true)
			g.rondas()
			g.rondas()
			g.put(0, "queda.txt", "antes")
			idx := make([]int, n)
			for i := 0; i < n; i++ {
				idx[i] = i
			}
			g.iguales(idx...)

			for i := 1; i < n; i++ {
				g.apagar(i)
			}
			if r := g.put(0, "solo.txt", "perdido"); r.Estado != 200 {
				t.Fatalf("PUT con réplicas apagadas: %d", r.Estado)
			}
			g.apagar(0)
			for i := 1; i < n; i++ {
				g.reiniciar(i)
			}
			g.dir.caer("origen-1")
			g.rondas()
			g.pasar(ventana(g))
			g.rondas()
			g.quiereRol(1, RolPrimario)
			if r := g.get(1, "solo.txt"); r.Estado != 404 {
				t.Fatalf("antes de que vuelva, solo.txt no tenía que estar: %d", r.Estado)
			}

			g.reiniciar(0)
			g.rondas()
			g.rondas()
			g.quiereRol(0, RolRespaldo)
			g.quiereRol(1, RolPrimario)
			g.quiereLog(0, "ofrece recurso=solo.txt")
			g.quiereLog(1, "recupera_de_replica recurso=solo.txt")
			if r := g.get(1, "solo.txt"); r.Estado != 200 || string(r.Cuerpo) != "perdido" {
				t.Fatalf("el escritor no adoptó solo.txt: %d %q\n%s", r.Estado, r.Cuerpo, g.historiales())
			}
			vivos := []int{0}
			for i := 1; i < n; i++ {
				vivos = append(vivos, i)
			}
			g.iguales(vivos...)
		})
	}
}

// El nuevo escritor borró el archivo. El que vuelve todavía lo tiene:
// no se ofrece ni se adopta. El borrado manda.
func TestVuelveNoResucitaLoQueElEscritorBorro(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			g := montarGrupo(t, n, true)
			g.rondas()
			g.rondas()
			if r := g.put(0, "a.txt", "uno"); r.Estado != 200 {
				t.Fatalf("PUT: %d", r.Estado)
			}
			idx := make([]int, n)
			for i := 0; i < n; i++ {
				idx[i] = i
			}
			g.iguales(idx...)

			g.apagar(0)
			g.dir.caer("origen-1")
			g.rondas()
			g.pasar(ventana(g))
			g.rondas()
			g.quiereRol(1, RolPrimario)
			if r := g.delete(1, "a.txt"); r.Estado != 200 {
				t.Fatalf("DELETE en el nuevo escritor: %d", r.Estado)
			}
			if r := g.get(1, "a.txt"); r.Estado != 404 || r.Cabeceras.Get(protocolo.CabVersion) == "" {
				t.Fatalf("el escritor tenía que recordar el borrado: %d v=%s", r.Estado, r.Cabeceras.Get(protocolo.CabVersion))
			}

			g.reiniciar(0)
			g.rondas()
			g.rondas()
			g.quiereRol(0, RolRespaldo)
			g.quiereRol(1, RolPrimario)
			if r := g.get(1, "a.txt"); r.Estado != 404 {
				t.Fatalf("a.txt volvió después de la vuelta: %d %q\n%s", r.Estado, r.Cuerpo, g.historiales())
			}
			if r := g.get(0, "a.txt"); r.Estado != 404 {
				t.Fatalf("el que volvió sigue con a.txt: %d", r.Estado)
			}
			l := g.historiales()
			if strings.Contains(l, "recupera_de_replica recurso=a.txt") {
				t.Fatalf("el escritor resucitó a.txt:\n%s", l)
			}
		})
	}
}

// El archivo solo estaba en el origen caído. Al nuevo escritor le piden
// DELETE: nadie vivo lo tiene, se anota el borrado, y al volver no se
// resucita.
func TestDeleteSinCopiaVivaNoResucitaAlVolver(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			g := montarGrupo(t, n, true)
			g.rondas()
			g.rondas()
			for i := 1; i < n; i++ {
				g.apagar(i)
			}
			if r := g.put(0, "solo.txt", "x"); r.Estado != 200 {
				t.Fatalf("PUT: %d", r.Estado)
			}
			g.apagar(0)
			for i := 1; i < n; i++ {
				g.reiniciar(i)
			}
			g.dir.caer("origen-1")
			g.rondas()
			g.pasar(ventana(g))
			g.rondas()
			g.quiereRol(1, RolPrimario)
			if r := g.delete(1, "solo.txt"); r.Estado != 404 || r.Cabeceras.Get(protocolo.CabVersion) != "1" {
				t.Fatalf("DELETE sin copia viva: %d v=%s", r.Estado, r.Cabeceras.Get(protocolo.CabVersion))
			}
			g.quiereLog(1, "publica recurso=solo.txt version=1 metodo=DELETE", "causa=sin_copia_viva")

			g.reiniciar(0)
			g.rondas()
			g.rondas()
			g.quiereRol(0, RolRespaldo)
			g.quiereRol(1, RolPrimario)
			if r := g.get(1, "solo.txt"); r.Estado != 404 {
				t.Fatalf("solo.txt volvió después del DELETE: %d %q\n%s", r.Estado, r.Cuerpo, g.historiales())
			}
			if r := g.get(0, "solo.txt"); r.Estado != 404 {
				t.Fatalf("el que volvió sigue con solo.txt: %d", r.Estado)
			}
			l := g.historiales()
			if strings.Contains(l, "recupera_de_replica recurso=solo.txt") {
				t.Fatalf("el escritor resucitó solo.txt:\n%s", l)
			}
		})
	}
}

// El que volvió ya recibió el borrado. Si más tarde asume, el archivo
// sigue borrado: escanear no lo resucita.
func TestVuelveAsumeYElBorradoSigue(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			g := montarGrupo(t, n, true)
			g.rondas()
			g.rondas()
			for i := 1; i < n; i++ {
				g.apagar(i)
			}
			if r := g.put(0, "solo.txt", "x"); r.Estado != 200 {
				t.Fatalf("PUT: %d", r.Estado)
			}
			g.apagar(0)
			for i := 1; i < n; i++ {
				g.reiniciar(i)
			}
			g.dir.caer("origen-1")
			g.rondas()
			g.pasar(ventana(g))
			g.rondas()
			g.quiereRol(1, RolPrimario)
			if r := g.delete(1, "solo.txt"); r.Estado != 404 || r.Cabeceras.Get(protocolo.CabVersion) != "1" {
				t.Fatalf("DELETE sin copia viva: %d v=%s", r.Estado, r.Cabeceras.Get(protocolo.CabVersion))
			}

			g.reiniciar(0)
			g.rondas()
			g.rondas()
			g.quiereRol(0, RolRespaldo)
			if r := g.get(0, "solo.txt"); r.Estado != 404 {
				t.Fatalf("el que volvió sigue con solo.txt: %d", r.Estado)
			}

			g.apagar(1)
			g.dir.caer("origen-2")
			g.rondas()
			g.pasar(ventana(g))
			g.rondas()
			g.quiereRol(0, RolPrimario)
			if r := g.get(0, "solo.txt"); r.Estado != 404 {
				t.Fatalf("al asumir otra vez, solo.txt volvió: %d %q\n%s", r.Estado, r.Cuerpo, g.historiales())
			}
		})
	}
}

// El escritor cae, el nuevo modifica un archivo que ya existía, y el
// que vuelve copia esa versión. No es un archivo nuevo: es el mismo
// nombre, con el cuerpo y el número que dejó el escritor actual.
func TestVuelveYCopiaLaVersionQueElEscritorModifico(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			g := montarGrupo(t, n, true)
			g.rondas()
			g.rondas()
			if r := g.put(0, "cambia.txt", "uno"); r.Estado != 200 {
				t.Fatalf("PUT: %d", r.Estado)
			}
			idx := make([]int, n)
			for i := 0; i < n; i++ {
				idx[i] = i
			}
			g.iguales(idx...)

			g.apagar(0)
			g.dir.caer("origen-1")
			g.rondas()
			g.pasar(ventana(g))
			g.rondas()
			g.quiereRol(1, RolPrimario)
			if r := g.put(1, "cambia.txt", "dos"); r.Estado != 200 || r.Cabeceras.Get(protocolo.CabVersion) != "2" {
				t.Fatalf("PUT del nuevo escritor: %d v=%s", r.Estado, r.Cabeceras.Get(protocolo.CabVersion))
			}

			g.reiniciar(0)
			g.rondas()
			g.rondas()
			g.quiereRol(0, RolRespaldo)
			g.quiereRol(1, RolPrimario)
			g.quiereLog(0, "iguala con=origen-2")
			if r := g.get(0, "cambia.txt"); r.Estado != 200 || string(r.Cuerpo) != "dos" || r.Cabeceras.Get(protocolo.CabVersion) != "2" {
				t.Fatalf("el que volvió no copió la versión nueva: %d %q v=%s\n%s", r.Estado, r.Cuerpo, r.Cabeceras.Get(protocolo.CabVersion), g.historiales())
			}
			if r := g.get(1, "cambia.txt"); r.Estado != 200 || string(r.Cuerpo) != "dos" || r.Cabeceras.Get(protocolo.CabVersion) != "2" {
				t.Fatalf("el escritor perdió la modificación: %d %q v=%s", r.Estado, r.Cuerpo, r.Cabeceras.Get(protocolo.CabVersion))
			}
			vivos := []int{0}
			for i := 1; i < n; i++ {
				vivos = append(vivos, i)
			}
			g.iguales(vivos...)
		})
	}
}

// El que vuelve tiene una versión más alta que el escritor: las réplicas
// estaban apagadas cuando se modificó el archivo. Al volver, ofrece esa
// versión y el escritor la adopta. Sin la oferta, igualarCon dejaría la
// versión vieja del escritor.
func TestVuelveYOfreceVersionMasAlta(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			g := montarGrupo(t, n, true)
			g.rondas()
			g.rondas()
			if r := g.put(0, "alto.txt", "vieja"); r.Estado != 200 {
				t.Fatalf("PUT: %d", r.Estado)
			}
			idx := make([]int, n)
			for i := 0; i < n; i++ {
				idx[i] = i
			}
			g.iguales(idx...)

			for i := 1; i < n; i++ {
				g.apagar(i)
			}
			if r := g.put(0, "alto.txt", "nueva"); r.Estado != 200 || r.Cabeceras.Get(protocolo.CabVersion) != "2" {
				t.Fatalf("PUT con réplicas apagadas: %d v=%s", r.Estado, r.Cabeceras.Get(protocolo.CabVersion))
			}
			g.apagar(0)
			for i := 1; i < n; i++ {
				g.reiniciar(i)
			}
			g.dir.caer("origen-1")
			g.rondas()
			g.pasar(ventana(g))
			g.rondas()
			g.quiereRol(1, RolPrimario)
			if r := g.get(1, "alto.txt"); r.Estado != 200 || string(r.Cuerpo) != "vieja" || r.Cabeceras.Get(protocolo.CabVersion) != "1" {
				t.Fatalf("antes de que vuelva, el escritor tenía que seguir en la versión 1: %d %q v=%s", r.Estado, r.Cuerpo, r.Cabeceras.Get(protocolo.CabVersion))
			}

			g.reiniciar(0)
			g.rondas()
			g.rondas()
			g.quiereRol(0, RolRespaldo)
			g.quiereRol(1, RolPrimario)
			g.quiereLog(0, "ofrece recurso=alto.txt", "version=2")
			g.quiereLog(1, "recupera_de_replica recurso=alto.txt")
			if r := g.get(1, "alto.txt"); r.Estado != 200 || string(r.Cuerpo) != "nueva" || r.Cabeceras.Get(protocolo.CabVersion) != "2" {
				t.Fatalf("el escritor no adoptó la versión más alta: %d %q v=%s\n%s", r.Estado, r.Cuerpo, r.Cabeceras.Get(protocolo.CabVersion), g.historiales())
			}
			if r := g.get(0, "alto.txt"); r.Estado != 200 || string(r.Cuerpo) != "nueva" || r.Cabeceras.Get(protocolo.CabVersion) != "2" {
				t.Fatalf("el que volvió perdió su versión: %d %q v=%s", r.Estado, r.Cuerpo, r.Cabeceras.Get(protocolo.CabVersion))
			}
			vivos := []int{0}
			for i := 1; i < n; i++ {
				vivos = append(vivos, i)
			}
			g.iguales(vivos...)
		})
	}
}

// El GET con X-Solo-Local no busca: un primario sin el archivo contesta
// 404 aunque la réplica lo tenga.
func TestSoloLocalNoBuscaEnReplica(t *testing.T) {
	p := montarPar(t, true)
	p.put("a.txt", "uno")
	p.esperarIguales()
	p.prim.quitarLocal("a.txt")
	r, err := protocolo.Pedir(p.primCan, p.prim.cfg.Plazo(), http.MethodGet, "/a.txt",
		map[string]string{CabSoloLocal: "si"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Estado != 404 {
		t.Fatalf("X-Solo-Local tenía que dar 404: %d %q", r.Estado, r.Cuerpo)
	}
	if _, err := os.Stat(filepath.Join(p.base, "primario", "a.txt")); err == nil {
		t.Fatal("X-Solo-Local no tenía que recuperar el archivo")
	}
}
