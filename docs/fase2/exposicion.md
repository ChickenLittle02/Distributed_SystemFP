# Red de la exposición: receta y guion

Este documento es la receta de EXP-R05 y el guion para ensayar las pruebas manuales EXP-J05 a EXP-J16. Dice cómo levantar la red, cómo tumbar y levantar cada nodo, cómo agregar y quitar un borde y una ciudad, y qué mirar en la página en cada caso. Todo lo que se implemente en la exposición y en el resto del proyecto, de Rubén y de Samy, tiene que funcionar con estos nodos Docker. En esta red también tiene que ser posible partirla: cortar el camino entre nodos vivos y repararlo. `docker stop` no es esa partición. Las órdenes del corte están en `docker/expo.sh`: `partir` y `reparar`. Las casillas EXP-J17–J32 piden además los fallos que internet puede provocar: partir el núcleo, cortar un solo sentido, y mirar qué contestan el lector y quien publica. Esas órdenes todavía no están.

Estado al 1 ene: el código, el JSON y el guion están escritos y probados **sin Docker**, con procesos de verdad en una máquina (`go test ./fase2/expo`). El mismo día, más tarde, se construyó la imagen `p20:expo`, se corrió EXP-R04 con cuatro contenedores y se levantó la red de once nodos de EXP-R05. El mismo día se añadieron las órdenes de partición de EXP-J16 y se corrieron los tres cortes. En esta máquina `curl` a `localhost:8080` no recibe bytes; las lecturas de esa corrida se hicieron desde un contenedor en `p20`.

El 2 ene se vio la causa: Windscribe, con el cortafuegos encendido, acepta el tráfico local y el del túnel, y tira el resto. `localhost:8080` conecta; `docker-proxy` después no alcanza `172.28.0.40`. `docker/p20-lan.sh` pone dos ACCEPT para `172.28.0.0/16` delante de ese DROP. Tras correrlo, `curl` a `http://127.0.0.1:8080/` devolvió la página. Si Windscribe reescribe sus cadenas, se vuelve a correr el guion, o se enciende «Allow LAN traffic» en Windscribe.

## 1. Las dos formas de levantar la red

| | Sin Docker | Con Docker |
| --- | --- | --- |
| Orden | `go run ./fase2/cmd/expo` | `docker/expo.sh imagen` y `docker/expo.sh levantar` |
| Nodos | 3 directorios, 3 orígenes, intermedia, 3 bordes y la página; once procesos en `127.0.0.1` | los mismos once, un contenedor cada uno, en la red `p20` |
| Configuración | la escribe `cmd/expo` en una carpeta temporal, con puertos libres | `fase2/config.docker.expo.json` |
| Página | `http://127.0.0.1:8080` | `http://localhost:8080` |
| Ciudades | no hay: todos comparten una IP | tres: `172.28.1.0/24`, `172.28.2.0/24` y `172.28.3.0/24` |
| Lector de la página | toma los bordes vivos del directorio | pregunta al DNS de la CDN, como un navegador |
| Para qué sirve | ensayar y probar la página | la exposición |

Sin Docker el DNS no sirve para elegir borde: un registro A da una IP y no un puerto, y en esa corrida todos los bordes tienen la misma IP (`127.0.0.1`). Por eso el lector de la página usa ahí el directorio. En Docker cada contenedor tiene su IP y el lector pregunta al DNS, aunque todo corra en una máquina. Todo lo demás es igual.

## 2. La red en Docker

Una red de Docker, `172.28.0.0/16`. Cada ciudad es un `/24` dentro de ella. El DNS da primero los bordes que están en el `/24` de quien pregunta.

