// Pruebas de la configuración con directorios y con el DNS (26 dic): el
// JSON de ejemplo carga, el latido y la concesión salen de él, y los
// valores del DNS (nombre de la CDN, puerto del lector y bits de red)
// tienen su valor por defecto y su validación. No abren sockets.
package config

import (
	"testing"
	"time"
)

func TestConfiguracionDeEjemploConDirectorios(t *testing.T) {
	c, err := Cargar("../config.directorio.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Directorios) != 3 || c.CadaLatido() != 2*time.Second || c.Concesion() != 6*time.Second {
		t.Fatalf("directorios=%v latido=%s concesion=%s", c.Directorios, c.CadaLatido(), c.Concesion())
	}
	// Sin `respaldo` escrito, el cliente cuenta el segundo intento igual.
	if c.PlazoCliente() != 4500*time.Millisecond {
		t.Fatalf("plazo del cliente: %s", c.PlazoCliente())
	}
	c.Bordes = nil
	if err := c.Validar(); err != nil {
		t.Fatalf("con directorios los bordes no hacen falta: %v", err)
	}
	c.Directorios[0].Canal = "directorio-1:8111"
	if c.Validar() == nil {
		t.Fatal("la dirección de un directorio tiene que ser una IP literal")
	}
}

func TestConfiguracionDelDNS(t *testing.T) {
	c := &Config{Timeout: 2, Capacidad: 1, Expulsion: "LRU", Directorios: []Directorio{{Nombre: "d", Canal: "127.0.0.1:1", DNS: "127.0.0.1:53"}}}
	if err := c.Validar(); err != nil {
		t.Fatal(err)
	}
	if c.NombreCDN() != "cdn.ejemplo.com" || c.PuertoDelLector() != 80 || c.BitsDeRed() != 24 {
		t.Fatalf("%s %d %d", c.NombreCDN(), c.PuertoDelLector(), c.BitsDeRed())
	}
	for nombre, f := range map[string]func(*Config){
		"dns": func(c *Config) {
			c.Directorios = []Directorio{{Nombre: "d", Canal: "127.0.0.1:1", DNS: "localhost:53"}}
		},
		"puerto": func(c *Config) { c.PuertoLector = 70000 },
		"red":    func(c *Config) { c.RedBits = 33 },
	} {
		mala := *c
		f(&mala)
		if mala.Validar() == nil {
			t.Errorf("%s: tenía que fallar", nombre)
		}
	}
}
