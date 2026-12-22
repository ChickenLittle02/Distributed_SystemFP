# Explicaciones de la fase 2

Notas para poder decir, con palabras propias, qué es el `canal` de un nodo, qué significa que los dos canales sean HTTP, cómo un mensaje viaja por `Pedir` / `Servir` sobre `transporte`, qué hacen las pruebas de `fase2/protocolo`, y cómo el origen numera, entrega y publica un archivo. Las revisiones de F2-S02 y F2-S04 (Rubén, 20 dic) usan este texto. El 21 dic se agregaron las notas de Go que hacen falta para leer el borde: pánico, `defer`, slice, `nil`, mapa y struct. El mismo día se agregó cuándo entra el colapso de la bajada, y por qué `TestColapsaCopiaVencidaUnSoloGet` frena el origen. El mismo día se agregó por qué la anotación del aviso no baja de versión. El 22 dic se agregó por qué las marcas de ausencia vencidas se purgan al guardar o al volcar. El mismo día se agregó qué es `copias`, qué es una marca sin bytes, por qué ocupa 0 y por qué LRU no la sacaba. El mismo día se agregó qué significa un `304` de `siguiente`, por qué el hash solo se comparaba en el `200`, cuál era el problema, y los códigos HTTP de esta fase. El mismo día se agregó cómo quedó la reconciliación: baja el archivo y compara el hash. El mismo día se agregó qué es `volcar`, por qué hay que llamarlo, por qué un `hit` sin volcar deja mal quién sale primero si después hay que expulsar, y qué significa que `Pedir` saque una marca de ausencia vencida de memoria sin volcar. El mismo día se agregó cómo quedó el punto (2): el `hit` y esa marca llaman a `volcar`.

La fase 1 no se describe aquí. Sus notas están en `docs/explicaciones.md`. El mapa del código nativo es `docs/fase2/codigo.md`. Las decisiones son `docs/fase2/decisiones.md`.

## Los dos canales son HTTP

En este proyecto hay dos conversaciones de contenido:

1. El lector pide el archivo al borde.
2. Si el borde no tiene una copia usable, pide el archivo al origen.

Las dos usan HTTP: `GET /apunte.txt`, cabeceras y cuerpo, el mismo tipo de mensaje que abre un navegador. En la fase 1 esas llamadas las hacía Ray. En la fase 2 se ven como HTTP. La decisión del 20 nov está en `docs/decisiones.md`, «HTTP en los dos canales; publicar solo en el origen».

HTTP es el idioma del mensaje. El camino por el que viaja no es el mismo en todos los saltos:

| Salto | Idioma | Camino |
| --- | --- | --- |
| Lector → borde | HTTP | `net/http` en la `direccion` del borde. `borde-1` escucha `127.0.0.1:8001`. El navegador abre una URL. |
| Quien publica → origen | HTTP | `net/http` en `origen_http` (`127.0.0.1:8000`). `PUT` crea o reemplaza; `DELETE` borra. |
| Borde → origen | HTTP | `protocolo.Pedir` entrega los bytes a `transporte` (`Marcar` / `Enviar` / `Recibir`) hacia `origen_canal` (`127.0.0.1:8100`). |
| Origen → borde (aviso) | HTTP | El mismo `Pedir` / `transporte`, hacia el `canal` del borde (`127.0.0.1:8101` en `borde-1`). |

El tablero de F2-S02 pide que el `GET` borde→origen salga por `enviar` / `recibir`: un intento, con plazo, sin proxy y sin redirección. El lector y quien publica usan `net/http`, que abre sus propios sockets. `transporte` sigue siendo el único que abre el socket entre nodos.

## `Pedir` y `Servir` sobre `transporte`

`transporte` solo mueve bytes: abre TCP a una IP literal, manda un bloque y recibe un bloque. No sabe qué es un `GET`. El paquete está en `fase2/transporte` (F2-R02).

`protocolo` pone el HTTP encima de esos bytes:

- `Pedir` es el lado que llama. Arma un `GET` o un `POST` con `net/http`, lo convierte en bytes con `Request.Write`, y esos bytes se los da a `transporte`. Cuando vuelven los bytes de respuesta, los lee como HTTP con `http.ReadResponse`.
- `Servir` es el lado que atiende. `transporte` acepta la conexión, `Servir` lee los bytes, los convierte en una petición HTTP, se la pasa al manejador del origen o del borde, y manda la respuesta otra vez como bytes.

Una conexión lleva un solo mensaje. `Pedir` no usa `http.Client`, así que no reintenta, no lee `HTTP_PROXY` y no sigue un 302. Si el otro nodo no contesta, el error es el de `transporte`: `timeout` o `nodo_caido`.

El navegador no pasa por `Pedir`. Abre `http://127.0.0.1:8001/apunte.txt` y `net/http` del borde le contesta. Publicar contra el origen, igual: `curl` contra el puerto `8000`.

## El canal del borde

Cada borde tiene dos puertas, escritas en `fase2/config.json`:

```json
{"nombre": "borde-1", "direccion": "127.0.0.1:8001", "canal": "127.0.0.1:8101"}
```

- `direccion` (`8001`): la abre el lector. Ahí entra `GET /apunte.txt` y sale el archivo. `PUT` y `DELETE` responden `405`.
- `canal` (`8101`): la abre el origen. Ahí entra `POST /_invalidar/apunte.txt`. El lector no usa este puerto.

Al arrancar, `fase2/cmd/borde` escucha las dos: el `canal` con `transporte.Escuchar` y `protocolo.Servir(..., nodo.Avisos())`, y la `direccion` con `net/http` y `nodo.Handler()`.

`Avisos()` solo acepta ese `POST`. Si aplicó, responde `200` y anota `invalidacion_recibida`. Si `PerderAvisos` está activo, responde `202` y anota `invalidacion_perdida`. Si el borde no contesta, el origen anota `timeout` o `nodo_caido` y lo pone en `sin_respuesta=`.

El origen manda el aviso a `b.Canal`, no a la `direccion`. Un `GET /_invalidar/...` en `8001` responde `400`: ese nombre empieza por `_` y no es un recurso.

