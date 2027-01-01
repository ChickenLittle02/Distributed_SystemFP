// Pruebas de la configuración del respaldo (F2-S22) y de que ninguna
// dirección es un nombre (F2-S08). No abren sockets ni arrancan procesos.
package config

import "testing"

// El JSON de la entrega con respaldo carga, y el proceso del respaldo usa
// su propia carpeta.
func TestConfiguracionDeEjemploConRespaldo(t *testing.T) {
	c, err := Cargar("../config.respaldo.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := c.ParaRespaldo()
	if err != nil {
		t.Fatal(err)
	}
	if r.Contenido != "contenido-respaldo" || c.Contenido != "contenido" || r.Respaldo != "127.0.0.1:8110" {
		t.Fatalf("contenido del respaldo %q, del primario %q, canal %q", r.Contenido, c.Contenido, r.Respaldo)
	}
}

// El JSON plano de Docker nombra al respaldo, con IP de la red p20
// y otra carpeta. El proceso es origen -rol respaldo.
func TestConfigDockerNombraRespaldo(t *testing.T) {
	c, err := Cargar("../config.docker.json")
	if err != nil {
		t.Fatal(err)
	}
	if c.Respaldo != "172.28.0.11:8110" || c.RespaldoHTTP != "172.28.0.11:8010" {
		t.Fatalf("respaldo %q http %q", c.Respaldo, c.RespaldoHTTP)
	}
	r, err := c.ParaRespaldo()
	if err != nil {
		t.Fatal(err)
	}
	if r.Contenido != "contenido-respaldo" || c.Contenido != "contenido" {
		t.Fatalf("contenido del respaldo %q, del primario %q", r.Contenido, c.Contenido)
	}
}

// El JSON sin respaldo no arranca ese rol.
func TestSinRespaldoNoHayRolRespaldo(t *testing.T) {
	c, err := Cargar("../config.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.ParaRespaldo(); err == nil {
		t.Fatal("sin la dirección respaldo no debería arrancar el rol")
	}
}

// En la misma máquina, primario y respaldo no comparten carpeta. En
// máquinas distintas (Docker) la misma ruta sí vale: cada una tiene su disco.
func TestRespaldoNoComparteCarpetaEnLaMismaMaquina(t *testing.T) {
	c := &Config{OrigenCanal: "127.0.0.1:8100", Respaldo: "127.0.0.1:8110", Contenido: "contenido"}
	if _, err := c.ParaRespaldo(); err == nil {
		t.Fatal("misma IP y respaldo_contenido vacía: tenía que fallar")
	}
	c.RespaldoContenido = "./contenido/"
	if _, err := c.ParaRespaldo(); err == nil {
		t.Fatal("misma IP y la misma carpeta escrita de otra forma: tenía que fallar")
	}
	c.RespaldoContenido = "contenido-respaldo"
	if r, err := c.ParaRespaldo(); err != nil || r.Contenido != "contenido-respaldo" {
		t.Fatalf("otra carpeta: %v", err)
	}
	c.RespaldoContenido, c.Respaldo = "", "172.28.0.11:8100"
	if r, err := c.ParaRespaldo(); err != nil || r.Contenido != "contenido" {
		t.Fatalf("otra máquina con la misma ruta tenía que valer: %v", err)
	}
}

// Un nombre en vez de una IP no arranca, en ninguna dirección.
func TestDireccionesSonIPLiteral(t *testing.T) {
	cambios := map[string]func(*Config){
		"direccion del borde": func(c *Config) { c.Bordes[0].Direccion = "borde-1:8001" },
		"canal del borde":     func(c *Config) { c.Bordes[1].Canal = "localhost:8102" },
		"origen_http":         func(c *Config) { c.OrigenHTTP = "origen:8000" },
		"origen_canal":        func(c *Config) { c.OrigenCanal = "origen:8100" },
		"siguiente":           func(c *Config) { c.Siguiente = "intermedia:8104" },
		"respaldo":            func(c *Config) { c.Respaldo = "respaldo:8110" },
		"respaldo_http":       func(c *Config) { c.RespaldoHTTP = "respaldo:8010" },
		"respaldo_http solo":  func(c *Config) { c.Respaldo = "" },
	}
	for nombre, cambiar := range cambios {
		c, err := Cargar("../config.respaldo.json")
		if err != nil {
			t.Fatal(err)
		}
		cambiar(c)
		if c.Validar() == nil {
			t.Errorf("%s: un nombre o un campo suelto tenía que impedir el arranque", nombre)
		}
	}
}
