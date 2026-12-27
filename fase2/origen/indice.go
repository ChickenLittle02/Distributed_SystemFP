// Índice de recursos: la lista de archivos que existen, servida como un
// recurso más, `indice.txt`. Al ser un archivo normal pasa por la caché:
// hit, aviso de invalidación, respaldo y copia vieja si el origen calla.
//
// Lo escribe solo el primario. El respaldo lo recibe por la bitácora, como
// cualquier archivo. Trae solo nombres, así que cambia al crear o borrar un
// archivo y no al modificarlo.
//
// No hace: no lista versiones ni tamaños, y no mira la carpeta: un archivo
// copiado a mano entra cuando el origen lo conoce (su primer GET o el
// arranque).
package origen

import (
	"crypto/sha256"
	"os"
	"sort"
	"strings"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
)

// cuerpoIndice arma el texto: los nombres que existen, sin el índice,
// ordenados, uno por línea. O(n log n). Quien llama tiene el cerrojo.
func (o *Origen) cuerpoIndice() ([]byte, int) {
	var nombres []string
	for n, e := range o.est {
		if e.existe && n != protocolo.RecursoIndice {
			nombres = append(nombres, n)
		}
	}
	if len(nombres) == 0 {
		return []byte{}, 0
	}
	sort.Strings(nombres)
	return []byte(strings.Join(nombres, "\n") + "\n"), len(nombres)
}

// actualizarIndice reescribe indice.txt si cambió el conjunto de nombres.
// Quien llama tiene el cerrojo y es el primario.
//
// Entra: nada. Sale: la línea nueva de la bitácora, el cuerpo y true si el
// índice cambió; false si quedó igual o no se pudo escribir.
// Si el otro nodo no contesta: no aplica; avisar y replicar la línea le
// toca a quien llama.
func (o *Origen) actualizarIndice() (Linea, []byte, bool) {
	cuerpo, cuantos := o.cuerpoIndice()
	h := sha256.Sum256(cuerpo)
	e := o.est[protocolo.RecursoIndice]
	if e != nil && e.existe && e.hash == h {
		return Linea{}, nil, false
	}
	_ = os.MkdirAll(o.cfg.Contenido, 0o755)
	if err := os.WriteFile(o.ruta(protocolo.RecursoIndice), cuerpo, 0o644); err != nil {
		registro.Registrar(o.nombre, "indice", "no_persiste", registro.D("recurso", protocolo.RecursoIndice), registro.D("error", err.Error()))
		return Linea{}, nil, false
	}
	if e == nil {
		e = &estado{}
		o.est[protocolo.RecursoIndice] = e
	}
	e.version++
	e.hash, e.existe = h, true
	l, err := o.apuntar(protocolo.RecursoIndice)
	if err != nil {
		registro.Registrar(o.nombre, "indice", "no_persiste", registro.D("recurso", protocolo.RecursoIndice), registro.D("seq", l.Seq), registro.D("error", err.Error()))
	}
	registro.Registrar(o.nombre, "indice", "indice", registro.D("version", e.version), registro.D("nombres", cuantos), registro.D("seq", l.Seq))
	return l, cuerpo, true
}
