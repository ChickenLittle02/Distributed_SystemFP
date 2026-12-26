# Diseño nativo (fase 2)

Las ocho respuestas que pide el tablero para el sistema sin Ray: un programa por nodo, en Go, cada uno en su proceso, sin memoria compartida. Las secciones 1 a 4 las redacta Samy (F2-S12–S15) y las revisa Rubén. Las secciones 5 a 8 las redacta Rubén (F2-R09–R12) y las revisa Samy. F2-J08 las da por cerradas cuando las ocho están revisadas por los dos.

Lo visible desde fuera sigue en `docs/contrato.md`. Qué hacía Ray y aquí se hace a mano está en `docs/mapa-ray.md` y en la tabla nativa de `docs/fase2/decisiones.md`. El código está descrito en `docs/fase2/codigo.md`. Cada decisión citada aquí está en `docs/fase2/decisiones.md` con su fecha y su título.

## 1. Protocolo: quién habla con quién y qué campos viajan (F2-S12, Samy)

Todo es HTTP/1.1 en claro (`cifrado = false`). El recurso va en la ruta, la versión y el `pedido_id` en cabeceras, y el archivo en el cuerpo, como bytes que no se interpretan. Hay dos transportes. El lector y quien publica usan `net/http` de la biblioteca estándar: un navegador o `curl` tienen que poder hablar con el sistema. Entre nodos del sistema (borde, intermedia, origen y respaldo), el mismo mensaje HTTP viaja por `fase2/transporte`: una conexión TCP, un envío con su largo delante, una respuesta, un intento y un plazo (entradas del 4 dic «`enviar` y `recibir` marcan una sola vez» y del 6 dic «HTTP sobre `enviar/recibir`; el origen tiene dos oyentes»).

| Quién → quién | Mensaje | Cabeceras que van | Respuestas |
| --- | --- | --- | --- |
| lector (navegador o `cmd/cliente`) → borde, por `net/http` | `GET /<recurso>` | `X-Pedido-Id` (si no viene, el borde lo crea) | `200` con el archivo, `X-Resultado: hit\|miss\|sirve_obsoleta`, `X-Version` y `X-Pedido-Id`; `404` con `X-Resultado: file_doesnt_exist`; `503` con `X-Resultado: rechaza`; `405` a `PUT` y `DELETE` |
| borde → `siguiente` (la intermedia o el origen), y la intermedia → origen, por el canal | `GET /<recurso>` | `X-Pedido-Id` (el del lector) y `X-Version-Local` solo si revalida | `200` con el archivo y `X-Version`, más `X-Misma: no` si venía versión; `304` sin cuerpo, con `X-Version` y `X-Misma: si`; `404` con `X-Resultado: file_doesnt_exist` |
| quien publica (`curl`) → origen primario, por `net/http` | `PUT /<recurso>` con el archivo; `DELETE /<recurso>` | `X-Pedido-Id` (opcional) | `200` con `X-Version`, `X-Bordes-Avisados` y `X-Respaldo`; `404` en el `DELETE` de algo que no estaba; `413` si el cuerpo pasa de 2 GiB; `400` si el nombre no es válido |
| quien publica → respaldo | `PUT` o `DELETE` | — | `403` con `X-Resultado: rechaza`: el respaldo no publica |
| origen → cada borde de la lista, o solo la intermedia si `jerarquia`; intermedia → bordes de su paquete, por el canal | `POST /_invalidar/<recurso>`, sin cuerpo | `X-Pedido-Id` (el del `PUT` o el `DELETE`), `X-Version` nueva y `X-Resultado: file_doesnt_exist` si se borró | `200`: aplicó el aviso; `202`: lo recibió y no lo aplicó (el aviso perdido simulado); cualquier otra cosa o nada: no contestó |
| primario → respaldo, por el canal | `POST /_replica/<recurso>`, con el archivo salvo en un borrado | `X-Pedido-Id`, `X-Seq`, `X-Version`, `X-Hash` y `X-Borrado` | `200` con `X-Replica: aplicado` o `duplicado`; `409` con `X-Replica: hueco`; `400` si el hash no es el del cuerpo |
| respaldo → primario, por el canal | `GET /_bitacora` | `X-Pedido-Id` y `X-Desde` (su `aplicado_hasta`) | `200` con JSON: `seq_actual` y las líneas posteriores (`seq`, recurso, versión, hash, borrado) |

