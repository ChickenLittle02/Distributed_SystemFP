#!/bin/sh
# Red de la exposición en Docker (EXP-R05, EXP-J16). Un `docker run` por
# nodo, sin compose. Cada orden de este guion es ese `docker run`, ese
# `docker stop` o ese `docker start`, escrito una sola vez para no
# copiarlo a mano. Desde EXP-J16 también corta y repara el camino entre
# nodos vivos, con iptables dentro del contenedor.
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
# nada de la red: solo arranca, para y corta el camino. Las opciones de
# `docker run` se pasan enteras aunque la ruta del repositorio tenga un
# espacio. `parar` apaga el proceso; `partir` deja el proceso vivo.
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
#   docker/expo.sh partir borde-origen [BORDE]  aísla ese borde del origen y de la intermedia
#   docker/expo.sh partir ciudad N   parte el /24 172.28.N.0 del resto
#   docker/expo.sh partir lados      dos lados: 172.28.0.0/24 y las ciudades
#   docker/expo.sh reparar           quita los cortes; los nodos siguen vivos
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
#
# Entra: el nombre del contenedor, su IP, las opciones de docker (pueden
# llevar rutas con espacios) y, tras `--`, el rol y los flags del nodo.
# Sale: el contenedor arriba, o el fallo de `docker run`.
# Si el otro nodo no contesta: no aplica; esta función solo arranca.
#
# Las opciones se juntan en líneas, no con espacios: `$PWD` puede tener
# un espacio (`4to Año`) y `$extra` sin comillas partiría `-v`.
correr() {
	nombre="$1"
	ip="$2"
	shift 2
	extra_nl=""
	while [ "$1" != "--" ]; do
		extra_nl="$extra_nl$1
"
		shift
	done
	shift
	rol_nl=""
	for a in "$@"; do
		rol_nl="$rol_nl$a
"
	done
	# Un argumento por línea: el salto conserva el espacio de la ruta.
	# `set -f` evita que un `*` de un argumento se expanda.
	todos_nl="$extra_nl$IMAGEN
$rol_nl-config
fase2/config.json
"
	oldifs=$IFS
	IFS='
'
	set -f
	# shellcheck disable=SC2086
	set -- $todos_nl
	set +f
	IFS=$oldifs
	docker run -d --restart=no --label p20=expo --cap-add NET_ADMIN --name "$nombre" --network "$RED" --ip "$ip" \
		-v "$CONFIG:/app/fase2/config.json:ro" -v "$PWD/logs:/app/logs" \
		"$@" >/dev/null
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

# nodos_vivos escribe un nombre de contenedor de la exposición por línea.
#
# Entra: nada. Sale: los nombres que ahora están arriba.
# Si el otro nodo no contesta: no aplica.
nodos_vivos() {
	docker ps --filter label=p20=expo --format '{{.Names}}'
}

# ip_de NOMBRE escribe la IP de ese contenedor en la red p20.
#
# Entra: el nombre. Sale: la IP, o vacío si no está.
# Si el otro nodo no contesta: no aplica.
ip_de() {
	docker inspect "$1" --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}'
}

# en_nodo NOMBRE [orden…] corre esa orden dentro del contenedor.
#
# Entra: el nodo y la orden (iptables). Sale: lo que salga la orden.
# Si el otro nodo no contesta: docker exec falla y el guion termina.
en_nodo() {
	nodo="$1"
	shift
	docker exec "$nodo" "$@"
}

# cortar_hacia NODO DESTINO deja caer lo que sale hacia DESTINO y lo que
# llega desde DESTINO. DESTINO es una IP o un prefijo.
#
# Entra: el contenedor y el destino. Sale: las dos reglas puestas.
# Si el otro nodo no contesta: no aplica; el corte es local a ese nodo.
cortar_hacia() {
	en_nodo "$1" iptables -A OUTPUT -d "$2" -j DROP
	en_nodo "$1" iptables -A INPUT -s "$2" -j DROP
}