| Nodo | IP | Puertos | Carpeta en la máquina |
| --- | --- | --- | --- |
| `directorio-1`, `-2`, `-3` | `172.28.0.31`, `.32`, `.33` | canal `8111`, `8112`, `8113`; DNS en el `53` | |
| `origen-1`, `-2`, `-3` | `172.28.0.10`, `.11`, `.12` | HTTP `8000` (en la máquina: `8000`, `8010`, `8020`); canal `8100` | `expo/origen-1`, `-2`, `-3` |
| `intermedia` | `172.28.0.20` | canal `8104` | `expo/volumen` |
| `borde-1` (ciudad 1) | `172.28.1.21` | lector en el `80`; canal `8101` | `expo/volumen` |
| `borde-2` (ciudad 2) | `172.28.2.22` | lector en el `80`; canal `8102` | `expo/volumen` |
| `borde-3` (ciudad 3) | `172.28.3.23` | lector en el `80`; canal `8103` | `expo/volumen` |
| `panel` | `172.28.0.40` | la página en el `8080` | |

Todos montan `fase2/config.docker.expo.json` como `/app/fase2/config.json` y la carpeta `logs/`. Un `docker run` es un nodo. No hay compose. `cifrado` está en `false`.

Qué tiene encendido esa configuración: los tres orígenes con sucesión (`origenes`), los tres directorios con DNS, `indice.txt`, la jerarquía con una intermedia (`jerarquia: true`), el salto al origen (`salto_al_origen: true`), el volumen de los bordes, y TTL de 30 s, `STALE_LIMIT` de 60 s y capacidad de 160 bytes.

## 3. Órdenes

`docker/expo.sh` no decide nada: cada orden es un `docker run`, un `docker stop` o un `docker start`, escrito una vez.

```text
docker/expo.sh imagen              # docker build -t p20:expo .
docker/expo.sh levantar            # crea la red p20 y arranca los once nodos
docker/expo.sh estado              # qué contenedores hay y en qué estado
docker/expo.sh logs borde-1        # docker logs -f borde-1
docker/expo.sh parar borde-2       # docker stop borde-2: deja de latir
docker/expo.sh arrancar borde-2    # docker start borde-2: vuelve con su IP
docker/expo.sh alta borde-8 172.28.1.28    # un borde nuevo en la ciudad 1, que no está en el JSON
docker/expo.sh ciudad 4            # una ciudad nueva: 172.28.4.0/24 con su borde-4
docker/expo.sh lector 4 uno.txt    # un lector de la ciudad 4 abre http://cdn.ejemplo.com/uno.txt
docker/expo.sh quitar borde-4      # docker rm -f borde-4: se quita la ciudad
docker/expo.sh partir borde-origen borde-1   # borde-1 no alcanza orígenes ni intermedia
docker/expo.sh partir ciudad 1     # el /24 172.28.1.0 queda partido del resto
docker/expo.sh partir lados        # dos lados: 172.28.0.0/24 y las ciudades
docker/expo.sh reparar             # quita los cortes; los nodos siguen vivos
docker/expo.sh bajar               # quita todos los contenedores y la red
```

`partir` deja los contenedores vivos y solo impide que el mensaje pase. `parar` sigue siendo `docker stop`: el nodo deja de latir. El corte usa `iptables` dentro de cada contenedor. Cada nodo arranca con `--cap-add NET_ADMIN`.

El `docker run` de un nodo, tal como lo arma el guion (aquí `borde-1`):

```text
docker run -d --restart=no --label p20=expo --cap-add NET_ADMIN --name borde-1 --network p20 --ip 172.28.1.21 \
  -v "$PWD/fase2/config.docker.expo.json:/app/fase2/config.json:ro" -v "$PWD/logs:/app/logs" \
  -v "$PWD/expo/volumen:/app/volumen" \
  p20:expo borde -nombre borde-1 -config fase2/config.json
```

Un origen es `p20:expo origen -nombre origen-2 -config fase2/config.json`, con `-v "$PWD/expo/origen-2:/app/contenido"` y `-p 8010:8000`. Un directorio es `p20:expo directorio -nombre directorio-1 -config fase2/config.json`. La página es `p20:expo panel -config fase2/config.json`, con `-p 8080:8080`.

Un lector de una ciudad es un contenedor con una IP de ese `/24` y `--dns` apuntando a los directorios. El resolver de Docker reenvía la pregunta desde la IP del contenedor, así el DNS ve de qué ciudad viene:

