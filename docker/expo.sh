#!/bin/sh
# Red de la exposición en Docker (EXP-R05). Un `docker run` por nodo, sin
# compose. Cada orden de este guion es ese `docker run`, ese `docker stop`
# o ese `docker start`, escrito una sola vez para no copiarlo a mano.
#
# La red: p20, 172.28.0.0/16, con fase2/config.docker.expo.json.
#   directorio-1..3   172.28.0.31..33   canal 811N, DNS en el 53
#   origen-1..3       172.28.0.10..12   HTTP 8000 (en la máquina: 8000, 8010, 8020), canal 8100
#   intermedia        172.28.0.20       canal 8104
#   borde-1..3        172.28.N.2N       lector en el 80, canal 810N; una ciudad (un /24) cada uno
#   panel             172.28.0.40       la página, en http://localhost:8080
# Carpetas en la máquina: expo/origen-N (el contenido de cada origen),
# expo/volumen (las copias de los bordes) y logs/ (el historial de todos).
#
# No hace: no resuelve nombres para la caché, no usa compose y no decide
# nada de la red: solo arranca y para contenedores.
#
# Uso, desde la raíz del repositorio:
#   docker/expo.sh imagen            construye la imagen
#   docker/expo.sh levantar          crea la red y arranca los once nodos
#   docker/expo.sh estado            qué contenedores hay
#   docker/expo.sh parar NODO        docker stop  (el nodo deja de latir)
#   docker/expo.sh arrancar NODO     docker start (vuelve con su IP)
#   docker/expo.sh alta NOMBRE IP    un borde que no está en el JSON
#   docker/expo.sh ciudad N          una ciudad nueva: el /24 172.28.N.0 y su borde-N (N de 4 a 9)
#   docker/expo.sh quitar NODO       docker rm -f
#   docker/expo.sh lector N ARCHIVO  un lector de la ciudad N abre http://cdn.ejemplo.com/ARCHIVO
#   docker/expo.sh logs NODO         docker logs -f
#   docker/expo.sh bajar             quita todos los contenedores y la red
set -e

IMAGEN="${P20_IMAGEN:-p20:expo}"
RED=p20
CONFIG="$PWD/fase2/config.docker.expo.json"
DATOS="$PWD/expo"

if [ ! -f "$CONFIG" ]; then
	echo "se corre desde la raíz del repositorio: falta $CONFIG" >&2
	exit 1
fi

# correr NOMBRE IP [opciones de docker…] -- ROL [flags del nodo…]
correr() {
	nombre="$1"
	ip="$2"
	shift 2
	extra=""
	while [ "$1" != "--" ]; do
		extra="$extra $1"
		shift
	done
	shift
	# shellcheck disable=SC2086
	docker run -d --restart=no --label p20=expo --name "$nombre" --network "$RED" --ip "$ip" \
		-v "$CONFIG:/app/fase2/config.json:ro" -v "$PWD/logs:/app/logs" $extra \
		"$IMAGEN" "$@" -config fase2/config.json >/dev/null
	echo "arriba: $nombre ($ip)"
}

directorio() { correr "directorio-$1" "172.28.0.3$1" -- directorio -nombre "directorio-$1"; }

origen() {
	mkdir -p "$DATOS/origen-$1"
	correr "origen-$1" "172.28.0.1$(($1 - 1))" -p "80$(($1 - 1))0:8000" -v "$DATOS/origen-$1:/app/contenido" -- origen -nombre "origen-$1"
}

intermedia() {
	mkdir -p "$DATOS/volumen"
	correr intermedia 172.28.0.20 -v "$DATOS/volumen:/app/volumen" -- borde -nombre intermedia
}

borde() {
	mkdir -p "$DATOS/volumen"
	correr "borde-$1" "172.28.$1.2$1" -v "$DATOS/volumen:/app/volumen" -- borde -nombre "borde-$1"
}

case "${1:-}" in
imagen)
	docker build -t "$IMAGEN" .
	;;
levantar)
	docker network inspect "$RED" >/dev/null 2>&1 || docker network create --subnet 172.28.0.0/16 "$RED" >/dev/null
	mkdir -p "$PWD/logs" "$DATOS/origen-1"
	# El contenido inicial va solo a origen-1: los otros dos lo copian al seguirlo.
	[ -f "$DATOS/origen-1/uno.txt" ] || printf 'primer archivo\n' >"$DATOS/origen-1/uno.txt"
	[ -f "$DATOS/origen-1/dos.txt" ] || printf 'segundo archivo\n' >"$DATOS/origen-1/dos.txt"
	for n in 1 2 3; do directorio "$n"; done
	for n in 1 2 3; do origen "$n"; done
	intermedia
	for n in 1 2 3; do borde "$n"; done
	correr panel 172.28.0.40 -p 8080:8080 -- panel
	echo "página: http://localhost:8080"
	;;
estado)
	docker ps -a --filter label=p20=expo --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'
	;;
parar)
	docker stop "$2"
	;;
arrancar)
	docker start "$2"
	;;
quitar)
	docker rm -f "$2"
	;;
alta)
	[ -n "$2" ] && [ -n "$3" ] || { echo "uso: alta NOMBRE IP" >&2; exit 1; }
	mkdir -p "$DATOS/volumen"
	correr "$2" "$3" -v "$DATOS/volumen:/app/volumen" -- borde -nombre "$2" -direccion "$3:80" -canal "$3:8109"
	;;
ciudad)
	case "$2" in
	[4-9]) ;;
	*) echo "uso: ciudad N, con N de 4 a 9" >&2; exit 1 ;;
	esac
	mkdir -p "$DATOS/volumen"
	correr "borde-$2" "172.28.$2.2$2" -v "$DATOS/volumen:/app/volumen" -- borde -nombre "borde-$2" -direccion "172.28.$2.2$2:80" -canal "172.28.$2.2$2:810$2"
	echo "lector de esa ciudad: docker/expo.sh lector $2 uno.txt"
	;;
lector)
	[ -n "$2" ] && [ -n "$3" ] || { echo "uso: lector CIUDAD ARCHIVO" >&2; exit 1; }
	# --dns: el resolver de Docker reenvía la pregunta a nuestro DNS desde
	# la IP de este contenedor, así el DNS ve de qué ciudad viene.
	docker run --rm --network "$RED" --ip "172.28.$2.${4:-50}" \
		--dns 172.28.0.31 --dns 172.28.0.32 --dns 172.28.0.33 \
		--entrypoint wget "$IMAGEN" -q -S -O - "http://cdn.ejemplo.com/$3"
	;;
logs)
	docker logs -f "$2"
	;;
bajar)
	ids=$(docker ps -aq --filter label=p20=expo)
	# shellcheck disable=SC2086
	[ -z "$ids" ] || docker rm -f $ids >/dev/null
	docker network rm "$RED" >/dev/null 2>&1 || true
	echo "red bajada; quedan expo/ y logs/ en la máquina"
	;;
*)
	sed -n '2,29p' "$0" | sed 's/^# \{0,1\}//'
	exit 1
	;;
esac
