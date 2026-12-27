#!/bin/sh
# Elige el proceso de este contenedor: origen, borde o directorio (F2-R15).
# No resuelve nombres, no abre la caché y no arranca compose.
# P20_ESCUCHA=0.0.0.0: el proceso escucha en todas las interfaces del
# contenedor, para que docker -p alcance el puerto. Quien marca a otro
# nodo sigue usando la IP literal de la configuración.
# Uso: docker run IMAGEN origen [flags]
#      docker run IMAGEN borde -nombre borde-1 [flags]
#      docker run IMAGEN directorio -nombre directorio-1 [flags]
set -e
if [ "$#" -lt 1 ]; then
	echo "uso: origen|borde|directorio [flags]" >&2
	exit 1
fi
export P20_ESCUCHA="${P20_ESCUCHA:-0.0.0.0}"
rol="$1"
shift
case "$rol" in
origen) exec /usr/local/bin/origen "$@" ;;
borde) exec /usr/local/bin/borde "$@" ;;
directorio) exec /usr/local/bin/directorio "$@" ;;
*)
	echo "uso: origen|borde|directorio [flags]" >&2
	exit 1
	;;
esac