```text
docker run --rm --network p20 --ip 172.28.1.50 --dns 172.28.0.31 --dns 172.28.0.32 --dns 172.28.0.33 \
  --entrypoint wget p20:expo -q -S -O - http://cdn.ejemplo.com/uno.txt
```

Sin Docker, las mismas cosas se escriben en la terminal de `go run ./fase2/cmd/expo`: `matar borde-2`, `lanzar borde-2`, `borde borde-4` (alta), `nodos` y `salir`.

## 4. La página

Seis pantallas. Cada una llama a algo que el nodo ya tiene.

| Pantalla | Qué enseña | A quién llama |
| --- | --- | --- |
| Orígenes | Cada origen: rol, mandato, a quién sigue, y cada archivo con versión y hash. Formulario para agregar, modificar y eliminar. | `GET /_estado` por el canal de cada origen. El `PUT` o el `DELETE`, al puerto HTTP del origen que escribe. |
| Cachés | Cada borde y la intermedia: bytes ocupados, y cada copia con versión, bytes, estado (fresca, obsoleta, invalidada, ausente), cuánto le falta para vencer y su puesto LRU. | `GET /_copias` por el canal de cada nodo. |
| Directorios | Cada nodo vivo, con rol, dirección, canal y mandato, y qué directorio lo ve. | `GET /_nodos` por el canal de cada directorio. |
| Lector | Pide un archivo por el nombre de la CDN. Enseña el archivo, el resultado, quién lo entregó y el `pedido_id`. | El DNS de la CDN y después el borde que el DNS da. |
| Historial | Las líneas de todos los nodos. Con un `pedido_id`, el pedido de punta a punta. | Lee `logs/<nodo>.log`. |
| Nodos | El comando para dar de alta un borde y si ya late. Si la intermedia está viva y a quién pide cada borde. | Lo mismo que Cachés y Directorios. |

La página no es un proxy ni una caché. No guarda archivos, no avisa a los bordes, no arranca contenedores y no escribe en el historial de ningún nodo. Un clic en un `pedido_id` lleva al historial de ese pedido.

## 5. Guion de las pruebas manuales

Cada fila dice qué hacer y qué tiene que verse. El historial queda en `logs/`.

