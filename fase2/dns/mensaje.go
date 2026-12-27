// Package dns contesta un solo nombre, el de la CDN, con las IP de los
// bordes vivos (F2-S19), y sabe preguntarlo.
//
// Este archivo es el mensaje de la RFC 1035: cabecera de 12 bytes, una
// pregunta y registros A. Son bytes a mano, sin biblioteca.
//
// No hace: no abre sockets (transporte), no reenvía preguntas de otros
// nombres, no contesta por TCP y no entiende extensiones EDNS: las ignora.
package dns

import (
	"encoding/binary"
	"errors"
	"net/netip"
	"strings"
)

// Códigos de respuesta que usa este servidor.
//
// Entra: no aplica. Sale: el RCODE del mensaje.
// Si el otro nodo no contesta: no aplica; son solo números.
const (
	SinError     = 0 // hay respuesta, o el nombre existe y no tiene ese tipo
	MalFormada   = 1
	FalloServid  = 2 // no hay ningún borde vivo que dar
	NoExiste     = 3 // otro nombre (NXDOMAIN)
	NoImplementa = 4
)

const (
	tipoA      = 1
	tipoTodos  = 255
	claseIN    = 1
	bitQR      = 1 << 15 // es una respuesta
	bitAA      = 1 << 10 // autoridad de este nombre
	bitRD      = 1 << 8
	largoCab   = 12
	maxNombre  = 255
	maxIPs     = 16 // 12 + pregunta + 16×16 cabe en 512
	punteroPre = 0xC00C
)

// errMensaje: los bytes no son un mensaje DNS que se pueda leer.
var errMensaje = errors.New("mensaje DNS mal formado")

type pregunta struct {
	id     uint16
	flags  uint16
	nombre string // en minúsculas, sin punto final
	tipo   uint16
	clase  uint16
	fin    int // dónde termina la pregunta en el mensaje
}

// leerPregunta lee la cabecera y la única pregunta. Con error, id y flags
// valen si había al menos una cabecera (fin > 0).
func leerPregunta(m []byte) (pregunta, error) {
	var p pregunta
	if len(m) < largoCab {
		return p, errMensaje
	}
	p.id, p.flags, p.fin = binary.BigEndian.Uint16(m), binary.BigEndian.Uint16(m[2:]), largoCab
	if binary.BigEndian.Uint16(m[4:]) != 1 {
		return p, errMensaje
	}
	var partes []string
	i := largoCab
	for {
		if i >= len(m) || i-largoCab >= maxNombre {
			return p, errMensaje
		}
		n := int(m[i])
		i++
		if n == 0 {
			break
		}
		if n > 63 || i+n > len(m) { // más de 63 sería un puntero: no va en una pregunta
			return p, errMensaje
		}
		partes = append(partes, string(m[i:i+n]))
		i += n
	}
	if i+4 > len(m) {
		return p, errMensaje
	}
	p.nombre = strings.ToLower(strings.Join(partes, "."))
	p.tipo, p.clase, p.fin = binary.BigEndian.Uint16(m[i:]), binary.BigEndian.Uint16(m[i+2:]), i+4
	return p, nil
}

func cabecera(id, flags uint16, preguntas, respuestas int) []byte {
	b := make([]byte, largoCab, 512)
	binary.BigEndian.PutUint16(b, id)
	binary.BigEndian.PutUint16(b[2:], flags)
	binary.BigEndian.PutUint16(b[4:], uint16(preguntas))
	binary.BigEndian.PutUint16(b[6:], uint16(respuestas))
	return b
}

// armarRespuesta repite la pregunta tal como vino y pone un registro A por IP.
func armarRespuesta(m []byte, p pregunta, codigo uint16, ips []netip.Addr, ttl uint32) []byte {
	flags := bitQR | bitAA | p.flags&bitRD | codigo
	if p.fin == largoCab { // no se pudo leer la pregunta
		return cabecera(p.id, flags, 0, 0)
	}
	if len(ips) > maxIPs {
		ips = ips[:maxIPs]
	}
	b := append(cabecera(p.id, flags, 1, len(ips)), m[largoCab:p.fin]...)
	for _, ip := range ips {
		b = binary.BigEndian.AppendUint16(b, punteroPre) // el nombre de la pregunta
		b = binary.BigEndian.AppendUint16(b, tipoA)
		b = binary.BigEndian.AppendUint16(b, claseIN)
		b = binary.BigEndian.AppendUint32(b, ttl)
		b = binary.BigEndian.AppendUint16(b, 4)
		b = append(b, ip.AsSlice()...)
	}
	return b
}

func armarPregunta(id uint16, nombre string) ([]byte, error) {
	b := cabecera(id, bitRD, 1, 0)
	for _, parte := range strings.Split(strings.TrimSuffix(nombre, "."), ".") {
		if len(parte) == 0 || len(parte) > 63 {
			return nil, errMensaje
		}
		b = append(append(b, byte(len(parte))), parte...)
	}
	b = append(b, 0, 0, tipoA, 0, claseIN)
	if len(b) > largoCab+maxNombre+4 {
		return nil, errMensaje
	}
	return b, nil
}

// leerRespuesta saca el código y las IP de los registros A.
func leerRespuesta(m []byte) (uint16, []netip.Addr, error) {
	p, err := leerPregunta(m)
	if err != nil {
		return 0, nil, err
	}
	var ips []netip.Addr
	i := p.fin
	for n := binary.BigEndian.Uint16(m[6:]); n > 0; n-- {
		if i, err = saltarNombre(m, i); err != nil || i+10 > len(m) {
			return 0, nil, errMensaje
		}
		tipo, largo := binary.BigEndian.Uint16(m[i:]), int(binary.BigEndian.Uint16(m[i+8:]))
		i += 10
		if i+largo > len(m) {
			return 0, nil, errMensaje
		}
		if tipo == tipoA && largo == 4 {
			ips = append(ips, netip.AddrFrom4([4]byte(m[i:i+4])))
		}
		i += largo
	}
	return p.flags & 0xF, ips, nil
}

func saltarNombre(m []byte, i int) (int, error) {
	for i < len(m) {
		n := int(m[i])
		switch {
		case n == 0:
			return i + 1, nil
		case n >= 0xC0: // un puntero termina el nombre
			return i + 2, nil
		case n > 63:
			return 0, errMensaje
		}
		i += 1 + n
	}
	return 0, errMensaje
}
