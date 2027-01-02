#!/bin/sh
# Deja que esta máquina hable con la red Docker p20 (172.28.0.0/16).
# Windscribe, con el cortafuegos encendido, acepta solo lo local y el
# túnel: docker-proxy conecta a localhost:8080 y después no alcanza
# 172.28.0.40. Firefox se queda sin página. Estas dos reglas ACCEPT
# van delante del DROP de Windscribe. Si Windscribe reescribe sus
# cadenas, hay que volver a correr este guion, o encender «Allow LAN
# traffic» en Windscribe.
#
# Uso, desde cualquier carpeta:
#   docker/p20-lan.sh
set -e

if ! docker info >/dev/null 2>&1; then
	echo "hace falta Docker para escribir las reglas del anfitrión" >&2
	exit 1
fi

# iptables del anfitrión pide root. Un contenedor privilegiado en la
# red del anfitrión sí puede escribirlas. La imagen p20:expo ya trae
# iptables.
regla() {
	cadena="$1"
	shift
	docker run --rm --privileged --network host --entrypoint iptables p20:expo \
		-C "$cadena" "$@" 2>/dev/null \
	|| docker run --rm --privileged --network host --entrypoint iptables p20:expo \
		-I "$cadena" 1 "$@"
}

regla windscribe_output -d 172.28.0.0/16 -m comment --comment "p20 docker lan" -j ACCEPT
regla windscribe_input -s 172.28.0.0/16 -m comment --comment "p20 docker lan" -j ACCEPT
echo "p20: el anfitrión ya puede hablar con 172.28.0.0/16"