| Casilla | Qué se hace | Qué se ve |
| --- | --- | --- |
| EXP-J10 Publicar y leer | En Orígenes, publicar `hola.txt`. En Lector, pedirlo dos veces. Publicar otro contenido y pedirlo. Eliminarlo y pedirlo. Listar. | `miss` y después `hit`. En Historial, el `hit` no tiene línea del origen. Tras el segundo `PUT`, en Cachés la copia sale `invalidada` y el pedido siguiente es `miss` con la versión 2. Tras el `DELETE`, `file_doesnt_exist` y la copia sale `ausente`. `indice.txt` deja de listarlo. |
| EXP-J11 Dos ciudades | `docker/expo.sh lector 1 uno.txt` y `docker/expo.sh lector 2 uno.txt`. Después `docker/expo.sh parar borde-1` y repetir el lector de la ciudad 1. | En `logs/directorio-*.log`, la pregunta de cada ciudad y el borde de su red primero. Pasada la concesión (6 s), el lector de la ciudad 1 recibe otro borde. |
| EXP-J05 Agregar y quitar una ciudad | `docker/expo.sh ciudad 4`, `docker/expo.sh lector 4 uno.txt`, y después `docker/expo.sh quitar borde-4`. | En Directorios aparece `borde-4`; en Cachés sale con la marca «alta nueva». El DNS de esa red da primero `172.28.4.24`. Al quitarlo, sale de Directorios a los 6 s y un lector de otra ciudad sigue pidiendo. |
| EXP-J06 Agregar y quitar un nodo | `docker/expo.sh alta borde-8 172.28.1.28`. Publicar un cambio de un archivo que ese borde tenga. `docker/expo.sh quitar borde-8`. | En Nodos, «late en el directorio». Tras el `PUT`, su copia sale `invalidada`: el aviso le llegó por la intermedia. Al quitarlo, un pedido se resuelve por otro borde. |
| EXP-J07 Apagar y levantar el origen que escribe | `docker/expo.sh parar origen-1`. Pedir un archivo que ningún borde tenga. Publicar. `docker/expo.sh arrancar origen-1`. | En Orígenes, `origen-1` sale «no contesta». El archivo llega: en Historial, `nodo_caido destino=origen-1` y la respuesta de otro origen. A los 8 a 10 s, `origen-2` sale como `primario` con mandato 2 y la página publica en él. Al volver, `origen-1` queda de `respaldo` con los mismos archivos. **Cambió respecto al texto de la casilla**: antes el respaldo contestaba `403` para siempre; ahora contesta `403` solo hasta que asume. |
| EXP-J08 Apagar y levantar una réplica | `docker/expo.sh parar origen-3`. Publicar dos veces. `docker/expo.sh arrancar origen-3`. | El `PUT` contesta con `réplica: origen-2=aplicado,origen-3=sin_respuesta`. Al volver, `origen-3` enseña las mismas versiones y hashes. |
| EXP-J09 Modificar el origen y verlo en la réplica | Publicar uno nuevo, reemplazarlo y eliminarlo, mirando las tres tarjetas de Orígenes. Después, cambiar a mano un archivo en `expo/origen-1/` y pedirlo al origen (`curl http://localhost:8000/uno.txt`), o esperar a que un borde lo revalide. | Las tres tarjetas cambian a la vez. El cambio a mano sube la versión y en Historial sale `cambio_de_disco`; las otras dos tarjetas lo enseñan sin otro `PUT`. |
| EXP-J12 Borde caído y aviso perdido | `docker/expo.sh parar borde-2`. Publicar un cambio. `docker/expo.sh arrancar borde-2`. | El lector sigue recibiendo el archivo por otro borde. Al volver, `borde-2` recarga su volumen y compara con arriba: la copia vieja no sale como `hit`. |
| EXP-J13 Frescura, expulsión y origen callado | Pedir un archivo y mirar Cachés 30 s. Publicar tres archivos de 80 bytes y pedirlos por el mismo borde. Parar los tres orígenes y pedir. | La copia pasa de `fresca` a `obsoleta`; el pedido siguiente `revalida`. Con 160 bytes de capacidad, el tercer archivo expulsa al primero de la tabla (`expulsion` en Historial). Con los orígenes parados: `sirve_obsoleta` hasta 60 s después de vencer, y después `rechaza`. |
| EXP-J14 Volumen, reinicio e intermedia | `docker/expo.sh parar borde-1` y `arrancar borde-1`. Después `docker/expo.sh parar intermedia` y pedir un archivo nuevo. | Las copias de `borde-1` vuelven. Con la intermedia parada, en Cachés cada borde sale «intermedia apartada: pide directo al origen» y el `PUT` contesta `bordes avisados: borde-1,borde-2,borde-3`. **Cambió respecto al texto de la casilla**: con `salto_al_origen` el borde sí salta al origen. |
| EXP-J15 Varios a la vez y archivo grande | Varios `docker/expo.sh lector N archivo` a la vez. Un archivo de 1 GB se publica con `curl -T archivo http://localhost:8000/grande.bin` (la página publica hasta 8 MB) y se pide con un lector. | Cada lector recibe el suyo. Para el archivo grande hay que subir `capacidad` y `timeout_segundos` en el JSON, como en F2-J17. |

## 6. El navegador de esta máquina como cliente

Para enseñarle al profesor: Firefox de esta computadora abre `http://cdn.ejemplo.com/<archivo>`. El navegador solo escribe el nombre. No elige borde y no lleva la lista. El DNS de la CDN le da las IP de los bordes vivos; Firefox pide a la primera.