Separar las dos puertas deja el contrato del lector en solo lectura. Un navegador que abre `http://127.0.0.1:8001/apunte.txt` pide un archivo; no dispara una invalidación. El origen habla de nodo a nodo por `8101`, con el mismo `Pedir` / `transporte` que la bajada.

La confirmación de F2-S02 (Rubén, 20 dic) es esta: cada borde tiene `direccion` y `canal`; el proceso escucha las dos; el aviso llega al `canal`; `200` aplicó y `202` no aplicó. Lo cubren `TestAvisoAplicadoMarcaYNoBorra` y `TestAvisoNoAplicadoSigueSiendoHit` en `fase2/borde`.

El origen también tiene dos puertas: `origen_http` para publicar y `origen_canal` para que los bordes bajen o revaliden. El mismo `http.Handler` atiende las dos. Eso está en `fase2/cmd/origen`.

## Qué hacen las pruebas de `fase2/protocolo`

Esas pruebas no arrancan el origen ni el borde de verdad. Arman un nodo de mentira en esta máquina:

1. `transporte.Escuchar("127.0.0.1:0", …)` abre un puerto en localhost. `127.0.0.1` es esta computadora. El puerto `0` le pide al sistema uno libre, por ejemplo `54321`.
2. `go Servir(o, h)` espera conexiones en ese puerto. Cuando llega un mensaje, se lo pasa a un manejador de prueba: una función corta que responde lo que la prueba necesita.
3. `Pedir("127.0.0.1:54321", …)` hace de cliente: marca, envía el HTTP y recibe la respuesta.

Así se comprueba que un mensaje HTTP cruza `Pedir` / `Servir` / `transporte` sin levantar tres procesos. El `canal` real del borde se prueba en `fase2/borde`, mandando `POST /_invalidar/<recurso>` a ese `canal`.

Qué comprueba cada prueba, y la corrida del 20 dic, está en `docs/fase2/codigo.md`, sección `fase2/protocolo`.

## El origen: versión, `GET`, `PUT` y `DELETE`

El origen es dueño de la versión de referencia. Lee y escribe `contenido/`. No guarda copias de caché, no aplica TTL ni `STALE_LIMIT`. El código está en `fase2/origen`. El proceso arranca con `go run ./fase2/cmd/origen -config fase2/config.json`.

Tiene dos puertas y un solo manejador: `127.0.0.1:8000` para quien publica y `127.0.0.1:8100` para que los bordes bajen o revaliden. Un `GET` de un borde y un `PUT` de `curl` caen en la misma función.

Por cada recurso guarda en memoria el número, el hash SHA-256 y si existe. La primera vez que ve el archivo, la versión es 1. Si el hash del disco cambió por fuera, sube en 1. Un `PUT` siempre sube la versión, aunque el contenido sea igual. Un `DELETE` sube la versión y marca que ya no existe. Desde el 21 dic esa tabla, el `seq` y la bitácora se escriben en `<contenido>/.estado.json` (F2-S24) y se leen al arrancar: un reinicio no vuelve a numerar desde 1.

`GET /apunte.txt`:

- Si no está: `404`, `X-Resultado=file_doesnt_exist`.
- Si está: `X-Version` con el número.
- Si llegó `X-Version-Local` y coincide: `304`, sin cuerpo, `X-Misma=si`.
- Si no llegó versión local, o no coincide: `200` con el archivo.

`PUT /apunte.txt` escribe el cuerpo en `contenido/`, sube la versión, avisa (F2-S06) y responde `200` con `X-Version`. `DELETE` borra, sube la versión, avisa y responde `200`. Si el archivo no estaba, el `DELETE` responde `404`. El borde no atiende `PUT` ni `DELETE`: responde `405`.

Un nombre con `/`, `..`, o que empiece por `.` o `_`, responde `400` y no toca `contenido/`.

## El cerrojo del origen

`Origen.mu` protege la tabla de versiones y cada lectura o escritura de disco junto con su versión, para que el archivo y el número no se separen. Se suelta después de leer, antes de mandar el archivo, y después de escribir o borrar, antes de avisar. Varios pedidos entran a la vez: un borde lento no detiene a los demás.

Esa es la decisión de F2-J11 del lado origen: a la vez, con la versión protegida. El borde usa la misma idea en la lista de copias. F2-J11 quedó cerrada el 21 dic: Samy la marcó en `schedule.md` y Rubén dejó el cierre en `docs/fase2/decisiones.md`, entradas «Pedidos simultáneos en el origen» y «Borde: hit, miss, TTL y cerrojo de la lista».

Qué comprueba cada prueba del origen, y la corrida del 20 dic, está en `docs/fase2/codigo.md`, sección `fase2/origen`.

## El colapso: solo cuando la copia no se puede servir

El colapso (`enVuelo`, F2-R19) junta pedidos del mismo nombre **mientras esa bajada no ha vuelto**. Entra solo si el pedido no puede contestarse con una copia usable.

`Pedir` mira el mapa en este orden:

1. Si hay una marca de ausencia todavía viva, el resultado es `hit estado=ausente` con `file_doesnt_exist`. No llama al origen y no entra en `enVuelo`.
2. Si hay copia, no está invalidada y el TTL todavía no venció, el resultado es `hit estado=fresca`. Entrega los bytes que ya tiene. No llama al origen y no entra en `enVuelo`.
3. Si no hay copia, anota `miss causa=no_esta` y hay que bajar el archivo entero.
4. Si la copia está invalidada, anota `miss causa=invalidada` y también hay que bajar el archivo entero. La copia marcada no se sirve.
5. Si la copia venció el TTL y no está invalidada, anota `miss causa=expirada` y hay que **revalidar**: un `GET` con `X-Version-Local`. El origen confirma si esa versión sigue siendo la suya (`304`) o manda otra (`200`).

Los casos 3, 4 y 5 son los que no pueden servir el archivo tal como está. Ahí sí hace falta hablar con `siguiente`. El colapso existe para que, si varios clientes piden ese mismo nombre **en ese momento**, no salga un `GET` por cliente.

