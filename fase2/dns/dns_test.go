// Pruebas del DNS: los bytes contra el cliente DNS de Go, que no es nuestro,
// y el resolutor contra servidores en puertos libres.
package dns

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/config"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro"
	"github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte"
)

func bordes(dirs ...string) []config.Borde {
	var out []config.Borde
	for i, d := range dirs {
		out = append(out, config.Borde{Nombre: fmt.Sprintf("borde-%d", i+1), Direccion: d})
	}
	return out
}

func servidor(t *testing.T, vivos func() []config.Borde) *Servidor {
	t.Helper()
	registro.Configurar(t.TempDir())
	registro.Consola(nil)
	return NuevoServidor("directorio-1", &config.Config{}, vivos)
}

func escuchar(t *testing.T, s *Servidor) string {
	t.Helper()
	o, err := transporte.EscucharUDP("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { o.Cerrar() })
	go s.Servir(o)
	return o.Direccion()
}

func ipsDe(s *Servidor, de string) string { return texto(s.elegir(netip.MustParseAddr(de))) }

// Con n bordes, uno por red: cada red recibe el suyo primero y luego los
// demás, sin repetir ni perder ninguno.
func TestPrimeroElBordeDeLaRed(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var dirs []string
			for i := 1; i <= n; i++ {
				dirs = append(dirs, fmt.Sprintf("10.0.%d.5:80", i))
			}
			s := servidor(t, func() []config.Borde { return bordes(dirs...) })
			for m := 0; m < 4; m++ {
				for i := 1; i <= n; i++ {
					ips := strings.Split(ipsDe(s, fmt.Sprintf("10.0.%d.99", i)), ",")
					vistas := map[string]bool{}
					for _, ip := range ips {
						vistas[ip] = true
					}
					if ips[0] != fmt.Sprintf("10.0.%d.5", i) || len(ips) != n || len(vistas) != n {
						t.Fatalf("red %d: %v", i, ips)
					}
				}
			}
		})
	}
}

// En una misma red se reparte: con n bordes, n preguntas empiezan por n
// distintos. Un borde en otro puerto no se da: el registro A no lo diría.
func TestRotaYDescartaOtroPuerto(t *testing.T) {
	s := servidor(t, func() []config.Borde {
		return bordes("10.0.1.1:80", "10.0.1.2:80", "10.0.1.3:80", "10.0.1.4:8080")
	})
	primeros := map[string]bool{}
	for i := 0; i < 3; i++ {
		ips := ipsDe(s, "10.0.1.99")
		if strings.Contains(ips, "10.0.1.4") {
			t.Fatalf("dio un borde de otro puerto: %s", ips)
		}
		primeros[strings.Split(ips, ",")[0]] = true
	}
	if len(primeros) != 3 {
		t.Fatalf("no rota: %v", primeros)
	}
}

// El cliente DNS de Go entiende la respuesta y los tres casos sin IP.
func TestLoEntiendeElClienteDeGo(t *testing.T) {
	vivos := bordes("127.0.0.1:80", "10.0.2.5:80")
	s := servidor(t, func() []config.Borde { return vivos })
	dir := escuchar(t, s)
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "udp", dir)
	}}
	ctx, fin := context.WithTimeout(context.Background(), 5*time.Second)
	defer fin()
	ips, err := r.LookupNetIP(ctx, "ip4", "CDN.ejemplo.com.")
	if err != nil || len(ips) != 2 {
		t.Fatalf("ips=%v err=%v", ips, err)
	}
	// Pide A y AAAA a la vez: el AAAA vacío no puede tapar al A.
	if ips, err := r.LookupNetIP(ctx, "ip", "cdn.ejemplo.com."); err != nil || len(ips) != 2 {
		t.Fatalf("A y AAAA: ips=%v err=%v", ips, err)
	}
	var de *net.DNSError
	if _, err := r.LookupNetIP(ctx, "ip4", "otro.ejemplo.com."); !errors.As(err, &de) || !de.IsNotFound {
		t.Fatalf("otro nombre: %v", err)
	}
}