Eso no ocurre solo. El DNS de Ubuntu (`127.0.0.53`) no conoce `cdn.ejemplo.com`. Los directorios sí: `172.28.0.31`, `172.28.0.32` y `172.28.0.33`, puerto 53, dentro de `p20`. Además el host tiene que alcanzar esas IP y las de los bordes (`172.28.1.21`, `172.28.2.22`, `172.28.3.23`, puerto 80). Los bordes no publican el 80 en `localhost`.

No se pone `cdn.ejemplo.com` en `/etc/hosts`: eso clava una IP y el navegador deja de preguntar al DNS.

La pestaña Lector de `http://localhost:8080` ya hace el mismo camino; ahí el cliente es el panel. `docker/expo.sh lector 1 uno.txt` lo hace desde un contenedor de la ciudad 1. Esta sección es para que el cliente sea Firefox de esta máquina.

Hace falta administrador para `resolvectl`. El nombre del puente de Docker cambia en cada `levantar`: se busca por la IP `172.28.0.1`.

### Antes

Cerrar Windscribe. Si el cortafuegos de Windscribe sigue puesto, `docker/p20-lan.sh`. El WiFi puede estar apagado: esta red es local.

```bash
cd "/home/nebur02/Documents/4to Año/Distribuido/Distributed_SystemFP"
docker/expo.sh levantar
docker/expo.sh estado
```

Esperar 8 s. Tienen que estar los once contenedores `Up`.

### Comprobar que el host llega a `p20`

```bash
ping -c 1 -W 1 172.28.0.31
ping -c 1 -W 1 172.28.1.21
dig @172.28.0.31 cdn.ejemplo.com
```

El ping tiene que contestar. `dig` tiene que devolver las IP de los bordes vivos. Si el ping falla, el host no llega al puente: Windscribe u otro cortafuegos.

### Decirle a esta máquina que pregunte a la CDN

```bash
PUENTE=$(ip -4 -o addr show | awk '/inet 172.28.0.1\// {print $2}')
echo "puente: $PUENTE"
sudo resolvectl dns "$PUENTE" 172.28.0.31 172.28.0.32 172.28.0.33
sudo resolvectl domain "$PUENTE" '~ejemplo.com'
resolvectl query cdn.ejemplo.com
```

`resolvectl query` tiene que devolver las IP de los bordes. El `~ejemplo.com` manda solo esa zona a nuestro DNS; el resto de nombres sigue igual.

### Abrir el archivo

En Firefox:

```text
http://cdn.ejemplo.com/uno.txt
http://cdn.ejemplo.com/alto.txt
http://cdn.ejemplo.com/indice.txt
```

Tiene que verse el archivo. La barra de direcciones sigue en `cdn.ejemplo.com`. En `logs/directorio-1.log` queda la pregunta DNS. En `logs/borde-N.log` queda el `miss` o el `hit`.

Si Firefox dice que no encuentra el servidor: volver a `resolvectl query cdn.ejemplo.com`. Si esa orden sí resuelve, recargar Firefox (a veces guarda el fallo anterior).

### Al terminar

Devolver el DNS de esta máquina y bajar la red:

```bash
PUENTE=$(ip -4 -o addr show | awk '/inet 172.28.0.1\// {print $2}')
sudo resolvectl revert "$PUENTE"
docker/expo.sh bajar
```

## 7. Qué falta

- Las casillas EXP-J05 a EXP-J16 son pruebas manuales de Rubén y Samy: este documento las prepara, no las cierra. La red de once nodos ya se levantó una vez, en la corrida de EXP-R05. Los tres cortes de EXP-J16 ya se corrieron una vez, con los nodos vivos.
- El texto de EXP-J07 y EXP-J14 en `schedule.md` describe el comportamiento anterior al 1 ene. Hay que decidir si se cambia el texto o se apaga `origenes` o `salto_al_origen` para esas dos corridas.
- Las casillas EXP-J17–J32 son los fallos que internet puede provocar y esta receta aún no puede correr: partir el núcleo, cortar un solo sentido, retrasar un mensaje, y mirar el servicio en cada corte. EXP-J17 pide las órdenes. El detalle está en `schedule.md`.
