// Prueba del cliente con la lista viva (26 dic): si se le da una función
// que devuelve los bordes vivos, pide a esos y no a los de la
// configuración, y deja de pedir a uno que salió de la lista. Los bordes
// son servidores de prueba.
package cliente

import (
	"testing"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo"
)

// El cliente elige en cada pedido entre los bordes vivos, no entre los de la
// configuración. Sin ninguno, rechaza.
func TestClienteSigueALosBordesVivos(t *testing.T) {
	escrito, n := borde(t, sirve(protocolo.Hit))
	nuevo, _ := borde(t, sirve(protocolo.Miss))
	c, _ := armar(t, escrito)
	var vivos []config.Borde
	c.SeguirBordes(func() []config.Borde { return vivos })
	if r := c.Pedir("a.txt", "v1"); r.Resultado != protocolo.Rechaza || *n != 0 {
		t.Fatalf("sin vivos: %s, %d pedidos al escrito", r.Resultado, *n)
	}
	vivos = []config.Borde{{Nombre: "borde-9", Direccion: nuevo}}
	if r := c.Pedir("a.txt", "v2"); r.Resultado != protocolo.Miss || r.Fuente != "borde-9" {
		t.Fatalf("con borde-9: %s de %s", r.Resultado, r.Fuente)
	}
}