func TestCodigos(t *testing.T) {
	vivos := bordes("10.0.1.5:80")
	s := servidor(t, func() []config.Borde { return vivos })
	de := netip.MustParseAddr("10.0.1.9")
	buena, _ := armarPregunta(7, "cdn.ejemplo.com")
	con := func(f func([]byte)) []byte { m := append([]byte(nil), buena...); f(m); return m }
	otra, _ := armarPregunta(7, "ejemplo.com")
	for _, c := range []struct {
		nombre string
		m      []byte
		codigo uint16
		ips    int
	}{
		{"a", buena, SinError, 1},
		{"aaaa", con(func(m []byte) { m[len(m)-3] = 28 }), SinError, 0},
		{"otro_nombre", otra, NoExiste, 0},
		{"dos_preguntas", con(func(m []byte) { m[5] = 2 }), MalFormada, 0},
		{"cortada", buena[:20], MalFormada, 0},
		{"puntero", con(func(m []byte) { m[12] = 0xC0 }), MalFormada, 0},
		{"actualizacion", con(func(m []byte) { m[2] = 5 << 3 }), NoImplementa, 0},
	} {
		r := s.Contestar(c.m, de)
		if r == nil || binary.BigEndian.Uint16(r) != 7 || binary.BigEndian.Uint16(r[2:])&0xF != c.codigo || int(binary.BigEndian.Uint16(r[6:])) != c.ips {
			t.Errorf("%s: %x", c.nombre, r)
		}
	}
	if s.Contestar(buena[:5], de) != nil || s.Contestar(con(func(m []byte) { m[2] |= 0x80 }), de) != nil {
		t.Error("contestó a basura o a una respuesta")
	}
	vivos = nil
	if r := s.Contestar(buena, de); binary.BigEndian.Uint16(r[2:])&0xF != FalloServid {
		t.Errorf("sin bordes: %x", r)
	}
}

// 20 bordes: la respuesta sigue cabiendo en un datagrama.
func TestCabeEnUnDatagrama(t *testing.T) {
	var dirs []string
	for i := 1; i <= 20; i++ {
		dirs = append(dirs, fmt.Sprintf("10.0.1.%d:80", i))
	}
	s := servidor(t, func() []config.Borde { return bordes(dirs...) })
	m, _ := armarPregunta(1, "cdn.ejemplo.com")
	r := s.Contestar(m, netip.MustParseAddr("10.0.1.99"))
	if _, ips, err := leerRespuesta(r); err != nil || len(ips) != maxIPs || len(r) > transporte.MaxDatagrama {
		t.Fatalf("%d bytes, %d ips, %v", len(r), len(ips), err)
	}
}

// Un servidor que calla y otro sin bordes: se usa el tercero, y el pedido
// siguiente va directo a él.
func TestResolutorPruebaElSiguiente(t *testing.T) {
	bueno := servidor(t, func() []config.Borde { return bordes("127.0.0.1:80") })
	vacio := NuevoServidor("directorio-2", &config.Config{}, func() []config.Borde { return nil })
	mudo, err := transporte.EscucharUDP("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mudo.Cerrar() })
	cfg := &config.Config{Timeout: 0.4, EvitarBorde: 10, Directorios: []config.Directorio{
		{Nombre: "directorio-1", DNS: mudo.Direccion()},
		{Nombre: "sin-dns"},
		{Nombre: "directorio-2", DNS: escuchar(t, vacio)},
		{Nombre: "directorio-3", DNS: escuchar(t, bueno)},
	}}
	r := NuevoResolutor("cliente-1", cfg)
	bs := r.Bordes()
	if len(bs) != 1 || bs[0].Direccion != "127.0.0.1:80" || bs[0].Nombre != "127.0.0.1" {
		t.Fatalf("%+v", bs)
	}
	inicio := time.Now()
	if bs := r.Bordes(); len(bs) != 1 || time.Since(inicio) > 150*time.Millisecond {
		t.Fatalf("el segundo pedido volvió a esperar al mudo: %v en %s", bs, time.Since(inicio))
	}
}

// Ningún datagrama tumba al servidor ni al resolutor.
func FuzzMensaje(f *testing.F) {
	m, _ := armarPregunta(7, "cdn.ejemplo.com")
	s := NuevoServidor("directorio-1", &config.Config{}, func() []config.Borde { return bordes("10.0.1.5:80") })
	registro.Configurar(f.TempDir())
	registro.Consola(nil)
	f.Add(m)
	f.Add(s.Contestar(m, netip.MustParseAddr("10.0.1.9")))
	f.Fuzz(func(t *testing.T, b []byte) {
		if r := s.Contestar(b, netip.MustParseAddr("10.0.1.9")); len(r) > transporte.MaxDatagrama && len(b) <= transporte.MaxDatagrama {
			t.Fatalf("%d bytes", len(r))
		}
		_, _, _ = leerRespuesta(b)
	})
}
