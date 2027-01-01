// Prueba del plan de arranque con directorios (26 dic): los directorios
// van primero, antes del origen y de los bordes, para que cada nodo
// encuentre a quién latir. Solo arma el plan: no lanza procesos.
package arranque

import (
	"testing"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
)

// Los directorios van primero: los demás los consultan al arrancar.
func TestPlanPoneLosDirectoriosPrimero(t *testing.T) {
	ruta := "../config.directorio.json"
	cfg, err := config.Cargar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	nodos, err := Plan(cfg, ruta)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodos) != 3+1+3+cfg.Clientes || nodos[0].Bin != "directorio" || nodos[2].Nombre != "directorio-3" || nodos[3].Bin != "origen" {
		t.Fatalf("plan: %+v", nodos)
	}
}