Sin colapso, diez clientes sobre la misma copia vencida serían diez revalidaciones: diez `GET` con `X-Version-Local`, diez esperas al origen, y el origen vería diez comprobaciones del mismo archivo. Con colapso, el primero crea la entrada de `enVuelo`, suelta el cerrojo y hace el único `GET`. Quien llega después, mientras esa revalidación no ha vuelto, ve la copia todavía vencida, encuentra `enVuelo`, anota `miss causa=expirada` y `espera_bajada junto=<pedido del primero>`, y espera el canal `listo`. Cuando el origen contesta, el primero renueva o guarda, cierra `listo`, y todos reciben la misma entrega. En el historial hay una sola línea `pide_origen` de esa bajada.

Lo mismo vale si el archivo no está o si la copia está invalidada: una sola bajada, y los demás esperan.

El colapso no junta un `hit`. Si la copia está fresca, cada cliente recibe sus bytes del mapa. No hay nada que revalidar. Tampoco junta archivos distintos: la clave de `enVuelo` es el nombre.

Cuando la revalidación termina, `renovar` pone un `expira` nuevo y la copia vuelve a estar fresca. `cerrarBajada` saca la entrada de `enVuelo`. Un pedido que entra **después** de eso encuentra la copia fresca en el paso 2 y es `hit`. No anota `espera_bajada`, porque ya no hay bajada en curso. Eso es el comportamiento correcto del borde: el archivo otra vez se puede servir sin preguntar al origen.

## Por qué `TestColapsaCopiaVencidaUnSoloGet` frenó el origen

Esta prueba quiere demostrar el caso 5: n clientes piden la misma copia **vencida**, uno revalida y los demás esperan esa revalidación. Para demostrarlo, los n pedidos tienen que entrar mientras la copia sigue vencida y el `304` no ha vuelto.

«Llegar tarde», en el punto (3) de la revisión del 21 dic, quiere decir que ese pedido entra a `Pedir` **después de que la revalidación ya terminó** y el líder ya renovó el TTL. En ese momento la copia está fresca. `Pedir` sale por `hit estado=fresca` y no llega a `enVuelo`. No anota `miss` ni `espera_bajada`.

En el borde real ese `hit` no es un fallo. Un cliente que pide cuando la copia ya está fresca tiene que recibir `hit` sin bajar otra vez. El problema era solo de la prueba: había armado un escenario que a veces dejaba de ser «n clientes coinciden sobre una copia vencida».

`comprobarColapso` exige n−1 esperas porque F2-R19 dice: el primero baja; los demás esperan; hay una sola línea `pide_origen`. Si la prueba lanza n pedidos y todos encuentran la copia vencida, uno es el líder (`pide_origen`) y los otros n−1 anotan `espera_bajada junto=` ese líder. Con n=4, espera 3 líneas `espera_bajada`. Si uno de los cuatro llegó tarde y dejó `hit estado=fresca`, su historial no tiene `espera_bajada` y la comprobación falla.

La prueba vieja guardaba la copia, adelantaba el reloj 33 s y lanzaba n `GET` a la vez con `pedirJuntos`. Esas goroutines salen juntas, pero no entran a `Pedir` en el mismo instante. El origen falso contesta muy rápido. En la mayoría de las corridas, los n pedidos alcanzaban a entrar mientras el líder todavía esperaba el `304`. En algunas, el líder terminaba antes: el origen contestaba, `renovar` ponía el TTL nuevo y `cerrarBajada` sacaba `enVuelo`. Otro `GET` de esa misma tanda todavía no había entrado a `Pedir`. Cuando entraba, la copia ya estaba fresca: `hit` sin `espera_bajada`. Samy lo midió: 2 de cada 30 corridas. El origen había visto igual un solo `GET` de revalidación y todos habían recibido `hola`. Lo que no se cumplía era que **los n pedidos de la prueba** se hubieran unido.

Por eso el 21 dic cambió solo la prueba. `Pedir` no cambió. Si un pedido llega después de la revalidación, **sigue siendo `hit`**. Unirlo a una bajada que ya terminó no tendría sentido: la copia ya está fresca y no hay `listo` que esperar. Lo que cambió es que la prueba ahora arma a propósito la ventana en la que el colapso sí aplica.

La prueba nueva hace esto:

1. Frena el origen. Cuando recibe el `GET` de `apunte.txt`, avisa por `entro` y se queda parado hasta que la prueba suelte. Mientras está frenado, la revalidación no puede terminar. La copia sigue vencida. `enVuelo` sigue ocupado.
2. Lanza solo el primero (`v1`). Ese pedido ve la copia vencida, crea `enVuelo` y manda el `GET` con `X-Version-Local`.
3. Espera a que el origen **ya haya recibido** ese `GET`. En ese instante `v1` ya es el líder: ya anotó `pide_origen` y la bajada está en curso, parada. Lanzar a los demás antes no garantizaría que `v1` hubiera llegado primero a crear `enVuelo`.
4. Recién entonces lanza `v2`…`vn`. Cada uno entra a `Pedir`, ve la copia todavía vencida, encuentra `enVuelo` y anota `espera_bajada junto=v1`.
5. Espera a ver esas líneas en el log. Lanzarlos no basta: una goroutine puede tardar un poco en llegar. La línea `espera_bajada` confirma que ya entró y ya se unió.
6. Suelta el origen. El `304` vuelve, `v1` renueva, cierra `listo`, y los que esperaban despiertan con el mismo `hit`.

Mientras el origen está frenado, ningún pedido de esa tanda puede llegar después de la revalidación: la revalidación no puede terminar. Cuando por fin termina, los n−1 ya dejaron `espera_bajada`. Después de eso, un pedido nuevo sí sería `hit`, y la prueba ya no lo cuenta dentro del colapso.

La decisión está en `docs/fase2/decisiones.md`, entrada del 21 dic «La prueba de la copia vencida espera a quien se une a la revalidación». El diseño del colapso de la copia vencida está en `docs/fase2/propuesta-caches.md`, caso 3.

## La anotación del aviso no baja de versión

El aviso no solo marca la copia. También deja en `avisos` el número de versión que trajo. `guardar` mira ese número: si la bajada vuelve con una versión menor, entrega los bytes al cliente y no deja esa copia como `hit`. Esa defensa solo sirve si el número anotado es el más alto que ya se vio.