# aceptar_antes NODO PREFIJO pone ACCEPT delante, para el propio lado.
#
# Entra: el contenedor y el prefijo que sí puede hablar. Sale: las reglas.
# Si el otro nodo no contesta: no aplica.
aceptar_antes() {
	en_nodo "$1" iptables -I OUTPUT -d "$2" -j ACCEPT
	en_nodo "$1" iptables -I INPUT -s "$2" -j ACCEPT
}

# reparar_todos quita las reglas de corte de cada nodo vivo.
#
# Entra: nada. Sale: iptables vacío en cada contenedor de la exposición.
# Si el otro nodo no contesta: no aplica.
reparar_todos() {
	for n in $(nodos_vivos); do
		en_nodo "$n" iptables -F
	done
}

# partir_borde_origen BORDE aísla ese borde de los tres orígenes y de la
# intermedia. El borde sigue vivo y sigue hablando con los directorios.
#
# Entra: el nombre del borde. Sale: el corte puesto.
# Si el otro nodo no contesta: no aplica.
partir_borde_origen() {
	borde_n="$1"
	ip_b=$(ip_de "$borde_n")
	[ -n "$ip_b" ] || { echo "no está $borde_n" >&2; exit 1; }
	reparar_todos
	for dest in 172.28.0.10 172.28.0.11 172.28.0.12 172.28.0.20; do
		cortar_hacia "$borde_n" "$dest"
	done
	for n in origen-1 origen-2 origen-3 intermedia; do
		cortar_hacia "$n" "$ip_b"
	done
	echo "partido: $borde_n aislado del origen y de la intermedia; el proceso sigue vivo"
}

# partir_ciudad N parte el /24 172.28.N.0 del resto de 172.28.0.0/16.
#
# Entra: N de la ciudad. Sale: el corte puesto.
# Si el otro nodo no contesta: no aplica.
partir_ciudad() {
	ciudad_n="$1"
	prefijo="172.28.$ciudad_n.0/24"
	reparar_todos
	for n in $(nodos_vivos); do
		ip=$(ip_de "$n")
		case "$ip" in
		172.28."$ciudad_n".*)
			cortar_hacia "$n" 172.28.0.0/16
			aceptar_antes "$n" "$prefijo"
			;;
		*)
			cortar_hacia "$n" "$prefijo"
			;;
		esac
	done
	echo "partido: ciudad $ciudad_n ($prefijo) del resto; los procesos siguen vivos"
}

# partir_lados deja dos lados: el núcleo 172.28.0.0/24 (orígenes,
# directorios, intermedia y página) y las ciudades. Cada lado habla
# por dentro.
#
# Entra: nada. Sale: el corte puesto.
# Si el otro nodo no contesta: no aplica.
partir_lados() {
	reparar_todos
	for n in $(nodos_vivos); do
		ip=$(ip_de "$n")
		case "$ip" in
		172.28.0.*)
			cortar_hacia "$n" 172.28.0.0/16
			aceptar_antes "$n" 172.28.0.0/24
			;;
		*)
			cortar_hacia "$n" 172.28.0.0/24
			;;
		esac
	done
	echo "partido: dos lados, 172.28.0.0/24 y las ciudades; los procesos siguen vivos"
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
partir)
	case "${2:-}" in
	borde-origen)
		partir_borde_origen "${3:-borde-1}"
		;;
	ciudad)
		case "$3" in
		[1-9]) partir_ciudad "$3" ;;
		*) echo "uso: partir ciudad N" >&2; exit 1 ;;
		esac
		;;
	lados)
		partir_lados
		;;
	*)
		echo "uso: partir borde-origen [BORDE] | partir ciudad N | partir lados" >&2
		exit 1
		;;
	esac
	;;
reparar)
	reparar_todos
	echo "red reparada; los nodos siguen vivos"
	;;
bajar)
	ids=$(docker ps -aq --filter label=p20=expo)
	# shellcheck disable=SC2086
	[ -z "$ids" ] || docker rm -f $ids >/dev/null
	docker network rm "$RED" >/dev/null 2>&1 || true
	echo "red bajada; quedan expo/ y logs/ en la máquina"
	;;
*)
	sed -n '2,37p' "$0" | sed 's/^# \{0,1\}//'
	exit 1
	;;
esac
