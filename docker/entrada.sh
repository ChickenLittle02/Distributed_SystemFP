#!/bin/sh
# Elige el proceso de este contenedor: origen, borde o directorio (F2-R15),
# y desde el 1 ene también panel (la página de la exposición) y cliente
# (un lector de línea de órdenes). Un origen del grupo `origenes` se
# arranca con `origen -nombre origen-N`. La red de la exposición se
# levanta con docker/expo.sh (docs/fase2/exposicion.md).
# No resuelve nombres, no abre la caché y no arranca compose.
# P20_ESCUCHA=0.0.0.0: el proceso escucha en todas las interfaces del
# contenedor, para que docker -p alcance el puerto. Quien marca a otro
# nodo sigue usando la IP literal de la configuración.
# Si no se pasa -config, el proceso lee fase2/config.json (127.0.0.1).
# En la red p20 hay que montar config.docker.json encima de
# /app/fase2/config.json, o pasar -config fase2/config.docker.json,
# y dar --network p20 y la IP de la fila. Receta: docs/fase2/codigo.md.
# Uso en esa red, con el JSON de Docker montado:
#   docker run --network p20 --ip 172.28.0.10 \
#     -v "$PWD/fase2/config.docker.json:/app/fase2/config.json:ro" \
#     IMAGEN origen -config fase2/config.json
#   docker run --network p20 --ip 172.28.0.11 \
#     -v "$PWD/fase2/config.docker.json:/app/fase2/config.json:ro" \
#     IMAGEN origen -rol respaldo -config fase2/config.json
#   docker run --network p20 --ip 172.28.0.21 \
#     -v "$PWD/fase2/config.docker.json:/app/fase2/config.json:ro" \
#     IMAGEN borde -nombre borde-1 -config fase2/config.json
#   docker run --network p20 --ip 172.28.0.31 \
#     -v "$PWD/fase2/config.docker.ciudades.json:/app/fase2/config.json:ro" \
#     IMAGEN directorio -nombre directorio-1 -config fase2/config.json
set -e
if [ "$#" -lt 1 ]; then
	echo "uso: origen|borde|directorio|panel|cliente [flags]" >&2
	exit 1
fi
export P20_ESCUCHA="${P20_ESCUCHA:-0.0.0.0}"
rol="$1"
shift
case "$rol" in
origen) exec /usr/local/bin/origen "$@" ;;
borde) exec /usr/local/bin/borde "$@" ;;
directorio) exec /usr/local/bin/directorio "$@" ;;
panel) exec /usr/local/bin/panel "$@" ;;
cliente) exec /usr/local/bin/cliente "$@" ;;
*)
	echo "uso: origen|borde|directorio|panel|cliente [flags]" >&2
	exit 1
	;;
esac