El origen manda los avisos fuera de su cerrojo. Dos `PUT` seguidos pueden llegar al revés: primero el aviso de la versión 3, después el de la versión 2. Hasta el 21 dic `aviso` escribía siempre el número que acababa de llegar. Quedaba anotada la 2. Una bajada de versión 2 se guardaba como fresca y era `hit` unos 30 s, aunque el origen ya estaba en 3. Un aviso sin `X-Version` deja la versión en 0 y también pisaba la anotación.

Desde el 21 dic el número solo sube. Si ya hay un 3, un 2 no lo cambia, y un 0 tampoco. El aviso igual marca la copia: el pedido siguiente no es `hit` de la versión vieja. Lo que no puede bajar es el número que `guardar` va a comparar.

La decisión está en `docs/fase2/decisiones.md`, entrada del 21 dic «Un aviso de versión menor no baja la anotación». La prueba es `TestAvisoVersionMenorNoPisaAnotacion`.

## Las marcas de ausencia vencidas no se quedan para siempre

Un 404 deja en el mapa una marca sin bytes, 10 s. Mientras vive, otro pedido de ese nombre es `hit estado=ausente` y no llama al origen. Eso evita que una ráfaga de 404 vuelva a salir una y otra vez.

La marca ocupa 0. LRU no la echa, porque `ocupados` no la cuenta. Hasta el 22 dic esa marca solo salía si alguien volvía a pedir **ese** nombre, o si llegaba un aviso. Si nadie volvía a pedir `nada-7.txt`, la marca se quedaba. Con muchos 404 de nombres distintos, el mapa y `mapa.json` crecían sin tope.

Desde el 22 dic, al guardar una copia y al volcar el volumen, se recorre el mapa y se sacan las marcas cuyo vencimiento ya pasó. Una marca todavía viva se queda: el 404 repetido sigue sin llamar al origen. Un `PUT` o un `DELETE` sigue borrando la marca. El pedido de un nombre cuya marca ya se purgó vuelve a ser `miss causa=no_esta`.

La decisión está en `docs/fase2/decisiones.md`, entrada del 22 dic «Las marcas de ausencia vencidas se purgan al guardar o al volcar». La prueba es `TestAusenciasVencidasSePurganAlGuardarOVolcar`.

### Qué es `copias`, y qué es una marca sin bytes

`copias` es el mapa de la caché del borde. La clave es el nombre del archivo (`apunte.txt`, `nada.txt`). El valor es lo que el borde recuerda de ese nombre.

Ahí pueden vivir dos cosas distintas.

Una **copia con cuerpo**. El origen contestó 200 y mandó el archivo. El borde guarda el nombre, la versión, los bytes (`hola`, el contenido de `apunte.txt`) y hasta cuándo esa copia está fresca. El siguiente `GET` de ese nombre, dentro del TTL, es `hit`: el borde entrega esos bytes y no llama al origen.

Una **marca sin bytes**. El origen contestó 404: ese archivo no existe. No hay contenido que guardar. El borde igual anota el nombre en `copias`, con `ausente: true`, sin versión útil y sin bytes. Eso es la marca: un recordatorio de que hace un momento se preguntó y no estaba. Dura `ttl_ausencia_segundos`, que en `fase2/config.json` es 10.

Mientras esa marca vive, otro `GET` del mismo nombre no vuelve a preguntar al origen. El borde mira `copias`, ve la marca todavía viva y contesta otra vez 404 `file_doesnt_exist`. En el log eso es `hit estado=ausente`. Sirve para una ráfaga: diez clientes piden `nada.txt` casi juntos, el origen ve un solo `GET`, y los demás se contestan con el recuerdo.

A los 10 s la marca vence. El recuerdo deja de valer y hay que preguntar otra vez.

### Por qué ocupa 0

La capacidad del borde se mide en bytes del cuerpo. En `fase2/config.json` el tope es 160. `ocupados` suma `len(bytes)` de cada copia que sí tiene archivo.

La marca no tiene archivo. `bytes` está vacío, y el código ni siquiera la suma: `ocupados` recorre `copias` y solo cuenta las entradas que no están `ausente`.

Ocupar 0 quiere decir que, para el tope de 160 bytes, esa marca no gasta sitio. Un 404 de `nada.txt` deja `apunte.txt` en la caché. Un archivo que no existe no saca de la caché un archivo que sí existe. Lo cubre `TestAusenciaNoExpulsaCopia`.

### Por qué LRU no la sacaba

LRU expulsa cuando hace falta sitio: entra un cuerpo nuevo y `ocupados()` más los bytes nuevos pasa el tope. Entonces `expulsarCuerpo` saca la copia con cuerpo menos usada. Las marcas las salta, porque ocupan 0 y echarlas no libera bytes.

Como la marca no suma al tope, meter mil marcas de mil nombres distintos no llena los 160 bytes. LRU no se dispara. El mapa `copias` sí crece: cada nombre es una entrada más. Si el borde tiene volumen, `mapa.json` también crece, porque `volcar` escribe todo lo que hay en `copias`.

Hasta el 22 dic esa marca solo salía en dos casos: alguien volvía a pedir **ese mismo** nombre y `Pedir` veía la marca ya vencida, o llegaba un aviso de `PUT` o `DELETE` de ese nombre. Si nadie volvía a pedir `nada-7.txt`, la marca vencida se quedaba. El tope de bytes no la veía. LRU no tenía motivo para tocarla.

### Cómo quedó

El recuerdo de 10 s sigue igual. Lo que cambió es la salida de las marcas ya vencidas.

Cuando alguien pide un archivo y el origen dice 404, `noExiste` deja la marca en `copias` con vencimiento de ahora más 10 s.

Mientras no pasen esos 10 s, otro `GET` de ese nombre es `hit estado=ausente` y el origen no se entera. Un `PUT` o un `DELETE` borra la marca en el acto, para no esconder un archivo que acaba de aparecer.

Cuando ya pasaron los 10 s, la marca puede salir por tres caminos:

1. Alguien pide otra vez ese nombre. `Pedir` ve la marca vencida, la saca y pregunta al origen. El pedido es `miss causa=no_esta`.
2. Se guarda una copia nueva. `guardar` recorre `copias` y saca todas las marcas cuyo vencimiento ya pasó, aunque nadie haya vuelto a pedir esos nombres.
3. Se vuelca el volumen. `volcar` hace el mismo recorrido antes de escribir `mapa.json`, para que el disco no arrastre marcas vencidas.