Reglas que fija el protocolo:

- **El cuerpo es el archivo tal cual.** No hay JSON ni un formato propio alrededor del archivo: HTTP ya lo delimita con `Content-Length`. Ray hacía esa serialización solo. El tope es 2 GiB y un cuerpo mayor se rechaza; no se recorta (entrada del 20 dic «Una imagen, un `docker run` por nodo, y el cuerpo viaja como bytes»). La única respuesta en JSON es la de `/_bitacora`, que no lleva archivos.
- **Los nombres son los del historial.** `X-Resultado` lleva exactamente los resultados del contrato (`hit`, `miss`, `sirve_obsoleta`, `rechaza`, `file_doesnt_exist`). Quien lee un log y quien lee una respuesta ven las mismas palabras.
- **`304` quiere decir «misma versión»**, como `If-None-Match` y `Not Modified` en HTTP. La pregunta y la bajada son la misma llamada; solo cambia si viajan bytes. Vale en cada salto, porque el de abajo no sabe si arriba hay otra caché o el origen (entrada del 20 dic «Cada caché pide a `siguiente` y la intermedia no atiende clientes»).
- **La escritura no pasa por la caché.** El borde responde `405` a `PUT` y `DELETE`, y el respaldo `403`.
- **Un recurso es un nombre de archivo simple**: sin `/` ni `\`, y sin empezar por `.` ni por `_`. Las rutas que empiezan por `_` son las internas (`/_invalidar`, `/_replica`, `/_bitacora`). Los archivos de estado (`.estado.json`) empiezan por punto, así que ningún nodo los sirve ni los acepta como recurso.
- **Las rutas internas solo existen en el canal.** `/_replica` y `/_bitacora` las atiende `CanalHandler`; el puerto `net/http` de quien publica no las tiene.

## 2. Identidad de recurso y `pedido_id`; arranque estático y lista de miembros (F2-S13, Samy)

**Identidad de recurso.** Un recurso es su nombre de archivo en la carpeta del origen (`contenido/`). Dos nodos hablan del mismo recurso si usan el mismo nombre; no hay un identificador aparte. Lo que distingue dos versiones es el número de versión del origen, un entero que empieza en 1. Sube con cada `PUT` y cada `DELETE`, aunque el contenido sea igual, y cada vez que el hash SHA-256 del archivo en disco cambia por fuera. El entero y el hash se guardan en `<contenido>/.estado.json`, así que un reinicio no vuelve a numerar desde 1. Un archivo que cambió con el proceso caído sube de versión al arrancar (entrada del 21 dic «La versión, el hash y la bitácora del origen viven en `.estado.json`»). Borrar un recurso no borra su entrada: si vuelve, la versión sigue subiendo. La versión la decide solo el primario; el respaldo copia la suya (sección 3).

**`pedido_id`.** Lo crea quien inicia el pedido: `cmd/cliente`, con seis dígitos hexadecimales como en la fase 1, o el borde si el lector es un navegador sin `X-Pedido-Id`. Viaja en `X-Pedido-Id` en todas las llamadas que ese pedido provoca (lector → borde → intermedia → origen) y vuelve en la respuesta. Una publicación tiene el suyo, y ese mismo `pedido_id` lo llevan el aviso a cada borde y la línea al respaldo. `grep "pedido=<id>" logs/*.log` enseña el recorrido entero, también lo que disparó un `PUT`. Cuando varios clientes esperan la misma bajada (el colapso del 17 dic), cada uno conserva el suyo: el que baja anota `pide_origen` y los demás `espera_bajada junto=<el del que baja>`.

**Arranque estático.** No hay descubrimiento. `fase2/config.json` dice las direcciones del origen (`origen_http`, `origen_canal`), del respaldo (`respaldo`, `respaldo_http`), de la intermedia y la lista de bordes, con nombre, dirección del lector y canal. Todas son IP literales: el transporte no resuelve nombres, así que el resolver nunca elige el nodo. Cada programa lee ese archivo al arrancar: el cliente para saber a qué bordes pedir y en qué orden, el borde para saber cuál es su `siguiente`, el origen para saber a quién avisar y quién es su respaldo, y el respaldo para saber quién es el primario. El tablero acepta esta decisión si está justificada, y lo está: en una CDN real la lista de nodos la tiene el operador, no la descubren los nodos entre sí, y la red de la entrega (N=3 bordes, M=4 clientes) la armamos nosotros. Un borde que no está en la lista no recibe avisos ni pedidos. Añadirlo es editar el archivo y reiniciar a quien lo use.

**Lista de miembros.** Es esa lista, y es la misma en todos los nodos porque todos leen el mismo archivo. Nadie la cambia en caliente. «Vivo» o «caído» no es un estado de la lista: lo decide cada llamada (sección 8). El cliente aparta un borde que no contestó durante `evitar_borde_segundos` (10 s), y el nodo pegado al origen aparta al primario durante `ventana_primario_segundos` (F2-R17, 22 dic). Ninguno de los dos cambia la lista.

## 3. Qué se puede reintentar y cómo se reconoce un duplicado (F2-S14, Samy)

**Quién reintenta.** El transporte no reintenta nunca: un `Dial` por llamada y un plazo que cubre la llamada entera. El `Transport` de Go podría repetir un `GET` sobre una conexión cortada, y por eso no se usa entre nodos. El reintento lo decide quien llama, y siempre cambiando de destino, nunca repitiendo el mismo:

- **El cliente** manda el mismo `pedido_id` al siguiente borde del selector si uno no contesta o responde `rechaza`. Cada intento deja su línea `solicitud`.
- **El nodo pegado al origen** prueba el primario una vez y, si no contesta, el respaldo una vez (F2-R17, desde el 22 dic). Un `404` del primario no se prueba en el respaldo. Mientras el primario está apartado, los pedidos van al respaldo sin pagar el plazo.
- **El borde** no repite contra su `siguiente`: si no contesta, aplica `STALE_LIMIT` (F2-R06, desde el 22 dic): dentro de 60 s desde el vencimiento, y si la copia no está invalidada, `sirve_obsoleta`; si no, `rechaza`. Una segunda espera de 2 s no cambia la decisión y duplica la latencia. Si hay una bajada del mismo nombre en curso, los demás clientes la esperan en vez de salir otra vez.
- **El origen** no repite un aviso. El borde que no se enteró se pone al día al revalidar.
- **El primario** no repite una línea al respaldo. La línea se queda en la bitácora, y el respaldo la pide al arrancar o cuando la siguiente le llega con hueco.
- **Quien publica**: si su `PUT` no tiene respuesta, lo repite la persona.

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

**Invalidación perdida.** El aviso sale una sola vez por `PUT` o `DELETE`, en paralelo a todos los destinos, con el plazo de la configuración. Puede perderse de tres formas, y cada una deja una huella distinta:

- el borde no está (conexión rechazada): el origen anota `nodo_caido destino=<borde>`;
- el borde no contesta a tiempo: `timeout destino=<borde>`;
- el borde contesta `202`: lo recibió y no lo aplicó. Es la simulación del aviso perdido (`PerderAvisos`); el borde anota `invalidacion_perdida`.

En los tres casos el borde queda fuera de `bordes=` en la línea `invalidar` del origen. Esa ausencia es la evidencia cuando el mensaje se pierde de verdad, porque entonces el borde no escribe nada. La copia vieja de ese borde sigue la regla de frescura: se sirve como `hit` mientras no venza (entre 30 y 33 s con el azar del TTL), y al vencer el borde revalida con `X-Version-Local`. El origen contesta `200` con la versión nueva y la copia se reemplaza. El sistema converge solo, por el TTL; la invalidación solo lo adelanta. Cota: si el aviso no llegó, una copia vieja se sirve como `hit` como mucho 33 s después de la publicación. Con jerarquía hay un salto más: si el aviso no llega a la intermedia, ella no lo reenvía y su copia vieja dura su propio TTL. En el peor caso la cota se suma entre los dos saltos.

**Borde que vuelve.** Hay dos casos, según cómo arranque el borde:

- **Sin `volumen`:** arranca vacío. No tiene copias que puedan estar viejas, así que no hay nada que poner al día. El primer pedido de cada archivo es `miss`. No avisa a nadie: no está en ningún registro que haya que actualizar. El cliente lo vuelve a probar cuando pasa `evitar_borde_segundos`, y el origen le sigue mandando avisos, que caen sobre copias que no tiene (`habia_copia=no`).
- **Con `volumen`:** carga su mapa y, antes de abrir los oyentes, lo reconcilia con `siguiente`. Una copia con versión mayor arriba, o borrada arriba, se tira, así que los avisos que se perdió mientras estaba caído no le dejan un `hit` falso. Si `siguiente` calla en ese pase, mandan el TTL y `STALE_LIMIT` (entrada del 20 dic «El volumen vuelve a llenar la memoria y se reconcilia con `siguiente`»).

La ficha F3-S03 cuenta el caso que se corra.

**Origen o respaldo que vuelve.**

- **El primario** carga `.estado.json` y recorre su carpeta. No pide nada a nadie, porque es el único que escribe.
- **El respaldo** carga su estado y pide al primario la cola desde `aplicado_hasta`, un intento. De cada nombre baja solo la última versión, así que un archivo que nadie tocó no viaja. Si el primario no contesta, atiende con lo que tenía y vuelve a pedir la cola con la siguiente línea que le llegue con hueco. Mientras una línea no le llegó, su `GET` puede dar la versión anterior. Es F11, declarado y acotado a esa ventana.

**Confianza con el canal en claro.** Nada viaja cifrado ni firmado, y el diseño lo asume:

- Cualquiera que alcance `origen_http` puede publicar. No hay cuentas. Un lector no puede cambiar la versión de referencia por la puerta del borde (`405`) ni por la del respaldo (`403`), pero sí por la del primario si la alcanza.
- Un nodo acepta `POST /_invalidar` de quien se lo mande. Un tercero puede marcar copias y forzar misses, pero no hacer servir contenido falso por esa vía, porque el borde solo guarda lo que baja de su `siguiente`.
- Un tercero que alcance el canal del respaldo podría mandarle una línea falsa. El respaldo comprueba que `X-Hash` sea el hash del cuerpo, y eso detecta un cuerpo corrupto, no uno forjado: quien forja calcula el hash bueno. Tampoco comprueba quién manda la línea.
- Un tercero en la red puede suplantar al origen ante el borde y darle bytes falsos. Es lo que cubriría TLS entre borde y origen, el plus (TLS-S01–S04): el borde comprobaría el certificado del origen. El canal entre lector y borde seguiría en claro.
- El historial, las copias en disco y `.estado.json` tampoco están protegidos.

Lo que esta fase garantiza sobre frescura, versiones y `STALE_LIMIT` (`docs/contrato.md`) vale **suponiendo que los mensajes llegan de quien dicen**. La frase de confianza de `docs/garantias.md` (fase 3, F3-S07 y TLS-S04) sale de aquí.

## 5. Qué estado hay y quién es dueño (F2-R09, Rubén; revisa Samy)

Redacta Rubén. Hechos que esta sección tiene que recoger, ya decididos: el primario es dueño de la versión de referencia; el respaldo guarda una copia de esa tabla y no la cambia (entrada del 21 dic); cada borde y la intermedia son dueños solo de su copia; una copia en una caché no es un acuse durable del origen.

## 6. Cuándo una lectura está completa, y por qué guardar en caché no es un acuse durable (F2-R10, Rubén; revisa Samy)

Redacta Rubén.

## 7. Partición, `STALE_LIMIT`, y qué cambia cuando el origen vuelve (F2-R11, Rubén; revisa Samy)

Redacta Rubén, a partir de los doce casos de `Decisiones_Conciliar_Profe.md` y de F2-R06. Con un solo escritor, «durante el corte se lee, no se publica» vale también para el respaldo.

## 8. Cómo se detecta un nodo que no responde (F2-R12, Rubén; revisa Samy)

Redacta Rubén. Lo que ya está en el código de los dos lados: `fase2/transporte` distingue el plazo vencido (`timeout`) de la conexión que no abre o se corta (`nodo_caido`). El origen, el respaldo, el borde y el cliente anotan esa palabra con `destino=`.
