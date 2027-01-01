# Diseño nativo (fase 2)

Las ocho respuestas que pide el tablero para el sistema sin Ray: un programa por nodo, en Go, cada uno en su proceso, sin memoria compartida. Las secciones 1 a 4 las redacta Samy (F2-S12–S15) y las revisa Rubén. Las secciones 5 a 8 las redacta Rubén (F2-R09–R12) y las revisa Samy. F2-J08 las da por cerradas cuando las ocho están revisadas por los dos.

Lo visible desde fuera sigue en `docs/contrato.md`. Qué hacía Ray y aquí se hace a mano está en `docs/mapa-ray.md` y en la tabla nativa de `docs/fase2/decisiones.md`. El código está descrito en `docs/fase2/codigo.md`. Cada decisión citada aquí está en `docs/fase2/decisiones.md` con su fecha y su título.

## 1. Protocolo: quién habla con quién y qué campos viajan (F2-S12, Samy)

Todo es HTTP/1.1 en claro (`cifrado = false`). El recurso va en la ruta, la versión y el `pedido_id` en cabeceras, y el archivo en el cuerpo, como bytes que no se interpretan. Hay dos transportes. El lector y quien publica usan `net/http` de la biblioteca estándar: un navegador o `curl` tienen que poder hablar con el sistema. Entre nodos del sistema (borde, intermedia, origen y respaldo), el mismo mensaje HTTP viaja por `fase2/transporte`: una conexión TCP, un envío con su largo delante, una respuesta, un intento y un plazo (entradas del 4 dic «`enviar` y `recibir` marcan una sola vez» y del 6 dic «HTTP sobre `enviar/recibir`; el origen tiene dos oyentes»).

| Quién → quién | Mensaje | Cabeceras que van | Respuestas |
| --- | --- | --- | --- |
| lector (navegador o `cmd/cliente`) → borde, por `net/http` | `GET /<recurso>` | `X-Pedido-Id` (si no viene, el borde lo crea) | `200` con el archivo, `X-Resultado: hit\|miss\|sirve_obsoleta`, `X-Version` y `X-Pedido-Id`; `404` con `X-Resultado: file_doesnt_exist`; `503` con `X-Resultado: rechaza`; `405` a `PUT` y `DELETE` |
| borde → `siguiente` (la intermedia o el origen), y la intermedia → origen, por el canal | `GET /<recurso>` | `X-Pedido-Id` (el del lector) y `X-Version-Local` solo si revalida | `200` con el archivo y `X-Version`, más `X-Misma: no` si venía versión; `304` sin cuerpo, con `X-Version` y `X-Misma: si`; `404` con `X-Resultado: file_doesnt_exist`, y con `X-Version` si el origen o el respaldo saben en qué versión se borró; `503` con `X-Resultado: rechaza` si `siguiente` es la intermedia y no tiene nada que entregar |
| nodo pegado al origen (cada borde en la corrida plana, la intermedia con jerarquía) → respaldo, por el canal, solo si el primario no contestó o está apartado (F2-R17) | el mismo `GET /<recurso>` | las mismas: `X-Pedido-Id` y `X-Version-Local` si revalida | las mismas `200`, `304` y `404`; un `404` sin `X-Version`, o con una menor que la conocida, no confirma un borrado |
| quien publica (`curl`) → origen primario, por `net/http` | `PUT /<recurso>` con el archivo; `DELETE /<recurso>` | `X-Pedido-Id` (opcional) | `200` con `X-Version`, `X-Bordes-Avisados` y `X-Respaldo`; `404` en el `DELETE` de algo que no estaba; `413` si el cuerpo pasa de 2 GiB; `400` si el nombre no es válido; `500` si no se pudo escribir el archivo o guardar `.estado.json` (en el segundo caso el aviso y la réplica salen igual) |
| quien publica → respaldo | `PUT` o `DELETE` | — | `403` con `X-Resultado: rechaza`: el respaldo no publica |
| origen → cada borde de la lista, o solo la intermedia si `jerarquia`; intermedia → bordes de su paquete, por el canal | `POST /_invalidar/<recurso>`, sin cuerpo | `X-Pedido-Id` (el del `PUT` o el `DELETE`), `X-Version` nueva y `X-Resultado: file_doesnt_exist` si se borró | `200`: aplicó el aviso; `202`: lo recibió y no lo aplicó (el aviso perdido simulado); `400`: `X-Version` falta, no es un entero o es menor que 1, y no se aplica; con cualquier cosa que no sea `200` ni `202`, el origen anota el destino en `sin_respuesta=` |
| primario → respaldo, por el canal | `POST /_replica/<recurso>`, con el archivo salvo en un borrado | `X-Pedido-Id`, `X-Seq`, `X-Version`, `X-Hash` y `X-Borrado` | `200` con `X-Replica: aplicado` o `duplicado`; `409` con `X-Replica: hueco`; `400` si el hash no es el del cuerpo |
| respaldo → primario, por el canal | `GET /_bitacora` | `X-Pedido-Id` y `X-Desde` (su `aplicado_hasta`) | `200` con JSON: `seq_actual` y las líneas posteriores (`seq`, recurso, versión, hash, borrado) |
| respaldo → primario, por el canal, después de `/_bitacora` | `GET /<recurso>`, uno por cada nombre de esa cola cuya última línea no sea un borrado | `X-Pedido-Id` (el que disparó la puesta al día) | `200` con el archivo y `X-Version`; `404` si ya se borró. La bitácora dice qué cambió y no lleva bytes: los bytes viajan aquí |

Mensajes que añadió el 26 dic (nota del 28 dic). Los tres primeros solo existen si la configuración trae `directorios`; el último existe siempre.

| Quién → quién | Mensaje | Cabeceras o campos que van | Respuestas |
| --- | --- | --- | --- |
| cada nodo → cada directorio, por el canal, cada 2 s | `POST /_latido/<nombre>`, con JSON: rol, direcciones y encarnación | — | `200` con la foto (`completa` y la lista de nodos vivos); `409` si ese nombre ya late con una encarnación mayor; `400` si el cuerpo no es válido |
| cualquier nodo → directorio, por el canal | `GET /_nodos` | — | `200` con la misma foto en JSON |
| lector → directorio, por UDP (DNS, RFC 1035) | pregunta `A` de `cdn.ejemplo.com` | el identificador de la pregunta | las IP de los bordes vivos que atienden en `puerto_lector`, primero las de la red de quien pregunta, TTL 1 s; `NXDOMAIN` para otro nombre; `SERVFAIL` si no hay bordes |
| lector → borde | `GET /indice.txt` | las de cualquier `GET` | la lista de nombres, uno por línea; es un recurso más. `PUT` y `DELETE` de ese nombre en el origen dan `400` |

El DNS es el único mensaje que no es HTTP ni viaja por `transporte` TCP: es un datagrama UDP, abierto también en `fase2/transporte` (`udp.go`). Las decisiones están en `docs/fase2/decisiones.md`, entradas del 26 dic «Directorio propio de nodos vivos», «El DNS vive en el directorio y da varias IP» y «La lista de archivos es un recurso, `indice.txt`».

Reglas que fija el protocolo:

- **El cuerpo es el archivo tal cual.** No hay JSON ni un formato propio alrededor del archivo: HTTP ya lo delimita con `Content-Length`. Ray hacía esa serialización solo. El tope es 2 GiB y un cuerpo mayor se rechaza; no se recorta (entrada del 20 dic «Una imagen, un `docker run` por nodo, y el cuerpo viaja como bytes»). JSON solo hay en los mensajes internos que no llevan archivos: la respuesta de `/_bitacora`, el cuerpo y la respuesta de `/_latido` y la respuesta de `/_nodos`.
- **Los nombres son los del historial.** `X-Resultado` lleva exactamente los resultados del contrato (`hit`, `miss`, `sirve_obsoleta`, `rechaza`, `file_doesnt_exist`). Quien lee un log y quien lee una respuesta ven las mismas palabras.
- **`304` quiere decir «misma versión»**, como `If-None-Match` y `Not Modified` en HTTP. La pregunta y la bajada son la misma llamada; solo cambia si viajan bytes. Vale en cada salto, porque el de abajo no sabe si arriba hay otra caché o el origen (entrada del 20 dic «Cada caché pide a `siguiente` y la intermedia no atiende clientes»).
- **La escritura no pasa por la caché.** El borde responde `405` a `PUT` y `DELETE`, y el respaldo `403`.
- **Un recurso es un nombre de archivo simple**: sin `/` ni `\`, y sin empezar por `.` ni por `_`. Las rutas que empiezan por `_` son las internas (`/_invalidar`, `/_replica`, `/_bitacora`, `/_latido` y `/_nodos`). Los archivos de estado (`.estado.json`) empiezan por punto, así que ningún nodo los sirve ni los acepta como recurso.
- **Las rutas internas solo existen en el canal.** `/_replica` y `/_bitacora` las atiende `CanalHandler`; el puerto `net/http` de quien publica no las tiene. `/_invalidar` la atiende el canal de cada borde y de la intermedia, no la puerta del lector. `/_latido` y `/_nodos` las atiende el canal del directorio.

## 2. Identidad de recurso y `pedido_id`; arranque estático y lista de miembros (F2-S13, Samy)

**Identidad de recurso.** Un recurso es su nombre de archivo en la carpeta del origen (`contenido/`). Dos nodos hablan del mismo recurso si usan el mismo nombre; no hay un identificador aparte. Lo que distingue dos versiones es el número de versión del origen, un entero que empieza en 1. Sube con cada `PUT` y cada `DELETE`, aunque el contenido sea igual, y cada vez que el hash SHA-256 del archivo en disco cambia por fuera. El entero y el hash se guardan en `<contenido>/.estado.json`, así que un reinicio no vuelve a numerar desde 1. Un archivo que cambió con el proceso caído sube de versión al arrancar (entrada del 21 dic «La versión, el hash y la bitácora del origen viven en `.estado.json`»). Borrar un recurso no borra su entrada: si vuelve, la versión sigue subiendo. La versión la decide solo el primario; el respaldo copia la suya (sección 3).

**`pedido_id`.** Lo crea quien inicia el pedido: `cmd/cliente`, con seis dígitos hexadecimales como en la fase 1, o el borde si el lector es un navegador sin `X-Pedido-Id`. Viaja en `X-Pedido-Id` en todas las llamadas que ese pedido provoca (lector → borde → intermedia, si la hay → primario) y vuelve en la respuesta. Si el primario calla, el `GET` al respaldo lleva el mismo `pedido_id`. Una publicación tiene el suyo (si quien publica no lo manda, lo crea el origen), y ese mismo `pedido_id` lo llevan el aviso a cada borde y la línea al respaldo. `grep "pedido=<id>" logs/*.log` enseña el recorrido entero, también lo que disparó un `PUT`. Si una línea llega al respaldo con hueco, el `GET /_bitacora` y cada `GET /<recurso>` de esa puesta al día llevan el `pedido_id` de la publicación que la disparó; la puesta al día del arranque lleva la palabra `arranque`. El latido y la consulta al directorio no llevan `pedido_id`: no los provoca ningún pedido. Cuando varios clientes esperan la misma bajada (el colapso del 17 dic), cada uno conserva el suyo: el que baja anota `pide_origen` y los demás `espera_bajada junto=<el del que baja>`.

**Arranque estático.** No hay descubrimiento. `fase2/config.json` dice las direcciones del origen (`origen_http`, `origen_canal`), del respaldo (`respaldo`, `respaldo_http`), de la intermedia y la lista de bordes, con nombre, dirección del lector y canal. Todas son IP literales: el transporte no resuelve nombres, así que el resolver nunca elige el nodo. Cada programa lee ese archivo al arrancar: el cliente para saber a qué bordes pedir y en qué orden, el borde para saber cuál es su `siguiente`, el origen para saber a quién avisar y quién es su respaldo, y el respaldo para saber quién es el primario. El tablero acepta esta decisión si está justificada, y lo está: en una CDN real la lista de nodos la tiene el operador, no la descubren los nodos entre sí, y la red de la entrega (N=3 bordes, M=4 clientes) la armamos nosotros. Un borde que no está en la lista no recibe avisos ni pedidos. Sin `directorios`, añadirlo es editar el archivo y reiniciar a quien lo use; con `directorios` no hace falta (abajo).

**Lista de miembros.** Es esa lista, y es la misma en todos los nodos porque todos leen el mismo archivo. Nadie la cambia en caliente. «Vivo» o «caído» no es un estado de la lista: lo decide cada llamada (sección 8). El cliente aparta un borde que no contestó durante `evitar_borde_segundos` (10 s), y el nodo pegado al origen aparta al primario durante `ventana_primario_segundos` (F2-R17, 22 dic). Ninguno de los dos cambia la lista.

**Con directorio** (26 dic, opcional). Si la configuración trae `directorios`, lo anterior cambia: solo las direcciones de esos directorios se conocen de antemano. El primario, el respaldo, la intermedia y cada borde laten cada 2 s en todos (`POST /_latido/<nombre>`) con su rol, sus direcciones y su encarnación, y la respuesta trae la lista viva. Un borde que no está en ningún JSON entra así: arranca con `-nombre`, `-direccion` y `-canal`, se anuncia, y los demás lo ven en su siguiente latido. El cliente no se anuncia, porque nadie tiene que encontrarlo: `cmd/cliente` consulta `GET /_nodos` cada 2 s y elige entre los bordes vivos. Con `-dns` no consulta esa lista: pregunta el nombre de la CDN en cada pedido. Una concesión dura tres latidos, 6 s. Los directorios no se hablan: el nodo une lo que contesten y basta con uno. Si callan todos, vale la última lista. Cada llamada sigue marcando una IP literal, una vez. Sin `directorios`, todo queda como en los dos párrafos de arriba. Decisión: `docs/fase2/decisiones.md`, entrada del 26 dic «Directorio propio de nodos vivos». Cada directorio con `dns` contesta además `cdn.ejemplo.com` con las IP de los bordes vivos, primero las de la red de quien pregunta. Es para el lector, que no lleva la lista; los nodos no lo usan entre sí.

## 3. Qué se puede reintentar y cómo se reconoce un duplicado (F2-S14, Samy)

**Quién reintenta.** El transporte no reintenta nunca: un `Dial` por llamada y un plazo que cubre la llamada entera. El `Transport` de Go podría repetir un `GET` sobre una conexión cortada, y por eso no se usa entre nodos. El reintento lo decide quien llama. Dentro de un mismo pedido, siempre cambia de destino y nunca repite el mismo:

- **El cliente** manda el mismo `pedido_id` al siguiente borde del selector si uno no contesta o responde `rechaza`. Cada intento deja su línea `solicitud`. `file_doesnt_exist` es final: el borde contestó que el archivo no existe, y el cliente no prueba otro.
- **El cliente con `-dns`** pregunta el nombre a un directorio y, si calla, contesta con error o no da ninguna IP, pregunta al siguiente. El que falló queda al final durante `evitar_borde_segundos` (10 s). Si ninguno da una IP, el resultado es `rechaza`. Con las IP en la mano, vale el punto anterior.
- **El nodo pegado al origen** prueba el primario una vez y, si no contesta, el respaldo una vez (F2-R17, desde el 22 dic). Un `404` del primario no se prueba en el respaldo. Mientras el primario está apartado, los pedidos van al respaldo sin pagar el plazo. Un `404` del respaldo sin `X-Version`, o con una menor que la conocida, no es un borrado: anota `respaldo_no_confirma` y aplica `STALE_LIMIT` (26 dic).
- **El borde** no repite contra su `siguiente`: si no contesta, aplica `STALE_LIMIT` (F2-R06, desde el 22 dic): dentro de 60 s desde el vencimiento, y si la copia no está invalidada, `sirve_obsoleta`; si no, `rechaza`. Una segunda espera de 2 s no cambia la decisión y duplica la latencia. Si hay una bajada del mismo nombre en curso, los demás clientes la esperan en vez de salir otra vez. Desde el 30 dic, un mensaje que llegó y no se puede usar no cuenta como «no contesta»: se anota `respuesta_invalida` y `rechaza`. El mismo día, un `503` con `X-Resultado=rechaza` de `siguiente` sí aplica `STALE_LIMIT`: esa fuente no entregó el archivo.
- **El origen** no repite un aviso. El borde que no se enteró se pone al día al revalidar.
- **El primario** no repite una línea al respaldo. La línea se queda en la bitácora, y el respaldo la pide al arrancar o cuando la siguiente le llega con hueco.
- **Quien publica**: si su `PUT` no tiene respuesta, lo repite la persona.

Hay dos llamadas que sí vuelven al mismo destino. No son reintentos de un pedido, porque nadie está esperando ese resultado; son trabajo que se repite solo:

- **El latido.** Cada 2 s sale otro al mismo directorio, haya contestado el anterior o no. Es una ronda nueva con el estado actual, no el mensaje anterior otra vez. Repetirlo renueva la concesión y no cambia nada más.
- **La puesta al día del respaldo.** Si `GET /_bitacora` o la bajada de un archivo falla, esa pasada termina y `aplicado_hasta` no avanza. La siguiente ocasión (otro hueco u otro arranque) vuelve a pedir al mismo primario desde el mismo punto. No hay otro destino posible: el primario es el único que tiene la cola.

**Qué es seguro repetir.**

- `GET` no cambia nada. Solo puede subir la versión si alguien cambió el archivo a mano, y eso lo haría igual el primer `GET`.
- `POST /_invalidar` repetido marca una copia que ya estaba marcada.
- `POST /_replica` repetido: el respaldo compara `X-Seq` con su `aplicado_hasta` y contesta `duplicado` sin tocar nada. Una línea con versión menor o igual que la que ya tiene no cambia el archivo.
- `GET /_bitacora` repetido devuelve la misma cola, y aplicarla dos veces da el mismo resultado.
- `DELETE` repetido da `404` la segunda vez.
- **`PUT` no es idempotente en la versión.** Cada `PUT` sube la versión, aunque el contenido sea el mismo, y vuelve a avisar. Repetir un `PUT` que no tuvo respuesta deja el mismo contenido con una versión más. Los bordes marcan la copia y la vuelven a bajar: cuesta un miss y no da un resultado falso. Lo dice la carta al profesor (caso 6), y no hay un registro de publicaciones ya hechas.

**Cómo se reconoce un duplicado.** Hay dos mecanismos distintos:

- **En la réplica, por `seq`.** Es el único lugar donde un nodo guarda qué ya aplicó (`aplicado_hasta`), porque allí repetir o desordenar sí cambiaría el estado. Hay un solo escritor (el primario), así que hay un solo contador y `seq` ordena todas las líneas (entrada del 21 dic «Un solo escritor: el respaldo no publica»).
- **En los pedidos, por el `pedido_id`, en el historial.** No se reconocen en los nodos. El mismo `pedido_id` en dos líneas `solicitud` del cliente es un reintento en otro borde. Ningún nodo guarda los `pedido_id` vistos para rechazar repetidos: ninguna lectura lo necesita, y guardarlos sería estado que habría que acotar y limpiar.

Lo que sí se garantiza es que repetir no corrompe la versión, que es la ficha F3-S05. En el origen las versiones y la bitácora se tocan bajo un cerrojo (`sync.Mutex`), porque cada pedido se atiende en su goroutine. En Ray ese cerrojo lo ponía el actor.

## 4. Invalidación perdida, borde que vuelve, y confianza con el canal en claro (F2-S15, Samy)

**Invalidación perdida.** El aviso sale una sola vez por `PUT` o `DELETE`, en paralelo a todos los destinos, con el plazo de la configuración. Puede no aplicarse de cuatro formas, y cada una deja una huella distinta:

- el borde no está (conexión rechazada): el origen anota `nodo_caido destino=<borde>`;
- el borde no contesta a tiempo: `timeout destino=<borde>`;
- el borde contesta `202`: lo recibió y no lo aplicó. Es la simulación del aviso perdido (`PerderAvisos`); el borde anota `invalidacion_perdida`;
- el borde contesta algo que no es `200` ni `202`, o que no se puede leer: el origen anota `nodo_caido destino=<borde>` con `causa=estado_<código>` o `causa=mensaje_ilegible`. Aquí el otro lado sí habló, y por eso la línea lleva causa. Un `400` es un aviso con `X-Version` ilegible: el borde no lo aplica (31 dic).

En los cuatro casos el borde queda fuera de `bordes=` en la línea `invalidar` del origen. Esa ausencia es la evidencia cuando el mensaje se pierde de verdad, porque entonces el borde no escribe nada.

«Queda en el historial» no quiere decir que el origen vea la caché del otro nodo. El aviso es una llamada con plazo: el origen manda el `POST`, espera y anota lo que volvió por el socket. `200` es «aplicó». `202` es «recibió y no aplicó». Silencio o conexión rechazada es `timeout` o `nodo_caido`, y ese nombre entra en `sin_respuesta=`. El origen no se entera de si la copia quedó marcada por dentro. Tampoco distingue «el `POST` nunca llegó» de «el `POST` llegó, el borde aplicó, y el `200` se perdió al volver»: en ese segundo caso anotaría `sin_respuesta` aunque el borde sí hubiera invalidado. El historial registra la observación de quien llamó. Si el borde está apagado, el origen sí se entera de que su aviso no obtuvo respuesta: es el mismo criterio de «no responde» de la sección 8. Un mensaje que de verdad no llega no produce `invalidacion_perdida` en el borde; esa línea solo la escribe la simulación `PerderAvisos`, porque el interruptor es local. El camino, con palabras propias, está en `docs/fase2/explicaciones.md`, «Invalidación perdida: qué queda en el historial».

La copia vieja de ese borde sigue la regla de frescura: se sirve como `hit` mientras no venza (entre 30 y 33 s con el azar del TTL), y al vencer el borde revalida con `X-Version-Local`. El origen contesta `200` con la versión nueva y la copia se reemplaza. El sistema converge solo, por el TTL; la invalidación solo lo adelanta. Cota: si el aviso no llegó, una copia vieja se sirve como `hit` como mucho 33 s después de la publicación. Con jerarquía hay un salto más: si el aviso no llega a la intermedia, ella no lo reenvía y su copia vieja dura su propio TTL. En el peor caso la cota se suma entre los dos saltos.

**Con `directorios`, el origen avisa a los bordes vivos**, no a los de la configuración, y aparece una quinta forma de no enterarse: no estar en esa lista. Entonces el origen ni lo intenta y no hay línea con ese nombre; la huella está en `lista_viva` del origen y en `nodo_retirado` del directorio. Pasa en dos casos:

- Un borde vivo que no llega a ningún directorio sale de la lista a los 6 s y deja de recibir avisos, aunque siga atendiendo a sus lectores y bajando del primario.
- Un borde nuevo entra en la lista del origen en el siguiente latido del origen, hasta 2 s después de anunciarse. Lo que se publique en ese rato no se le avisa.

En los dos la cota es la misma que con un aviso perdido: 33 s como `hit`, y después revalida.

Dos cosas más sobre qué se avisa. Un `PUT` que crea un archivo, o un `DELETE`, avisa también de `indice.txt`, porque cambia la lista de nombres. Un archivo cambiado a mano en `contenido/` sube la versión cuando el origen lo lee y no manda aviso: es un límite declarado, con la misma cota.

**Borde que vuelve.** Hay dos casos, según cómo arranque el borde:

- **Sin `volumen`:** arranca vacío. No tiene copias que puedan estar viejas, así que no hay nada que poner al día. El primer pedido de cada archivo es `miss`. Sin `directorios` no avisa a nadie: no está en ningún registro que haya que actualizar. El cliente lo vuelve a probar cuando pasa `evitar_borde_segundos`, y el origen le sigue mandando avisos, que caen sobre copias que no tiene (`habia_copia=no`).
- **Con `volumen`:** carga su mapa y, antes de abrir los oyentes, lo reconcilia con `siguiente`. Una copia con versión mayor arriba, o borrada arriba, se tira, así que los avisos que se perdió mientras estaba caído no le dejan un `hit` falso. Si este nodo está pegado al origen y el primario calla en ese pase, se prueba el respaldo una vez, como en un pedido normal (F2-R17); si el respaldo trae una versión menor que la copia, la copia se queda. Si callan todos, mandan el TTL y `STALE_LIMIT` (entrada del 20 dic «El volumen vuelve a llenar la memoria y se reconcilia con `siguiente`»). Desde el 30 dic, al cargar se recalcula el hash sobre los bytes: si el JSON trae otro, esa copia no entra. Un `200` con `X-Resultado=sirve_obsoleta` no confirma la copia: se deja lo cargado.

Con `directorios`, en los dos casos el borde que vuelve sí se anuncia. Primero consulta la lista, reconcilia si tiene volumen, abre el canal y solo entonces late, para no recibir avisos antes de poder atenderlos. Lleva una encarnación mayor que la de antes, así que su entrada sustituye a la vieja aunque la concesión anterior no haya vencido.

La ficha F3-S03 cuenta el caso que se corra.

**Origen o respaldo que vuelve.**

- **El primario** carga `.estado.json` y recorre su carpeta. No pide nada a nadie, porque es el único que escribe.
- **El respaldo** carga su estado y pide al primario la cola desde `aplicado_hasta`, un intento. De cada nombre baja solo la última versión, así que un archivo que nadie tocó no viaja. Si el primario no contesta, atiende con lo que tenía y vuelve a pedir la cola con la siguiente línea que le llegue con hueco. Mientras una línea no le llegó, su `GET` puede dar la versión anterior. Es F11, declarado y acotado a esa ventana.

**Confianza con el canal en claro.** Nada viaja cifrado ni firmado, y el diseño lo asume:

- Cualquiera que alcance `origen_http` puede publicar. No hay cuentas. Un lector no puede cambiar la versión de referencia por la puerta del borde (`405`) ni por la del respaldo (`403`), pero sí por la del primario si la alcanza.
- Un nodo acepta `POST /_invalidar` de quien se lo mande. Un tercero puede marcar copias y forzar misses, pero no hacer servir contenido falso con un aviso, porque el borde solo guarda lo que baja de su `siguiente`.
- Un tercero que alcance el canal del respaldo podría mandarle una línea falsa. El respaldo comprueba que `X-Hash` sea el hash del cuerpo, y eso detecta un cuerpo corrupto, no uno forjado: quien forja calcula el hash bueno. Tampoco comprueba quién manda la línea.
- Un tercero en la red puede suplantar al origen ante el borde y darle bytes falsos. El canal entre lector y borde también va en claro.
- Con `directorios`, cualquiera que alcance el canal de un directorio puede anunciarse. El directorio comprueba la forma del latido (nombre, rol, IP literales) y no quién lo manda. Anunciarse como borde mete una IP ajena en la lista y en el DNS, y un lector puede acabar en ella. Anunciarse como primario con una encarnación mayor es peor: los nodos toman como primario al de encarnación más alta, y los bordes bajarían de ahí. Así que con `directorios` sí hay una vía para hacer servir contenido falso sin estar en medio de la red.
- La pregunta y la respuesta DNS van en claro por UDP y sin firma (no hay DNSSEC). Quien esté en el camino puede contestar con otra IP, y el lector no tiene cómo notarlo.
- El historial, las copias en disco y `.estado.json` tampoco están protegidos.

Lo que esta fase garantiza sobre frescura, versiones y `STALE_LIMIT` (`docs/contrato.md`) vale **suponiendo que los mensajes llegan de quien dicen**. La frase de confianza de `docs/garantias.md` (fase 3, F3-S07) sale de aquí.

## 5. Qué estado hay y quién es dueño (F2-R09, Rubén; revisa Samy)

Cada proceso guarda solo lo suyo. Nadie lee la memoria de otro: lo que un nodo sabe de otro lo pregunta por HTTP, o lo recibe en un aviso. «Dueño» quiere decir quién puede cambiar ese dato. Quien solo lo copia, o solo lo lee, no es dueño.

| Estado | Dónde vive | Quién lo cambia | Quién lo lee |
| --- | --- | --- | --- |
| Archivos de `contenido/`, versión, hash, `seq` y bitácora | Primario: memoria y `<contenido>/.estado.json` | Solo el primario: `PUT`, `DELETE`, o un cambio de hash en disco | Bordes, intermedia y respaldo, con `GET` o con la cola de la bitácora |
| Copia de esa tabla y de esos archivos | Respaldo: su carpeta y su `.estado.json`; `aplicado_hasta` es su `seq` | Solo al aplicar una línea del primario | El nodo pegado al origen, cuando el primario no contestó (F2-R17) |
| Copias, orden LRU, marcas, avisos vistos, bajadas en curso y bajadas sueltas | Cada borde y la intermedia: memoria; si hay `volumen`, también `mapa.json` (las bajadas sueltas no se vuelcan) | Solo ese nodo | El lector (el borde) o el borde de abajo (la intermedia) |
| Hasta cuándo el primario está apartado (`primarioHasta`) | Memoria del nodo pegado al origen: cada borde en la corrida plana, la intermedia con jerarquía | Ese mismo nodo: la pone al apartar al primario `ventana_primario_segundos` (2 s); la borra cuando, pasada la ventana, el primario contesta | Ese mismo nodo, en cada `GET` hacia arriba |
| Orden de los bordes y castigo de 10 s | Proceso del cliente | El selector de ese cliente | Ese mismo cliente |
| Lista de miembros y plazos | `fase2/config.json` | Nadie en caliente: se edita el archivo y se reinicia | Todos los programas, al arrancar |
| Lista viva de nodos, solo con `directorios` (nota del 28 dic) | Cada directorio, en memoria: nombre, rol, direcciones, encarnación y vencimiento de la concesión. Cada nodo guarda su última lista (`fase2/miembros`). | El nodo dueño de cada entrada, al latir cada 2 s; el directorio la borra a los 6 s sin latido. No se escribe en disco. | Origen, bordes y cliente, en cada pedido o aviso |
| Historial | `logs/<nodo>.log` y la consola de ese proceso | Solo ese nodo, por `registro.Registrar` | Quien lee los logs |

**El primario es dueño de la versión de referencia.** Un recurso es su nombre en `contenido/` (sección 2). La versión es un entero que empieza en 1 y sube con cada `PUT`, cada `DELETE` y cada cambio de hash en disco. Esa tabla, el hash, `seq` y la bitácora se escriben en `.estado.json` en cada cambio y se leen al arrancar (entrada del 21 dic «La versión, el hash y la bitácora del origen viven en `.estado.json`»). Un reinicio no vuelve a numerar desde 1. Quien publica habla solo con el primario: el borde responde `405` y el respaldo `403` (`docs/contrato.md`, «Quién publica»). El origen no guarda copias de caché, no aplica TTL y no aplica `STALE_LIMIT`.

**El respaldo guarda una copia y no la cambia.** Es el mismo programa, con otra carpeta. Aplica las líneas que el primario le entrega, o las que pide con `GET /_bitacora` desde `aplicado_hasta`. No sube versiones por su cuenta. Si un archivo de su disco no coincide con su hash, no lo sirve. Su `GET` puede ir atrasado mientras una línea no le llegó: es F11, declarado (entrada del 21 dic «Un solo escritor: el respaldo no publica»). No se vuelve dueño si el primario calla. Durante el corte se lee; no se publica.

**Cada borde es dueño solo de su copia.** La copia tiene nombre, versión, bytes, hash, vencimiento, marca de invalidada y, si el origen dijo que no está, marca de ausencia sin bytes. El mismo nodo guarda el orden LRU, la versión más alta que trajo un aviso aplicado (`avisos`), las bajadas en curso (`enVuelo`) y cuántas bajadas de cada nombre un aviso ya soltó y todavía no cerraron (`sueltas`). Mientras ese conteo no llegue a cero, la anotación no se borra. Esa versión de la copia es la que el borde vio al bajar o al revalidar. No es la versión de referencia: si el primario ya subió y el aviso no llegó, la copia puede seguir en el número viejo hasta que venza el TTL (sección 4). Otro borde no ve este mapa. La intermedia es el mismo programa: es dueña de sus copias, no atiende lectores y reenvía el aviso a su paquete. El borde de abajo no es dueño de la copia de la intermedia.

**El nodo pegado al origen es dueño de hasta cuándo el primario está apartado.** Esa fecha (`primarioHasta`) vive solo en su memoria. En la corrida plana, cada borde. Con jerarquía, la intermedia. Un borde detrás de la intermedia no la tiene: su `siguiente` es la intermedia, y no lee `respaldo`. Cuando el primario no contesta, ese nodo pide al respaldo y aparta al primario 2 s. Mientras esa fecha no pasa, los pedidos van al respaldo y no vuelven a pagar el plazo. Pasada la ventana, el siguiente `GET` prueba al primario; si contesta, la fecha se borra. Un `404` no la pone: el archivo no está, y eso es contestación. No es una copia, no viaja en el aviso y no entra en `mapa.json`. Un reinicio la pierde: al volver, el nodo prueba al primario como si nunca lo hubiera apartado. El primario y el respaldo no la conocen.

**El volumen llena la memoria; no es otra caché.** Sin `volumen`, el borde arranca vacío y el primer pedido de cada archivo es `miss`. Con `volumen`, `mapa.json` guarda la foto de ese mapa. Al arrancar se carga y se reconcilia con `siguiente`. El volumen no atiende pedidos (entrada del 20 dic «El volumen vuelve a llenar la memoria y se reconcilia con `siguiente`»). Cada borde tiene su carpeta `volumen/<nombre>`: tres bordes no pisan el mismo archivo. Desde el 30 dic el hash se recalcula sobre los bytes al cargar, y un `sirve_obsoleta` de `siguiente` no tira la copia local (entrada del 30 dic «El hash del volumen se recalcula y un sirve_obsoleta no confirma la copia»).

**El cliente no es dueño de ninguna copia ni de ninguna versión.** Crea el `pedido_id`, pide el recurso y recibe versión y resultado (`docs/contrato.md`). El selector, que vive en ese proceso, recuerda qué borde no contestó durante `evitar_borde_segundos`. Ese castigo no cambia la lista de miembros (sección 2).

**La configuración y el historial no se comparten en memoria.** Todos leen el mismo JSON al arrancar. Cada nodo escribe solo su `logs/<nodo>.log`. `grep "pedido=<id>" logs/*.log` junta esas líneas; no hay un archivo común.

**Una copia en una caché no es un acuse durable del origen.** Un acuse durable sería esto: el origen anota, en un sitio que sobrevive al reinicio, «este borde ya tiene la versión N», y da la publicación por cerrada solo cuando esa anotación existe. Aquí eso no ocurre. Guardar el archivo en el borde, o en la intermedia, no confirma que el primario lo tenga, ni que esa versión siga siendo la que manda. El origen no lleva esa lista. El aviso sale una vez y puede perderse. El `hit` de una copia fresca termina en el borde: el origen no ve ese pedido. Lo durable del origen es `.estado.json` y los archivos de su carpeta. Lo durable del borde, si hay volumen, es su `mapa.json`, y ese archivo solo habla de sus copias. Cuándo una lectura está completa, y por qué ese guardado no cierra la publicación, lo dice la sección 6.

## 6. Cuándo una lectura está completa, y por qué guardar en caché no es un acuse durable (F2-R10, Rubén; revisa Samy)

**Qué es un acuse durable del origen.** Un acuse es una confirmación: alguien deja dicho «esto ya quedó hecho». Durable quiere decir que esa confirmación queda escrita en un sitio que sobrevive al reinicio de quien la anotó. En este sistema, el acuse durable de una publicación es del primario: el archivo quedó en su `contenido/`, y la versión, el hash y la línea de la bitácora quedaron en `.estado.json`. Quien publica recibe `200` con `X-Version` cuando eso ya ocurrió. Ese `200` es el acuse de la escritura. No dice que algún borde ya tenga el archivo nuevo.

Un acuse durable del origen sobre una caché sería otra frase: el origen guarda, en disco, que el borde-1 ya tiene la versión 5, y trata esa copia como prueba de que la publicación llegó. Este diseño no hace eso. El origen no tiene una tabla de «quién tiene qué copia». Tras el `PUT` o el `DELETE` manda el aviso una vez y anota quién aplicó, quién respondió `202` y quién no contestó. Esa línea `invalidar` es historial, no un acuse durable de las cachés: un borde fuera de `bordes=` puede seguir sirviendo la copia vieja hasta que venza el TTL (sección 4).

**Cuándo una lectura está completa.** Una lectura está completa cuando el lector ya recibió el resultado de ese pedido. El contrato pide tres cosas: `version` si hay archivo, `resultado` y, si hay archivo, los bytes (`docs/contrato.md`). El cliente cierra el pedido con la línea `respuesta`. Un navegador lo cierra cuando el borde le escribe la respuesta HTTP. Hasta ese momento el pedido sigue abierto, aunque el borde ya haya hablado con `siguiente`.

Cada resultado cierra la lectura de un modo distinto:

- **`hit`.** La copia estaba fresca, o el origen acaba de confirmar la misma versión y el TTL volvió a empezar. El borde entrega los bytes que ya tenía. En el `hit` fresco el origen no ve el pedido. La lectura está completa en el borde.
- **`miss`.** No había una copia usable. El borde bajó el archivo de `siguiente` (o del respaldo, si el primario no contestó) y entrega esos bytes. La lectura está completa cuando el lector los recibió. Guardar la copia (`guarda`) ocurre en ese mismo pedido, y puede no ocurrir: un cuerpo mayor que el tope se entrega con `no_guarda causa=no_cabe`. El lector igual recibió el archivo. Guardar no es lo que completa la lectura.
- **`sirve_obsoleta`.** Nadie de arriba contestó, hay copia no invalidada y la edad desde el vencimiento cabe en `STALE_LIMIT`. El lector recibe esa copia. La lectura está completa: recibió un archivo. No está completa como «vi la versión que el origen tiene ahora»: el origen no contestó, y esa versión puede ir atrasada. El detalle de esa rama es la sección 7.
- **`file_doesnt_exist`.** El origen (o el respaldo) contestó que el recurso no está, o el borde todavía recuerda ese `404` en la marca de 10 s. No hay bytes. La lectura está completa: el lector sabe que el archivo no existe.
- **`rechaza`.** No se entrega el archivo. El cliente llega aquí después de agotar los bordes. La lectura está completa como rechazo, no como entrega.

Si varios clientes esperan la misma bajada, cada uno cierra su propio `pedido_id`. Quien esperó anota `espera_bajada` y recibe la misma entrega. Su lectura no queda completa cuando el primero empezó a bajar: queda completa cuando él recibió el resultado.

**Por qué guardar en caché no es un acuse durable del origen.** Guardar es un hecho local del borde. El origen no se entera de `guarda`, ni de `mapa.json`, ni de un `hit` posterior. Tres pruebas de que no es un acuse:

1. **La publicación no espera a las cachés.** El `PUT` responde cuando el primario ya escribió el archivo y `.estado.json`. `X-Bordes-Avisados` dice quién aplicó el aviso. Un borde que no aplicó no deshace la publicación. El archivo nuevo entra en un borde cuando un lector lo pide, no cuando el origen termina de avisar.
2. **El origen no guarda quién tiene la copia.** No hay un registro durable de «borde-1 tiene la versión 5». Si lo hubiera, un reinicio del origen podría exigir que esas copias siguieran ahí. No lo exige. Cada borde es dueño solo de su copia (sección 5).
3. **La copia puede desaparecer sin que el origen cambie.** LRU puede expulsarla. Un reinicio sin volumen la borra. Un aviso la marca. En los tres casos el primario sigue teniendo el archivo y la versión. Si el `guarda` hubiera sido el acuse de la publicación, perder la copia desharía esa publicación. No la deshace.

La intermedia y el colapso no cambian esto. Las dos guardan una copia, o juntan una bajada. Ninguna de las dos escribe en el origen que la versión ya está repartida. Lo durable de una lectura, si hay que buscarlo en algún disco, es el archivo del primario. Lo que el borde guarda sirve para el pedido siguiente de ese mismo borde.

## 7. Partición, `STALE_LIMIT`, y qué cambia cuando el origen vuelve (F2-R11, Rubén; revisa Samy)

Esta sección sale de los doce casos de `Decisiones_Conciliar_Profe.md` y de F2-R06. El código de la regla está en `fase2/borde/borde.go` (`aplicarLimite`). El contrato visible sigue en `docs/contrato.md`.

**Qué es una partición.** Una partición es un corte de comunicación. Dos programas siguen encendidos, y un mensaje de uno no llega al otro. El borde puede seguir atendiendo al lector. El origen puede seguir atendiendo a quien publica y a los otros bordes. Lo que se rompe es el camino entre ellos.

No es lo mismo que apagar un proceso. Si se mata el origen, los bordes ven «no contestó». Si se corta el cable y los dos programas siguen vivos, los bordes también ven «no contestó». Desde el borde las dos cosas se parecen: `timeout` o `nodo_caido` (sección 8). El experimento no es el mismo. Matar el proceso demuestra una caída. Cortar el camino, con los dos vivos, demuestra una partición. El capítulo 10 del curso lo dice así, y la carta al profesor lo deja escrito: matar el origen no demuestra el corte de red.

En la fase 1 el corte era una bandera dentro del programa: el borde decidía no llamar (`particion(True)`, `docs/experimento-fase1.md`). En esta fase el corte tiene que ser de comunicación, con los dos programas encendidos. El código no tiene esa bandera. El corte se provoca cerrando el puerto o impidiendo que el mensaje pase.

**Los tipos de corte que usa este diseño.** No hay un solo dibujo. Hay varios, y cada uno cambia lo que el lector puede recibir.

1. **Corte en los dos sentidos, un borde contra el origen.** El borde no puede bajar ni preguntar. El origen no puede avisarle. Los clientes siguen llegando a ese borde. Los otros bordes siguen viendo al origen. Es el caso del enunciado (README §9): el borde guarda la versión 4 y el origen ya va por la 5. Es el escenario F6 de la biblioteca, con el grupo del borde de un lado y el origen del otro.
2. **Corte en un solo sentido.** Un lado puede enviar y la vuelta no llega, o al revés. Hay dos dibujos. El borde no puede salir hacia el origen, pero el aviso del origen sí entra: si marca la copia, deja de entregarse. O el borde manda la pregunta y la respuesta no vuelve: se acaba el plazo, y para el borde es «no contestó». No hay un canal extra para adivinar si la pregunta llegó. El borde solo lee. La duda fuerte queda en quien publica: si el `PUT` no tiene respuesta, no sabe si el archivo quedó guardado. Repetirlo sube otra versión (sección 3).
3. **Un borde aislado; los demás siguen viendo al origen.** Es el equivalente de F5 (partición minoritaria) que propone la carta. No hay tres copias del origen votando. El lado chico es ese borde. El lado grande es el origen y los bordes que sí lo ven. El lado chico puede seguir leyendo con lo que ya tiene. No publica y no cambia la versión que manda. El lado grande sigue entregando la versión del origen.
4. **Ningún borde llega al origen.** Todos los clientes llegan a los bordes. Cada borde usa solo lo que ya guardó. Uno puede tener la versión 4 y otro la 5. No se ponen de acuerdo entre ellos. Dos lectores pueden recibir versiones distintas mientras dura el corte.
5. **Dos bordes no se ven entre sí.** Los dos sí ven al origen y a sus clientes. El servicio no cambia: los bordes no se piden archivos uno al otro. Cada uno baja de su `siguiente` lo que le falta.
6. **El cliente no llega a un borde.** El borde puede estar vivo y hasta ver al origen, y este cliente no le llega. O el borde está apagado. El cliente de prueba anota el fallo y prueba otro borde. El navegador no recorre la lista. Esto no es el corte del origen, pero se mezcla con él cuando el borde aislado además rechaza por el límite.
7. **El origen está apagado, no incomunicado.** Se mata el programa. La regla que ve el borde es la misma, porque «no contestó» no dice si el origen está muerto o cortado. Igual se corren por separado. Cuando el origen vuelve a arrancar, el siguiente pedido pone la copia al día.

Con jerarquía hay un corte más: la intermedia calla y el origen sigue vivo. El borde de abajo no salta al origen. Aplica `STALE_LIMIT` con su copia local, porque no tiene otra dirección (entrada del 17 dic «Caché intermedia»). Desde el 30 dic vale lo mismo si la intermedia viva contesta `503` con `X-Resultado=rechaza`: esa fuente no entregó el archivo. Con N=3 hay un solo paquete, así que la intermedia es un punto único de fallo. Por eso F2-J13 corre plana.

**Quién manda durante el corte.** El que manda sigue siendo el origen primario. El borde no se vuelve un segundo origen. No guarda publicaciones para mandarlas después. El respaldo tampoco publica: `PUT` y `DELETE` responden `403` siempre, conteste o no el primario (entrada del 21 dic «Un solo escritor: el respaldo no publica»). «Durante el corte se lee, no se publica» vale para el borde y para el respaldo. Si los dos aceptaran escrituras, una partición dejaría dos versiones que mandan. Con un solo escritor hay una sola versión de referencia. Lo que se pierde es publicar mientras el primario está caído o incomunicado. Quien publica tiene que esperar a que el primario vuelva.

**Qué hace el borde antes de aplicar el límite.** `STALE_LIMIT` no es el primer paso. Primero se prueba `siguiente`, un intento. Si este nodo está pegado al origen y el primario no contestó, se prueba el respaldo una vez (F2-R17). Solo si también calla, o si el borde no tiene otra dirección, entra la regla. Un `404` del primario es contestación: el archivo no está, y no se pregunta al respaldo. Un `404` del respaldo sin `X-Version`, o con una menor que la conocida, no prueba que el archivo se haya borrado: el respaldo puede ir atrasado. Se anota `respaldo_no_confirma` y se aplica `STALE_LIMIT` con la copia local. La copia no se tira y no se deja marca de ausencia (entrada del 26 dic «Un 404 del respaldo cuenta según su versión»). Una respuesta que sí llegó y no se puede leer (`304` sin `X-Misma=si`, `200` sin versión, otro estado) se anota `respuesta_invalida` y `rechaza`. Eso no es silencio: alguien contestó, y servir la copia vencida mentiría. Desde el 30 dic vale lo mismo si el intento devolvió un error que no es fallo de transporte: bytes que no son HTTP, un marco o un cuerpo más grande que el tope, una dirección que no es IP literal, o un plazo de cero. El historial deja `respuesta_invalida` con `causa` y `detalle`, y el lector ve `rechaza`. Desde el 30 dic, un `503` con `X-Resultado=rechaza` no es ese caso: se anota `siguiente_rechaza` y se aplica `STALE_LIMIT` con la copia local.

**Qué es `STALE_LIMIT`.** Es el tope de tiempo durante el cual una copia ya vencida todavía se puede entregar, si nadie de arriba contestó. En esta entrega vale 60 segundos. El ejemplo del enunciado habla de 10 minutos. Se eligió 60 para poder mostrar, en una corrida corta, una copia servida dentro del límite y otra rechazada por pasarse. Las pruebas pueden acortar el número; la regla no cambia.

La edad se cuenta desde el vencimiento (`expira`), no desde que se guardó. Una copia recién vencida lleva edad 0, no 30. Con TTL de 30 s y azar 0, a los 33 s la copia lleva 3 s obsoleta. El límite es inclusivo: a los 60 s todavía se entrega; a los 61, no. Con el azar del TTL, una copia puede entregarse hasta 93 segundos después de guardada si el origen sigue en silencio (`docs/contrato.md`, «Frescura»). El tiempo es la única medida que el borde puede tomar solo: mientras no habla con el origen no puede saber cuántas versiones va atrasado.

**Las cinco ramas, cuando nadie de arriba contestó.** El historial deja siempre `origen_no_responde`, con la edad y el límite. Después:

- **Copia fresca.** El borde no llama a `siguiente`. El lector recibe `hit`. El corte no se nota, porque dentro de la frescura el borde no necesita al origen. Publicar en ese mismo momento es otra operación: si quien publica no llega al primario, la publicación falla.
- **Copia vencida, no invalidada, edad ≤ 60 s.** El lector recibe `sirve_obsoleta`: 200, versión y cuerpo. Recibe la versión que el borde tenía, no la que el origen puede tener ahora. Se acepta ese atraso a cambio de seguir contestando.
- **Copia vencida y edad > 60 s.** Ese borde rechaza, con `causa=supera_limite`. La copia no se borra. El cliente de prueba pasa al siguiente borde. El navegador se queda con esa respuesta. Rechazar por copia demasiado vieja no es lo mismo que borde apagado.
- **Copia invalidada.** No se entrega, aunque la edad quepa. El borde ya sabe que esa copia no vale. `STALE_LIMIT` no la habilita.
- **Sin copia, o marca de ausencia.** `rechaza causa=no_esta`. No hay nada que entregar.

La copia no se borra por el silencio. Solo sale si LRU la elige, o si más tarde el origen dice que el archivo ya no existe. Si varios clientes esperan la misma bajada, todos reciben el mismo `sirve_obsoleta` o el mismo `rechaza`. En el canal, `sirve_obsoleta` sale 200 con cuerpo, no 304: un 304 diría que esa versión está confirmada, y nadie la confirmó. Si la intermedia sirve `sirve_obsoleta`, el borde de abajo la entrega y no la guarda: guardarla renovaría el TTL de una copia que el origen no confirmó.

**Los doce casos, en una tabla.** El texto largo está en `Decisiones_Conciliar_Profe.md`. Aquí queda la decisión de cada uno, ya con el respaldo y la jerarquía de esta fase.

| Caso | Qué pasa | Qué se decide |
| --- | --- | --- |
| 1 | Copia fresca y camino cortado | Se entrega `hit`. El corte no se consulta. |
| 2 | Copia vencida, dentro del límite, corte en los dos sentidos | `sirve_obsoleta`. El lector recibe la versión del borde. |
| 3 | La copia pasó el límite | Ese borde `rechaza`. La copia sigue guardada. El cliente de prueba prueba otro borde. |
| 4 | El aviso sí llegó, y después se corta | No se entrega, aunque quepa en 60 s. |
| 5 | El aviso no llega porque el camino está cortado | Vale la regla de la edad (casos 1, 2 y 3). El atraso se declara; no se tapa. |
| 6 | Corte en un solo sentido | Para el borde, «no contestó». No se repite la llamada. Quien publica, si no ve respuesta, no sabe si el `PUT` quedó. |
| 7 | El camino vuelve | El siguiente pedido, si la copia está vencida o marcada, pregunta. No hay lista de escrituras que rehacer. |
| 8 | Un borde aislado; los demás ven al origen | El lado chico lee con lo que tiene. No publica. El lado grande sigue con la versión del origen. |
| 9 | El origen está apagado | Misma regla de lectura que el corte. Se corre aparte. Al arrancar, el siguiente pedido pone al día. |
| 10 | Dos bordes no se ven | No cambia el servicio. |
| 11 | El cliente no llega a un borde | El cliente de prueba prueba otro. El navegador no recorre la lista. |
| 12 | Ningún borde llega al origen | Cada borde aplica la regla con su copia. Pueden salir versiones distintas. |

**Qué cambia cuando el origen vuelve.** Se quita el corte. Los procesos no se reinician por eso. El origen no recorre solo a los bordes: el aviso que no pudo salir durante el corte no se reintenta. El borde no empuja el archivo nuevo. Espera al siguiente pedido.

Ese pedido, si la copia está vencida y no está marcada, pregunta a `siguiente` con `X-Version-Local`. Si es la misma, no viaja el archivo, la copia vuelve a estar fresca y el lector ve `hit`. Si es otra, el borde guarda la nueva y el lector ve `miss`. Si la copia está marcada, el aviso ya dijo que esa versión no vale: el borde baja el archivo entero, sin `X-Version-Local`. No hay revalidación ni `304` (`TestCopiaInvalidadaNoMandaVersionLocal`). Si el origen dice que ya no está, el lector ve `file_doesnt_exist` y el borde tira la copia. Si el borde se había reiniciado sin volumen, no tiene copia y simplemente la baja. Con volumen, al arrancar reconcilia con `siguiente`; si `siguiente` calla en ese pase, se deja lo cargado y mandan el TTL y `STALE_LIMIT` (sección 4).

El primario, al volver, carga `.estado.json` y recorre su carpeta. No pide nada a nadie: es el único que escribe. El respaldo, al volver, pide la cola desde `aplicado_hasta`. Pasada la ventana de 2 s, el nodo pegado al origen vuelve a probar el primario; si contesta, el log dice `primario_de_vuelta`. No hay una lista de operaciones que rehacer, porque durante el corte nadie del lado de las cachés aceptó escrituras.

**Qué no promete este trato.** No se promete que el lector vea siempre la última versión. Durante el corte puede recibir una copia atrasada, o un rechazo. Dos bordes pueden entregar versiones distintas. El silencio del origen no se trata como si el archivo se hubiera borrado. No se deja que el borde acepte publicaciones. No se hace que dos bordes escriban el mismo archivo y después mezclen las dos versiones. Matar el origen no se presenta como prueba del corte de red.

## 8. Cómo se detecta un nodo que no responde (F2-R12, Rubén; revisa Samy)

«No responde» se decide en cada llamada. No hay un latido, ni un vigilante que recorra la lista, ni un estado «vivo» o «caído» guardado en la configuración. La lista de miembros no cambia cuando un nodo calla (sección 2). Quien llama espera un rato. Si en ese rato no llega una respuesta usable, anota el fallo y sigue con la regla de ese camino: otro borde, el respaldo, `STALE_LIMIT`, o dejar el aviso en `sin_respuesta`. Desde el 26 dic, con `directorios` en la configuración sí hay un latido (sección 2): saca de la lista al borde que calla 6 s y anota `nodo_retirado`. No sustituye a esta regla: entre el fallo y el retiro, y para el primario y el respaldo siempre, decide cada llamada.

**Qué es el plazo.** `timeout_segundos` en `fase2/config.json` vale 2. Es el tiempo máximo de un intento hacia otro nodo. Tiene que ser mayor que cero: un plazo cero esperaría para siempre, y `Marcar` lo rechaza antes de abrir el socket. El plazo cubre el intento entero: marcar, enviar y recibir. No se reinicia a mitad de camino. En el lado que acepta, el plazo de esa conexión empieza cuando `Aceptar` entrega el socket. Un oyente sin clientes puede quedarse esperando: esa espera no es el plazo del otro nodo. Desde el 26 dic, justo antes de responder ese plazo se renueva: lo que el nodo tardó en decidir no se le quita al envío.

**Cada nivel espera más que el de abajo** (26 dic). Con los mismos 2 s en todos, el cliente se iba justo antes de recibir `sirve_obsoleta`. Sea T = `timeout_segundos` y el margen T/4. El nodo pegado al origen gasta E = T, o 2T si hay respaldo. El borde espera a la intermedia E + T/4. El cliente espera al borde E + T/4, o E + T/2 si hay intermedia. El origen espera el aviso de la intermedia T + T/4. Con T = 2 s, el cliente espera 2,5 s sin respaldo, 4,5 s con él y 5 s con intermedia y respaldo. Se calcula en `fase2/config`; el JSON no tiene claves nuevas.

**Las dos palabras.** El historial usa las mismas de la fase 1 (`docs/codigo.md`, `fase1/borde.py` y `fase1/cliente.py`).

- **`timeout`.** El plazo venció. El otro lado puede estar vivo: aceptó la conexión y no contestó a tiempo, o tardó más de lo que el plazo permite. Quien llamó deja de esperar.
- **`nodo_caido`.** La conexión no abre, o se corta. Nadie escucha en ese puerto, el sistema rechaza el `Dial`, o el otro cierra a medias mientras se lee o se escribe.

Las dos quieren decir «no contestó». Para `STALE_LIMIT` y para el cambio de destino, las dos disparan la misma regla (sección 7). Se distinguen porque el historial tiene que poder decir si el mensaje ni siquiera salió o si salió y la respuesta no volvió. Un corte en un solo sentido (caso 6 de la carta) se ve, desde quien espera, como una de estas dos.

`timeout` y `nodo_caido` no son códigos HTTP. No hubo respuesta: no hay `200` ni `404` que leer (`docs/fase2/codigo.md`, «Códigos HTTP de esta fase»).

**Dónde se clasifica, entre nodos.** Entre borde, intermedia, origen y respaldo, el único que abre el socket es `fase2/transporte` (entrada del 4 dic «`enviar` y `recibir` marcan una sola vez»). `Marcar` hace un `Dial` a una IP literal. `Enviar` escribe el largo y el mensaje una vez. `Recibir` lee exactamente esos bytes. Si el sistema devuelve un plazo vencido, la clase es `timeout`. Cualquier otro fallo de esa conexión es `nodo_caido`. No hay un segundo `Dial`. `protocolo.Pedir` arma el HTTP, lo manda por ese transporte y, si el otro no contesta, devuelve ese mismo `Fallo`. Quien llama lee `Clase` y la anota.

**El cliente no pasa por `transporte`.** El lector habla con el borde por `net/http`, porque un navegador tiene que poder hacerlo. El cliente del sistema usa un `http.Client` propio: plazo, sin proxy, sin redirección y sin keep-alive (entrada del 6 dic «El cliente solo habla con bordes»). Si el error de esa llamada es un plazo vencido, anota `timeout destino=<borde>`. Si la conexión falla de otro modo, anota `nodo_caido destino=<borde>`. Un `302`, o un estado que el contrato no define, también se anota `nodo_caido` con `causa=estado_302` o `causa=estado_<n>`: ese borde no entregó una respuesta usable, y el cliente prueba el siguiente.

**Quién anota, y con qué `destino=`.** Cada nodo escribe solo su log. La palabra va con el nombre o el papel de quien no contestó:

| Quién llama | A quién | Qué anota si no hay respuesta usable |
| --- | --- | --- |
| Cliente | un borde | `timeout` o `nodo_caido` `destino=borde-N`. Después prueba el siguiente. El borde que no contestó queda apartado `evitar_borde_segundos`. |
| Borde o intermedia | `siguiente` | `timeout` o `nodo_caido` `destino=siguiente`. Si está pegado al origen, prueba el respaldo. Si no, entra `STALE_LIMIT`. |
| Nodo pegado al origen | respaldo | `timeout` o `nodo_caido` `destino=respaldo`. Si también calla, entra `STALE_LIMIT`. |
| Origen | un borde o la intermedia, al avisar | `timeout` o `nodo_caido` `destino=<nombre>`. Ese nodo queda en `sin_respuesta=` de la línea `invalidar`. No se reintenta el aviso. |
| Primario | respaldo, al replicar | `timeout` o `nodo_caido` `destino=respaldo`. La línea se queda en la bitácora. La publicación igual responde. |
| Respaldo | primario, al pedir la bitácora | `pide_bitacora … resultado=timeout` o `resultado=nodo_caido`. Sigue sirviendo lo que tenía. |
| Intermedia | un borde de su paquete, al reenviar el aviso | `timeout` o `nodo_caido` `destino=<borde>`. |

`grep "pedido=<id>" logs/*.log` junta esas líneas. El `destino=` dice quién no contestó en ese salto.

**Qué sí es una respuesta.** Un `200`, un `304` y un `404` son contestación. El nodo habló. Un `404` no aparta al primario ni dispara `STALE_LIMIT`: el archivo no está. Un `202` del aviso también es contestación: el borde recibió el mensaje y no lo aplicó. Eso es aviso perdido simulado, no un nodo mudo (sección 4). El `404` del respaldo tiene una condición más, desde el 26 dic: trae la versión del borrado y no es menor que la conocida (sección 3).

**Qué se anota como fallo aunque haya llegado un mensaje.** No son silencio de transporte:

- Al mandar o reenviar un aviso, y al replicar al respaldo: si el mensaje llegó y no se pudo leer, el origen, el borde y la intermedia anotan `nodo_caido` con `causa=mensaje_ilegible`. En el aviso, ese destino entra en `sin_respuesta=`.
- Llegó un estado que ese camino no espera: se anota `nodo_caido` con `causa=estado_<n>`. En el aviso, ese destino no entra en `bordes=`.
- En el `GET` del borde hacia `siguiente`, una respuesta ilegible (`304` sin `X-Misma=si`, `200` sin versión) se anota `respuesta_invalida` y el lector ve `rechaza`. Eso no entra en `STALE_LIMIT`: alguien contestó (sección 7). Desde el 30 dic, un error del `GET` que no es fallo de transporte sigue el mismo camino: `respuesta_invalida` con `causa=mensaje_ilegible`, `cuerpo_grande`, `direccion` o `plazo`, y `detalle` con el texto del error. No se anota `nodo_caido`. Desde el 30 dic, un `503` con `X-Resultado=rechaza` de `siguiente` no entra en esa lista: se anota `siguiente_rechaza` y se aplica `STALE_LIMIT`.

En el failover, un estado del primario que no es `200`, `304` ni `404` también cuenta como «no contestó» para probar el respaldo: el historial deja `nodo_caido destino=siguiente causa=estado_<n>` (F2-R17). Desde el 30 dic, si el primario mandó bytes que no se pueden leer, o un error que no es fallo de transporte, se anota `respuesta_invalida` y también se prueba el respaldo. El final, si el último destino tampoco entregó una contestación usable, es `rechaza`.

**Qué no hace esta detección.** No dice si el nodo está apagado o solo incomunicado. Desde quien llama, las dos se ven igual. El experimento de partición y el de matar el proceso se corren por separado (sección 7). No cambia la lista de miembros. No reintenta el mismo destino: el transporte no abre otra conexión, y quien llama, si reintenta, cambia de destino (sección 3). No espera para siempre. No usa `http.Get` ni el `Transport` por defecto entre nodos: esos podrían repetir un `GET` y tapar el fallo.

**Qué pasa después, según quién llamó.** El cliente prueba otro borde. El nodo pegado al origen prueba el respaldo una vez y aparta al primario `ventana_primario_segundos`. El borde, si nadie de arriba contestó, aplica `STALE_LIMIT`. El origen deja el aviso en `sin_respuesta=` y el borde que no se enteró se pone al día al revalidar. El respaldo, si el primario no contestó la bitácora, atiende con lo cargado y vuelve a pedir cuando llegue una línea con hueco. En todos esos caminos el fallo ya quedó escrito, con la palabra y el `destino=`.