Una marca que todavía no cumplió los 10 s se queda. La purga solo saca las vencidas.

Ejemplo: llegan 404 de `nada-0.txt`, `nada-1.txt` y `nada-2.txt`. Nadie los vuelve a pedir. A los 11 s las tres marcas ya vencieron, y siguen en el mapa hasta que ocurra un `guarda` o un `volcar`. En ese momento salen. El siguiente `GET` de `nada-0.txt` vuelve a preguntar al origen.

Así el recuerdo de 10 s sigue cortando la ráfaga, y el mapa deja de crecer sin tope por nombres ausentes que nadie volvió a pedir.

## Qué significa un 304 de `siguiente`

`siguiente` es el nodo al que el borde le pide el archivo: el origen, o la intermedia si hay jerarquía. Un `304` de `siguiente` quiere decir: «la versión que me mandaste sigue siendo la mía; no te mando el archivo otra vez».

El origen numera cada archivo. Un `PUT` sube la versión, aunque el contenido sea igual. El borde, cuando ya tiene una copia, puede preguntar así:

```http
GET /apunte.txt
X-Version-Local: 1
```

`X-Version-Local` es la versión que el borde tiene guardada.

El origen compara ese número con su versión actual:

- Si coinciden, responde **`304`**, cabecera `X-Misma: si`, **sin cuerpo**. El archivo no viaja. El borde se queda con los bytes que ya tenía.
- Si no coinciden, responde **`200`**, `X-Misma: no`, y manda el archivo nuevo.

Eso es la revalidación. En un pedido normal del lector, cuando el TTL ya venció, el borde usa el `304` para renovar el TTL y contestar `hit` sin bajar otra vez el archivo. El lector nunca recibe `304`: en su dirección el borde siempre manda `200` con el cuerpo.

### Qué significa que el hash solo se compare cuando la respuesta es 200

El **hash** es una huella de los bytes del archivo: `sha256` del cuerpo. Dos archivos con el mismo contenido tienen el mismo hash. Si cambia un solo byte, el hash cambia.

El borde guarda esa huella junto a la copia. Sirve para preguntar: «¿estos bytes son los mismos que bajé?», no solo «¿el número de versión es el mismo?».

Cuando llega un **`200`**, `siguiente` mandó el archivo. Entonces sí hay cuerpo, y se puede comparar la huella con la guardada.

Cuando llega un **`304`**, no hay cuerpo. No hay bytes que hashear. Hasta el 22 dic, `Reconciliar` en ese caso solo miraba el código HTTP: si era `304`, daba por buena la copia. El hash guardado no se usaba.

Por eso se decía: el hash solo se compara en la rama `200`. En la rama `304` se confiaba en el número de versión.

### Cuál era el problema

La versión es un entero que pone el origen. El hash es la huella del contenido. Si el origen pierde `.estado.json` y vuelve a numerar desde 1, puede pasar esto:

1. El borde tenía `apunte.txt` versión **1**, cuerpo `viejo`, y eso quedó en `mapa.json`.
2. El origen se reinicia, pierde el estado, y el archivo en disco ahora es `nuevo`. Como no recuerda la versión anterior, lo numera otra vez como **1**.
3. Al arrancar, el borde pregunta con `X-Version-Local: 1`.
4. El origen ve versión 1 = versión 1 y responde **`304`**, sin cuerpo.
5. `Reconciliar` anota `resultado=misma` y deja la copia `viejo`.
6. El lector pide `apunte.txt` y, si el TTL sigue vivo, recibe **`hit` con `viejo`**, aunque el origen ya tiene `nuevo`.

Si en ese arranque el borde **no** manda `X-Version-Local`, el origen responde `200` con `nuevo`. El borde hashea esos bytes, ve que no coinciden con el hash guardado, y tira la copia vieja.

Desde el 21 dic el origen persiste versión y hash, así que este caso solo aparece si se pierde `.estado.json`. La revisión de Samy pide igual no fiarse solo del `304` en la reconciliación: bajar el archivo y comparar el hash.

En la revalidación de un pedido normal el `304` sigue valiendo: ahí el origen lleva rato vivo y la versión es la de ahora. El hueco estaba en el pase de arranque, cuando el borde acaba de cargar copias del disco y todavía no ha visto los bytes de `siguiente`.

## La reconciliación baja el archivo y compara el hash

Desde el 22 dic, `Reconciliar` no manda `X-Version-Local`. El `GET` de arranque es como el de un `miss`: `siguiente` manda el archivo entero, o dice que no está.

Si llega `200`, se comparan la versión y el hash. Si las dos coinciden, la copia se queda. Si el hash es otro, aunque el número sea el mismo, se tira. El primer pedido de ese nombre es `miss` con el contenido nuevo, no `hit` del viejo.

Un `304` en ese pase ya no confirma la copia. Sin cuerpo no hay hash. Si `siguiente` contestara `304` sin que se le hubiera pedido la versión local, el pase lo trata como respuesta no usable: se deja lo cargado y se anota `calla`. Un origen o una intermedia correctos no mandan `304` si no llegó `X-Version-Local`.

La revalidación de un pedido con TTL vencido no cambia: sigue mandando `X-Version-Local` y sigue aceptando `304`.

La decisión está en `docs/fase2/decisiones.md`, entrada del 22 dic «La reconciliación baja el archivo y compara el hash». La prueba es `TestVolumenMismaVersionOtroHashNoEsHit`.

## Códigos HTTP de la fase 2

El código HTTP es el número de la respuesta. Aparte viaja `X-Resultado` (`hit`, `miss`, `file_doesnt_exist`, `rechaza`): el número dice cómo terminó el mensaje; `X-Resultado` dice qué decidió la caché.

### Lectura del archivo (`GET`)

