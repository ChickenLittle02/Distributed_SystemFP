// Package registro es el historial compartido de la fase 2 (F2-S01).
//
// Responsabilidad: la única función que escribe líneas de operación, con el
// formato del README («Registro de operaciones»): hora, nodo, pedido=<id>,
// operación y pares clave=valor en el orden en que se pasan. Cada línea va a
// <logs>/<nodo>.log y a la consola del proceso.
//
// No hace: no decide hit, miss ni invalidación, no abre sockets y no guarda
// el contenido de los archivos. Nadie más escribe en logs/.
package registro

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Dato es un par clave=valor de la línea.
//
// Entra: no aplica; lo arma D.
// Sale: Clave y Valor, en el orden en que se pasan a Registrar.
// Si el otro nodo no contesta: no aplica; este tipo no habla con nadie.
type Dato struct {
	Clave string
	Valor any
}

// D arma un Dato: registro.D("recurso", "apunte.txt").
//
// Entra: la clave y el valor. Sale: el Dato.
// Si el otro nodo no contesta: no aplica.
func D(clave string, valor any) Dato { return Dato{clave, valor} }

var (
	mu      sync.Mutex
	carpeta = "logs"
	// consola es donde se repite cada línea; nil la silencia (pruebas).
	consola io.Writer = os.Stdout
	// quejas es donde se dice que una línea no llegó al .log.
	quejas io.Writer = os.Stderr
	fallos int
)

// Fallos dice cuántas líneas no se pudieron guardar en el .log desde que
// arrancó el proceso.
//
// Entra: nada. Sale: la cuenta.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func Fallos() int {
	mu.Lock()
	defer mu.Unlock()
	return fallos
}

// Configurar fija la carpeta del historial.
//
// Entra: la ruta (vacía no cambia nada). Sale: nada.
// Si el otro nodo no contesta: no aplica; aquí no se llama a nadie.
func Configurar(ruta string) {
	mu.Lock()
	defer mu.Unlock()
	if ruta != "" {
		carpeta = ruta
	}
}

// Consola cambia el destino de la copia en pantalla.
//
// Entra: el writer, o nil para apagarla. Sale: nada.
// Si el otro nodo no contesta: no aplica.
func Consola(w io.Writer) {
	mu.Lock()
	defer mu.Unlock()
	consola = w
}

// Registrar anota una operación.
//
// Entra: nodo, pedido_id, operación y los datos en orden.
// Sale: la línea escrita, sin salto de línea final.
// Si el otro nodo no contesta: no aplica, esta función no habla con nadie.
// Un cerrojo hace que las líneas de varias goroutines no se mezclen.
// Si el .log no se puede abrir o escribir, la línea sale igual por la
// consola, el fallo se dice por stderr («registro_fallo») y Fallos lo
// cuenta. El nodo sigue atendiendo.
func Registrar(nodo, pedidoID, operacion string, datos ...Dato) string {
	partes := []string{time.Now().Format("15:04:05.000"), nodo, "pedido=" + pedidoID, operacion}
	for _, d := range datos {
		partes = append(partes, fmt.Sprintf("%s=%v", d.Clave, d.Valor))
	}
	linea := strings.Join(partes, " ")

	mu.Lock()
	defer mu.Unlock()
	if err := escribir(filepath.Join(carpeta, nodo+".log"), linea); err != nil {
		fallos++
		if quejas != nil {
			_, _ = fmt.Fprintf(quejas, "registro_fallo nodo=%s error=%q linea=%q\n", nodo, err.Error(), linea)
		}
	}
	if consola != nil {
		_, _ = fmt.Fprintln(consola, linea)
	}
	return linea
}

// escribir agrega la línea al archivo y devuelve el primer error: crear la
// carpeta, abrir, escribir o cerrar.
func escribir(ruta, linea string) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(ruta, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(linea + "\n"); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
