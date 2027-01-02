# Distributed_SystemFP

Proyecto final de Sistemas Distribuidos. Tema **P20 — Caché de contenido en el borde y red de distribución**.

Equipo: Rubén Martínez Rojas (C411) y Samy R. Sosa Justiz (C412).

La arquitectura actual, ya sin Ray, está en [informe-arquitectura.pdf](informe-arquitectura.pdf). El prototipo de la primera entrega está en [informe-fase1.pdf](informe-fase1.pdf). El enunciado del tema es [P20](https://matcom.github.io/distributed-systems-2026/es/projects/p20-edge-cache/).

Este README describe el sistema que hay ahora en `main`: la red de la exposición, con tres orígenes, una intermedia, tres bordes, tres directorios y la página.

## Qué es el sistema

El **origen** guarda los archivos de verdad y es dueño de la versión: un número que sube cada vez que el archivo cambia. Hay tres orígenes. Uno escribe: acepta crear, cambiar o borrar. Los otros dos son copias de respaldo. Reciben cada cambio cuando contestan, pueden entregar un archivo si hace falta, y publican solo cuando asumen el papel de escritor.

El **borde** es la caché cercana a quien pide. Hay tres, uno por ciudad. Una **ciudad** es un grupo de máquinas en la misma red pequeña.

La **intermedia** es otra caché, en el medio. Los tres bordes le piden a ella, y ella pide al origen. Si las tres ciudades piden el mismo archivo, el origen lo entrega una sola vez.

El **directorio** sabe quién está vivo y en qué dirección. También contesta el nombre de la red, `cdn.ejemplo.com`. Ese servicio de nombres es el DNS. Hay tres directorios.

El **lector** pide un archivo. Solo conoce `cdn.ejemplo.com`. Pregunta el nombre, recibe direcciones de bordes vivos y pide a la primera. Si esa no contesta o no entrega, prueba la siguiente. No habla con el origen.

**Quien publica** crea, cambia o borra un archivo. Habla solo con el origen que escribe.

**Quien opera** mira la red: qué hay guardado, quién está vivo y qué pasó con un pedido. Para eso está la página de la exposición. La página no guarda archivos y ningún pedido del lector pasa por ella.

Cada máquina anota lo que hizo en su **historial**. Un **pedido** se puede seguir de una máquina a otra con el `pedido_id`.

## Qué se puede pedir

El lector pide un archivo por su nombre. También puede pedir la lista, `indice.txt`. Esa lista es un archivo más: pasa por la caché y se avisa igual cuando cambia.

Quien publica crea o reemplaza un archivo, o lo borra. En los dos casos la versión sube en uno. El borde rechaza esas dos operaciones.

Al pedir un archivo, la respuesta termina de una de estas cinco maneras: `hit`, `miss`, `sirve_obsoleta`, `file_doesnt_exist` o `rechaza`. El significado de cada una está en [docs/contrato.md](docs/contrato.md).

## Qué promete

Si el borde entrega una copia que todavía está al día, el origen no ve ese pedido.

Una copia se considera al día durante 30 segundos, más un poco de azar de hasta 3 segundos. Pasado ese tiempo, el borde pregunta antes de entregarla.

Si el origen avisa que un archivo cambió, el borde marca la copia y deja de darla. La copia vieja no vuelve a salir por el camino del contenido vencido.

Si el aviso no llega a un borde, la copia vieja se puede seguir dando solo hasta que venza su tiempo de vida: como mucho 33 segundos. Con la intermedia en el camino, esa espera se suma una vez más.

Si el origen no contesta, el borde puede entregar una copia vencida durante 60 segundos después de vencer (`STALE_LIMIT`). Pasado ese límite, ese borde ya no la entrega.

Publicar lo acepta el origen que en ese momento escribe. Cuando quien publica recibe que el cambio se aceptó, el archivo y su versión ya están en el disco de ese origen.

Si se apagan dos máquinas del servicio, queda al menos una de cada tipo que hace falta. Un origen vivo sigue entregando archivos ya publicados. Si se apagó el que escribe, publicar vuelve cuando otro origen asume, al cabo de unos segundos. Cuando las dos máquinas vuelven, cada una se reintegra sola.

## Qué no promete

El lector no ve siempre la última versión. Mientras la copia está al día, o durante un corte, puede recibir una anterior. Dos bordes pueden dar versiones distintas en ese rato.

El que escribe se elige por el orden de la lista. Basta con un origen vivo.

Los mensajes viajan en claro (`cifrado = false`). Las promesas valen suponiendo que cada mensaje llega de quien dice llegar.

## Arquitectura

La red del servicio tiene diez máquinas. Cada una corre un solo programa. En la exposición cada una es un contenedor de Docker, con su propia dirección. Docker arranca esas cajas. No reparte pedidos ni guarda archivos.

| Pieza | Cuántas | Dirección en la exposición | Programa |
| --- | --- | --- | --- |
| Orígenes | 3 | `172.28.0.10`, `.11`, `.12` | `fase2/cmd/origen` |
| Intermedia | 1 | `172.28.0.20` | `fase2/cmd/borde` |
| Bordes | 3, uno por ciudad | `172.28.1.21`, `172.28.2.22`, `172.28.3.23` | `fase2/cmd/borde` |
| Directorios | 3 | `172.28.0.31`, `.32`, `.33` | `fase2/cmd/directorio` |

Fuera de esas diez hay tres programas más: el lector, quien publica, y la página en `172.28.0.40`. Si la página se apaga, la red sigue igual.

```text
 quien publica                         lectores
      │                                   │
      │ PUT / DELETE                      │ GET http://cdn.ejemplo.com/<archivo>
      ▼                                   ▼
 origen-1 (escribe) ──copia──► origen-2, origen-3
      │
      │ pide / aviso
      ▼
 intermedia
      │
      ├── borde-1 (ciudad 1)
      ├── borde-2 (ciudad 2)
      └── borde-3 (ciudad 3)

 directorio-1, directorio-2, directorio-3
      ▲ avisos de vida cada 2 s
      └── DNS: cdn.ejemplo.com → IP de los bordes vivos
```

Hay tres caminos, y los tres están en el código del proyecto.

1. La puerta de los clientes. El lector le habla al borde y quien publica al origen, con el mismo tipo de mensaje que usa un navegador.
2. El canal entre máquinas. Borde, intermedia, origen y directorio se hablan por `fase2/transporte`: una conexión a una dirección escrita, un mensaje, una respuesta, un intento y un plazo de 2 segundos.
3. El DNS. El lector pregunta `cdn.ejemplo.com` a un directorio. El mensaje se arma y se lee a mano.

Si la intermedia no contesta, el borde pide él mismo al origen. Si el origen que escribe no contesta, se prueba otro origen. El aviso de que un archivo cambió va del origen a la intermedia, y de la intermedia a los bordes. Si la intermedia no recibe el aviso, el origen avisa él mismo a cada borde.

Cada máquina avisa a cada directorio, cada 2 segundos, que sigue viva. Una máquina desaparece de la lista cuando pasa 6 segundos sin avisar.

El detalle de cada pieza, de un pedido de punta a punta y de dos fallos a la vez está en [informe-arquitectura.pdf](informe-arquitectura.pdf).

## La página

Se abre en el navegador y tiene seis pantallas.

| Pantalla | Qué enseña |
| --- | --- |
| Orígenes | Cada origen: si escribe o copia, el mandato, a quién sigue, y cada archivo con su versión. Desde aquí también se publica o se borra. |
| Cachés | Cada borde y la intermedia: cada copia, su versión, su tamaño y si está al día, vencida, marcada o ausente. |
| Directorios | Qué máquinas da por vivas cada directorio, con su papel y su dirección. |
| Lector | Pide un archivo por el nombre de la red y enseña el archivo, qué pasó y quién lo entregó. |
| Historial | Las líneas de todas las máquinas. Con un `pedido_id`, el recorrido de punta a punta. |
| Nodos | El mandato para dar de alta un borde, si ese borde ya avisa que está vivo, y si la intermedia está viva. |

Mirar orígenes, cachés y directorios es una lectura: no baja archivos y no cuenta como pedido del lector.

## Cómo correr la fase 2

Go 1.22 o superior, sin bibliotecas externas. Desde la raíz del repositorio:

```text
go test ./fase2/... -race            # todas las pruebas (unos 4 minutos; lanza procesos de verdad)
go run ./fase2/cmd/expo              # la red entera en esta máquina, con la página en http://127.0.0.1:8080
go run ./fase2/cmd/dosfallos         # mata cada par de tipos de nodo y comprueba que la red sigue y se recupera
go run ./fase2/cmd/demo              # la demostración con fallos, leyendo por el nombre de la CDN (necesita dos IP locales)
```

`cmd/expo` levanta tres directorios, tres orígenes, la intermedia, tres bordes y la página. En su terminal se escribe `matar borde-2`, `lanzar borde-2`, `borde borde-4` (alta de un borde nuevo), `nodos` o `salir`.

Un nodo suelto se arranca con `go run ./fase2/cmd/origen`, `cmd/borde`, `cmd/directorio`, `cmd/cliente` o `cmd/panel`, cada uno con `-config <json>` y `-nombre <nodo>`. Los JSON de ejemplo están en `fase2/config*.json`.

### La red de la exposición en Docker

Un `docker run` por nodo. No hay compose. La receta completa está en [docs/fase2/exposicion.md](docs/fase2/exposicion.md).

```text
docker/expo.sh imagen              # docker build -t p20:expo .
docker/expo.sh levantar            # crea la red p20 y arranca los once nodos
docker/expo.sh estado              # qué contenedores hay y en qué estado
docker/expo.sh logs borde-1        # docker logs -f borde-1
docker/expo.sh parar borde-2       # docker stop: el nodo deja de latir
docker/expo.sh arrancar borde-2    # docker start: vuelve con su IP
docker/expo.sh alta borde-8 172.28.1.28
docker/expo.sh ciudad 4
docker/expo.sh lector 1 uno.txt
docker/expo.sh partir borde-origen borde-1
docker/expo.sh partir ciudad 1
docker/expo.sh partir lados
docker/expo.sh reparar
docker/expo.sh bajar
```

La página queda en `http://localhost:8080`. La configuración de esa red es `fase2/config.docker.expo.json`: TTL de 30 s, `STALE_LIMIT` de 60 s, capacidad de 160 bytes, jerarquía, salto al origen, tres orígenes y tres directorios.

Partir la red corta el camino entre nodos vivos y se puede reparar. Apagar un contenedor es otra cosa: mata el programa.

Si Windscribe u otro cortafuegos impide que esta máquina alcance `172.28.0.0/16`, `docker/p20-lan.sh` deja pasar esa red. Para abrir `http://cdn.ejemplo.com/<archivo>` en el navegador de esta máquina, los pasos están en la sección 6 de [docs/fase2/exposicion.md](docs/fase2/exposicion.md).

## Cómo correr la fase 1 (prototipo con Ray)

Python 3.9 o superior y Ray (`pip install -r requirements.txt`). Desde la raíz del repositorio:

```text
python3 -m fase1.arrancar_sistema      # origen, dos bordes y cliente: miss, hit, file_doesnt_exist
python3 -m fase1.escenarios todos      # TTL, LRU, selector, invalidación, aviso perdido, revalidación, partición
python3 -m fase1.checklist             # los diez comportamientos comprobados en logs/ (~40 s)
```

Esa corrida usa TTL de 30 s y `STALE_LIMIT` de 60 s. Una corrida corta los acorta con `P20_TTL=3 P20_STALE_LIMIT=4`.

## Dónde está cada documento

| Qué | Dónde |
| --- | --- |
| Tablero de tareas | [schedule.md](schedule.md) |
| Arquitectura actual, sin Ray | [informe-arquitectura.pdf](informe-arquitectura.pdf) |
| Receta de la exposición | [docs/fase2/exposicion.md](docs/fase2/exposicion.md) |
| Decisiones de la fase 2 | [docs/fase2/decisiones.md](docs/fase2/decisiones.md) |
| Mapa del código y corridas de la fase 2 | [docs/fase2/codigo.md](docs/fase2/codigo.md) |
| Diseño nativo | [docs/fase2/diseno-nativo.md](docs/fase2/diseno-nativo.md) |
| Diagrama de la fase 2 | [docs/fase2/diagrama.md](docs/fase2/diagrama.md) |
| Explicaciones con palabras propias | [docs/fase2/explicaciones.md](docs/fase2/explicaciones.md) |
| Lo visible desde fuera al pedir un archivo | [docs/contrato.md](docs/contrato.md) |
| Informe de la fase 1 | [informe-fase1.pdf](informe-fase1.pdf) |
| Decisiones, código y diagrama de la fase 1 | [docs/decisiones.md](docs/decisiones.md), [docs/codigo.md](docs/codigo.md), [docs/diagrama.md](docs/diagrama.md) |
| Uso de asistentes de IA | [ai_use.md](ai_use.md) |

## Registro de operaciones

Origen, bordes, intermedia, directorios, selector y cliente anotan cada operación relevante en un historial de texto. El historial sirve para seguir un pedido de punta a punta y comprobar qué rama de la regla se tomó. No se guarda el contenido del archivo: solo la decisión y los datos que la justifican.

Todas las anotaciones pasan por una única función compartida:

```text
registrar(nodo, pedido_id, operacion, datos...)
```

En la fase 2 esa función es `fase2/registro.Registrar`. Nadie escribe el historial por su cuenta. Así el formato es el mismo en todos los programas.

### Identificador de pedido

El cliente crea un `pedido_id` al armar la solicitud y lo incluye en el mensaje. El borde lo copia cuando habla con la intermedia o con el origen, y el origen lo copia en su propia línea. Si el lector es un navegador y no manda el identificador, lo crea el borde. Filtrar el historial por ese identificador muestra el recorrido completo del pedido.

### Qué se anota

Cada operación del sistema produce una línea. Estas son las que cierran un pedido o una publicación:

| Quién | Operación | Qué queda escrito |
| --- | --- | --- |
| Cliente | `solicitud` | Recurso y borde elegido |
| Cliente | `respuesta` | Versión recibida y resultado (`hit`, `miss`, `sirve_obsoleta`, `rechaza` o `file_doesnt_exist`) |
| Borde | `hit` | Recurso, versión y estado `fresca` |
| Borde | `miss` | Recurso y causa: `no_esta`, `expirada`, `invalidada` o `supera_limite` |
| Borde | `pide_origen` | Recurso y versión local, si había |
| Origen | `responde` | Recurso y versión entregada |
| Borde | `guarda` | Recurso, versión y expiración |
| Borde | `expulsion` | Recurso que sale, política y recurso que entra |
| Origen | `invalidar` | Recurso, versión nueva y cachés avisadas |
| Borde | `invalidacion_recibida` o `invalidacion_perdida` | Recurso |
| Borde | `revalida` | Versión local, versión del origen, y si renovó o bajó otra |
| Borde | `origen_no_responde` | Recurso, segundos de obsolescencia y `STALE_LIMIT` |
| Borde | `sirve_obsoleta` o `rechaza` | La rama que tomó la regla |
| Cualquiera | `timeout` o `nodo_caido` | A quién se llamó y que no contestó |

Un miss también se anota cuando la copia está guardada y no se puede usar: expirada, invalidada o por encima de `STALE_LIMIT`. No solo cuando el archivo falta.

La edad de la copia, la expiración y `STALE_LIMIT` se escriben como datos de la línea. Quien lee el historial no tiene que recalcularlos.

Otras líneas de la red actual, entre ellas `salta_al_origen`, `aviso_directo`, `publica`, `cambio_de_disco` y los avisos de vida, están descritas en [docs/fase2/codigo.md](docs/fase2/codigo.md).

### Formato de una línea

Cada línea lleva siempre la hora, el nodo, el `pedido_id` y la operación. El resto son los datos de esa operación.

Un primer pedido, resuelto contra el origen:

```text
12:01:03.120 cliente pedido=7d2 solicitud recurso=apunte.pdf fuente=borde-1
12:01:03.131 borde-1 pedido=7d2 miss recurso=apunte.pdf causa=no_esta
12:01:03.140 borde-1 pedido=7d2 pide_origen recurso=apunte.pdf
12:01:03.155 origen-1 pedido=7d2 responde recurso=apunte.pdf version=1
12:01:03.160 borde-1 pedido=7d2 guarda recurso=apunte.pdf version=1 expira=12:01:33
12:01:04.010 cliente pedido=7d2 respuesta version=1 resultado=miss
```

Una copia vencida, con el origen inalcanzable y dentro del límite:

```text
12:11:20.004 borde-1 pedido=9af origen_no_responde recurso=apunte.pdf edad_segundos=40 stale_limit=60
12:11:20.008 borde-1 pedido=9af sirve_obsoleta recurso=apunte.pdf version=4
```

### Dónde se guarda

Cada nodo abre un archivo al arrancar y agrega ahí una línea por operación:

```text
logs/origen-1.log
logs/origen-2.log
logs/origen-3.log
logs/intermedia.log
logs/borde-1.log
logs/borde-2.log
logs/borde-3.log
logs/directorio-1.log
logs/cliente.log
```

La misma línea se muestra en la consola de ese programa, para verla mientras corre. El directorio `logs/` no se versiona.

Para reconstruir un pedido:

```text
grep "pedido=7d2" logs/*.log
```

Los aciertos y los fallos se cuentan a partir de las líneas `hit` y `miss`. Esa cuenta es la que permite decir si la caché está sirviendo de algo.

## Transporte y cifrado

La comunicación entre las máquinas del servicio pasa siempre por un único punto de transporte. La lógica de caché, versiones, invalidación, revalidación y registro no abre sockets.

Origen, intermedia, bordes y directorios se hablan solo con estas dos operaciones:

```text
enviar(destino, mensaje)
recibir() -> mensaje
```

Por encima de esas operaciones el mensaje sigue siendo HTTP en claro: recurso, versión, `pedido_id` e invalidación. `enviar` y `recibir` usan TCP. El DNS usa UDP, también desde `fase2/transporte`. Con ese canal se construye y se prueba el resto del sistema.

El cifrado queda apagado en la configuración:

```text
cifrado = false
```

Con `false`, el transporte abre el socket y escribe el mensaje tal cual.

## El problema que resuelve

Las cachés reducen la distancia entre el contenido y los clientes. La distribución de copias introduce consistencia y obsolescencia: un borde puede seguir atendiendo cuando perdió el camino al origen, y un aviso de invalidación puede retrasarse, perderse o llegar solo a algunos nodos.

El sistema tiene que elegir fuente, distinguir acierto y fallo, expulsar cuando se llena, controlar versión y frescura, invalidar y revalidar, tratar fallos de nodos, y decir bajo qué condición se permite servir una copia obsoleta. Esas decisiones, ya tomadas para el sistema nativo, están juntas en [docs/fase2/decisiones.md](docs/fase2/decisiones.md), entrada del 28 dic «Las decisiones que el README dejó abiertas, juntas (F2-J14)».