| Código | Nombre | Dónde | Qué significa aquí |
| --- | --- | --- | --- |
| **200** | OK | Lector → borde; borde → `siguiente`; intermedia → borde | Hay archivo. Va el cuerpo y `X-Version`. En el lector, `X-Resultado` es `hit` o `miss`. |
| **304** | Not Modified | Solo entre cachés y origen, nunca al lector | La versión local coincide. Sin cuerpo. `X-Misma: si`. El que preguntó se queda con los bytes que ya tenía. |
| **404** | Not Found | Origen, respaldo, borde, intermedia | Ese nombre no existe. `X-Resultado: file_doesnt_exist`. Sin cuerpo. |
| **503** | Service Unavailable | Borde → lector; intermedia → borde | No se pudo entregar. `X-Resultado: rechaza`. `siguiente` calló, o la respuesta no se pudo leer. |

### Aviso de invalidación (`POST /_invalidar/<recurso>`)

| Código | Nombre | Qué significa aquí |
| --- | --- | --- |
| **200** | OK | El borde (o la intermedia) **aplicó** el aviso: marcó la copia, o aceptó el aviso aunque no hubiera copia. |
| **202** | Accepted | El aviso **llegó** y este nodo **no lo aplicó** (`PerderAvisos`). El origen lo anota en `perdido=`. No se reintenta. |

### Publicar en el origen (`PUT` / `DELETE`)

| Código | Nombre | Qué significa aquí |
| --- | --- | --- |
| **200** | OK | El primario escribió o borró, subió la versión y avisó. |
| **403** | Forbidden | Se intentó publicar en el **respaldo**. El respaldo no publica. `X-Resultado: rechaza`. |
| **405** | Method Not Allowed | `PUT` o `DELETE` contra el **borde**. El borde no publica. |
| **413** | Request Entity Too Large | El cuerpo del `PUT` pasa de 2 GiB. No se escribe un archivo recortado. |
| **500** | Internal Server Error | El origen no pudo escribir el archivo, borrarlo, o guardar `.estado.json`. |

### Réplica y bitácora (primario ↔ respaldo)

| Código | Nombre | Qué significa aquí |
| --- | --- | --- |
| **200** | OK | La línea se aplicó, o era un duplicado ya visto; o la bitácora se entregó. |
| **403** | Forbidden | El primario recibió un `POST` de réplica: él no recibe réplica. |
| **409** | Conflict | Hueco: llegó una línea que no es la siguiente. El respaldo se pone al día con `GET /_bitacora`. |

### Pedido mal formado, en origen y borde

| Código | Nombre | Qué significa aquí |
| --- | --- | --- |
| **400** | Bad Request | El nombre no es un recurso (`/`, empieza por `.` o `_`), o la línea de réplica viene mal, o falta `X-Desde`. |
| **405** | Method Not Allowed | El método no es el de esa puerta: por ejemplo `GET` en el canal de avisos, o `POST` en la dirección del lector. |

### Lo que el cliente trata como fallo del borde

| Código | Qué hace el cliente |
| --- | --- |
| **302** | Un borde no debe redirigir. El cliente no sigue el `302`: anota `nodo_caido … causa=estado_302` y prueba el otro borde. |
| Cualquier otro que no sea 200 / 404 / 503 con el `X-Resultado` esperado | Igual: ese borde no sirvió; se prueba el siguiente. |

`timeout` y `nodo_caido` **no** son códigos HTTP. Son fallos de `transporte`: el otro nodo no contestó a tiempo, o la conexión se cortó. En ese caso no hay número 200 ni 304: no hubo respuesta.

En una frase: **`304` es «misma versión, no te mando bytes»**. El **hash** es la huella de los bytes, y solo se puede calcular si llegó un **`200` con cuerpo**. En la reconciliación de hoy el borde no pide `304`: baja el archivo y compara esa huella.

## Qué es `volcar`, y por qué el hit y la marca vencida tienen que llamarlo

La caché vive en memoria: el mapa `copias` y la lista `orden`. Si el proceso se apaga, esa memoria se pierde.

Cuando `volumen` está escrita, el borde guarda una foto de esa memoria en `volumen/<nombre>/mapa.json`. Esa foto la escribe `volcar`.

`volcar` hace esto:

1. Si no hay volumen, no hace nada.
2. Toma el cerrojo y recorre `orden` de adelante hacia atrás.
3. Por cada nombre anota versión, hash, bytes, vencimiento, si está invalidada y si es marca de ausencia.
4. Anota también `avisos`.
5. Escribe primero `mapa.json.tmp` y después lo renombra a `mapa.json`, para no dejar un archivo a medias.

Al arrancar, `Nuevo` lee ese `mapa.json` y vuelve a llenar la memoria. El orden de la lista sale de `Orden` en el archivo: el primero de esa lista queda adelante, el último queda atrás.

Hay que llamarlo cada vez que la memoria cambia y ese cambio tiene que sobrevivir al reinicio. Si no se llama, el disco se queda con la foto anterior. Al volver, la memoria se llena de esa foto vieja.

### Por qué un hit sin volcar deja mal quién sale primero

LRU quiere decir: si hace falta sitio, sale la copia con cuerpo menos usada hace más tiempo.

La lista `orden` guarda ese uso:

- **Adelante**: la menos usada. Es la primera candidata a salir.
- **Atrás**: la más usada hace poco.

`MoveToBack` mueve una copia al final. Un `hit` hace exactamente eso: este archivo se acaba de usar; no lo eches el primero.

`expulsarCuerpo` recorre desde adelante y saca la primera copia con cuerpo. Las marcas de ausencia las salta, porque ocupan 0.

Ejemplo con tope de 2 bytes:

1. Se guarda `a.txt` (1 byte) y después `b.txt` (1 byte). Orden en memoria y en disco: `a.txt`, `b.txt`. La menos usada es `a.txt`.
2. Un lector pide otra vez `a.txt`. Es `hit`. En memoria, `MoveToBack` deja: `b.txt`, `a.txt`. Ahora la menos usada es `b.txt`.
3. Hasta el 22 dic ese `hit` no llamaba a `volcar`. En disco seguía: `a.txt`, `b.txt`.
4. El borde se reiniciaba. `cargarVolumen` leía el disco y rearmaba: `a.txt`, `b.txt`.
5. Entraba `c.txt`. Hacía falta sitio. LRU miraba el orden de ahora, que había salido del disco: salía `a.txt`.

En memoria, antes del reinicio, tenía que salir `b.txt`, porque `a.txt` se había usado después. Tras el reinicio salía `a.txt`, que era la más reciente.

Eso es «quién sale primero si después hay que expulsar»: no se entrega un archivo equivocado. Se echa de la caché el archivo que, según el uso real, no tenía que salir todavía. El siguiente pedido de ese nombre es `miss` y se vuelve a bajar. El `hit` de los que sí quedaron sigue trayendo los bytes correctos. Por eso la revisión dice que no vuelve un `hit` incorrecto.

### Qué significa que Pedir saque una marca vencida de memoria y no vuelque

Un 404 deja en `copias` una marca sin bytes, 10 s. Mientras vive, otro pedido de ese nombre es `hit estado=ausente`.

Cuando alguien pide ese nombre después de los 10 s, `Pedir` ve la marca ya vencida y hace `sacar`: la borra de `copias` y de `orden`. Eso es solo memoria. Después sigue como `miss causa=no_esta` y pregunta a `siguiente`.

Hasta el 22 dic ese `sacar` no llamaba a `volcar`. En `mapa.json` la marca seguía escrita.

Qué pasaba entonces:

1. En memoria, `nada.txt` ya no estaba.
2. En disco, `nada.txt` seguía como marca de ausencia.
3. Si el borde se reiniciaba antes de un `volcar` posterior, `cargarVolumen` volvía a meter esa marca en memoria.
4. Si los 10 s ya habían pasado, esa marca recargada estaba vencida. No se servía como `hit` de un archivo.

Otra vez: no salía un `hit` con bytes viejos. Lo que quedaba mal era que el disco arrastraba una marca que la memoria ya había tirado.

Si después del `sacar` el origen contestaba 404 otra vez, `noExiste` dejaba una marca nueva y `volcar` escribía el disco. El hueco se veía cuando `siguiente` no contestaba: nadie guardaba después, y `mapa.json` se quedaba con la marca vieja.

## El hit y la marca vencida ya se vuelcan

Desde el 22 dic:

- Un `hit` de copia fresca, y un `hit estado=ausente`, hacen `MoveToBack` y llaman a `volcar`. El disco queda con el orden de ahora.
- Si `Pedir` saca una marca vencida, llama a `volcar` en cuanto suelta el cerrojo, aunque `siguiente` no conteste después.

Al reiniciar, si hay que expulsar, sale la menos usada según los `hit` que hubo antes de apagar. Una marca que `Pedir` ya había sacado no reaparece desde `mapa.json`.

La decisión está en `docs/fase2/decisiones.md`, entrada del 22 dic «El hit y la marca vencida que saca Pedir se vuelcan». Las pruebas son `TestVolumenHitConservaOrdenLRU` y `TestVolumenPedirSacaMarcaVencidaDelDisco`.

## Go: pánico, `defer`, slice, `nil`, mapa y struct

Estas notas son del lenguaje. El código del borde las usa. No cambian el hit, el miss ni el aviso.

### Pánico

Un **pánico** (`panic`) es la forma en que Go aborta la función que está corriendo cuando algo no puede seguir. No es un `error` que se devuelve. La función deja de ejecutar las líneas que faltaban.

Ejemplos típicos:

- leer un índice fuera de un slice
- desreferenciar un puntero `nil`
- escribir en un mapa `nil`
- llamar a `panic("...")` a propósito

En las pruebas del 21 dic el pánico se provoca a propósito: el reloj del borde se cambia por una función que llama a `panic("reloj")`. `guardar` hace `b.ahora()` con el cerrojo tomado. Si `ahora` entra en pánico, `guardar` se corta ahí y no llega al `Unlock` de más abajo. Lo mismo puede pasar en `renovar` y en `noExiste`.

En el borde real el código de producción no llama a `panic` a propósito. Un pánico puede salir de un fallo de programación. El punto de la revisión es: si ocurre, el nodo tiene que poder seguir atendiendo.

`net/http` recupera el pánico del manejador. El proceso no se cae. El `GET` de ese cliente se corta: la conexión se cierra sin una respuesta HTTP completa. Los demás pedidos siguen en otras goroutines. Eso solo sirve si el cerrojo quedó libre.

### `defer`

`defer` aplaza una llamada hasta que la función termina. Go anota la llamada y sigue. Esa llamada corre al salir de la función: por un `return`, por el final, o por un pánico. Si hay varios `defer`, salen en orden inverso: el último anotado es el primero que corre.

```go
b.mu.Lock()
defer b.mu.Unlock()
```

`Lock` ocurre ya. `Unlock` queda anotado. Da igual si el resto termina bien o entra en pánico: al salir, Go llama a `Unlock`.

En `guardar`, `renovar` y `noExiste` el `defer` es una función anónima, porque a veces el cerrojo ya se soltó a mano antes de `volcar` y del registro. La bandera `suelto` evita un segundo `Unlock`. En `renovar` también hay que soltar antes de la segunda bajada: esa bajada vuelve a tomar `b.mu`, y `sync.Mutex` no es reentrante.

El líder de `Pedir` tiene otro `defer`, el de `cerrarBajada`. Ese no suelta el cerrojo de `Pedir`: para entonces ya lo soltó. Cierra la bajada, saca la entrada y despierta a quien esperaba `listo`.

Camino con pánico en `guardar`:

1. `Lock`
2. se anota el `defer`
3. `ahora` entra en pánico
4. `guardar` no llega al `Unlock` a mano
5. Go ejecuta el `defer` mientras el pánico sube
6. `suelto` sigue en `false`, así que el `defer` llama a `Unlock`
7. el pánico sigue hacia `traer`, `Pedir` y `servir`
8. `net/http` lo recupera

Un `Unlock` escrito solo al final del camino feliz no corre en ese caso: el pánico se salta esas líneas.

### Por qué el cerrojo tiene que soltarse

`b.mu` protege copias, orden LRU, marcas, `enVuelo` y avisos. Mientras una goroutine lo tiene, cualquier otra que haga `b.mu.Lock()` espera.

Eso es correcto durante el tramo corto en que se mira o se cambia el mapa. Deja de ser correcto si esa goroutine ya salió por un pánico y el cerrojo sigue tomado.

Sin el `defer`, después del pánico el manejador de ese `GET` termina, porque `net/http` recupera el pánico, y `b.mu` sigue tomado. El siguiente `GET` entra a `Pedir`, llega a `Lock` y se queda ahí. El nodo sigue vivo y el puerto sigue abierto, pero no contesta.

Hay un segundo bloqueo, el de `listo`. Quien no es líder espera `<-v.listo` sin tomar `b.mu`. Si el líder entra en pánico en `guardar` y nadie cierra `listo`, esos clientes se quedan dormidos aunque el cerrojo se haya soltado.

Cuando sí se suelta: el pedido que paniqueó sigue fallando; el mapa puede haber quedado a medias si el pánico ocurrió en mitad de una modificación; el siguiente pedido puede tomar `b.mu` y atender. El `defer` suelta el cerrojo y no deshace esos cambios. Cuando sí se cierra `listo`: quien esperaba despierta; si no había entrega, recibe `rechaza`; `enVuelo` de esa bajada se saca. `sync.Once` impide cerrar el mismo canal dos veces.

### Slice

Un **slice** es una secuencia de elementos del mismo tipo, con largo que puede crecer. Se escribe `[]T`: los corchetes van vacíos.

`[]byte` es un slice de bytes. El cuerpo de un archivo vive ahí: `"hola"` ocupa 4 bytes. En `Entrega` el campo es `Bytes []byte`. En `copia` el campo es `bytes []byte`.

Un array tiene largo fijo y ese largo forma parte del tipo. `hash [32]byte` son exactamente 32 bytes. `[]byte` puede tener 0, 4 o 17 millones.

Lo que más se usa:

- `len(s)`: cuántos elementos hay ahora
- `s[i]`: el elemento en la posición `i`, empezando en 0
- `append(s, x)`: agrega y puede devolver un slice nuevo, por eso se reasigna
- `s[a:b]`: un tramo desde `a` hasta antes de `b`

En el borde, `paquete` es un slice de bordes a los que se reenvía el aviso: `[]config.Borde`. Al copiarlo:

```go
destinos := append([]config.Borde(nil), b.paquete...)
```

Eso arma un slice nuevo con los mismos elementos. El `...` significa “todos los de `b.paquete`”.

Un slice por dentro apunta a un array, y guarda desde qué posición empieza y cuántos elementos muestra. Dos slices pueden compartir el mismo array. Por eso el borde clona los bytes antes de entregarlos.

### Mapa

Un **mapa** guarda pares clave → valor. Se escribe `map[K]V`.

En `Borde` hay tres, todos con clave `string` (el nombre del recurso):

- `copias`: de nombre a la entrada de la lista LRU
- `enVuelo`: de nombre a la bajada que ya salió
- `avisos`: de nombre a la versión más alta que anotó un aviso

Uso típico:

- `m[clave]` lee el valor; si la clave no está, devuelve el valor cero de `V`
- `m[clave] = valor` escribe
- `delete(m, clave)` borra
- `v, ok := m[clave]` dice además si la clave existía
- `len(m)` cuenta las claves

En `Pedir`: `if v := b.enVuelo[recurso]; v != nil`. Si ese nombre ya tiene una bajada, `v` es el puntero a esa `bajada`. Si no hay entrada, `v` es `nil`.

Un mapa hay que crearlo antes de escribir. `Nuevo` usa `map[string]*bajada{}`, un mapa vacío listo para escribir. También se puede usar `make`.

Leer de un mapa `nil` está permitido y se comporta como un mapa vacío. Escribir en un mapa `nil` entra en pánico.

El mapa de Go no es seguro para varias goroutines a la vez. Por eso `copias`, `enVuelo` y `avisos` se tocan bajo `b.mu`.

### Struct

Un **struct** agrupa varios campos, cada uno con nombre y tipo.

```go
type Entrega struct {
	Resultado string
	Version   int
	Bytes     []byte
}
```

`Entrega` tiene tres campos: el resultado (`hit`, `miss`, `rechaza`, …), la versión y los bytes.

`copia` también es un struct: recurso, versión, bytes, hash, vencimiento, marca de invalidada y marca de ausencia.

Se accede con punto: `c.version`, `c.bytes`, `e.Resultado`.

Se crea nombrando los campos: `copia{recurso: recurso, version: version, ...}`. El `&` toma su dirección y deja un puntero `*copia`.

Un struct puede tener métodos. `estado` es un método de `copia`: `func (c *copia) estado(...)`. `(c *copia)` dice que esta función pertenece a un puntero a `copia`.

`Borde` también es un struct: junta nombre, configuración, cerrojo, mapas y el resto del estado del nodo.

Los campos con mayúscula (`Resultado`, `Bytes`) se pueden usar desde otro paquete. Los de minúscula (`recurso`, `bytes`) solo dentro de `borde`.

### `nil`

`nil` significa “no apunta a nada” o “todavía no se creó”. Es el valor cero de punteros, slices, mapas, canales, funciones e interfaces. `error` es una interfaz.

Si `b.azar` es `nil`, nadie asignó una función de azar, y `plazoFrescura` usa `rand.Intn`.

Un puntero `nil` no apunta a ningún struct. En `MarcarInvalidada`: `if el == nil || ...`. `el == nil` quiere decir que ese nombre no está en `copias`. Leer un campo de un puntero `nil` entra en pánico, por eso primero se pregunta si es `nil`.

Un slice `nil` tiene `len` 0. Se puede recorrer y se le puede hacer `append`. Un mapa `nil` se puede leer; escribir en él entra en pánico. Un canal `nil` bloquea para siempre al enviar o recibir.

`err != nil` quiere decir que la llamada falló.

### Cómo se juntan en el borde

`Borde` es un struct. Dentro tiene mapas (`copias`, `enVuelo`, `avisos`) y un slice (`paquete`). Cada copia es otro struct. Los bytes de esa copia son un slice `[]byte`. Si un nombre no está en el mapa, el puntero que sale es `nil`, y el código pregunta `el == nil` antes de usarlo.

Si se escribe en un mapa que sigue en `nil`, o se lee un campo de un puntero `nil`, Go entra en pánico: la función se aborta en esa línea.
