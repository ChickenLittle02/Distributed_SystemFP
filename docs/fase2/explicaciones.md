# Explicaciones de la fase 2

Notas para poder decir, con palabras propias, qué es el `canal` de un nodo, qué significa que los dos canales sean HTTP, cómo un mensaje viaja por `Pedir` / `Servir` sobre `transporte`, qué hacen las pruebas de `fase2/protocolo`, y cómo el origen numera, entrega y publica un archivo. Las revisiones de F2-S02 y F2-S04 (Rubén, 20 dic) usan este texto. El 21 dic se agregaron las notas de Go que hacen falta para leer el borde: pánico, `defer`, slice, `nil`, mapa y struct. El 22 dic se agregó la diferencia entre `:=` y `=`. El mismo día se agregó cuándo entra el colapso de la bajada, y por qué `TestColapsaCopiaVencidaUnSoloGet` frena el origen. El 26 dic se agregó por qué las pruebas del mismo nombre ausente y de la bajada invalidada también frenan el origen. El mismo día se agregó por qué la anotación del aviso no baja de versión. El 22 dic se agregó por qué las marcas de ausencia vencidas se purgan al guardar o al volcar. El mismo día se agregó qué es `copias`, qué es una marca sin bytes, por qué ocupa 0 y por qué LRU no la sacaba. El mismo día se agregó qué significa un `304` de `siguiente`, por qué el hash solo se comparaba en el `200`, cuál era el problema, y los códigos HTTP de esta fase. El mismo día se agregó cómo quedó la reconciliación: baja el archivo y compara el hash. El mismo día se agregó qué es `volcar`, por qué hay que llamarlo, por qué un `hit` sin volcar deja mal quién sale primero si después hay que expulsar, y qué significa que `Pedir` saque una marca de ausencia vencida de memoria sin volcar. El mismo día se agregó cómo quedó el punto (2): el `hit` y esa marca llaman a `volcar`.

El 22 dic se agregó qué hace el nodo pegado al origen cuando el primario no contesta: un intento al respaldo, la ventana de 2 s, y por qué un `404` no se prueba en el otro. El mismo día se agregó por qué el plazo y la ventana son dos claves, y por qué un JSON sin `ventana_primario_segundos` no arranca con ventana 0. El mismo día se agregó cómo entra `STALE_LIMIT` cuando nadie de arriba contesta. El 30 dic se agregó que un mensaje ilegible no entra en esa regla. El mismo día se agregó que un `503 rechaza` de `siguiente` sí aplica el límite. El mismo día se agregó que al cargar el volumen se recalcula el hash, y que un `sirve_obsoleta` en la reconciliación no tira la copia. El mismo día se agregó que la sección 5 nombra hasta cuándo el primario está apartado. El mismo día se agregó que la sección 7 nombra la copia marcada, las cinco ramas y `respaldo_no_confirma`. El mismo día se agregó que la sección 8 separa el mensaje ilegible del aviso y el del `GET`. El 31 dic se agregó que F2-R17 nombra `arriba()`, prueba el `500` del primario y deja el límite de los 150 ms. El mismo día se agregó que la receta de Docker usa `config.docker.json` y nombra tres ejecutables. El mismo día se agregó que `Recibir` aparta el largo que anuncia el otro lado, y que esa reserva queda como límite. El mismo día se agregó que el aviso no anota un nombre nunca pedido, y que un `X-Version` ilegible no aplica. El mismo día se confirmó F2-S01: si el historial no puede escribir el `.log`, el fallo se ve. El mismo día se confirmó F2-S02: el HTTP de los dos canales, y que un puerto cerrado no reintenta. El mismo día se confirmó F2-S03: la tabla nativa cita el mapa de Ray y no lo copia. El mismo día se confirmó F2-S04: el origen HTTP, y que el `DELETE` de un archivo que no existe deja su línea. El mismo día se confirmó F2-S05: el navegador pide el archivo a un borde fijo. El mismo día se confirmó F2-S06: el aviso de invalidación, y que si el estado no se guarda el aviso sale igual. El mismo día se confirmó F2-S07: la revalidación por HTTP. El mismo día se confirmó F2-S08: el selector de fuente, y que el cliente no habla con el origen. El mismo día se confirmó F2-S09: las pruebas del origen. El mismo día se revisó F2-S10: el diagrama nativo. El mismo día se agregó que el diagrama y el informe finales muestran el sistema de después del 1 de enero. El mismo día, más tarde, se dejó escrito que esas dos piezas van antes de la exposición. El mismo día, más tarde aún, se dejó escrito que el informe final incluye el código de la exposición. El mismo día se revisó F2-S12: el protocolo de la sección 1. El 1 ene se re-revisó esa casilla: las cuatro observaciones quedan cerradas. El mismo día se revisó F2-S13: la identidad, el `pedido_id` y la lista de la sección 2. El 1 ene se re-revisó esa casilla: las tres observaciones quedan cerradas. El mismo día se revisó F2-S14: reintentos y duplicados de la sección 3. El 1 ene se re-revisó esa casilla: las tres observaciones quedan cerradas. El mismo día se revisó F2-S15: aviso perdido, vuelta y confianza de la sección 4. El 1 ene se re-revisó esa casilla: las cuatro observaciones quedan cerradas. El mismo día se revisó F2-S19: el DNS de la CDN, y el lector que abre el nombre como un navegador. El 1 ene se re-revisó esa casilla: las tres observaciones quedan cerradas. El mismo día el tablero pide una prueba de agregar y quitar ciudades, si no complica de más. El mismo día se confirmó F2-S20: el navegador abre el nombre de la CDN, y el `hit` no llega al origen. El mismo día se confirmó F2-S21: varios bordes piden a la vez, y cada uno recibe el suyo. El mismo día se confirmó F2-S22: el respaldo es el mismo programa, y no publica. El 1 ene se llenó `config.docker.json` con el respaldo, y la receta plana de Docker levanta ese proceso. El mismo día se confirmó F2-S23: quien publica entrega la línea al respaldo. El mismo día se revisó F2-S24: la versión y la bitácora sobreviven al proceso. El mismo día se revisó F2-S11: las filas de Samy de la tabla nativa. El mismo día se confirmó F2-S16: el disclosure de la fase 2 nombra las dos herramientas. El mismo día se confirmó F2-J09: las dos ciudades en Docker, el `hit` no llega al origen, y al apagar un borde el pedido sale del otro. El mismo día se revisó F2-J14: las seis decisiones que el README dejó abiertas. El mismo día se confirmó F2-J16: con el respaldo apagado la cola se pide al volver, y con el primario apagado el borde lee del respaldo. El mismo día se recorrió F2-R13: el código de Samy, sus comentarios y las decisiones que faltan. El mismo día, más tarde, se recorrió F2-J08: el checklist de la fase 2, del lado de Rubén. El mismo día se decidió que la anotación del aviso se queda mientras la bajada que él soltó no haya vuelto. El 30 dic se agregó qué comprueban las pruebas de F2-R07. El mismo día se agregó qué hace `:=` y qué hace `=`. El mismo día se agregó qué comprueban las pruebas de F2-R18. El 26 dic se agregó cómo se levanta la topología de F2-J12: N y M salen de la configuración y cada nodo es un proceso. El mismo día se agregó F2-J01: un proceso manda una línea a otro y los dos la anotan. El mismo día se agregó por qué tres pruebas del colapso frenan el origen hasta ver a quien se une. El mismo día se agregó F2-J02: miss, bajada y hit con origen, borde y cliente en procesos separados. El mismo día se agregó F2-J10: publicar en el origen, leer por el borde, y el borde rechaza `PUT` y `DELETE`. El mismo día se agregó F2-J03: el texto congelado de invalidar y de revalidar, y la expulsión vista en el log. El mismo día se agregó qué significa que una invalidación perdida quede en el historial: las tres huellas, qué ve el origen por el socket y por qué existe `PerderAvisos`. El mismo día se corrió F2-J04: un borde apagado no impide el pedido, y la invalidación perdida queda en `logs/`. El mismo día se corrió F2-J05: partición de `borde-1` contra el origen, `sirve_obsoleta` dentro de `STALE_LIMIT` y `rechaza` fuera. El mismo día se corrió F2-J13: las tres pautas con N=3, M=4 y procesos separados. El 1 ene, más tarde, se dejó escrito que todo lo que implementen Rubén y Samy corre en los nodos Docker y que esa red admite particiones: cortar el camino con los nodos vivos, distinto de `docker stop`. El mismo día Rubén revisó EXP-J01: las pantallas de la exposición, y que el lector usa el DNS cuando cada borde tiene su IP. El mismo día, más tarde, se construyó la imagen Docker de la exposición y se corrió EXP-R04. El mismo día se levantó la red de once nodos de EXP-R05. El mismo día se implementó EXP-J16: partir esa red con los nodos vivos. El mismo día, después, se dejó escrita la idea de conservar la versión más alta al sincronizar, con un solo escritor, y EXP-R06 anota que hay que revisarla cuando vuelve a haber origen. El mismo día se dejó escrito que el núcleo de orígenes no se parte, salieron las casillas que valoraban esa partición, y EXP-R06 pasa a ser la caída del origen, la asunción y la vuelta. El 2 ene se agregó que la exposición tiene que probar también los fallos que internet puede provocar, y el tablero suma EXP-J17–J32.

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

## Recibir aparta el largo que anuncia el otro lado

`Recibir` lee primero cuatro bytes. Esos cuatro bytes dicen cuántos vienen detrás. Si el número cabe en `MaxMensaje` (2 GiB + 1 MiB), el código pide un hueco de ese tamaño y después lee el cuerpo. Un anuncio de 2 GiB aparta 2 GiB aunque el cuerpo todavía no haya llegado. Si el otro lado se calla, esa memoria queda ocupada hasta que vence el plazo.

Eso queda como límite de esta fase. Bajar el tope impediría el archivo de 1 GB de F2-J17. Leer el cuerpo a trozos evitaría apartar el hueco entero con solo cuatro bytes; ese cambio toca el camino del archivo grande y no entra después del congelado del 23 dic. `Enviar` copia el mensaje entero al marco: es el mismo gasto de memoria que ya está en la entrada del 28 dic «Límite: un archivo de 1 GB pide varios GiB de memoria en cada nodo».

Las pruebas nuevas no cambian ese código. `TestLargoMayorQueMaxMensajeEsErrGrande` anuncia un largo mayor que el tope: `Recibir` devuelve `ErrGrande` y no espera el cuerpo. `TestMarcarSinAceptarEsTimeout` deja un oyente en `127.0.0.1` sin aceptar y con la cola llena: `Marcar` vuelve con `timeout`. Un puerto cerrado da `nodo_caido`; aquí el saludo no se completa.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «Recibir reserva el largo anunciado; queda como límite». La corrida está en `docs/fase2/codigo.md`, sección `fase2/transporte`.

El navegador no pasa por `Pedir`. Abre `http://127.0.0.1:8001/apunte.txt` y `net/http` del borde le contesta. Publicar contra el origen, igual: `curl` contra el puerto `8000`.

## El canal del borde

Cada borde tiene dos puertas, escritas en `fase2/config.json`:

```json
{"nombre": "borde-1", "direccion": "127.0.0.1:8001", "canal": "127.0.0.1:8101"}
```

- `direccion` (`8001`): la abre el lector. Ahí entra `GET /apunte.txt` y sale el archivo. `PUT` y `DELETE` responden `405`.
- `canal` (`8101`): la abre el origen. Ahí entra `POST /_invalidar/apunte.txt`. El lector no usa este puerto.

Al arrancar, `fase2/cmd/borde` escucha las dos: el `canal` con `transporte.Escuchar` y `protocolo.Servir(..., nodo.Avisos())`, y la `direccion` con `net/http` y `nodo.Handler()`.

`Avisos()` solo acepta ese `POST`. Si aplicó, responde `200` y anota `invalidacion_recibida`. Si `PerderAvisos` está activo, responde `202` y anota `invalidacion_perdida`. Si el borde no contesta, el origen anota `timeout` o `nodo_caido` y lo pone en `sin_respuesta=`. El detalle de esas tres huellas está más abajo, en «Invalidación perdida: qué queda en el historial».

El origen manda el aviso a `b.Canal`, no a la `direccion`. Un `GET /_invalidar/...` en `8001` responde `400`: ese nombre empieza por `_` y no es un recurso.

Separar las dos puertas deja el contrato del lector en solo lectura. Un navegador que abre `http://127.0.0.1:8001/apunte.txt` pide un archivo; no dispara una invalidación. El origen habla de nodo a nodo por `8101`, con el mismo `Pedir` / `transporte` que la bajada.

La confirmación de F2-S02 (Rubén, 20 dic) es esta: cada borde tiene `direccion` y `canal`; el proceso escucha las dos; el aviso llega al `canal`; `200` aplicó y `202` no aplicó. Lo cubren `TestAvisoAplicadoMarcaYNoBorra` y `TestAvisoNoAplicadoSigueSiendoHit` en `fase2/borde`.

El origen también tiene dos puertas: `origen_http` para publicar y `origen_canal` para que los bordes bajen o revaliden. El mismo `http.Handler` atiende las dos. Eso está en `fase2/cmd/origen`.

## Invalidación perdida: qué queda en el historial

F2-J04 pide que una invalidación perdida quede en el historial. Eso no quiere decir que el origen adivine un paquete perdido, ni que vea por dentro la caché del borde. Quiere decir que el caso queda escrito en `logs/`, con una huella distinta según cómo se perdió. El diseño nativo, sección 4, nombra tres.

El aviso no es un disparo a ciegas. Tras un `PUT` o un `DELETE`, el origen hace `POST /_invalidar/<recurso>` al `canal` de cada destino, espera la respuesta con el plazo, y anota lo que observó en esa llamada. No reintenta.

Las tres huellas:

1. **El borde no está.** La conexión se rechaza. El origen anota `nodo_caido destino=<borde>` y pone ese nombre en `sin_respuesta=` de la línea `invalidar`. El borde no escribe: no recibió el `POST`.
2. **El borde no contesta a tiempo.** El origen anota `timeout destino=<borde>` y también `sin_respuesta=`. El borde no escribe si el mensaje no llegó, o si llegó y la respuesta no volvió.
3. **El aviso llegó y el borde no lo aplicó.** Eso no es un mensaje perdido en la red. Es la simulación `PerderAvisos`: el borde recibe el `POST`, no marca la copia, responde `202` y anota `invalidacion_perdida`. El origen ve el `202` y pone ese borde en `perdido=`.

En los tres casos el borde queda fuera de `bordes=` en la línea `invalidar` del origen. Esa ausencia es la evidencia cuando el mensaje se pierde de verdad, porque entonces el borde no puede anotar nada.

### Cómo se entera el origen, y de qué no se entera

El origen se entera solo de lo que volvió por el socket:

- `200`: el borde dijo que aplicó.
- `202`: el borde dijo que recibió y no aplicó.
- silencio o conexión rechazada: no hubo respuesta usable.

No se entera de si la copia quedó marcada por dentro. Tampoco distingue «el `POST` nunca llegó» de «el `POST` llegó, el borde aplicó, y el `200` se perdió al volver». En ese segundo caso el origen anotaría `timeout` o `sin_respuesta` aunque el borde sí hubiera invalidado. El historial registra la observación de quien llamó, no la verdad interna del otro nodo.

Si el borde está apagado, el origen sí se entera de que su aviso no obtuvo respuesta. Eso no es ver el otro proceso: es el mismo criterio de «no responde» de cualquier llamada con plazo (`docs/fase2/diseno-nativo.md`, sección 8). El aviso no se reintenta. El borde que no se enteró se pone al día cuando vence el TTL y revalida con `X-Version-Local`. Mientras la copia siga fresca, ese borde puede seguir sirviendo la versión vieja como `hit`. La cota es 33 s con el TTL de 30.

### Por qué existe `PerderAvisos`

En la fase 1, si el actor de Ray vivía, la llamada llegaba. El interruptor era la forma de simular «llegó y no se aplicó», y el README asigna la línea `invalidacion_perdida` al borde (`docs/decisiones.md`, «Cómo se simula una invalidación que un borde no aplica»). En la fase 2 el mismo interruptor sigue: el borde sabe que soltó el aviso porque el interruptor es local. Un mensaje que de verdad no llega no produce esa línea en el borde. Ahí la evidencia está en el origen: `sin_respuesta=` y `nodo_caido` o `timeout`.

La revisión de Samy del 20 nov lo deja escrito: con un mensaje perdido de verdad, en la fase 2, la línea `invalidacion_perdida` no existe y la evidencia es la ausencia del borde en `bordes=` del origen.

### Las dos mitades de F2-J04

La casilla junta dos hechos distintos:

- Un borde apagado no impide resolver el pedido: el cliente prueba otro borde de la lista.
- Una invalidación perdida queda en el historial: o `invalidacion_perdida` en el borde (simulación, `202`), o `sin_respuesta=` en el origen (el aviso no obtuvo respuesta).

Las pruebas del origen ya cubren `202` y un canal cerrado (`TestInvalidacionPerdidaYBordeQueNoEsta`). F2-J04 pide verlo con procesos separados y evidencia en `logs/`. La corrida está más abajo, en «Borde apagado e invalidación perdida (F2-J04)».

## Qué hacen las pruebas de `fase2/protocolo`

Esas pruebas no arrancan el origen ni el borde de verdad. Arman un nodo de mentira en esta máquina:

1. `transporte.Escuchar("127.0.0.1:0", …)` abre un puerto en localhost. `127.0.0.1` es esta computadora. El puerto `0` le pide al sistema uno libre, por ejemplo `54321`.
2. `go Servir(o, h)` espera conexiones en ese puerto. Cuando llega un mensaje, se lo pasa a un manejador de prueba: una función corta que responde lo que la prueba necesita.
3. `Pedir("127.0.0.1:54321", …)` hace de cliente: marca, envía el HTTP y recibe la respuesta.

Así se comprueba que un mensaje HTTP cruza `Pedir` / `Servir` / `transporte` sin levantar tres procesos. El `canal` real del borde se prueba en `fase2/borde`, mandando `POST /_invalidar/<recurso>` a ese `canal`.

`TestNodoCaidoNoReintenta` cierra el oyente y pide. Hasta el 28 dic solo miraba que el error fuera `nodo_caido`. Un reintento corto, o esperar el plazo entero de 2 s, podía pasar igual. Desde el 28 dic cada `Pedir` tiene que volver en menos de 500 ms. Un puerto cerrado en esta máquina rechaza en milisegundos. Si `Pedir` reintentara o esperara los 2 s, la prueba fallaría.

Qué comprueba cada prueba, y las corridas del 20 y del 31 dic, está en `docs/fase2/codigo.md`, sección `fase2/protocolo`. La confirmación del 31 dic está en `docs/fase2/decisiones.md`, entrada «F2-S02: las dos observaciones del HTTP de los canales quedan cerradas».

## El origen: versión, `GET`, `PUT` y `DELETE`

El origen es dueño de la versión de referencia. Lee y escribe `contenido/`. No guarda copias de caché, no aplica TTL ni `STALE_LIMIT`. El código está en `fase2/origen`. El proceso arranca con `go run ./fase2/cmd/origen -config fase2/config.json`.

Tiene dos puertas y un solo manejador: `127.0.0.1:8000` para quien publica y `127.0.0.1:8100` para que los bordes bajen o revaliden. Un `GET` de un borde y un `PUT` de `curl` caen en la misma función.

Por cada recurso guarda en memoria el número, el hash SHA-256 y si existe. La primera vez que ve el archivo, la versión es 1. Si el hash del disco cambió por fuera, sube en 1. Un `PUT` siempre sube la versión, aunque el contenido sea igual. Un `DELETE` sube la versión y marca que ya no existe. Desde el 21 dic esa tabla, el `seq` y la bitácora se escriben en `<contenido>/.estado.json` (F2-S24) y se leen al arrancar: un reinicio no vuelve a numerar desde 1.

`GET /apunte.txt`:

- Si no está: `404`, `X-Resultado=file_doesnt_exist`.
- Si está: `X-Version` con el número.
- Si llegó `X-Version-Local` y coincide: `304`, sin cuerpo, `X-Misma=si`.
- Si no llegó versión local, o no coincide: `200` con el archivo.

`PUT /apunte.txt` escribe el cuerpo en `contenido/`, sube la versión, avisa (F2-S06) y responde `200` con `X-Version`. `DELETE` borra, sube la versión, avisa y responde `200`. Si el archivo no estaba, el `DELETE` responde `404` y, desde el 28 dic, anota `responde ... metodo=DELETE`. El borde no atiende `PUT` ni `DELETE`: responde `405`.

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

## Por qué las pruebas del mismo nombre ausente y de la bajada invalidada frenan el origen

El 21 dic se frenó el origen solo en la copia vencida. Quedaron otras pruebas que también exigen que n pedidos compartan una bajada, y que seguían lanzando los n `GET` a la vez con `pedirJuntos`. Esas goroutines salen juntas. No entran a `Pedir` en el mismo instante. El origen falso contesta muy rápido.

Hay dos ventanas distintas, según lo que queda en el mapa cuando la bajada termina.

**El nombre todavía no está.** `TestVariosClientesAlaVezCadaUnoElSuyo` pide n veces un nombre ausente (`e.txt` cuando n=3) y exige que los n sean `miss` y que el origen vea una sola bajada más. `TestColapsaMismoNombreAusente` hace lo mismo con `apunte.txt`. Si el líder ya guardó, `cerrarBajada` saca `enVuelo` y la copia queda fresca. Un pedido de esa misma tanda que todavía no había entrado a `Pedir` encuentra esa copia y es `hit estado=fresca`. En el borde real ese `hit` es correcto: el archivo ya se puede servir sin preguntar al origen. La prueba fallaba porque había armado «n clientes coinciden sobre un nombre que no está» y a veces uno llegaba cuando el nombre ya estaba. En la corrida de F2-J01, con n=3, salió `c4-2 pidió e.txt: 200 hit … se esperaba miss`. En la corrida de todo el módulo de esta sentada, `TestColapsaMismoNombreAusente` con n=4 salió `j3 pidió apunte.txt: 200 hit … se esperaba miss`.

**La copia está invalidada y la bajada no se guarda.** `TestAvisoVersionMenorNoPisaAnotacion` deja la anotación en 3, pone el origen en versión 2 y lanza n pedidos. `guardar` ve que 2 es menor que 3, anota `no_guarda causa=aviso_en_vuelo` y no deja esa copia como `hit`. La copia sigue invalidada. `cerrarBajada` igual saca `enVuelo`. Un pedido que entra después ve la copia invalidada, no encuentra bajada en curso y abre otro `GET`. Los n siguen recibiendo `miss` con `dos`, así que el cuerpo no delata el fallo. Lo que falla es el conteo: la prueba espera que, tras el miss inicial, esa bajada sume un solo `GET` (el origen queda en 2). En 40 corridas, con n=4, salió `los 4 de la bajada de versión 2 tenían que compartir un GET, vio 3`. Ese segundo `GET` es correcto si el pedido llegó tarde. La prueba quería demostrar que los n de esa tanda compartían la bajada.

Las dos fallas eran de la prueba. `Pedir` no cambió. Un `hit` después de guardar, y un `GET` nuevo después de una bajada que no se guardó, siguen siendo el comportamiento del borde.

Las tres pruebas ahora hacen lo mismo que `TestColapsaCopiaVencidaUnSoloGet`:

1. Frenan el origen en ese nombre. Mientras está frenado, la bajada no puede terminar.
2. Lanzan solo el primero. Ese pedido crea `enVuelo` y manda el `GET`.
3. Esperan a que el origen ya haya recibido ese `GET`.
4. Recién entonces lanzan a los demás. Cada uno ve el nombre todavía ausente, o la copia todavía invalidada, encuentra `enVuelo` y anota `espera_bajada`.
5. Esperan a ver esas líneas en el log.
6. Sueltan el origen. El líder termina, cierra `listo`, y los que esperaban despiertan con la misma entrega.

Mientras el origen está frenado, ningún pedido de esa tanda puede llegar después de la bajada. Cuando por fin termina, los n−1 ya dejaron `espera_bajada`.

La decisión está en `docs/fase2/decisiones.md`, entrada del 26 dic «Las pruebas del mismo nombre ausente y de la bajada invalidada esperan a quien se une».

## La anotación del aviso no baja de versión

El aviso no solo marca la copia. También deja en `avisos` el número de versión que trajo. `guardar` mira ese número: si la bajada vuelve con una versión menor, entrega los bytes al cliente y no deja esa copia como `hit`. Esa defensa solo sirve si el número anotado es el más alto que ya se vio.

El origen manda los avisos fuera de su cerrojo. Dos `PUT` seguidos pueden llegar al revés: primero el aviso de la versión 3, después el de la versión 2. Hasta el 21 dic `aviso` escribía siempre el número que acababa de llegar. Quedaba anotada la 2. Una bajada de versión 2 se guardaba como fresca y era `hit` unos 30 s, aunque el origen ya estaba en 3. Un aviso sin `X-Version` deja la versión en 0 y también pisaba la anotación.

Desde el 21 dic el número solo sube. Si ya hay un 3, un 2 no lo cambia. El aviso igual marca la copia: el pedido siguiente no es `hit` de la versión vieja. Lo que no puede bajar es el número que `guardar` va a comparar. Desde el 31 dic un aviso sin `X-Version` usable no entra en esa comparación: responde 400 y no aplica.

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

Desde el 30 dic, un `200` con `X-Resultado=sirve_obsoleta` tampoco confirma la copia. El detalle está en «Un sirve_obsoleta en la reconciliación no tira la copia».

## Al cargar el volumen se recalcula el hash

`mapa.json` guarda, de cada copia, los bytes y el hash. El hash es la huella de esos bytes: SHA-256 del cuerpo.

Hasta el 30 dic, al arrancar, el borde copiaba el hash escrito en el JSON. No volvía a calcularlo sobre los bytes. Si alguien cambiaba el cuerpo en el archivo y dejaba el hash viejo, la memoria quedaba con bytes nuevos y huella vieja. En la reconciliación, `siguiente` mandaba el archivo de verdad. El borde comparaba esa huella vieja con el hash del cuerpo de `siguiente`. Si coincidían, anotaba `misma` y dejaba la copia. El lector, con el TTL todavía vivo, recibía `hit` de los bytes cambiados, que nadie había bajado.

Desde el 30 dic, al cargar se recalcula siempre SHA-256 sobre los bytes. Si el JSON trae un hash y no coincide, esa copia no entra: el historial anota `volumen_error causa=hash`. El primer pedido de ese nombre es `miss` y baja el archivo. Si el hash falta o está mal escrito, se queda la huella recalculada: no hay una huella con la que mentir.

La decisión está en `docs/fase2/decisiones.md`, entrada del 30 dic «El hash del volumen se recalcula y un sirve_obsoleta no confirma la copia». La prueba es `TestVolumenHashDistintoNoCarga`.

## Un sirve_obsoleta en la reconciliación no tira la copia

En un pedido normal, si `siguiente` contesta `200` con `X-Resultado=sirve_obsoleta`, el borde de abajo entrega esos bytes y no los guarda. Esa copia no está confirmada: el origen no contestó, y quien sirvió tenía una copia vencida.

Hasta el 30 dic, `Reconciliar` no miraba esa cabecera. Un `200` era un `200`. Detrás de la intermedia puede pasar esto:

1. El borde cargó del disco `apunte.txt` versión 2, cuerpo `nuevo`.
2. El origen calla. La intermedia tiene versión 1, cuerpo `hola`, ya vencida, y la sirve como `sirve_obsoleta`.
3. El pase de arranque pide `apunte.txt` sin `X-Version-Local`. Llega `200` con `hola`.
4. El hash de `hola` no es el de `nuevo`. El pase anotaba `tira` y sacaba la copia local.
5. El lector, con el TTL de la copia cargada todavía vivo, ya no tenía `nuevo`. El siguiente pedido bajaba, o recibía el obsoleto de la intermedia.

Desde el 30 dic, si el `200` trae `X-Resultado=sirve_obsoleta`, el pase anota `reconcilia resultado=sirve_obsoleta`, deja la copia cargada y sigue con el nombre siguiente. No anota `misma`. No tira. Esa respuesta no confirma nada.

La decisión está en la misma entrada del 30 dic. La prueba es `TestVolumenSirveObsoletaNoTiraCopia`.

## Códigos HTTP de la fase 2

El código HTTP es el número de la respuesta. Aparte viaja `X-Resultado` (`hit`, `miss`, `file_doesnt_exist`, `rechaza`): el número dice cómo terminó el mensaje; `X-Resultado` dice qué decidió la caché.

### Lectura del archivo (`GET`)

| Código | Nombre | Dónde | Qué significa aquí |
| --- | --- | --- | --- |
| **200** | OK | Lector → borde; borde → `siguiente`; intermedia → borde | Hay archivo. Va el cuerpo y `X-Version`. En el lector, `X-Resultado` es `hit`, `miss` o `sirve_obsoleta`. |
| **304** | Not Modified | Solo entre cachés y origen, nunca al lector | La versión local coincide. Sin cuerpo. `X-Misma: si`. El que preguntó se queda con los bytes que ya tenía. |
| **404** | Not Found | Origen, respaldo, borde, intermedia | Ese nombre no existe. `X-Resultado: file_doesnt_exist`. Sin cuerpo. |
| **503** | Service Unavailable | Borde → lector; intermedia → borde | No se pudo entregar. `X-Resultado: rechaza`. `siguiente` calló, la respuesta no se pudo leer, o `siguiente` contestó `rechaza` y este nodo no tiene copia usable. |

### Aviso de invalidación (`POST /_invalidar/<recurso>`)

| Código | Nombre | Qué significa aquí |
| --- | --- | --- |
| **200** | OK | El borde (o la intermedia) **aplicó** el aviso: marcó la copia, o aceptó el aviso aunque no hubiera copia. Un nombre que este nodo nunca pidió también responde 200, y no deja entrada en `avisos`. |
| **202** | Accepted | El aviso **llegó** y este nodo **no lo aplicó** (`PerderAvisos`). El origen lo anota en `perdido=`. No se reintenta. |
| **400** | Bad Request | El nombre no es un recurso, o `X-Version` falta, no es un entero o es menor que 1. El aviso no se aplica. |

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

Al arrancar, `Nuevo` lee ese `mapa.json` y vuelve a llenar la memoria. El orden de la lista sale de `Orden` en el archivo: el primero de esa lista queda adelante, el último queda atrás. Desde el 30 dic, al cargar se recalcula el hash sobre los bytes; si el JSON trae otro, esa copia no entra.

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

## Si el primario no contesta, el nodo pegado al origen pide al respaldo

Hasta el 22 dic el borde, o la intermedia, tenía una sola dirección de arriba: `siguiente`. Si esa dirección callaba, el pedido era `rechaza`. El respaldo ya existía (F2-S22) y ya servía `GET` con el mismo contrato que el primario, pero nadie le pedía el archivo.

**Quién puede leer `respaldo`.** Solo el nodo pegado al origen: aquel cuyo `siguiente` es el canal del primario. En la corrida plana, cada borde. Con jerarquía, la intermedia. Un borde detrás de la intermedia no lee `respaldo`, aunque la clave esté escrita: si la intermedia calla, no hay otra dirección. El código lo decide `arriba()`: sin directorio, hace falta `respaldo`, hace falta `origen_canal`, y `HaciaArriba()` tiene que ser ese canal. Con directorio, el nodo pegado al origen pide al canal vivo del primario y, si hace falta, al del respaldo.

**Qué cuenta como «el primario contestó».** Un `200`, un `304` o un `404`. Las tres son respuestas. Un `404` quiere decir que el archivo no está: no se pregunta al respaldo, porque el respaldo podría ir atrasado y devolver una versión que el primario ya negó. Un `404` tampoco aparta al primario.

**Qué cuenta como «no contestó».** `timeout` (el plazo venció) o `nodo_caido` (la conexión no abrió o se cortó). También un estado que no es `200`, `304` ni `404`. En esos casos el historial anota el fallo con `destino=siguiente` y el mismo pedido hace un `GET` al respaldo, un intento, otro destino. El transporte no reintenta el primario. Desde el 31 dic, `TestEstadoRaroDelPrimarioPideAlRespaldo` cubre el `500`: n=2, 3 y 4, el lector recibe el archivo del respaldo y el log tiene `causa=estado_500`. La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-R17 nombra arriba, prueba el 500 del primario y deja el límite de los 150 ms».

**La ventana.** Si cada pedido de la ráfaga pagara otra vez los 2 s del plazo, cuatro clientes esperarían de más con el primario ya caído. Por eso, tras el primer silencio, el primario queda apartado `ventana_primario_segundos` (2 s). En esa ventana el pedido va directo al respaldo y se anota `primario_apartado`. No se vuelve a marcar el primario. El reloj de esa ventana es el del borde, el mismo que mueve el TTL: en las pruebas se adelanta a mano. Esa fecha (`primarioHasta`) es estado del nodo pegado al origen: vive en su memoria, no entra en `mapa.json` y un reinicio la pierde. Desde el 30 dic la sección 5 de `docs/fase2/diseno-nativo.md` la nombra: quién es dueño, quién la cambia y quién la lee. La decisión está en `docs/fase2/decisiones.md`, entrada del 30 dic «La sección 5 nombra hasta cuándo el primario está apartado».

**El plazo y la ventana son dos números.** Hoy los dos valen 2 s, y no hacen el mismo trabajo. El plazo (`timeout_segundos`) es cuánto espera un `GET` a que el otro nodo conteste: si en 2 s no llega respuesta, ese intento es `timeout`. La ventana (`ventana_primario_segundos`) es cuánto tiempo, después de ese silencio, el primario queda apartado. Mientras la ventana vive, los pedidos van al respaldo y no vuelven a esperar esos 2 s del primario. `apartarPrimario` suma `ParaVentanaPrimario()` a `ahora` y deja esa hora en `primarioHasta`.

**Por qué hay una clave propia.** Si no existiera `ventana_primario_segundos`, el código tendría que sacar la duración de la ventana de algún otro número. Lo más simple sería usar el plazo: ventana = `timeout_segundos`. Entonces los dos números quedarían atados. La corrida grande de 1 GB (F2-J17) va a necesitar subir el plazo, porque 2 s no alcanzan para transferir ese cuerpo. Si la ventana fuera el mismo número que el plazo, al poner `timeout_segundos: 30` el primario quedaría apartado 30 s: durante esos 30 s nadie volvería a probar si el primario ya volvió. Al revés, si alguien quisiera una ventana más corta, tendría que bajar el plazo, y entonces un origen lento se trataría como caído. Por eso hay dos claves. En el JSON de hoy las dos valen 2, porque la pauta lo pide así. Mañana se puede subir el plazo y dejar la ventana en 2.

**Por qué el vacío queda igual que el plazo.** En Go, si el JSON no trae una clave numérica, el campo queda en `0`. Un `config.json` de antes del 22 dic no tiene `ventana_primario_segundos`. Al cargarlo, `VentanaPrimario` sería `0`. Ese `0` no significa «usa el valor de siempre»: significa cero segundos. Si el borde apartara al primario 0 s, la ventana ya habría vencido en el mismo instante. El pedido siguiente volvería a llamar al primario y pagaría otra vez el plazo. La ráfaga de cuatro clientes esperaría 2 s en cada pedido, que es justo lo que la ventana evita. Por eso `Cargar` copia el plazo cuando la clave falta o viene en 0. Un JSON viejo, con `timeout_segundos: 2` y sin la clave nueva, arranca con ventana de 2 s. El JSON actual escribe las dos claves en 2, así que ese relleno no se usa en la corrida normal; sirve para no romper un archivo que todavía no tiene la clave. `ParaVentanaPrimario` hace el mismo relleno por si alguien arma la configuración a mano, sin pasar por `Cargar`.

**La vuelta.** Pasados esos 2 s, el siguiente `GET` prueba el primario otra vez. Si contesta, se anota `primario_de_vuelta` y los que siguen vuelven a él. Esa prueba es la sonda: no hay un hilo que pregunte solo por preguntar. Si vuelve a callar, se aparta de nuevo.

**Qué hace el borde con la respuesta del respaldo.** Lo mismo que con la del primario. `200` guarda y el lector ve `miss`. `304` con la misma versión renueva el TTL y el lector ve `hit`. Un `404` con versión que no es menor que la conocida es `file_doesnt_exist`. Un `404` sin versión, o con una menor, no prueba el borrado: anota `respaldo_no_confirma` y aplica `STALE_LIMIT`. Una copia invalidada no se revalida: el `GET` va sin `X-Version-Local`, también cuando sale hacia el respaldo.

**Si callan los dos.** Entra `STALE_LIMIT` (F2-R06). Si hay copia no invalidada y la edad desde el vencimiento cabe en 60 s, el lector recibe `sirve_obsoleta`. Si no, `rechaza`.

**`Reconciliar`.** El pase de arranque usa el mismo `pedirArriba`. Si el primario calla y hay respaldo, pregunta al respaldo. Si callan, deja lo cargado, como antes.

La decisión está en `docs/fase2/decisiones.md`, entrada del 22 dic «El nodo pegado al origen pide al respaldo si el primario no contesta». El código está en `fase2/borde/borde.go` (`pedirArriba`).

## Si siguiente calla, STALE_LIMIT decide si se entrega la copia vencida

Hasta el 22 dic, si nadie de arriba contestaba, el pedido era `rechaza` aunque el borde tuviera la copia. El contrato ya decía otra cosa: si el origen no contesta y hay una copia no invalidada cuya edad cabe en `STALE_LIMIT`, se entrega esa copia (`docs/contrato.md`). La fase 1 lo hacía en `fase1/borde.py`, `_sin_origen`.

**Cuándo entra.** Solo si hubo silencio de transporte: `timeout` o `nodo_caido`. El orden es el de F2-R06: primero `siguiente`; si este nodo está pegado al origen y el primario calló, el respaldo; solo si tampoco hay respuesta, `aplicarLimite`. Si lo que calla es la intermedia, el borde no tiene otra dirección: vale el mismo límite, con su copia local. Un `404` del respaldo sin versión, o con una menor que la conocida, también entra: anota `respaldo_no_confirma` y aplica el límite. Una respuesta que sí llegó, pero no se puede leer (304 sin `X-Misma=si`, 200 sin versión, otro estado), se anota `respuesta_invalida` y `rechaza`. Eso no es silencio: el origen está vivo, y servir la copia vencida mentiría.

Desde el 30 dic entra también en esa misma regla cualquier error del intento que no sea fallo de transporte. Hay cuatro casos. Llegaron bytes y no son HTTP: `causa=mensaje_ilegible`. El marco o el cuerpo pasan del tope: `cuerpo_grande`. La dirección no es una IP literal, así que la pregunta ni salió: `direccion`. El plazo no era mayor que cero: `plazo`. En los cuatro se anota `respuesta_invalida` con `destino`, esa causa y `detalle` (el texto del error, con `_` en lugar de espacios), y el lector ve `rechaza`. La copia se queda. No se anota `origen_no_responde` ni `sirve_obsoleta`. Si hay respaldo, el primario que devolvió ese error sigue pasando al respaldo; si el último destino también devolvió un error que no es de transporte, el final es `rechaza`. `TestMensajeIlegibleNoSirveObsoleta` cubre el primer caso: copia vencida dentro del límite, origen que escribe `esto no es http`, 503 `rechaza`. La decisión está en `docs/fase2/decisiones.md`, entrada del 30 dic «Un mensaje ilegible no entra en STALE_LIMIT». El mismo día la sección 8 de `docs/fase2/diseno-nativo.md` separa ese `GET` del aviso: al mandar o reenviar un aviso, y al replicar al respaldo, un mensaje ilegible sigue siendo `nodo_caido causa=mensaje_ilegible`. La decisión está en la entrada del 30 dic «La sección 8 separa el mensaje ilegible del aviso y el del GET».

**La edad.** Se cuenta desde el vencimiento (`expira`), no desde que se guardó. Con TTL de 30 s y azar 0, a los 33 s la copia lleva 3 s obsoleta. El límite es 60 s, y es inclusivo: a los 60 s todavía se entrega; a los 61, no. El contrato lo dice en «Frescura». Contar desde que se guardó adelantaría el rechazo 30 s.

**Las cinco ramas.** `origen_no_responde` queda siempre, con la edad y el límite. Después:
- copia fresca: `hit`, sin llamar a `siguiente`;
- sin copia, o marca de ausencia: `rechaza causa=no_esta` (`edad_segundos=sin_copia`);
- invalidada: `rechaza causa=invalidada`, aunque la edad quepa;
- edad ≤ 60 s: `sirve_obsoleta`, 200 con versión y cuerpo;
- edad > 60 s: `rechaza causa=supera_limite`.

La copia no se borra en ningún caso. Si el origen vuelve, el pedido siguiente de una copia vencida y no marcada revalida con `X-Version-Local`. Una copia marcada baja el archivo entero, sin esa cabecera. Solo sale si LRU la elige. Desde el 30 dic la sección 7 de `docs/fase2/diseno-nativo.md` dice lo mismo: cinco ramas, copia marcada sin `X-Version-Local`, y `respaldo_no_confirma` cuando el `404` del respaldo no confirma el borrado. La decisión está en `docs/fase2/decisiones.md`, entrada del 30 dic «La sección 7 nombra la copia marcada, las cinco ramas y respaldo_no_confirma».

**El lector y el canal.** El lector recibe 200 y `X-Resultado: sirve_obsoleta`. En el canal de la intermedia pasa lo mismo: 200 con cuerpo. No es 304. Un 304 diría que esa versión está confirmada, y nadie la confirmó.

**Jerarquía.** Si la intermedia sirve `sirve_obsoleta`, el borde de abajo la entrega (`pasarObsoleta`) y no llama a `guardar`. Guardarla renovaría el TTL de una copia que el origen no confirmó, y el pedido siguiente sería `hit`. Sin guardar, el siguiente sigue viendo la copia vencida y vuelve a preguntar.

Desde el 30 dic, si la intermedia viva contesta `503` con `X-Resultado: rechaza`, el borde de abajo anota `siguiente_rechaza` y aplica `STALE_LIMIT` con su copia local. Esa fuente no entregó el archivo. Con la intermedia muerta ya se hacía lo mismo; una intermedia viva no puede dejar al lector peor. Un `503` sin esa cabecera sigue siendo respuesta ilegible. `TestIntermediaVivaRechazaDentroDelLimiteSirveObsoleta` cubre el caso: n=2, 3 y 4 bordes, origen callado, límite de la intermedia en 1 s, cada borde entrega su copia. La decisión está en `docs/fase2/decisiones.md`, entrada del 30 dic «Un 503 rechaza de siguiente aplica STALE_LIMIT».

**Colapso.** Si varios piden el mismo nombre y la bajada termina en `sirve_obsoleta` o en `rechaza`, quien esperaba recibe esa misma entrega. Hay un solo `GET` hacia arriba.

**El vacío queda en 60.** Si el JSON no trae `stale_limit_segundos`, el campo queda en 0. Un límite 0 rechazaría toda copia vencida, incluso la de edad 0. Por eso `Cargar` deja 60, igual que el contrato. `ParaStale` hace el mismo relleno si alguien arma la configuración a mano.

La decisión está en `docs/fase2/decisiones.md`, entrada del 22 dic «Si siguiente calla, STALE_LIMIT decide si se entrega la copia vencida». El código está en `fase2/borde/borde.go` (`aplicarLimite`).

## Qué comprueban las pruebas de F2-R07

F2-R07 no cambia el borde. Pide pruebas que corran solas de cuatro cosas: hit, miss, expulsión, y `STALE_LIMIT` dentro y fuera del límite.

**Por qué no bastaban las pruebas viejas.** `TestMissLuegoHitNoVuelveAlOrigen` y `TestHitDejaAlMenosUsadoParaLaExpulsion` ya mostraban el contrato con un cliente y un pedido. Una corrida así puede pasar aunque, con varios clientes a la vez, un hit salga con el archivo de otro o el origen reciba un `GET` de más. Las de F2-R06 ya miraban dentro y fuera del límite por separado. F2-R07 pide además recorrer las dos ramas sobre la misma copia, como el escenario `obsoleto` de la fase 1.

**Miss y hit.** `TestR07MissYHitVariosClientes` lanza n clientes (2, 3 y 4). Cada uno pide su archivo a la vez. Los n son `miss`, cada uno con su cuerpo, y el origen ve n `GET`. Después cada cliente hace 4 `hit` de su archivo. Esos `hit` no suman `GET`. El historial de cada `pedido_id` nombra solo su recurso.

**Expulsión.** `TestR07ExpulsionVariosClientes` pone el tope en 2 bytes. Caben `a.txt` y `b.txt`. Un `hit` de `a.txt` la deja al final: la menos usada pasa a ser `b.txt`. Entra `c.txt` y el log dice `expulsion recurso=b.txt` antes de `guarda`. n clientes hacen 4 `hit` de `a.txt` y 4 de `c.txt`: siguen en el borde y no bajan otra vez. Pedir `b.txt` es `miss causa=no_esta`: ya no está.

**Dentro y fuera del límite.** `TestR07StaleDentroYFuera` guarda n archivos, pone el azar en 0 y adelanta 33 s. El origen calla. n clientes hacen 4 pedidos: todos `sirve_obsoleta`. El reloj llega a 91 s: la edad es 61, ya pasó el límite de 60. Los mismos pedidos son `rechaza causa=supera_limite`. El origen vuelve y cada archivo es `miss causa=expirada`: la copia no se borró al pasar el límite.

**Correrlas solas.** `go test ./fase2/borde -race -count=1 -run 'TestR07'` ejecuta solo estas tres. El origen de cada una es falso. El reloj se mueve a mano.

La decisión está en `docs/fase2/decisiones.md`, entrada del 22 dic «Pruebas del borde: hit, miss, expulsión y STALE_LIMIT».

## Qué comprueban las pruebas de F2-R18

F2-R18 no cambia el borde. Pide pruebas que corran solas del respaldo: primario callado, los dos callados, revalidación con `304`, y la ventana de 2 s.

**Por qué no bastaban las pruebas de F2-R17.** Esas pruebas ya mostraban el failover. `TestVentanaNoPagaPlazoDelPrimario`, `TestRevalidaContraRespaldoEsHit` y `TestLosDosCalladosEsRechaza` corrían con un cliente y un pedido. Una corrida así puede pasar aunque, con varios clientes a la vez, alguien reciba el archivo de otro o el primario vea un `GET` de más dentro de la ventana. F2-R06 ya cubría los dos callados con copia dentro del límite. F2-R18 junta las cuatro frases del tablero, con n=2, 3 y 4 y m=4, y recorre también fuera del límite sobre la misma copia.

**Primario callado.** `TestR18PrimarioCalladoVariosClientes` cierra el primario. El respaldo tiene n archivos. n clientes piden a la vez: cada uno es `miss` con su cuerpo. El log muestra el fallo del primario (`destino=siguiente`) o, si otro pedido ya apartó al primario, `primario_apartado`. Después cada cliente hace 4 `hit`: el respaldo no suma `GET`.

**Los dos callados.** `TestR18LosDosCallados` cierra primario y respaldo. Sin copia, n clientes hacen 4 pedidos: `rechaza`, y el log nombra los dos destinos. Con copia y TTL vencido, a los 33 s la misma tanda es `sirve_obsoleta`. A los 91 s la edad es 61: `rechaza causa=supera_limite`. Se reabre el primario y se adelanta 2 s para que venza la ventana: cada archivo es `miss causa=expirada`. La copia no se borró.

**Revalidación.** `TestR18RevalidaRespaldoVariosClientes` guarda n copias, pone el azar en 0 y adelanta 33 s. El primario se cierra. El respaldo confirma la misma versión. n clientes revalidan a la vez: `hit`, `X-Version-Local`, `revalida renovo=si`, sin `guarda`. Los n×4 `hit` siguientes no vuelven al respaldo.

**La ventana.** `TestR18VentanaVariosClientes` deja al primario aceptando sin contestar. El primer pedido de `semilla.txt` paga el plazo de 200 ms y trae el archivo del respaldo. Dentro de la ventana, n clientes piden n archivos: van al respaldo, anotan `primario_apartado`, y el primario sigue en un `GET`. Los n×4 `hit` no llaman al primario.

**Correrlas solas.** `go test ./fase2/borde -race -count=1 -run 'TestR18'` ejecuta solo estas cuatro. El primario y el respaldo de cada una son falsos. El reloj se mueve a mano.

La decisión está en `docs/fase2/decisiones.md`, entrada del 22 dic «Pruebas del respaldo en el borde».

## Go: pánico, `defer`, slice, `nil`, mapa, struct, `:=` y `=`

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

### `:=` y `=`

En Go, `:=` declara una variable y le pone un valor. `=` asigna un valor a una variable que ya existe.

**`:=` crea el nombre.** En las pruebas del borde:

```go
b := montar(t, time.Second)
```

`b` no existía. Go mira el tipo de lo que devuelve `montar` y crea `b` con ese tipo. A partir de esa línea, `b` se puede usar. En `TestR07MissYHitVariosClientes` aparecen juntos:

```go
b := montar(t, time.Second)
b.borde.capacidad = 4096
var primeros []respuestaCliente
quiere := map[string]respuestaCliente{}
nombres := make([]string, n)
```

`b := ...` declara `b`. `quiere := ...` declara `quiere`. `nombres := ...` declara `nombres`. `var primeros []respuestaCliente` también declara, con otra forma: el nombre nace con el valor cero, un slice vacío.

`:=` solo vale dentro de una función. En el paquete, a nivel de archivo, se usa `var` o `const`:

```go
var nClientes = []int{2, 3, 4}

const mPedidos = 4
```

**`=` cambia un valor que ya está declarado.** `b.borde.capacidad = 4096` escribe 4096 en un campo que ya existe. `nombres[i] = nombre` pone el nombre en la posición `i` de un slice que ya se creó con `make`. `primeros = append(primeros, ...)` guarda el slice que devuelve `append`: `primeros` se había declarado con `var`.

**Cuándo Go acepta cada uno.** `=` exige que el nombre ya exista. `capacidad = 4096` sin haber declarado `capacidad` no compila. `:=` exige que al menos un nombre de la izquierda sea nuevo. Si todos ya existen, tampoco compila.

Hay un caso mixto que sí vale:

```go
l, err := transporte.Escuchar("127.0.0.1:0", 2*time.Second)
```

Si `err` ya existía y `l` no, `:=` declara `l` y reasigna `err`. En Go eso aparece mucho: `valor, err := ...`.

**El tipo.** Con `:=`, el tipo lo decide el valor de la derecha. `b := montar(...)` hace que `b` sea `*banco`. Con `=`, el tipo ya está fijado: `b = "hola"` no vale si `b` es `*banco`. `var x int = 3` declara y asigna a la vez, y el tipo lo escribes tú. `:=` es la forma corta cuando el tipo se deduce.

| | `:=` | `=` |
|---|---|---|
| Qué hace | Declara y asigna | Asigna |
| El nombre | Tiene que ser nuevo, o al menos uno nuevo si hay varios | Tiene que existir ya |
| Dónde | Dentro de una función | En cualquier asignación válida |
| Tipo | Lo infiere Go | Ya está declarado |

En una prueba típica el orden es: primero `:=` o `var` para crear, después `=` para cambiar.

## Cómo se levanta la topología (F2-J12)

La fase 1 dejaba escrito «un origen, dos bordes y un cliente». La entrega pide N bordes y M clientes, y esos números salen de `fase2/config.json`: N es el largo de `bordes`, M es `clientes`. El archivo de ejemplo trae 3 y 4, que es la corrida de F2-J13. Si se cambia el JSON, el arranque cambia con él.

`go run ./fase2/cmd/arranque -config fase2/config.json` lee ese archivo, compila los tres programas de nodo y lanza un proceso por cada uno. Primero el origen, porque el borde al arrancar pregunta a `siguiente`. Después cada borde de la lista. Después los M clientes. Cada cliente del arranque lleva `-esperar`: si no, `cmd/cliente` pediría archivos y terminaría, y no quedarían M procesos.

Cada nodo anota `pedido=arranque listo` en su `logs/<nodo>.log`. El arranque no sigue al siguiente hasta ver esa línea y hasta que el puerto acepte una conexión. Así no se lanza un cliente contra un borde que todavía no escucha.

`-una-vez` sirve para comprobar y parar. Sin esa bandera, la topología se queda hasta Ctrl+C.

Esto no pide archivos. El miss y el hit con procesos separados son F2-J02: esa corrida lanza origen, bordes y un cliente que sí pide, no los M clientes en `-esperar`. Las tres pautas, con varios pedidos, son F2-J13. El respaldo es F2-J16. El DNS es F2-S19.

## Una línea entre dos procesos (F2-J01)

Antes de pedir un archivo hay que ver tres cosas juntas: dos programas distintos se hablan, los dos dejan escrito lo mismo, y la dirección no está escondida en el código.

`go run ./fase2/cmd/j01 -config fase2/config.json` lanza `j01-escucha` y `j01-envia`. El que escucha abre `origen_canal` del JSON (`127.0.0.1:8100` en el archivo de ejemplo). El que envía marca esa misma IP, un solo intento, y manda `hola-j01` por `transporte`. No hay HTTP en esta corrida: es la línea en claro, para ver el socket y el historial sin mezclar la caché.

Cada uno escribe su `logs/<nodo>.log`. Los dos anotan `linea=hola-j01`, `cifrado=false` y esa dirección. Si la línea solo apareciera en un log, el otro proceso no la habría visto. Si la dirección estuviera escrita en el código, cambiar el JSON no cambiaría el destino.

`cifrado=false` está en `fase2/config.json`. `Cargar` rechaza `true`.

Las direcciones son el arranque estático. Nadie descubre al otro. El operador escribe las IP en el JSON. El transporte no resuelve nombres: `localhost` falla antes de marcar. En esta entrega la red la armamos nosotros, así que esa lista vale.

Esto no pide `apunte.txt`. El miss y el hit, con origen, borde y cliente, son F2-J02.

## Miss, bajada y hit en procesos separados (F2-J02)

En Ray, `fase1/arrancar_sistema.py` creaba origen, dos bordes y un cliente, y pedía `apunte.txt` dos veces: miss y después hit. El contrato visible era el mismo: el cliente recibe versión, resultado y bytes. Lo que Ray escondía era el proceso, el socket y el historial de cada nodo.

F2-J02 pide ese mismo camino con programas distintos. `go run ./fase2/cmd/j02 -config fase2/config.json` lee las direcciones del JSON, lanza el origen, cada borde de la lista y `cliente-1`. Nadie comparte el mapa de copias: si el hit saliera de una variable del mismo proceso, no habría `logs/borde-1.log` aparte de `logs/origen.log`.

El cliente no habla con el origen. Pide a `borde-1`, el primero de la lista. El primer `GET` encuentra el borde vacío: `miss causa=no_esta`, `pide_origen`, el origen responde `version=1`, el borde anota `guarda` y el cliente ve `miss` con 50 bytes. El contrato de `docs/contrato.md` dice que `miss` trae versión y contenido: aquí la versión es 1 y el cuerpo es el de `contenido/apunte.txt`.

Los cuatro pedidos siguientes, el m=4 de la entrega, encuentran la copia fresca. El borde anota `hit estado=fresca` y no llama al origen. En `logs/origen.log` sigue habiendo un solo `responde` de `apunte.txt`. Eso es el hit: se entrega la copia, no se baja otra vez.

`borde-2` y `borde-3` arrancan y no reciben el pedido. El selector usa el primero mientras ese borde contesta. Esta corrida no pone a varios clientes ni a varios bordes a pedir a la vez: eso es F2-J13. Tampoco publica: `PUT` y `DELETE` son F2-J10.

Las pruebas de `fase2/borde` ya mostraban miss y hit contra un origen falso, en el mismo proceso. Hacían falta para el cerrojo y el TTL. No sustituyen esta corrida: F2-J02 pide procesos separados y evidencia en `logs/`.

## Publicar sin pasar por la caché (F2-J10)

Publicar es escribir o borrar un archivo. En esta fase eso solo se acepta en el origen primario, en `origen_http` (`127.0.0.1:8000`). El borde no guarda lo que alguien le mande con `PUT`: responde `405`. El contrato está en `docs/contrato.md`, «Quién publica».

`go run ./fase2/cmd/j10 -config fase2/config.json` lanza el origen, los tres bordes y, cuando hace falta leer, `cliente-1`. Quien publica no es el cliente del lector: el cliente solo hace `GET`. El `PUT` y el `DELETE` salen de la corrida hacia `8000`.

El archivo es `j10.txt`, no `apunte.txt`. Así esta corrida no pisa el archivo de F2-J02.

El primer `PUT` crea `j10.txt` con `j10-v1`. El origen anota `publica … version=1 metodo=PUT` y avisa a los tres bordes. Todavía nadie tenía copia: cada borde anota `invalidacion_recibida … habia_copia=no`. Después el cliente pide por `borde-1`. El borde no tiene el archivo: `miss causa=no_esta`, `pide_origen`, `guarda version=1`. El cliente ve `miss` con 6 bytes. Los cuatro `hit` siguientes salen de esa copia.

El segundo `PUT` escribe `j10-v2`. El origen sube a la versión 2 aunque el nombre sea el mismo, y vuelve a avisar. `borde-1` ya tenía la versión 1: anota `invalidacion_recibida … version_local=1 version=2 habia_copia=si`. La copia no se borra: se marca. El `GET` siguiente no puede ser `hit` de `j10-v1`. Es `miss causa=invalidada`, baja la versión 2 y la guarda. El cliente ve `miss version=2`.

Antes de borrar, la corrida manda `PUT` y `DELETE` a `127.0.0.1:8001`, la dirección del lector de `borde-1`. Las dos responden `405`. El disco del origen sigue en `j10-v2`. Si el borde hubiera aceptado el `PUT`, el origen habría cambiado o la caché habría quedado distinta del origen.

El `DELETE` va otra vez a `8000`. El origen borra el archivo, sube a la versión 3 y avisa. `borde-1` marca la copia de la versión 2. El `GET` siguiente pregunta al origen, recibe `404`, anota `borra causa=file_doesnt_exist` y el cliente ve `file_doesnt_exist`. Los pedidos de después, mientras dura la marca de 10 s, son `hit estado=ausente`: siguen sin entregar la copia vieja.

`borde-2` y `borde-3` reciben los avisos y no atienden al cliente. El selector usa el primero. Esta corrida no simula un aviso perdido: eso es F2-J04. Tampoco reescribe el texto de invalidar: eso es F2-J03.

## Texto congelado de invalidar y de revalidar (F2-J03)

Invalidar y revalidar no son el mismo camino. Invalidar ocurre cuando el origen publica: avisa, el borde marca la copia y el pedido siguiente no puede servirla. Revalidar ocurre cuando la copia venció y nadie la marcó: el borde pregunta si la versión sigue siendo la misma.

El texto que queda fijo es este.

Cuando alguien hace `PUT` o `DELETE` en el origen primario, el origen avisa a cada borde de la lista. El aviso va al `canal` del borde, no a la dirección del lector. El borde anota `invalidacion_recibida`. Si tenía copia, la marca y no la borra: los bytes siguen ahí, pero esa copia ya no es usable. El `GET` siguiente no es `hit`. Es `miss causa=invalidada`. El borde baja el archivo entero, sin preguntar por la versión local, porque la copia marcada no se revalida. Si el origen entrega el archivo nuevo, el cliente ve `miss` con esa versión. Si el origen dice que ya no está, el borde borra y el cliente ve `file_doesnt_exist`. `STALE_LIMIT` no sirve una copia invalidada: aunque el origen calle, esa copia no se entrega.

Cuando la copia venció el TTL y no está marcada, el borde sí revalida. Manda `X-Version-Local` con la versión que tiene. Si el origen confirma esa misma versión, responde `304` sin cuerpo: el borde anota `revalida … renovo=si`, el TTL vuelve a contar y el cliente ve `hit`. No se vuelve a bajar el archivo. Si el origen tiene otra versión, responde `200` con el cuerpo nuevo: el borde anota `revalida … renovo=no bajo_otra=si`, guarda y el cliente ve `miss`. Una copia todavía fresca no pregunta. Una copia marcada tampoco: esa ya tomó el camino de invalidar.

La expulsión es otra cosa: no habla de frescura. El borde guarda como mucho 160 bytes. `apunte.txt`, `apunte-2.txt` y `apunte-3.txt` pesan 50, 73 y 76. Cualquier par cabe. Los tres suman 199 y no caben. Si entra un archivo y no hay sitio, sale la copia menos usada recientemente y el log anota `expulsion recurso=… politica=LRU entra=…`.

`go run ./fase2/cmd/j03 -config fase2/config.json` deja esas tres cosas en `logs/`, con origen, bordes y cliente en procesos separados. La corrida pone `P20_TTL=3`: con TTL de 3 s no se suma azar y a los 4 s la copia está obsoleta. Así se ve la revalidación sin esperar los 30–33 s de la configuración normal.

Primero pide los apuntes. `apunte.txt` y `apunte-2.txt` caben. Un `hit` de `apunte.txt` deja a `apunte-2.txt` como la menos usada. Entra `apunte-3.txt`: el log de `borde-1` anota `expulsion recurso=apunte-2.txt … entra=apunte-3.txt`. El pedido siguiente de `apunte-2.txt` es `miss`: ya no estaba.

Después publica `j03.txt`. El primer `PUT` crea la versión 1. El `GET` es `miss` y guarda. El segundo `PUT` sube a la versión 2 y avisa. `borde-1` anota `invalidacion_recibida … version_local=1 version=2 habia_copia=si`. El `GET` siguiente es `miss causa=invalidada` y trae la versión 2. Los cuatro `hit` de después salen de esa copia.

Pasan 4 s. El `GET` anota `miss causa=expirada`, pregunta con la versión 2, el origen responde `misma=si`, el borde anota `revalida … renovo=si` y el cliente ve `hit`. Esa es la rama de la misma versión.

La corrida escribe `j03-v3` en disco y no hace `PUT`. Nadie avisa: la copia no queda marcada. El origen, al leer, ve el hash distinto y sube a la versión 3. Pasan otros 4 s. El `GET` revalida con la versión 2, el origen responde `misma=no` y el cuerpo nuevo, el borde anota `revalida … version_origen=3 renovo=no bajo_otra=si` y el cliente ve `miss version=3`. Esa es la rama de otra versión. Si se hubiera hecho `PUT`, el aviso habría marcado la copia y el camino habría sido invalidar, no revalidar.

`borde-2` y `borde-3` reciben los avisos y no atienden al cliente. Esta corrida no apaga un borde ni pierde un aviso: eso es F2-J04.

## Borde apagado e invalidación perdida (F2-J04)

F2-J04 junta dos hechos. El primero: si un borde no está, el lector sigue pudiendo pedir el archivo. El segundo: si un aviso se pierde, eso queda escrito en `logs/`. Las tres huellas y lo que el origen puede ver están arriba, en «Invalidación perdida: qué queda en el historial».

`go run ./fase2/cmd/j04 -config fase2/config.json` lanza el origen, los tres bordes y, cuando hace falta leer, `cliente-1`. `borde-2` arranca con `-perder-avisos`: el aviso le llega y no lo aplica. Ese interruptor tiene que vivir en el proceso del borde. No se puede fingir desde el origen.

Primero el cliente pide `apunte.txt`. El selector usa `borde-1`. Es `miss`: `borde-1` baja el archivo y lo guarda.

Después la corrida apaga `borde-1`. El proceso termina; `8001` y `8101` dejan de escuchar. El cliente vuelve a pedir `apunte.txt`. El selector prueba otra vez `borde-1`, porque cada `cliente-1` de esta corrida es un proceso nuevo. La conexión se rechaza: el cliente anota `nodo_caido destino=borde-1` y prueba `borde-2`. `borde-2` no tenía el archivo: `miss`, baja, guarda. El cliente ve `miss` con `fuente=borde-2`. Los cuatro pedidos siguientes son `hit` en `borde-2`. El borde apagado no impidió resolver el pedido.

Con `borde-1` todavía apagado, la corrida publica `j04.txt` versión 1. El origen avisa a los tres. A `borde-1` no llega: el origen anota `nodo_caido destino=borde-1` y `sin_respuesta=borde-1`. `borde-1` no escribe nada: no recibió el `POST`. Esa es la huella del mensaje que de verdad no llega. A `borde-2` sí llega: anota `invalidacion_perdida` y responde `202`. El origen lo pone en `perdido=borde-2`. `borde-3` aplica y entra en `bordes=`.

El cliente pide `j04.txt`. Otra vez `borde-1` no está; `borde-2` lo baja: `miss` versión 1. Los cuatro `hit` siguientes salen de esa copia.

El segundo `PUT` sube a la versión 2. Otra vez `borde-1` queda en `sin_respuesta=`. `borde-2` anota `invalidacion_perdida … version_local=1 version=2` y no marca la copia. El `GET` siguiente a `borde-2` es `hit` de la versión 1, no `miss` de la 2. Si el aviso se hubiera aplicado, la copia habría quedado marcada y el cliente habría visto la versión nueva. Mientras el TTL no venza, esa copia vieja se sigue sirviendo. Esta corrida no espera a que venza: el `hit` de la versión 1 ya muestra que el aviso no se aplicó.

`borde-3` recibe los avisos y no atiende al cliente. Esta corrida no parte el origen: eso es F2-J05.

## Partición: servir dentro de STALE_LIMIT y rechazar fuera (F2-J05)

F2-J05 pide una partición de verdad. Origen y borde siguen encendidos. Lo que se rompe es el camino entre ellos. Matar el origen no demuestra ese corte: el diseño lo deja escrito en `docs/fase2/diseno-nativo.md`, sección 7. En la fase 1 el corte era una bandera dentro del programa. En esta fase el código no tiene esa bandera.

`go run ./fase2/cmd/j05 -config fase2/config.json` lanza el origen, los tres bordes y, cuando hace falta leer, `cliente-1`. `P20_TTL=3` y `P20_STALE_LIMIT=4` acortan la espera, igual que en la fase 1. Con TTL 3 no hay azar.

`borde-1` no marca al origen directo. La bajada pasa por un cable TCP de la corrida, y el aviso del origen a `borde-1` pasa por otro. Esos cables solo copian bytes. No son una caché ni un proxy de la entrega: F2-J08 sigue pidiendo que el lector hable con un borde y el borde con el origen. Aquí el cable es el camino que después se cierra. `iptables` haría el mismo corte y en esta máquina pide root.

Primero se publica `j05.txt` versión 1. El cliente pide. `borde-1` baja, guarda y los cuatro pedidos siguientes son `hit`.

Después se cierran los dos cables. El origen sigue en `8000` y `8100`. `borde-1` sigue en `8001` y `8101`. El cliente pide otra vez: la copia todavía está fresca, así que es `hit` y el corte no se nota.

Con el camino cortado se publica la versión 2. El origen escribe el archivo y avisa. A `borde-1` no llega: el origen anota `nodo_caido destino=borde-1` y `sin_respuesta=borde-1`. `borde-2` y `borde-3` sí reciben el aviso. Quien publica pregunta al origen y ve la versión 2. Esa es la partición: el origen ya va por la 2 y `borde-1` sigue con la 1.

A los 4 s la copia de `borde-1` está vencida. El borde intenta revalidar, el cable no abre, anota `nodo_caido destino=siguiente` y `origen_no_responde` con edad 1 y límite 4. Entrega `sirve_obsoleta` de la versión 1. El lector recibe la versión que el borde tenía, no la del origen. Los cuatro pedidos siguientes hacen lo mismo.

A los 5 s más la edad es 6, mayor que 4. `borde-1` anota `rechaza causa=supera_limite`. La copia no se borra. El cliente de prueba prueba `borde-2`. `borde-2` sí ve al origen: baja la versión 2 y el cliente ve `miss` con `fuente=borde-2`. Los pedidos siguientes vuelven a intentar `borde-1` primero, porque cada `cliente-1` de esta corrida es un proceso nuevo; `borde-1` vuelve a rechazar y `borde-2` sirve `hit` de la versión 2.

Se reparan los cables. El siguiente `GET` llega a `borde-1`. La copia sigue vencida, el origen ya contesta, la versión local es 1 y la del origen es 2: `revalida renovo=no bajo_otra=si`, `guarda` versión 2 y el cliente ve `miss`. El aviso que no salió durante el corte no se reintenta solo. El siguiente pedido es el que pone la copia al día.

`borde-3` recibe los avisos del lado grande y no atiende al cliente. Esta corrida no cubre las tres pautas: eso es F2-J13.

## Las tres pautas con N=3 y M=4 (F2-J13)

Las tres pautas de la entrega son estas. Un origen, N bordes y M clientes, con N y M de la configuración. Varios clientes coinciden en un mismo borde, piden a la vez y cada uno recibe el archivo que pidió. Varios bordes piden al origen a la vez y el origen le devuelve a cada uno el suyo. El historial se sigue por `pedido_id` y no se cruza con el archivo de otro.

`TestVariosClientesAlaVezCadaUnoElSuyo` y `TestVariosBordesAlaVezCadaUnoElSuyo` ya cubren las dos pautas de pedidos con nodos de prueba. F2-J13 pide la corrida con procesos de verdad. F2-J12 levanta la topología y deja a los clientes en `-esperar`: anotan `listo` y no piden. Esta corrida usa ese arranque, para los clientes y los vuelve a lanzar para que pidan.

`go run ./fase2/cmd/j13 -config fase2/config.json` lee 3 bordes y 4 clientes. Arranca el primario, los tres bordes y `cliente-1` … `cliente-4`. Cuando todos anotaron `listo`, para solo los clientes. Origen y bordes siguen vivos.

Sin `-borde`, el selector empieza siempre por el primero de la lista. Los cuatro clientes hablarían primero con `borde-1`. F2-J13 pide que cada cliente abra el `GET` contra la dirección de su borde. `-borde borde-2` pone ese nombre al frente. Si ese borde no contestara, el selector seguiría con los demás, como en F2-S08.

Primera pauta, la del origen. Tres clientes salen a la vez: `cliente-1` pide `apunte.txt` a `borde-1`, `cliente-2` pide `apunte-2.txt` a `borde-2`, `cliente-3` pide `apunte-3.txt` a `borde-3`. Ningún borde tenía copia. Los tres bajan al origen juntos. El origen anota tres `responde`, cada uno con su `pedido_id` y su recurso. `0cb0cf` recibe 50 bytes, `39f478` 73 y `fd1f83` 76. Nadie recibió el archivo de otro.

Segunda pauta, la del borde. `cliente-1` y `cliente-4` van los dos a `borde-1`, a la vez. `cliente-1` pide `apunte.txt`, que ya está: `hit`, 50 bytes. `cliente-4` pide `apunte-2.txt`, que en `borde-1` no está: `miss`, 73 bytes. En el log de `borde-1`, el historial de `7b563b` solo nombra `apunte.txt` y el de `51099b` solo nombra `apunte-2.txt`. Los dos archivos caben en 160 bytes (50+73).

Después cada uno de los cuatro clientes hace cuatro `hit` de su archivo, otra vez contra su borde. `cliente-4` sigue en `borde-1` con `apunte-2.txt`. Esos `hit` no vuelven al origen.

Cada pedido tiene su `pedido_id` de seis hex. El mismo id aparece en el cliente, en el borde y, si hubo bajada, en el origen. No hay un id con el recurso de otro.

Esta corrida no arranca el respaldo. El respaldo no cuenta como otro origen aquí.

## Cómo se encuentran los nodos: directorio, latidos y DNS (26 dic)

**El problema.** Hasta ahora cada nodo leía de `config.json` la dirección de los demás. Si un contenedor arranca con otra IP, nadie lo encuentra, y para sumar un borde había que editar el archivo y reiniciar todo.

**El directorio.** Es un programa que guarda una tabla: nombre del nodo, rol y direcciones. Lo único que cada nodo necesita saber de antemano es dónde están los directorios. El directorio no llama a nadie: son los nodos los que le hablan.

**El latido.** Cada 2 s el nodo le manda al directorio «soy `borde-2`, estoy en esta dirección». Eso es un latido. La respuesta trae la tabla entera, así que con el mismo viaje el nodo se anuncia y se entera de quién más está.

**La concesión.** Cada latido vale 6 s, tres latidos. Si el nodo deja de latir, su entrada vence y el directorio la saca y anota `nodo_retirado`. Así se detecta una caída sin que nadie tenga que avisar. Son tres latidos para que perder uno o dos por la red no retire a un nodo sano. El directorio no sabe si el nodo murió o solo perdió la red: desde afuera se ven igual.

**La encarnación.** Es un número que el nodo fija al arrancar: la hora de ese instante. Si `borde-2` se reinicia en otra dirección, trae una encarnación mayor. Un latido atrasado del proceso viejo trae la menor, y el directorio lo rechaza con `409`. Sin esto, ese latido viejo devolvería a la tabla una dirección donde ya no hay nadie.

**Por qué tres directorios y sin consenso.** Uno solo sería un punto único de fallo. Con tres, cada nodo late en los tres y une lo que le contesten; alcanza con uno. No necesitan ponerse de acuerdo entre ellos, porque cada nodo escribe solo su propia entrada: nunca hay dos escritores discutiendo el mismo dato. Si dos directorios difieren, gana la encarnación mayor. Consenso (Raft, Paxos) hace falta cuando varios quieren escribir lo mismo, y aquí no pasa.

**Qué pasa si caen los directorios.** Con dos caídos, todo sigue. Con los tres caídos, cada nodo se queda con la última lista que vio: los archivos se siguen sirviendo y publicando. Lo que se pierde es enterarse de cambios. Cuando un directorio vuelve, arranca vacío y lo dice (`completa=false`) durante 6 s; mientras tanto, los nodos suman lo que traiga y no borran a nadie por no verlo ahí.

**El DNS.** El lector de verdad es un navegador, y un navegador no late ni lleva listas: solo conoce el nombre `cdn.ejemplo.com`. Por eso cada directorio contesta también preguntas DNS: devuelve las IP de los bordes vivos, y pone primero el borde que está en la misma red que quien pregunta. Cada red hace de ciudad. Si ese borde murió hace un segundo y todavía figura, el lector prueba la IP siguiente.

**Qué no cambió.** Cada llamada entre nodos sigue marcando una IP literal, una sola vez y con plazo. El directorio solo cambia de dónde sale esa IP. Y sin `directorios` en la configuración, todo funciona como antes.

**Cómo verlo.** `go run ./fase2/cmd/arranque -config fase2/config.directorio.json` levanta tres directorios, el origen, tres bordes y cuatro clientes. En `logs/` hay que buscar `registra`, `lista_viva` y `nodo_retirado`. Para preguntar el DNS: `dig @127.0.0.1 -p 8151 cdn.ejemplo.com`.

## Cómo sabe el lector qué archivos hay: `indice.txt` (26 dic)

El origen guarda un archivo más, `indice.txt`, con un nombre por línea. Cada vez que se crea o se borra un archivo, lo reescribe y le sube la versión. Para la caché es un archivo cualquiera: el borde lo guarda, lo sirve como `hit`, y cuando el origen avisa que cambió, lo vuelve a pedir.

Por eso no hizo falta tocar el borde, y por eso la lista aguanta los mismos fallos que un archivo: si muere el primario, el respaldo tiene la misma lista; si no hay nadie arriba, el borde entrega la que tenía mientras dure `STALE_LIMIT`.

Modificar un archivo no cambia la lista, porque la lista solo trae nombres. Nadie puede publicar `indice.txt`: el origen responde `400`.

La demo (`go run ./fase2/cmd/demo`) lo enseña todo junto: un lector que solo conoce `cdn.ejemplo.com` pide la lista y un archivo cada segundo, mientras el guion mata el borde cercano, el primario y dos directorios. Al final dice cuántos pedidos fallaron; tienen que ser cero.

## La receta de Docker usa config.docker.json

La imagen de F2-R15 arranca un nodo por `docker run`. Hay tres ejecutables: `origen`, `borde` y `directorio`. `docker/entrada.sh` elige uno. No hay compose.

Hay dos JSON. `fase2/config.json` tiene `127.0.0.1`: es el de las corridas locales, con procesos en esta máquina. `fase2/config.docker.json` tiene las IP de la red `p20` (`172.28.0.10`, `172.28.0.11`, `172.28.0.21`, …). Desde el 1 ene ese JSON nombra el respaldo en `172.28.0.11`. La imagen copia los dos. Si el proceso no recibe `-config`, lee `fase2/config.json`.

`docker run IMAGEN borde -nombre borde-1` es esa receta corta. Dentro del contenedor, `127.0.0.1` es el propio contenedor. En la red `p20` ese borde no llega al origen. Tampoco queda en la IP de su fila: falta `--network p20` y `--ip`.

La receta que sí arranca la corrida monta `config.docker.json` encima de `/app/fase2/config.json`, pone `--network p20` y la IP del nodo. Sin ese montaje, `-config fase2/config.docker.json` lee el mismo archivo, que la imagen también copia. El origen, con `contenido/` montado, escribe versión, hash y bitácora en `contenido/.estado.json`. El respaldo es otro `docker run`, `origen -rol respaldo`, en `172.28.0.11`, y escribe en `contenido-respaldo`.

No se cambió el arranque: `entrada.sh` no elige el JSON de Docker por su cuenta, y la imagen no copia ese JSON como `config.json`. Un `docker run` sin red ni IP fija seguiría sin ser un nodo de `p20`, y las corridas locales necesitan el archivo de `127.0.0.1`.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «La receta de Docker usa config.docker.json y nombra tres ejecutables». El respaldo de esa receta está en la entrada del 1 ene «config.docker.json nombra el respaldo». La receta completa está en `docs/fase2/codigo.md`, sección `Dockerfile` y `docker run`.

## El aviso no anota un nombre nunca pedido

El aviso no solo marca la copia. También deja en `avisos` el número de versión que trajo. `guardar` mira ese número: si la bajada vuelve con una versión menor, entrega los bytes al cliente y no deja esa copia como `hit`. Esa anotación hace falta aunque todavía no haya copia, **si** el archivo se está bajando en ese momento. Si no se anotara, la bajada de versión 1 se guardaría como fresca después del `PUT`.

Hasta el 31 dic el borde anotaba **todo** nombre avisado, aunque nunca lo hubiera pedido. Un `PUT` de `nunca-7.txt` dejaba una entrada. Solo se borraba al guardar ese nombre o al dejar marca. Con muchos nombres distintos, `avisos` y `mapa.json` crecían sin tope. Es el mismo defecto que las marcas de ausencia antes de la purga del 22 dic.

Desde el 31 dic se anota solo si hay copia, bajada en vuelo, anotación previa o marca de ausencia. Un aviso de un nombre nunca pedido responde 200 y no deja entrada. El pedido posterior de ese nombre baja el archivo como cualquier `miss`.

Un `X-Version` ilegible se tomaba como 0 y respondía 200. El 0 no puede compararse con la copia ni con la anotación, y el aviso igual marcaba. Desde el 31 dic ese aviso responde 400 y no aplica: la copia fresca sigue siendo `hit`. Si había bajada en vuelo, esa bajada no guarda y no deja marca de ausencia: el aviso no trajo un número, y guardar igual dejaría `hit` de una versión que el origen puede haber cambiado.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «El aviso no anota un nombre nunca pedido, y un X-Version ilegible no aplica». Las pruebas son `TestAvisoDeNombreNuncaPedidoNoAnota`, `TestAvisoSinVersionDuranteBajadaNoGuarda`, `TestAvisoSinVersionDuranteBajada404NoDejaMarca` y `TestAvisoSinVersionConCopiaNoMarca`.

## La anotación del aviso se queda mientras la bajada suelta no vuelve

El aviso anota la versión. `guardar` mira ese número: si la bajada vuelve con una versión menor, entrega los bytes y no deja `hit`. Hasta el 1 ene, cuando otra bajada guardaba la versión nueva, esa anotación se borraba. Eso bastaba mientras la copia nueva siguiera en el mapa: si la bajada vieja volvía después, `guardar` veía una copia de versión mayor y no la pisaba.

El hueco aparece si LRU expulsa esa copia nueva antes de que vuelva la vieja. Pasos: `p1` pide `a.txt` y el origen tarda en contestar la v1; llega el aviso de la v2, que anota y saca a `p1` de `enVuelo`; `p2` baja la v2 y, al guardar, borraba la anotación; otro archivo expulsa `a.txt`; vuelve `p1`. No hay anotación ni copia. La v1 se guardaba fresca. El pedido siguiente era `hit` con `viejo`.

Desde el 1 ene la anotación se queda mientras haya una bajada de ese nombre que el aviso ya soltó y que todavía no cerró. `p2` puede guardar la v2; la anotación sigue. Si LRU expulsa `a.txt`, `p1` todavía ve el 2, anota `no_guarda causa=aviso_en_vuelo` y no deja la v1 como `hit`. El pedido siguiente baja otra vez y trae la versión nueva.

Si esa bajada trae la versión anotada o una mayor, se guarda. Una versión menor no queda fresca: la anotación sigue ahí para compararla.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «La anotación del aviso se queda mientras la bajada suelta no vuelve». La prueba es `TestBajadaSueltaTrasExpulsionNoGuardaVersionVieja`.

## Si el historial no puede escribir el `.log`

Cada nodo anota su historial con `Registrar`. La línea va a `logs/<nodo>.log` y a la consola. Hasta el 28 dic, si el disco no dejaba abrir o escribir ese archivo, el error se ignoraba. Quien llamaba recibía la línea como si se hubiera guardado. En la fase 1, `fase1/registro.py` deja que ese fallo se vea: si el disco falla, la llamada no termina como si nada.

Desde el 28 dic el nodo no se apaga: un disco lleno no es motivo para dejar de servir archivos. La línea sale igual por consola. Por `stderr` queda `registro_fallo`, con el nodo, el error y la línea que no se guardó. `Fallos()` cuenta esas líneas. `Registrar` sigue devolviendo la línea: cambiar la firma habría tocado cientos de llamadas.

La línea perdida no se recupera. El `grep` por `pedido_id` en `logs/` no la muestra. Por eso el fallo tiene que verse en el momento, por `stderr`, que no depende del disco que falló.

La decisión está en `docs/fase2/decisiones.md`, entradas del 28 dic «El fallo de escritura del historial se ve y no detiene el nodo» y del 31 dic «F2-S01: las dos observaciones del historial quedan cerradas». La prueba es `TestFalloDeEscrituraSeVe`.

## La tabla nativa cita el mapa de Ray

En la fase 1, `docs/mapa-ray.md` dice qué hacía Ray sin que lo programáramos: crear el proceso, llevar el mensaje, saber llegar al otro nodo, avisar si murió. En la fase 2 eso hay que escribirlo. F2-S03 pide un borrador de esa tabla.

El borrador del 21 dic no copia el mapa. El mapa pregunta qué pide el README, qué hace nuestro código, qué hace Ray y qué habrá que escribir. La tabla nativa pregunta otra cosa: qué hacía Ray, qué opciones nativas había, cuál se eligió y qué se pierde. Cita la sección «Por requisito». No pega sus filas.

Las filas de Rubén iban como borrador. Él las completó el 26 dic. Esa tabla es la vigente. El borrador se queda: una decisión vieja no se borra.

Al borrador le faltaba la fila de hit, miss, tiempo de vida y expulsión. Esa regla ya era nuestra; Ray no la decidía. El 26 dic se añadió. También se corrigió el colapso: un pedido que entra después del aviso ya no se une a la bajada vieja.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S03: el borrador de la tabla nativa queda revisado».

## El `DELETE` de un archivo que no existe deja su línea

El origen es dueño del archivo. Quien publica hace `PUT` o `DELETE`. El borde pide con `GET`. Si el archivo está, sale con su versión. Si no está, `404`.

Hasta el 28 dic, pedir un archivo que no existía dejaba rastro: el `GET` anotaba `responde ... file_doesnt_exist`. Intentar **borrar** ese mismo archivo contestaba `404` y no escribía nada. En el log no quedaba el `pedido_id`. Quien miraba el historial no veía ese intento.

Desde el 28 dic el `DELETE` de un nombre ausente anota igual que el `GET`: `responde recurso=<r> resultado=file_doesnt_exist metodo=DELETE`. No sube versión y no avisa a nadie, porque no cambió nada. Borrar otra vez lo que ya se borró, y borrar lo que nunca existió, dejan esa línea.

Los comentarios públicos del origen (`Nombre`, `Origen`, `Nuevo`, `Handler`) dicen qué entra, qué sale, y qué hace si el otro nodo no contesta. El aviso tras publicar es F2-S06. Varios bordes a la vez es F2-S21.

La decisión está en `docs/fase2/decisiones.md`, entradas del 28 dic «Observaciones de Rubén sobre el origen: qué cambió y qué queda como límite» y del 31 dic «F2-S04: las dos observaciones del origen HTTP quedan cerradas». La prueba es `TestCanalRevalidaTrasPutIgualYTrasDelete`.

El 1 ene ese contrato cambió para el nombre que nadie vivo tiene: el `DELETE` sigue contestando `404`, y además anota el borrado. Borrar otra vez lo ya borrado sigue sin cambiar nada. Sección «El `DELETE` sin copia viva deja el borrado anotado».

## El navegador pide el archivo a un borde fijo

El lector no tiene que ser nuestro `cmd/cliente`. Un navegador abre `http://127.0.0.1:8001/apunte.txt`. Esa es la dirección de `borde-1`. No hay DNS ni selector: el borde está fijo.

El navegador no manda `X-Pedido-Id`. El borde lo crea y anota el pedido. La primera vez no tiene copia: `miss`, pregunta al origen, guarda y entrega el archivo. Al recargar, la copia sigue fresca: `hit`. El origen no vuelve a ver ese archivo.

`cmd/cliente` hace el mismo `GET` para las pruebas. Si el navegador ve el archivo y el cliente automático también, el borde atiende a un lector cualquiera, no solo al nuestro.

Esto no es F2-S20. Ahí el navegador tiene que resolver `cdn.ejemplo.com` con nuestro DNS.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S05: el navegador contra un borde fijo queda revisado». La corrida está en `docs/fase2/codigo.md`, «Prueba manual con el navegador (F2-S05)».

## Si el estado no se guarda, el aviso sale igual

Quien publica hace `PUT` o `DELETE`. El origen escribe el archivo, sube la versión y avisa a los bordes. El aviso es lo que impide que un borde siga dando la copia vieja como fresca.

Hasta el 28 dic, si no se podía guardar `.estado.json`, el origen respondía `500` y no avisaba. El archivo ya había cambiado. Un borde con la versión anterior podía seguir en `hit` hasta que venciera el TTL, sin ninguna de las tres huellas de la invalidación perdida.

Desde el 28 dic el aviso sale igual. El historial anota `no_persiste`. Quien publicó recibe `500`, porque el cambio no sobrevive a un reinicio, y la respuesta lleva `X-Version` y `X-Bordes-Avisados`. Avisar de más no hace daño. No avisar deja una copia vieja como fresca.

Un cambio hecho a mano en `contenido/`, sin `PUT`, sigue sin aviso. Se publica con `PUT`. El borde revalida cuando vence el TTL.

La decisión está en `docs/fase2/decisiones.md`, entradas del 28 dic «Observaciones de Rubén sobre el origen: qué cambió y qué queda como límite» y del 31 dic «F2-S06: las seis observaciones del aviso quedan cerradas». La prueba es `TestSiElEstadoNoSeGuardaElAvisoSaleIgual`.

## La revalidación compara el número de versión

Cuando la copia del borde venció el TTL, el borde no baja el archivo a ciegas. Pregunta al origen con `X-Version-Local`: «tengo la versión 1; ¿sigue siendo la tuya?»

El origen compara ese número con su versión actual. Si coinciden, responde `304` sin cuerpo: el archivo no viaja. Si no coinciden, manda el archivo nuevo. Un `PUT` sube la versión aunque el contenido sea igual: por eso, después de ese `PUT`, la versión 1 ya no revalida. Un `DELETE` también sube la versión: revalidar después es `404`.

El lector nunca recibe `304`. En su dirección el borde siempre manda `200` con el cuerpo, o dice que no está.

`get` suelta el cerrojo y después escribe el `304`. Un `PUT` en esa ventana puede confirmar una versión que ya cambió. El aviso de ese `PUT` marca la copia. Si el aviso se pierde, el TTL vuelve a preguntar.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S07: las tres observaciones de la revalidación quedan cerradas». Las pruebas son `TestCanalRevalidaTrasPutIgualYTrasDelete` y `TestCanalVariosBordesRespuestaRevalidacionYMismoNombre`.

## El cambio de borde lo decide el selector

El lector pide un archivo. Hay varios bordes, y alguno puede estar caído. El cliente no elige: pide el recurso. El selector, que vive junto al cliente, recorre los bordes en el orden de la configuración.

Si `borde-1` no contesta (`timeout` o `nodo_caido`), o contesta `rechaza`, o manda un `302`, el cliente prueba `borde-2`. Un `302` no se sigue: si se siguiera, el cambio de fuente lo decidiría la redirección. Un nombre en la dirección tampoco vale: si valiera, el resolver de `net/http` elegiría la IP. Por eso `Validar` exige IP literal.

El borde que no respondió queda al final durante 10 segundos. No se descarta: cuando vence el castigo, vuelve a su sitio. El siguiente pedido del mismo cliente ya no empieza por el caído.

`file_doesnt_exist` es final. «No está» es respuesta del origen, no un fallo de fuente. Si ningún borde entrega, el resultado es `rechaza`. El cliente no habla con el origen: si lo hiciera, se saltaría la caché y el `STALE_LIMIT`.

Cada intento anota `solicitud` con `fuente=borde-N`. La respuesta final anota `respuesta`.

Queda como límite: si un borde todavía guarda la marca de ausencia de 10 s y el archivo ya volvió, el cliente no pregunta al siguiente. Un archivo que vuelve llega con un aviso, que borra la marca.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S08: las cuatro observaciones del selector quedan cerradas». Las pruebas son `TestBordeCaidoPasaAlOtro`, `TestTresBordesUnoCaidoVariosClientes` y `TestDireccionesSonIPLiteral`.

## Las pruebas del origen separan timeout de nodo_caido

F2-S09 pide tres pruebas que corran solas: la respuesta del origen, la invalidación perdida, y el borde que no está.

La respuesta es el `GET`: el archivo con su versión, el `304` si la versión local coincide, o `404` si no está. La invalidación perdida es un borde que recibe el aviso y contesta `202`: no aplicó. El borde que no está es un canal cerrado: la conexión se rechaza.

`timeout` es otra causa. El borde acepta la conexión y se queda mudo hasta que vence el plazo. Si las pruebas solo cubrían el puerto cerrado, un origen que esperara para siempre a un borde mudo podría pasar. Por eso `TestInvalidacionListaEnteraConTimeout` pone las tres causas juntas: `202`, `timeout` y `nodo_caido`. Cada una queda fuera de `bordes=`, con su nombre.

Las pruebas chicas de `origen_test.go` siguen entrando por `httptest`. Muestran un contrato. Encima, las de `abarcadoras_test.go` entran por el canal con `protocolo.Pedir`, como lo hace un borde, y lanzan n = 2, 3 y 4 con m = 4. Un caso de un pedido y dos nodos puede pasar aunque el origen cruce cuerpos cuando hay varios bordes pidiendo a la vez.

Estas pruebas no levantan `cmd/origen` ni bordes reales. Eso es F2-J13.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S09: las cuatro observaciones de las pruebas del origen quedan cerradas». Las pruebas son `TestGetRevalidaYNoExiste`, `TestInvalidacionPerdidaYBordeQueNoEsta`, `TestCanalVariosBordesRespuestaRevalidacionYMismoNombre` y `TestInvalidacionListaEnteraConTimeout`.

## La exposición de la red queda para después del 1 de enero

El 1 de enero se entrega el sistema que ya está construido. Esa corrida no pide una página nueva, ni que respaldo, DNS, directorio y jerarquía queden encendidos a la vez.

Para la exposición sí hace falta operar la red a mano: publicar, tumbar un borde, tumbar el origen y ver el respaldo, volver a levantar, añadir un borde, armar la intermedia, y ver logs y copias. Parte de eso ya se puede hacer con `curl`, `docker stop` y `logs/`. Las pantallas y la receta de demostración son trabajo nuevo.

Ese trabajo no entra en la entrega del 1. Queda en `schedule.md`, sin fecha: empieza cuando la entrega ya está preparada, y se hace lo antes posible.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «La exposición de la red en Docker queda para después de la entrega del 1 de enero». Ese orden cambió el 1 ene: el código de la exposición se termina antes de la fase 3. Ver «El código de la exposición se termina antes de la fase 3».

## El diagrama nativo tiene que mostrar quién habla con el respaldo

F2-S10 pide un dibujo del sistema sin Ray. Cada caja es un proceso. Cada flecha dice si va por `net/http` o por el canal. El de la fase 1 se queda en `docs/diagrama.md`.

El archivo del 21 dic ya separa las dos corridas. En la plana, el lector pide a un borde, el borde pide al origen, y quien publica habla solo con el primario. En la jerárquica, los bordes piden a la intermedia, y el origen avisa solo a ella. El texto de debajo dice los dueños: el primario numera, el respaldo copia, cada borde guarda solo sus copias.

El dibujo de la corrida plana no deja ver la réplica. `POST /_replica` sale del primario hacia las cajas vacías de arriba de los bordes. `GET /_bitacora` vuelve desde esas mismas cajas. El respaldo está abajo, y esas dos flechas no lo tocan. En el código, el primario manda la línea al canal del respaldo, y el respaldo pide la bitácora al primario. Quien mira solo el dibujo no ve ese camino.

El directorio y el DNS tampoco están. El 26 dic cada nodo puede latir en un directorio, y el lector puede preguntar `cdn.ejemplo.com`. El diseño nativo los nombra. El diagrama, no.

Por eso F2-S10 sigue abierta. El dibujo final, después del código de la exposición y antes de la demostración, es FIN-S01.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S10: el diagrama nativo queda revisado, con dos observaciones».

## El diagrama y el informe finales muestran el sistema de después del 1 de enero

El 1 de enero se entrega el sistema que ya está construido, con su diagrama y su informe. Después viene la exposición: pantallas, red de demostración, y operar a mano lo que ya está.

La defensa razona sobre ese sistema final. Si el diagrama y el informe se quedan en lo del 1, no muestran las pantallas ni esa red. Por eso, cuando la exposición ya está hecha, EXP-S06 actualiza `docs/fase2/diagrama.md` y EXP-J05 actualiza el informe de arquitectura y `docs/informe.md`. Esas dos casillas no entran en la entrega del 1.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «El diagrama y el informe finales quedan con el sistema de después del 1 de enero». Esa colocación cambió el mismo día: ver la nota siguiente.

## El diagrama y el informe finales van antes de la exposición

El 1 de enero se entrega el proyecto con el informe. Esa entrega no espera a las pantallas.

Cuando esa entrega ya está preparada, el diagrama y el informe finales muestran el sistema entregado: origen, bordes, clientes, respaldo, directorio y DNS. Las flechas de réplica llegan al respaldo. Eso es FIN-S01 y FIN-J01.

La exposición empieza después. Las pantallas y la red de demostración no entran en esos dos documentos.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «El diagrama y el informe finales van antes de la exposición». Ese contenido cambió el mismo día: ver la nota siguiente.

## El informe final incluye el código de la exposición

El 1 de enero se entrega el proyecto con el informe de ese día. Después se escribe el código de la exposición: pantallas, lecturas, logs, alta de un borde, armar la intermedia.

El informe final no se queda en lo del 1. Cuenta el DNS y el directorio, la intermedia, la réplica del origen, el proceso para modificar la arquitectura y ese código nuevo. El diagrama final dibuja lo mismo.

Eso se escribe cuando el código de la exposición ya está, y antes de la demostración. Así el informe habla de piezas que ya existen.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «El informe final incluye el código de la exposición». Ese orden cambió el 1 ene: ver la nota siguiente.

## El código de la exposición se termina antes de la fase 3

El código de la exposición se escribe después de la fase 2. Pantallas, lecturas, logs, alta de un borde, armar la intermedia, red de demostración.

La fase 3 empieza cuando ese código ya está. La campaña, la comparación y el informe miden y cuentan ese sistema, con esas piezas. Las ocho fichas de fallo siguen. El diagrama y el informe finales van después de la fase 3, y antes de la demostración.

Ese bloque incluye también las pruebas manuales. Ver «Las pruebas manuales de la exposición se hacen a mano para enseñar el funcionamiento».

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «El código de la exposición se termina antes de la fase 3».

## El protocolo nativo tiene que nombrar cada conversación

F2-S12 pide decir, sin Ray, quién habla con quién y qué campos viajan. La sección 1 de `docs/fase2/diseno-nativo.md` es esa lista.

El texto del 21 dic ya separa las dos puertas. El lector y quien publica entran por `net/http`. El borde, la intermedia, el origen y el respaldo hablan por el canal: un intento, un plazo, sin reintento. Un `GET` del lector lleva `X-Pedido-Id`. Un `GET` hacia arriba lleva esa misma cabecera, y `X-Version-Local` solo si revalida. Un `PUT` sube la versión, avisa y replica. El aviso es `POST /_invalidar`. La réplica es `POST /_replica`. La bitácora es `GET /_bitacora`. El 28 dic se sumaron el latido, `GET /_nodos`, la pregunta DNS y `GET /indice.txt`.

Hay conversaciones que el código sí hace y esa lista no nombra. Si el primario calla, el nodo pegado al origen manda el mismo `GET` al respaldo. La fila del `GET` hacia arriba dice «la intermedia o el origen», y el respaldo no entra. Después de pedir la bitácora, el respaldo baja cada archivo con `GET /<recurso>` al primario: la bitácora no lleva bytes. Esa fila tampoco está. La regla del JSON se quedó en el 21 dic: `/_bitacora` ya no es la única respuesta en JSON, porque el latido y `GET /_nodos` contestan la foto. Las rutas internas citadas omiten `/_latido` y `/_nodos`.

Por eso F2-S12 sigue abierta. Quien escribió la sección decide si añade esas filas y corrige esas dos reglas.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S12: el protocolo nativo queda revisado, con cuatro observaciones». El 31 dic, más tarde, Samy añadió esas filas y corrigió esas dos reglas. El 1 ene Rubén las re-revisó: «El protocolo nativo queda cerrado».

## El protocolo nativo queda cerrado

El 1 ene volví a leer la sección 1. El código no se tocó. Si el primario calla, el nodo pegado al origen manda el mismo `GET` al respaldo. Después de pedir la bitácora, el respaldo baja cada archivo con `GET /<recurso>` al primario: la bitácora no lleva bytes. El latido y `GET /_nodos` contestan JSON, igual que `/_bitacora`. Las rutas internas son cinco: `/_invalidar`, `/_replica`, `/_bitacora`, `/_latido` y `/_nodos`. Cada una vive en el canal que la atiende.

También están las tres notas del 31 dic. Si la intermedia no tiene nada que entregar, contesta `503` con `rechaza`. Si el `PUT` no puede guardar `.estado.json`, quien publicó recibe `500` y el aviso sale igual. Un aviso con `X-Version` ilegible responde `400` y no se aplica.

Quedan notas que no reabren la casilla. La réplica puede responder `400`, `403` o `500` por otras causas. La bitácora pide `X-Desde`. El `404` de la intermedia no lleva la versión del borrado. El DNS acepta también una pregunta de tipo cualquiera.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «F2-S12: las cuatro observaciones del protocolo quedan cerradas». Lo que se leyó está en `docs/fase2/codigo.md`, «Re-revisión del 1 ene: F2-S12».

## La lista y el `pedido_id` tienen que seguir al nodo que de verdad habla

F2-S13 pide decir qué es un recurso, cómo se sigue un pedido, y quién está en la lista al arrancar. La sección 2 de `docs/fase2/diseno-nativo.md` es esa respuesta.

El texto del 21 dic ya deja tres cosas claras. Un recurso es su nombre en `contenido/`. La versión es un entero del primario, guardado en `.estado.json`. El `pedido_id` son seis dígitos hexadecimales: lo crea el cliente, o el borde si el navegador no lo manda, y `grep "pedido=<id>"` enseña el recorrido. Sin directorio, todos leen el mismo JSON, las direcciones son IP literales, y un borde caído no sale de la lista: lo decide cada llamada.

El 26 dic se sumó el directorio. Solo esas direcciones se conocen de antemano. El latido, la concesión de 6 s y el DNS para el lector coinciden con el código.

Hay tres cosas que el código sí hace y esa sección no nombra. Si el primario calla, el `GET` al respaldo lleva el mismo `pedido_id`. La puesta al día también: `GET /_bitacora` y el `GET` de cada archivo. El párrafo estático dice que añadir un borde es editar el JSON; con directorio, un borde nuevo se anuncia él mismo. El cliente, con directorio, consulta `GET /_nodos` y no late; con `-dns` pregunta el nombre y no mira esa lista.

Por eso F2-S13 sigue abierta. Quien escribió la sección decide si completa el recorrido, el alta de un borde y el papel del cliente.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S13: la identidad, el `pedido_id` y la lista quedan revisados, con tres observaciones». El 31 dic, más tarde, Samy completó ese recorrido, el alta de un borde y el papel del cliente. El 1 ene Rubén las re-revisó: «La lista y el `pedido_id` quedan cerrados».

## La lista y el `pedido_id` quedan cerrados

El 1 ene volví a leer la sección 2. El código no se tocó. Si el primario calla, el `GET` al respaldo lleva el mismo `pedido_id`. Si una línea llega al respaldo con hueco, `GET /_bitacora` y cada `GET /<recurso>` de esa puesta al día llevan el `pedido_id` de la publicación. La del arranque lleva la palabra `arranque`. El latido y la consulta al directorio no llevan `pedido_id`.

Sin `directorios`, añadir un borde es editar el JSON y reiniciar. Con `directorios`, un borde que no está en ningún JSON arranca con `-nombre`, `-direccion` y `-canal`, se anuncia, y los demás lo ven en su siguiente latido. El cliente no se anuncia: `cmd/cliente` consulta `GET /_nodos` cada 2 s. Con `-dns` pregunta el nombre de la CDN y no mira esa lista.

Quedan notas que no reabren la casilla. Quien publica sin `X-Pedido-Id` recibe uno del origen. `cmd/directorio` lee por defecto `fase2/config.directorio.json`. Un cambio de hash en disco sube la versión y no manda aviso: es el límite de F2-S06. La frase «el respaldo copia la suya (sección 3)» apunta a la réplica de la sección 1.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «F2-S13: las tres observaciones de la identidad y la lista quedan cerradas». Lo que se leyó está en `docs/fase2/codigo.md`, «Re-revisión del 1 ene: F2-S13».

## Reintentar no es siempre cambiar de destino

F2-S14 pide decir qué se puede reintentar y cómo se reconoce un duplicado. La sección 3 de `docs/fase2/diseno-nativo.md` es esa respuesta.

El texto del 21 dic ya deja lo principal. El transporte no reintenta. El cliente, si un borde calla o responde `rechaza`, manda el mismo `pedido_id` al siguiente. El nodo pegado al origen prueba el respaldo una vez. El borde no espera otra vez a `siguiente`: aplica `STALE_LIMIT`. Un aviso y una línea de réplica salen una vez. Repetir un `PUT` sube la versión. En la réplica, `seq` dice si la línea ya se aplicó. En un pedido, el `pedido_id` se ve en el historial; ningún nodo lo guarda para rechazar el repetido.

Hay tres cosas que el código sí hace y esa sección no deja claras. El latido siguiente va al mismo directorio: no es un reintento de este, y tampoco cambia de destino. La puesta al día, si falla, vuelve a pedir al mismo primario. `file_doesnt_exist` cierra el pedido: el cliente no prueba otro borde. Con `-dns`, si un servidor calla, se pregunta al siguiente.

Por eso F2-S14 sigue abierta. Quien escribió la sección decide si acota la regla del destino, nombra el `404` final y suma el DNS.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S14: reintentos y duplicados quedan revisados, con tres observaciones». El 31 dic, más tarde, Samy acotó esa regla, nombró el `404` final y sumó el DNS. El 1 ene Rubén las re-revisó: «Reintentos y duplicados quedan cerrados».

## Reintentos y duplicados quedan cerrados

El 1 ene volví a leer la sección 3. El código no se tocó. «Siempre cambia de destino» vale dentro de un pedido: el cliente prueba otro borde, y el nodo pegado al origen prueba el respaldo. El latido siguiente va a los mismos directorios: es una ronda nueva, no el mensaje anterior otra vez. La puesta al día, si falla, vuelve a pedir al mismo primario, porque no hay otro destino con la cola. `file_doesnt_exist` cierra el pedido: el borde contestó que el archivo no está, y el cliente no prueba otro. Con `-dns`, si un directorio calla, contesta con error o no da ninguna IP, se pregunta al siguiente; si ninguno da una IP, el resultado es `rechaza`.

El resto de la sección sigue coincidiendo con el código. El transporte no reintenta. Un `rechaza` de un borde no es final. Un `404` del primario no se prueba en el respaldo. El borde no espera otra vez a `siguiente`. Un aviso y una línea de réplica salen una vez. Repetir un `PUT` sube la versión. En la réplica, `seq` dice si la línea ya se aplicó. En un pedido, el `pedido_id` se ve en el historial; ningún nodo lo guarda para rechazar el repetido.

Quedan notas que no reabren la casilla. El cliente usa un `http.Transport` propio con `DisableKeepAlives`. `DELETE` repetido da `404` si el primero ya borró. Si el primario contesta un estado que no es `200`, `304` ni `404`, el nodo pegado al origen también prueba el respaldo; la sección 1 ya dice «si el primario no contestó».

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «F2-S14: las tres observaciones de reintentos y duplicados quedan cerradas». Lo que se leyó está en `docs/fase2/codigo.md`, «Re-revisión del 1 ene: F2-S14».

## El aviso perdido y la confianza tienen que nombrar el directorio

F2-S15 pide decir qué pasa si la invalidación no llega, qué pasa si un nodo vuelve, y qué se puede creer con el canal en claro. La sección 4 de `docs/fase2/diseno-nativo.md` es esa respuesta.

El texto del 21 dic ya deja lo principal. El aviso sale una vez. Si el borde no está, el origen anota `nodo_caido`. Si no contesta a tiempo, `timeout`. Si contesta `202`, el borde anota `invalidacion_perdida`. Mientras la copia siga fresca, ese borde puede servir la versión vieja como `hit`, como mucho 33 s. Sin volumen, al volver arranca vacío. Con volumen, carga el mapa, recalcula el hash y pregunta a `siguiente` antes de atender. El primario recorre su carpeta. El respaldo pide la cola. Nadie firma los mensajes: quien alcance el primario puede publicar, y un aviso falso marca copias.

Hay cuatro cosas que el código sí hace y esa sección no nombra. Un aviso ilegible, o con `400`, deja `nodo_caido` con causa. Con directorio, un borde que no late deja de recibir avisos, y al volver se anuncia. Cualquiera puede anunciarse en el directorio, y el DNS va en claro. Si el primario calla al reconciliar el volumen, se prueba el respaldo.

Por eso F2-S15 sigue abierta. Quien escribió la sección decide si suma esas huellas, el directorio y el respaldo en la reconciliación.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S15: aviso perdido, vuelta y confianza quedan revisados, con cuatro observaciones». El 31 dic, más tarde, Samy sumó esas huellas, el directorio, el respaldo en la reconciliación y la confianza del latido y del DNS. El 1 ene Rubén las re-revisó: «El aviso perdido, la vuelta y la confianza quedan cerrados».

## El aviso perdido, la vuelta y la confianza quedan cerrados

El 1 ene volví a leer la sección 4. El código no se tocó. Si el aviso vuelve ilegible, o con un estado que no es `200` ni `202`, el origen anota `nodo_caido` con `causa=mensaje_ilegible` o `causa=estado_<código>`. Un `400` es un aviso con `X-Version` ilegible: el borde no lo aplica. Con `directorios`, el origen avisa a los bordes vivos. Un borde que no llega a ningún directorio sale de la lista a los 6 s y deja de recibir avisos. Un borde nuevo entra en el siguiente latido del origen, hasta 2 s después de anunciarse. En los dos casos la cota es la misma: 33 s como `hit`, y después revalida. El borde que vuelve, con o sin volumen, se anuncia: primero consulta, reconcilia si tiene volumen, abre el canal y solo entonces late. Con volumen, si este nodo está pegado al origen y el primario calla en la reconciliación, se prueba el respaldo una vez; si el respaldo trae una versión menor, la copia se queda. La confianza nombra el directorio y el DNS: cualquiera puede anunciarse, anunciarse como primario con una encarnación mayor hace que los bordes bajen de ahí, y la pregunta DNS va en claro.

El resto de la sección sigue coincidiendo con el código. El aviso sale una vez. Las otras tres huellas son `nodo_caido`, `timeout` y `202` con `invalidacion_perdida`. El origen anota lo que volvió por el socket. Sin volumen el borde arranca vacío. Con volumen carga el mapa, recalcula el hash y reconcilia antes de atender. El primario recorre la carpeta. El respaldo pide la cola. Quien alcance el primario puede publicar. Un aviso falso marca copias y no hace servir contenido falso. El hash de la réplica detecta un cuerpo corrupto y no uno forjado.

Quedan notas que no reabren la casilla. La lista del origen puede tardar un latido más, hasta 2 s, después de que el directorio retire a un borde. Si ningún directorio contesta, vale la última lista. La reconciliación también tira una copia si la versión coincide y el hash no.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «F2-S15: las cuatro observaciones del aviso perdido, la vuelta y la confianza quedan cerradas». Lo que se leyó está en `docs/fase2/codigo.md`, «Re-revisión del 1 ene: F2-S15».

## El lector de la simulación abre el nombre, como un navegador

F2-S19 pide el DNS de `cdn.ejemplo.com`. Un usuario en internet abre esa URL en el navegador. No instala el cliente del proyecto, no lee `GET /_nodos` y no elige un borde. El sistema le da las IP; el navegador conecta.

El DNS de este proyecto hace lo de un DNS de caché: todas las IP vivas, primero las de la red de quien pregunta, TTL corto, y no reenvía el archivo. En la corrida del 31 dic Chromium de la ciudad A mostró `apunte.txt` e `indice.txt`. Al parar el borde de esa ciudad, Chromium recibió el mismo archivo por la otra IP, sin volver a preguntar al DNS. `wget`, que solo prueba la primera, falló en ese momento.

`cliente -dns` y `cmd/demo` sirvieron para probar el DNS con procesos. Los dos llevan código nuestro: el resolutor y el selector. Un navegador no lo lleva. Por eso la simulación final, el informe y la demostración usan el camino del navegador, y las piezas opcionales ya probadas (DNS, directorio, lista, respaldo, intermedia, volumen, dos ciudades) se quedan encendidas hasta entonces.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S19: el DNS, el directorio, `indice.txt` y la demo quedan revisados, con tres observaciones».

## El DNS de la CDN queda cerrado

El 1 ene volví a mirar las tres cosas que el 31 dejé abiertas. El código no se tocó. El directorio sigue contestando el nombre `cdn.ejemplo.com` con las IP de los bordes que están latiendo. Primero va la de la misma red. El archivo no viaja por esa respuesta.

`cliente -dns` y la demo siguen siendo para probar. Los dos preguntan el nombre con código nuestro y eligen un borde. Un usuario no lleva ese código: abre el nombre en el navegador, y el navegador conecta. Eso ya se vio el 31 con Chromium. Hoy corrí otra vez las pruebas del DNS, y pasan.

La casilla, arriba, sigue diciendo «una sola IP» y «la lista de F2-J12». Al lado dice, desde el 26, que en realidad van todas las IP de los bordes vivos. Esa nota es la que vale. El mapa ya no llama a esto «DNS mínimo».

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «F2-S19: las tres observaciones del DNS quedan cerradas». La corrida está en `docs/fase2/codigo.md`, «Re-revisión del 1 ene: F2-S19».

## Agregar y quitar una ciudad, si no complica de más

Hoy la red de dos ciudades tiene dos `/24`: cada uno es una ciudad, con su borde. El DNS mira ese prefijo. El directorio ya deja entrar un borde nuevo que late, sin editar la lista de los demás.

Cuando se armen las pruebas opcionales y las pruebas a mano, el tablero pide una más: agregar una ciudad y después quitarla. Agregar es levantar un `/24` nuevo, su borde y un lector que abre el nombre de la CDN. Quitar es parar esos nodos y ver que el DNS deja de dar ese borde. El lector de otra ciudad sigue pidiendo.

Si eso se puede hacer con un `docker run` más y no complica la receta, entra en EXP-J05. Si no, se deja escrito por qué.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «Prueba de agregar y quitar ciudades, si no complica de más». El 1 ene esa prueba deja de ser opcional: ver «Las pruebas manuales de la exposición se hacen a mano para enseñar el funcionamiento».

## Las pruebas manuales de la exposición se hacen a mano para enseñar el funcionamiento

El código de la exposición no se queda en las pantallas. Hay que operar la red a mano y enseñar lo que ya se probó.

Se agrega y se quita una ciudad. Se agrega y se quita un nodo. Se apaga el origen y se vuelve a levantar. Se apaga la réplica y se vuelve a levantar. Se modifica el origen y se mira la réplica. Encima van los casos que ya estaban en las pruebas: publicar y pedir por el nombre de la CDN, las dos ciudades, un borde caído, TTL, LRU, `STALE_LIMIT`, volumen, intermedia, varios pedidos a la vez y un archivo grande.

Cada corrida deja `logs/`. El lector abre `http://cdn.ejemplo.com/<recurso>`. Con el primario apagado, el respaldo sigue sin publicar: `PUT` y `DELETE` dan `403`, y la lectura sí puede salir de la réplica.

Esas casillas son EXP-J05–J15. El bloque del código de la exposición no cierra sin ellas.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «Las pruebas manuales de la exposición son obligatorias».

## El navegador abre el nombre de la CDN

F2-S05 era el navegador contra un borde fijo: `http://127.0.0.1:8001/apunte.txt`. F2-S20 es el otro camino. El usuario escribe `http://cdn.ejemplo.com/apunte-2.txt`. No escribe la IP del borde. No instala `cmd/cliente`.

El navegador pregunta el nombre. El DNS ya contestó las IP. El navegador conecta a una de ellas, en el puerto 80, y pide `/apunte-2.txt`. En la barra sigue el nombre. La primera vez el borde no tiene copia: `miss`, pregunta al origen y guarda. Al recargar, la copia sigue fresca: `hit`. El origen no ve ese segundo pedido.

En la corrida del 31 dic Chromium de la ciudad A abrió el nombre, mostró el archivo y conectó a `172.28.1.21`. Chromium de la ciudad B hizo lo mismo y conectó a `172.28.2.22`. En los dos, el `hit` quedó en el borde y no en el origen. `indice.txt` se abre igual.

`cliente -dns` no sustituye esta casilla: un usuario no lleva ese programa. El navegador de la máquina, fuera de Docker, sigue resolviendo con el sistema. En Docker, `--dns` apunta al directorio.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S20: el navegador abre el nombre de la CDN y el hit no llega al origen». La corrida está en `docs/fase2/codigo.md`, «Revisión del 31 dic: F2-S20».

## Varios bordes piden a la vez, y cada uno recibe el suyo

F2-S21 pide que el origen atienda varios `GET` juntos. Un borde pide `f0.txt` y otro pide `f1.txt`. Cada uno tiene que recibir el suyo. Si los dos piden `comun.txt`, los dos reciben `comun.txt`. Nadie se queda esperando a que el otro termine de leer. Cada pedido deja su `pedido_id` en el historial, junto al nombre que pidió.

El cerrojo cubre la tabla y la lectura del disco. Se suelta antes de mandar el cuerpo. Así un archivo grande no frena a los demás.

La prueba del 6 dic lanza 3×20 pedidos de archivos distintos. El 21 dic eso ya pasaba, y faltaban cuatro cosas: el mismo nombre a la vez, mirar cada `pedido_id`, entrar por el canal, y n = 2, 3 y 4 con m = 4. `TestCanalVariosBordesRespuestaRevalidacionYMismoNombre` cubre esas cuatro. Los «bordes» de esa prueba son goroutines. Los bordes de verdad, en procesos separados, son F2-J13.

La decisión está en `docs/fase2/decisiones.md`, entrada del 31 dic «F2-S21: las cuatro observaciones de los pedidos simultáneos quedan cerradas». La corrida está en `docs/fase2/codigo.md`, «Corrida del 31 dic: F2-S21, varios bordes a la vez».

## El respaldo es el mismo programa, y no publica

F2-S22 pide el origen de respaldo. No es otro programa: es `cmd/origen -rol respaldo`. El primario sigue en `8000` y `8100`. El respaldo escucha en `8010` y `8110`, y escribe en `contenido-respaldo`. Las dos carpetas no se mezclan.

Quien publica habla con el primario. Si alguien hace `PUT` o `DELETE` al respaldo, la respuesta es `403`. Da igual que el primario esté vivo o caído: hay un solo escritor.

`fase2/config.json` no nombra al respaldo. Sirve para las corridas planas. El JSON con respaldo es `fase2/config.respaldo.json`. `-rol respaldo` con el JSON plano no arranca.

En Docker hay dos recetas. `config.docker.json` es la plana de F2-R15: origen, respaldo y tres bordes. `config.docker.ciudades.json` es la de las dos ciudades. Las dos nombran el respaldo en `172.28.0.11`. `config.json` local sigue sin nombrarlo: esas corridas no levantan ese proceso.

Hasta el 31 dic el JSON plano no nombraba al respaldo. El 1 ene se llenó, y la receta suma el `docker run` de ese rol. Si el JSON nombra la IP y el contenedor no está, cada publicación espera el plazo y anota `sin_respuesta`.

La decisión del 31 dic está en `docs/fase2/decisiones.md`, entrada «F2-S22: el rol del respaldo queda confirmado, con Docker plano sin respaldo». La del 1 ene es «config.docker.json nombra el respaldo». Las corridas están en `docs/fase2/codigo.md`, «Corrida del 31 dic: F2-S22, rol del respaldo» y «Corrida del 1 ene: config.docker.json nombra el respaldo (F2-S22)».

## Quien publica entrega la línea al respaldo

F2-S23 pide que, después de un `PUT` o un `DELETE`, el primario le pase al respaldo la línea nueva. No es una carpeta compartida: cada proceso escribe la suya. El primario manda `POST /_replica/<recurso>` al canal del respaldo, un intento, con el plazo, a la vez que el aviso a los bordes. Viajan el número de línea, el nombre, la versión, el hash, si se borró, y el cuerpo. El cuerpo viaja siempre, salvo cuando el archivo se borró: entonces solo viaja la marca.

La respuesta de quien publicó lleva `X-Respaldo`. `aplicado` quiere decir que el respaldo guardó esa línea. `duplicado` quiere decir que ya la tenía. `hueco` quiere decir que le faltaba alguna anterior: el respaldo pide entonces la cola. `sin_respuesta` quiere decir que el respaldo no contestó. `sin_respaldo` quiere decir que este proceso no tiene a quién mandarle la línea. Si el respaldo no contesta, la publicación igual responde: el archivo ya está en el primario, y la línea espera en la bitácora.

El respaldo aplica solo la línea siguiente a la última que ya tenía. Por eso no vuelve a numerar desde 1: guarda la versión que le llegó. Su `GET` es el mismo contrato que el del primario: `200` con `X-Version`, `304` sin cuerpo si `X-Version-Local` coincide, `404` si no existe. Un nombre que nunca existió no lleva `X-Version`. Un nombre que se borró sí la lleva, con la versión del borrado.

`fase2/config.json` no nombra al respaldo. El JSON de la entrega con respaldo es `fase2/config.respaldo.json`. La corrida del 1 ene usó esas direcciones: el `PUT` de `s23.txt` dejó `X-Respaldo: aplicado`, el respaldo sirvió el archivo, el `304` llevó `X-Misma: si`, y con el respaldo apagado la publicación respondió `sin_respuesta`.

La decisión del 1 ene está en `docs/fase2/decisiones.md`, entrada «F2-S23: la línea nueva llega al respaldo». La corrida está en `docs/fase2/codigo.md`, «Corrida del 1 ene: F2-S23, la línea llega al respaldo».

## La versión y la bitácora sobreviven al proceso

F2-S24 pide que un reinicio no borre lo que el origen ya sabía. Cada archivo tiene un número de versión, un hash y una marca de si existe. Cada cambio deja una línea: número de línea, nombre, versión, hash y si se borró. Eso se escribe en `<contenido>/.estado.json`. Se escribe un archivo temporal y se renombra encima, así un corte a mitad deja el archivo anterior.

Al arrancar, el origen lee ese archivo. El primario recorre además la carpeta: un archivo nuevo entra con versión 1, uno que cambió con el proceso caído sube la versión, y uno que desapareció queda borrado. Si el JSON está roto, el proceso no arranca. Si se borra `.estado.json` a mano, el origen vuelve a numerar desde 1.

El respaldo guarda el mismo archivo en su carpeta. Su número de línea es `aplicado_hasta`: la última línea del primario que ya aplicó. Al arrancar pide al primario las líneas posteriores, un intento. Si el primario no contesta, atiende con lo que ya tenía. Un archivo que nadie tocó no viaja en esa puesta al día.

La corrida del 1 ene lo mostró con procesos reales. Tras reiniciar el primario, `s24.txt` siguió en versión 2. Un cambio a mano con el proceso caído subió a versión 4. El respaldo, al volver, pidió desde 11 y llegó a 16. Un segundo reinicio del respaldo pidió desde 16 y no bajó ningún archivo.

Hay un hueco que la revisión dejó abierto. El escaneo del primario deja la línea y no se la manda al respaldo. En la corrida, el respaldo vivo siguió sirviendo la versión 3 hasta el `PUT` siguiente: ese `PUT` vio un hueco, el respaldo pidió la cola y entonces sí tuvo la versión 4. El texto de la casilla todavía habla de pedir la cola antes de publicar, de igualar un cursor atrasado con la tabla de nombres, y de que el respaldo publique si el primario está caído. Desde el 21 dic el respaldo no publica, y en esta entrega la bitácora no se recorta.

La revisión del 1 ene está en `docs/fase2/decisiones.md`, entrada «F2-S24: revisión de la bitácora que sobrevive al proceso». La corrida está en `docs/fase2/codigo.md`, «Corrida del 1 ene: F2-S24, la bitácora sobrevive al proceso».

## Las filas de Samy tienen que nombrar el directorio y el DNS

F2-S11 pide revisar las filas de Samy de la tabla nativa. Esa tabla dice, para cada cosa que en la fase 1 hacía Ray, qué se eligió en Go y qué se pierde. La tabla vigente es la del 26 dic. El borrador del 21 dic se queda.

Tres filas coinciden con el código de hoy. La versión del origen vive en `.estado.json`. Varios pedidos entran a la vez, con un cerrojo que se suelta antes de mandar el archivo. El historial lo escribe `registro.Registrar` en el `.log` del nodo y en la consola.

Las demás filas describen el sistema del 21 dic. Entonces cada nodo leía una lista fija de direcciones. Desde el 26 dic hay un directorio: cada nodo late, un borde nuevo se anuncia sin estar en el JSON, y el DNS da las IP de los bordes vivos. El aviso, con jerarquía, va solo a la intermedia. F2-J15, la decisión del respaldo, se cerró el 21 dic; la fila todavía dice que está abierta. El reintento del cliente cambia de borde; el latido y la puesta al día vuelven al mismo destino.

Esta revisión no reescribe la tabla. Quien implementó las filas decide si las actualiza. F2-J14, las seis decisiones que el README dejó abiertas, se lee aparte: las filas no la sustituyen.

La revisión del 1 ene está en `docs/fase2/decisiones.md`, entrada «F2-S11: revisión de las filas de Samy de la tabla nativa». Lo que se leyó está en `docs/fase2/codigo.md`, «Revisión del 1 ene: F2-S11».

## El disclosure de la fase 2 nombra las dos herramientas

F2-S16 pide dejar por escrito, en el formato de la metodología, que se usó un asistente. El archivo es `ai_use.md`. No pide transcripciones. La responsabilidad por la corrección es de ustedes.

El bloque de la fase 1 ya nombra Claude Code y Cursor. El de la fase 2, hasta el 28 dic, nombraba solo Claude Code y dejaba escrito que Rubén añadía su parte. El 1 ene se añadió Cursor, las actividades del transporte, el borde, Docker, el arranque y las revisiones de las casillas de Samy, y la verificación de las corridas en Docker con Chromium.

Las reglas de la caché las decidieron ustedes. El asistente escribió código y texto a partir de esas decisiones. En tiempo de ejecución no decide el hit, el miss, el TTL ni `STALE_LIMIT`.

La revisión del 1 ene está en `docs/fase2/decisiones.md`, entrada «F2-S16: el disclosure de la fase 2 nombra las dos herramientas». Lo que se leyó está en `docs/fase2/codigo.md`, «Revisión del 1 ene: F2-S16».

## Las dos ciudades: cada una habla con su borde, y si ese borde cae habla con el otro

F2-J09 es la corrida de dos ciudades. Hay dos bordes, un origen, el DNS y un navegador en cada ciudad. Cada nodo es un `docker run`. Nadie usa compose. El lector escribe `http://cdn.ejemplo.com/apunte.txt`. No escribe la IP del borde.

Las dos ciudades no son dos redes de Docker aisladas. Son dos `/24` de la misma red: `172.28.1.0/24` y `172.28.2.0/24`. El DNS mira ese prefijo. La ciudad A recibe primero `172.28.1.21`. La ciudad B recibe primero `172.28.2.22`. Las dos reciben también la otra IP, como un DNS de caché.

En la corrida del 1 ene Chromium de A mostró el archivo y conectó a su borde. El primer pedido fue `miss`; al recargar, `hit`, y el origen no vio ese segundo pedido. Chromium de B hizo lo mismo con su borde. Al parar el borde de A, Chromium de A recibió el archivo del otro borde. Unos segundos después el DNS de A ya no nombraba el borde parado: solo daba `172.28.2.22`. El pedido de A se resolvió ahí. La ciudad B siguió pidiendo.

El origen de esta corrida es el primario. El respaldo puede estar levantado: mientras el primario contesta, el lector no le pide nada.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «F2-J09: las dos ciudades, el hit y el borde apagado quedan revisados». La corrida está en `docs/fase2/codigo.md`, «Revisión del 1 ene: F2-J09».

## Las seis decisiones abiertas, y el `hit` que no va al frente

F2-J14 pide que las seis decisiones que el README dejó abiertas se puedan leer en un solo sitio. La entrada del 28 dic las nombra: selección, expulsión, `STALE_LIMIT`, «el origen no responde», invalidación perdida y lista estática. Las filas de la tabla nativa no la sustituyen.

Cinco se pueden explicar con el código de hoy. El cliente prueba los bordes en el orden de la lista, de los vivos o de las IP del DNS. El que no responde queda al final 10 s y no se descarta. `STALE_LIMIT` es 60 s desde el vencimiento. El origen no responde cuando nadie de arriba contestó: ni el primario ni el respaldo, o la intermedia si el borde está detrás. Un mensaje ilegible no entra en esa regla. La invalidación perdida se simula con `-perder-avisos`. Sin directorio, la lista de N bordes es el JSON: la red de la entrega la armamos nosotros.

La de expulsión dice que un `hit` mueve la copia al frente. En este código el frente es la menos usada: de ahí sale la que se expulsa. Un `hit` y un `guarda` pasan la copia al final, que es la más usada. La entrada del 10 dic ya lo dice así.

Por eso F2-J14 sigue abierta. Quien escribió la entrada del 28 dic decide si corrige esa frase.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «F2-J14: revisión de las seis decisiones abiertas». Lo que se leyó está en `docs/fase2/codigo.md`, «Revisión del 1 ene: F2-J14».

## La corrida del respaldo: la cola al volver, y la lectura si el primario calla

F2-J16 es la corrida del respaldo. Hay un primario y un respaldo, el mismo programa, dos `docker run` con rol distinto. Nadie usa compose. Desde el 21 dic hay un solo escritor: el respaldo no publica, ni con el primario vivo ni caído.

La corrida simétrica apaga el respaldo. En el primario se crea un archivo, se modifica otro, se borra un tercero y un cuarto no se toca. Cada `PUT` o `DELETE` responde igual: la línea queda, y el log dice `sin_respuesta`. Un alta o una baja mueve también `indice.txt`, así que la cola tiene cinco líneas y no tres. Al levantar el respaldo pide esa cola desde `aplicado_hasta`. Solo viajan los archivos que cambiaron. El cuarto no viaja. Un `GET` al HTTP del respaldo devuelve el alta, la versión modificada y `404` en el borrado.

Después se apaga el primario. Un borde sin copia pide el archivo. El historial del borde muestra el fallo del primario (`timeout` en Docker, porque el contenedor parado deja de tener IP). El historial del respaldo muestra `responde`. El borde guarda y entrega. El pedido siguiente es `hit`. Otro archivo, dentro de la ventana de 2 s, anota `primario_apartado` y no vuelve a esperar al primario. Un `PUT` al respaldo da `403`.

En la corrida del 1 ene eso se vio en Docker, con `config.docker.json` y las IP de `p20`. F2-J09 no cambia: sigue siendo un origen, dos bordes, el DNS y dos clientes.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «F2-J16: la corrida del respaldo queda revisada». La corrida está en `docs/fase2/codigo.md`, «Revisión del 1 ene: F2-J16».

## El código de Samy: la línea del tablero está, y faltan cabeceras y algunas decisiones

F2-R13 pide recorrer el código de Samy y señalar comentarios o decisiones que faltan. Es el mismo trabajo que Samy hizo el 28 dic sobre el código de Rubén (F2-S17).

Cada función pública de origen, protocolo, cliente, registro, configuración, directorio, DNS, miembros y demo dice qué entra, qué sale y qué hace si el otro nodo no contesta. Eso ya está.

Faltan cabeceras. El servidor y el resolutor del DNS no dicen lo que no hacen. Cuatro archivos de prueba no tienen cabecera.

Hay decisiones que el código ya tomó y que no tienen entrada propia. El origen rechaza un nombre vacío, con `/` o que empiece por punto, y lo mira antes que el método. Un `PUT` escribe el archivo encima; `.estado.json` usa temporal y `rename`; ninguno de los dos espera al disco con `fsync`. El cliente apaga el keep-alive y el retraso de Happy Eyeballs. Si `Pedir` no puede leer la respuesta, el error no es el mismo que un `timeout`. El identificador de un pedido ignora si el azar falló. El DNS atiende una pregunta detrás de otra.

La casilla pide señalarlas. Completar el comentario o la entrada lo hace quien escribió el archivo.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «F2-R13: comentarios y decisiones que faltan en el código de Samy». Lo que se leyó está en `docs/fase2/codigo.md`, «Revisión del 1 ene: F2-R13».

## El checklist de la fase 2: lo que se puede comprobar solo, y las ocho respuestas

F2-J08 pide un checklist juntos. Una parte se puede comprobar en el repositorio y en una corrida. La otra pide leer los dos, en la misma sentada, las ocho respuestas de `docs/fase2/diseno-nativo.md`.

Lo que se comprobó el 1 ene: `cifrado` sigue en `false` en los cinco JSON, y la configuración no arranca con `true`. El programa nativo no importa Ray: Ray se queda en la fase 1. El lector pide a un borde. El borde, si hace falta, pide a `siguiente`. No hay un proxy ni una caché de biblioteca. La página de `fase1/interfaz.py` no entra en esta fase. La corrida de F2-J13 volvió a pasar: tres bordes pidieron a la vez, cada uno su archivo, y dos clientes del mismo borde recibieron cada uno el suyo.

Las ocho respuestas ya tienen casilla cerrada. El protocolo dice quién habla con quién. Un recurso es su nombre y el `pedido_id` recorre el pedido. El transporte no reintenta. El aviso sale una vez. El primario es dueño de la versión. Una lectura está completa cuando el lector recibió el resultado. Si el origen calla, entra `STALE_LIMIT`. Un nodo que no contesta deja `timeout` o `nodo_caido`.

Falta leerlas juntos. Hasta entonces la casilla sigue abierta.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «F2-J08: el checklist, del lado de Rubén». Lo que se leyó y se corrió está en `docs/fase2/codigo.md`, «Revisión del 1 ene: F2-J08».

## Tres orígenes: quién escribe cuando muere el que escribía

El curso pide que la red siga sirviendo y se recupere cuando fallan dos componentes cualesquiera a la vez. Con un primario y un respaldo eso no alcanzaba. Si caían los dos no quedaba origen. Y aunque cayera solo el primario, nadie podía publicar, porque el respaldo no publica.

Ahora el JSON puede traer una lista `origenes`. Son tres procesos del mismo programa. Se arrancan con `cmd/origen -nombre origen-1`, `origen-2` y `origen-3`, cada uno con su carpeta.

Sigue habiendo un solo escritor a la vez. Lo que cambió es que ya no es siempre el mismo proceso. Las reglas caben en cuatro frases:

- Al arrancar todos son respaldo. El primero de la lista que esté vivo es el que asume.
- Cada latido, cada origen pregunta a los otros dos «¿quién eres y qué rol tienes?» (`GET /_estado`) y mira los directorios.
- Si veo un primario, lo sigo. Si no veo ninguno y me toca, asumo.
- Si soy primario y veo otro con más derecho, cedo.

«Me toca» quiere decir: ningún origen que vaya antes que yo en la lista me contestó. Así no asumen dos a la vez: el tercero ve que el segundo está vivo y espera.

Un origen que vuelve después de caerse arranca como respaldo y sigue al que escribe. No le quita el papel. Si se lo quitara, cada reinicio cambiaría el escritor dos veces.

Con dos de los tres caídos, el que queda sigue atendiendo lecturas en el momento y, pasada la espera, asume y publica. Eso es lo que no da un sistema de mayoría: con dos de tres caídos no hay mayoría. Por eso no se usó.

La decisión está en `docs/fase2/decisiones.md`, entrada del 1 ene «Dos fallos a la vez: tres orígenes y sucesión del escritor». Las pruebas y la corrida están en `docs/fase2/codigo.md`, «Dos fallos a la vez, corrida del 1 ene».

## Por qué los directorios hacen de testigos

El 21 dic se decidió que el respaldo no publica, por una razón: desde el respaldo, «el primario no me contesta» puede ser que el primario murió o que se cortó el enlace entre los dos. Si el respaldo asume en el segundo caso, hay dos escritores.

Esa objeción sigue siendo cierta. Lo que se hizo es pedir una segunda opinión. Los directorios son tres procesos aparte, y ya hacían una cosa: quitar de la lista a un nodo que deja de latir. Entonces un respaldo asume solo si él no ve al primario, y además los directorios tampoco lo tienen como primario vivo, y además él ve al menos un directorio.

Si el respaldo no ve ningún directorio, no asume. Puede ser él el que está aislado.

Falta el otro lado. Un primario que se queda aislado no sabe que lo relevaron. Por eso, si durante una concesión no ve ningún directorio ni a ningún otro origen, deja de publicar él mismo. Contesta `503` con causa `sin_testigos`. Sigue contestando lecturas. Cuando vuelve a ver a alguien, publica otra vez.

El directorio no elige a nadie. Solo guarda lo que cada nodo dice de sí mismo, y un número más: el mandato.

Sin `directorios` en el JSON no hay testigos. Ahí vale solo la pregunta entre orígenes. Es un límite declarado.

## El mandato: el número que impide que un escritor viejo pise al nuevo

Cada vez que un origen asume, sube un número en uno. Ese número es el mandato. Lo guarda en su `.estado.json` y lo dice en su latido.

Cada línea que el primario manda a los otros lleva su mandato. Quien recibe una línea con un mandato menor que el que conoce la rechaza: `409` con `X-Replica: mandato_viejo`.

Sirve para un caso concreto. El primario queda aislado, otro asume con el mandato 2, y la red vuelve. El viejo, que sigue creyéndose primario con el mandato 1, intenta mandar una línea. Se la rechazan. Con ese rechazo se entera: cede, copia la tabla del nuevo, y a quien estaba publicando le contesta `409` con `X-Resultado: relevado`, para que publique otra vez en el primario.

Lo que el viejo publicó mientras estaba solo se descarta. Queda una línea por cada archivo: `descarta_divergente`. No se mezcla con lo del nuevo, porque nadie puede decir cuál de las dos versiones es la buena.

Cada origen guarda un segundo número, `sincronizado`: el mandato del escritor con el que coincide su tabla. Si no es el del primario que sigue, antes de aceptar sus líneas copia su tabla entera. La primera línea de un primario nuevo dispara esa copia en el momento, antes de contestar.

## El borde prueba los orígenes uno por uno

Antes el borde pegado al origen tenía un primario y un respaldo escritos. Ahora tiene una lista. Le hace un intento a cada uno, en orden, hasta que uno contesta. Empieza por el último que le dijo «soy el primario».

El que no contesta queda apartado una ventana, igual que antes el primario. Así el pedido siguiente no vuelve a pagar su plazo.

Quien contesta dice su rol en `X-Rol`. Si es el primario, su palabra vale. Si es un respaldo, puede ir atrasado, y el borde lo trata con cuidado: un `404` sin versión no borra la copia, y una versión menor que la que el borde ya tiene no se entrega ni se guarda.

El borde no decide quién es el primario. Solo pregunta.

Con todos los orígenes caídos pasa lo de siempre: `STALE_LIMIT`. La copia vencida se entrega hasta 60 s después de vencer.

## La intermedia ya no es un punto único de fallo

Con jerarquía, los tres bordes piden a la intermedia y ella pide al origen. El 17 dic se decidió que, si la intermedia calla, el borde no va al origen. Eso dejaba un punto único: con la intermedia caída, un archivo que el borde no tenía era `rechaza` en los tres bordes.

Hay una clave nueva, `salto_al_origen`. Con ella en `true`:

- El borde le hace su intento a la intermedia. Si no contesta, lo anota, la aparta una ventana y pide él mismo al origen. Anota `salta_al_origen`.
- Mientras está apartada, va directo, sin pagar el plazo otra vez.
- Pasada la ventana la prueba de nuevo. Si contesta, anota `intermedia_de_vuelta` y todo vuelve a pasar por ella.
- El origen hace lo mismo con el aviso: si la intermedia no lo recibe, avisa él a cada borde. Anota `aviso_directo`.

Si la intermedia contesta `503 rechaza`, eso es una respuesta: está viva y es el origen el que no contesta. Ahí el borde no salta.

Con la clave en `false`, que es el valor si no se escribe, todo sigue como el 17 dic y las pruebas de entonces pasan igual.

Mientras dura el salto se pierde lo que la intermedia aportaba: cada borde pide al origen por su cuenta.

## La revalidación compara también el hash

Cuando vence el TTL, el borde pregunta «tengo la versión 3, ¿sigue siendo esa?». Si el origen dice que sí, contesta `304` sin cuerpo.

Con varios orígenes el número solo no alcanza. Un primario puede morir con una versión 3 que no entregó a nadie. El nuevo publica después su propia versión 3, con otro contenido. El borde que tenía la 3 vieja preguntaría «¿sigue siendo la 3?» y recibiría que sí.

Por eso el borde manda también el hash de su copia, en `X-Hash-Local`. El origen contesta `304` solo si coinciden el número y el hash. El hash ya estaba guardado en los dos lados.

## Un archivo cambiado a mano también llega al respaldo

Si alguien copia, cambia o borra un archivo directamente en la carpeta del primario, el primario lo nota la primera vez que le piden ese nombre, o al arrancar. Sube la versión y apunta la línea. Eso ya pasaba.

Lo que faltaba era entregar esa línea. Quedaba en la bitácora: el respaldo la recibía con el siguiente `PUT`, y los bordes se enteraban cuando vencía el TTL.

Ahora el primario la entrega igual que una publicación: la manda a los otros orígenes y avisa a los bordes. Lo hace aparte del pedido que lo notó, para no hacerlo esperar, y con su propio `pedido_id`, `disco-<seq>`. La línea del historial es `cambio_de_disco` y dice en `visto_en=` qué pedido lo encontró.

Un archivo nuevo, en su versión 1, solo se manda a los otros orígenes: ningún borde puede tener una copia que avisar.

Un cambio a mano en la carpeta de un respaldo no se propaga. Su carpeta solo cambia por lo que le manda el primario.

## La demo y la VPN

La demo pone un borde por cada IP local, porque el DNS contesta una IP y una IP no lleva puerto. Para la segunda IP usaba la dirección con la que la máquina sale a internet.

Con una VPN encendida esa dirección es la del túnel. Se puede abrir un puerto ahí, pero no se puede marcar desde la misma máquina. El borde arrancaba, el DNS daba esa IP y el lector nunca llegaba.

Ahora la demo prueba cada IP candidata de verdad: abre un puerto y lo marca. Si no conecta en medio segundo, no la usa. Si queda una sola IP, lo dice y no corre. Antes corría y fallaba en los pasos 3 y 4, que parecía un fallo de la red y no lo era.

## Qué pares de fallos aguanta la red y cuáles no

La corrida `go run ./fase2/cmd/dosfallos` levanta diez procesos y mata cada par de tipos de nodo. Para cada par mira tres cosas: que el lector no pierda ningún pedido, que se pueda publicar, y que al revivirlos la red quede como antes.

| Caen a la vez | Qué sigue funcionando | Qué se nota |
| --- | --- | --- |
| Dos orígenes, con el primario | El tercero atiende las lecturas en el momento. Pasada la espera asume y publica. | Unos 8 s sin poder publicar, con latido de 2 s. |
| Dos orígenes que no escriben | El primario sigue igual. | La réplica anota `sin_respuesta` para los dos. |
| El primario y un directorio | Los otros dos directorios hacen de testigos; asume el siguiente. | Unos 8 a 10 s sin poder publicar. |
| El primario y la intermedia | Los bordes saltan al origen; asume el siguiente; el aviso va directo a los bordes. | Lo mismo, y se pierde el ahorro de la intermedia. |
| El primario y un borde | El lector usa otro borde; asume el siguiente. | Lo mismo. |
| Dos directorios | El tercero resuelve, recibe los latidos y hace de testigo. | Nada para el lector. |
| Un directorio y la intermedia | Saltan los bordes; quedan dos directorios. | Nada para el lector. |
| Un directorio y un borde | El lector usa otro borde. | Nada para el lector. |
| La intermedia y un borde | Los otros dos bordes saltan al origen. | Nada para el lector. |
| Dos bordes | El tercero atiende a todos. | Nada para el lector. |

Lo que no aguanta, dicho sin adornos:

- No es un sistema de mayoría. Si la red se parte de una forma muy concreta (el primario ve un directorio y un respaldo ve otro que ya lo retiró), puede haber dos escritores un rato. Al verse gana el mandato mayor y lo del otro se descarta.
- Una línea que el primario escribió y no entregó a nadie antes de morir se pierde.
- Mientras nadie asume no se puede publicar. Las lecturas no se cortan.
- Sin directorios no hay testigos.
- Tres orígenes caídos, o tres directorios caídos, quedan fuera: el requisito es dos.

## La página de la exposición

La página es un programa aparte, `cmd/panel`. Se abre en el navegador y tiene seis pantallas: orígenes, cachés, directorios, lector, historial y nodos.

No es un nodo de la caché. No late, no está en la lista de nadie y ningún pedido de un lector pasa por ella. Si se apaga, la red sigue igual.

Cada pantalla pregunta a los nodos algo que ellos ya saben contestar:

- Orígenes pregunta a cada origen quién es y qué archivos tiene.
- Cachés pregunta a cada borde y a la intermedia qué copias guarda.
- Directorios pregunta a cada directorio qué nodos ve vivos.
- Historial lee los archivos de `logs/`.

Publicar desde la página es lo mismo que publicar con `curl`: el `PUT` o el `DELETE` va al origen que escribe. El aviso a los bordes lo manda el origen. La página no avisa a nadie.

La página no es un proxy. Cuando el lector de la página pide un archivo, lo pide él, como un cliente más, y enseña lo que recibió.

El 2 ene revisé la pantalla de directorios. Levanté la red Docker, abrí `http://localhost:8080` y entré en Directorios. Vi los nodos vivos, el rol, la dirección, el canal, una columna por directorio y la concesión de 6 s. La página enseña lo que cada directorio tiene de `GET /_nodos`. El directorio no elige al primario: guarda lo que cada nodo dice de sí mismo. Un nodo desaparece cuando pasa esa concesión sin latir. Con eso doy EXP-S01 por revisada.

## Las lecturas no son pedidos

Para enseñar qué hay en una caché no sirve pedir los archivos. Un pedido cambia la caché: mueve el archivo al final del orden LRU, puede bajarlo de arriba, y deja `hit` o `miss` en el historial. Mirar cambiaría lo que se mira.

Por eso hay dos rutas aparte. `GET /_estado` en el origen y `GET /_copias` en el borde y en la intermedia. Contestan con una lista: nombres, versiones, hashes, estados. No mandan los bytes de ningún archivo.

No dejan línea en el historial. No mueven el orden LRU. No llaman a ningún otro nodo. Una prueba lo comprueba: lee tres veces, y después el historial es el mismo, el origen no recibió nada y el archivo que era `hit` sigue siendo `hit`.

El estado de una copia es una de cuatro palabras. `fresca`: está dentro del TTL. `obsoleta`: venció y hay que preguntar arriba. `invalidada`: llegó un aviso y no se puede entregar sin bajarla otra vez. `ausente`: el origen dijo que ese archivo no existe y el borde lo recuerda 10 s.

## El lector de la página abre el nombre de la CDN

El lector de la página solo conoce el nombre `cdn.ejemplo.com`. Pregunta al DNS de la CDN, recibe las IP de los bordes vivos y pide a la primera. No elige borde y no tiene la lista. Es el mismo código de `cmd/cliente -dns`.

Eso no funciona cuando todos los bordes tienen la misma IP: el DNS da una IP y no un puerto. Pasa en la corrida local de `127.0.0.1`. Ahí el lector toma los bordes vivos del directorio. La pantalla lo dice. En Docker, aunque sea una sola máquina, cada contenedor tiene su IP y el lector usa el DNS. Varias máquinas físicas, con una IP cada una, harían lo mismo; el tablero no pide esa corrida.

Cada lectura enseña el `pedido_id`. Un clic lleva al historial de ese pedido: la línea del lector, las del borde, las de la intermedia y la del origen, en orden. En un `hit` no hay línea del origen, y eso se ve.

El 2 ene revisé el lector de la página. En la red Docker el Lector pidió `http://cdn.ejemplo.com/uno.txt`. Solo conoce ese nombre: pregunta al DNS y pide a la IP que le dan. El primer pedido fue `miss` y trajo `primer archivo`. El segundo fue `miss` en otro borde, porque el DNS reparte. El tercero fue `hit` en el mismo borde. `no-esta.txt` dio `file_doesnt_exist`. Listar trajo `indice.txt`. Con los tres orígenes parados, dentro de `STALE_LIMIT` salió `sirve_obsoleta` y el archivo igual llegó; pasado el límite, `rechaza`. El `pedido_id` del `hit` no tiene línea del origen. Abrir `http://cdn.ejemplo.com/alto.txt` en Firefox de esta máquina es otro camino: el DNS de Ubuntu todavía no conoce ese nombre. Con eso doy EXP-S02 por revisada.

## Dar de alta un borde que no estaba

Un borde nuevo no se escribe en ningún JSON. Arranca con su nombre y sus dos direcciones, y late en los directorios. Desde ese momento está en la lista viva: el DNS lo da, el lector puede pedirle, y la intermedia le reenvía los avisos.

Esto ya funcionaba desde el 26 dic. Lo nuevo es que se puede hacer y ver en la exposición: una orden lo arranca y la página lo enseña con la marca «alta nueva».

Hay un rato corto en que el borde nuevo ya late y la intermedia todavía no lo sabe: hasta un latido, 2 s. Un aviso que salga justo ahí no le llega. No se pierde nada para siempre: la copia vence con el TTL y el borde vuelve a preguntar.

Quitarlo es pararlo. Deja de latir, y pasada la concesión (6 s) sale de la lista y el DNS deja de darlo.

## La red de la exposición, con Docker y sin Docker

La red es la misma en los dos casos: tres directorios, tres orígenes, la intermedia, tres bordes y la página.

Con Docker cada nodo es un contenedor, con su IP. Los tres bordes están en tres ciudades, que son tres subredes. El DNS le da a cada lector primero el borde de su ciudad. Es la que se usa en la exposición. Se levanta con `docker/expo.sh levantar`.

Sin Docker son once procesos en la misma máquina. No hay ciudades. Sirve para ensayar y para probar la página. Se levanta con `go run ./fase2/cmd/expo`.

El 1 ene, más tarde, se construyó la imagen `p20:expo` y se corrió EXP-R04: un `docker run` fue un nodo, la página leyó el origen, la caché y el directorio, y el historial salió igual en `docker logs` y en `logs/<nodo>.log`. El mismo día se levantó la red de once nodos: tres ciudades, DNS, réplica y las órdenes de parar, arrancar, agregar y quitar. El mismo día se añadieron las órdenes para partir esa red con los nodos vivos.

El 2 ene Firefox no abría `http://localhost:8080`. El panel sí contestaba dentro de `p20`. En esta máquina Windscribe tenía el cortafuegos encendido: deja pasar `localhost` y el túnel, y tira el resto. Docker publica el 8080 en `localhost`; el reenvío hacia `172.28.0.40` ya no es `localhost`, y Windscribe lo tiraba. Por eso `curl` conectaba y se quedaba sin bytes. `docker/p20-lan.sh` deja pasar la red `172.28.0.0/16`. Después de correrlo, la página llega al navegador de esta máquina.

## El núcleo de orígenes no se parte; caída, asunción y vuelta

En la red de la exposición los tres orígenes viven juntos: `172.28.0.10`, `172.28.0.11` y `172.28.0.12`, dentro de `172.28.0.0/24`. Es la misma red Docker. Mientras nadie ponga reglas `iptables` entre ellos, se alcanzan.

Las órdenes de EXP-J16 no cortan ese núcleo. `partir borde-origen` aísla una caché. `partir ciudad N` corta una ciudad. `partir lados` separa el núcleo de las ciudades, y dentro del núcleo el tráfico sigue. Por eso ahora no hay partición entre orígenes: haría falta un corte que esas órdenes no hacen.

Las casillas que valoraban esa partición salieron del tablero. Queda EXP-R06: el origen se cae, una réplica asume, el origen vuelve y se sincroniza.

El recorrido de hoy es este. `origen-1` deja de existir. `origen-2` asume, si le toca. `origen-1` vuelve, arranca como réplica y copia la tabla del escritor actual. Lo que `origen-1` tenía y el escritor no tiene se descarta (`descarta_divergente`).

Eso pierde un archivo que solo estaba en el disco de `origen-1`, porque la réplica no lo había recibido. La propuesta: al volver, `origen-1` ofrece esos nombres al escritor; si el escritor no los cambió desde que asumió, los adopta y los replica; después `origen-1` se iguala. Si el escritor ya cambió el nombre, manda su versión. Si `origen-1` no vuelve, el archivo sigue perdido, salvo que el `PUT` espere a una réplica.

La decisión está en `docs/fase2/decisiones.md`, entrada «El núcleo de orígenes no se parte; caída, asunción y vuelta». El 1 ene, más tarde, el código cerró esa brecha: el `PUT` espera a una réplica, el origen busca en las réplicas si no tiene el archivo, y al volver ofrece lo que el escritor no tiene. Sección siguiente.

## El `PUT` espera a una réplica; si el origen no tiene el archivo, lo busca

Hasta hoy el `PUT` se daba por bueno cuando el origen había escrito su disco. La réplica podía no haber recibido la línea. Si el origen caía y no volvía, el archivo se perdía.

Ahora la publicación espera. Si una réplica guardó la línea, el `PUT` contesta `200` y `X-Respaldo` dice `aplicado`. Si las réplicas están apagadas, el primario sigue publicando: EXP-J08 lo pide, y `X-Respaldo` dice `sin_respuesta`. En la corrida de Docker, `PUT busca.txt` con las tres réplicas vivas dejó `origen-2=aplicado,origen-3=aplicado`. Con `origen-2` y `origen-3` parados, `PUT sigue.txt` contestó `200` y `sin_respuesta`.

Si el origen no tiene un archivo, ya no contesta enseguida que no existe. Pregunta a las réplicas. Si alguna lo tiene, lo adopta y lo sirve. Si ninguna lo tiene, entonces sí: `404` y `file_doesnt_exist`. En Docker, con `origen-1` parado y `origen-2` ya escritor, `GET solo.txt` dio `404` porque nadie vivo lo tenía; `GET nadie.txt` también. Un borrado que el origen recuerda no se busca: si no, una réplica atrasada resucitaría el archivo.

Cuando el origen caído vuelve, ofrece al escritor los nombres que él tiene. El escritor los adopta. Después el que volvió se iguala. En Docker, al volver `origen-1`, `GET solo.txt` y `GET sigue.txt` en `origen-2` dieron `200`. El historial dice `ofrece … resultado=adoptado` y `recupera_de_replica`.

La búsqueda de un archivo que el escritor perdió y una réplica todavía tiene está en las pruebas `TestOrigenBuscaEnReplicaSiNoTieneElArchivo` y `TestGrupoBuscaEnReplicaSiElEscritorNoTieneElArchivo`, con n = 2, 3 y 4. En Docker, parar el escritor para quitarle el archivo hace que otro asuma y copie de la réplica: ese camino es la sucesión, no la búsqueda.

La decisión está en `docs/fase2/decisiones.md`, entrada «El `PUT` espera a una réplica; si el origen no tiene el archivo, lo busca».

## El `DELETE` sin copia viva deja el borrado anotado

Si el escritor nuevo ya había borrado un archivo, la vuelta no lo recupera. Faltaba el caso en que el archivo solo estaba en el origen caído: el escritor nuevo no lo tiene, nadie vivo lo tiene, y el `DELETE` contestaba `404` sin dejar constancia. Al volver, la oferta lo recuperaba.

Ahora ese `DELETE` sigue contestando `404`, y además anota el borrado. El `GET` siguiente lleva `X-Version`. Cuando el origen caído vuelve, el escritor ya sabe que ese nombre está borrado y no lo adopta.

En Docker: `PUT solo.txt` con las réplicas apagadas; cae `origen-1`; asume `origen-2`; `DELETE solo.txt` da `404` con `X-Version: 1` y el historial `causa=sin_copia_viva`. Vuelve `origen-1` con `solo.txt` en su disco. `GET solo.txt` sigue en `404`. `origen-1` anota `descarta_divergente recurso=solo.txt@v1`.

Borrar otra vez un nombre que ya estaba borrado no cambia nada: `404` y una línea `responde`.

La decisión está en `docs/fase2/decisiones.md`, entrada «El `DELETE` sin copia viva deja el borrado anotado».

## Al ponerse al día, el `DELETE` borra el archivo aunque la versión no suba

Al volver, el origen se iguala con el escritor y copia también los nombres borrados. En Docker eso ya se veía: `origen-1` volvió y `solo.txt` quedó borrado.

Faltaba la puesta al día por bitácora. `aplicar` dejaba quieta una línea cuya versión no era mayor que la local. El `DELETE` sin copia viva deja versión 1. Una réplica que todavía tenía el archivo en versión 1, o en versión 2, se quedaba con el archivo. Si esa réplica asumía después, `escanear` veía el archivo en disco y lo volvía a servir.

Ahora un `DELETE` se aplica si el nodo todavía tiene el archivo. Un `PUT` sigue sin pisar una versión local igual o mayor.

En la prueba, la réplica tenía `a.txt` y el primario anotó el borrado en versión 1. Al ponerse al día, el `GET` de la réplica dio `404` y el archivo salió de su disco. Eso se hizo con la versión local 1 y con la versión local 2.

En Docker: el mismo recorrido del `DELETE` sin copia viva; vuelve `origen-1` y `solo.txt` está borrado en los dos; cae `origen-2`; asume `origen-1` con mandato 3; `GET solo.txt` sigue en `404` con `X-Version: 1`.

La decisión está en `docs/fase2/decisiones.md`, entrada «Al ponerse al día, el `DELETE` borra el archivo aunque la versión no suba».

## Al sincronizar, la versión más alta, con un solo escritor

El proyecto ya decidió un solo escritor. El respaldo no publica. Con tres orígenes sigue habiendo uno solo que escribe a la vez.

Mientras eso se cumpla, al sincronizar los nodos se conserva la versión más alta. Ese número lo sube el único escritor. Un `PUT` lo sube. Un `DELETE` también lo sube: la versión más alta de un archivo borrado es ese borrado.

Esta idea queda escrita. El código de hoy no cambia. EXP-R06 la revisa cuando el origen vuelve y se pone al día con el que asumió. La decisión está en `docs/fase2/decisiones.md`, entrada «Al sincronizar, la versión más alta, con un solo escritor».

## La vuelta copia el archivo modificado, y ofrece la versión más alta

Había dos casos de la sincronización que el código ya hacía y que no tenían una prueba propia.

El primero: `origen-1` cae, `origen-2` asume y modifica `cambia.txt`, que ya existía. Al volver, `origen-1` se iguala y copia esa versión. En la prueba, con n = 2, 3 y 4, el que volvió quedó con el cuerpo nuevo y la versión 2. En Docker, `origen-1` anotó `iguala con=origen-2` y el `GET` de `cambia.txt` dio `dos` en los dos.

El segundo: las réplicas estaban apagadas cuando se modificó `alto.txt`. El escritor cae, otro asume y todavía tiene la versión vieja. Al volver, el que tenía la versión 2 la ofrece; el escritor la adopta. Sin esa oferta, igualarse copiaría la versión vieja. En Docker, antes de que volviera `origen-2`, `GET alto.txt` dio `vieja` versión 1; después, los dos dieron `nueva` versión 2, y el historial dice `ofrece … version=2 resultado=adoptado`.

La decisión está en `docs/fase2/decisiones.md`, entrada «Pruebas de la vuelta: archivo modificado y versión más alta».

## EXP-J16, partir la red Docker

Una partición no apaga el programa. `borde-1` sigue en `docker ps`, `docker top` enseña el proceso `borde`, y el ping al origen falla. Eso es el corte.

Hay tres órdenes. `partir borde-origen` deja a un borde sin camino al origen ni a la intermedia; todavía habla con el directorio y puede servir lo que ya tiene. `partir ciudad N` separa ese `/24` del resto: el borde de esa ciudad habla con un lector de la misma ciudad, y no con el origen. `partir lados` deja el núcleo (`172.28.0.0/24`) de un lado y las ciudades del otro; dentro de cada lado el ping sigue.

`reparar` borra las reglas. El ping vuelve. `parar` es otra cosa: apaga el contenedor.

## EXP-R05, la red de once nodos

`docker/expo.sh levantar` arranca la red de la exposición: tres directorios, tres orígenes, la intermedia, tres bordes (cada uno en su ciudad) y la página. Cada ciudad es un `/24`. El DNS le da a cada lector primero el borde de su ciudad.

Parar un borde es `docker stop`: deja de latir y, pasada la concesión, el DNS deja de darlo. El lector de esa ciudad pide a otro borde. Arrancarlo lo devuelve con la misma IP.

Si se para el origen que escribe, a los pocos segundos asume el siguiente de la lista. Si se para un respaldo, el primario sigue publicando y anota que esa réplica no contestó; al volver, el respaldo pide lo que le faltó.

El primer intento de levantar la red falló en esta máquina porque la ruta del proyecto tiene un espacio. El guion partía el montaje de la carpeta. Ya pasa cada opción de Docker entera.

## EXP-R04, la imagen en Docker

La imagen de la exposición trae cinco programas: origen, borde, directorio, la página y un lector de línea de órdenes. Arrancar un contenedor arranca uno de ellos. El historial de ese nodo se ve de dos maneras que dicen lo mismo: `docker logs` y el archivo `logs/<nodo>.log`.

Las lecturas de la página viajan por el canal, igual que el resto de los mensajes entre nodos. Un `wget` al puerto del canal no sirve: ese puerto espera el mensaje con el largo delante. La página sí habla ese formato, y en la corrida enseñó el estado del origen, las copias del borde y la lista del directorio. Mirar no dejó línea nueva en el historial.

En Docker el lector de la página pregunta `cdn.ejemplo.com`. En esta corrida el DNS le dio `172.28.1.21` y el segundo pedido fue `hit`.

## EXP-J01, revisada del lado de Rubén

El 1 ene Rubén leyó la decisión de las pantallas contra el código. De acuerdo: seis pantallas, la página no es proxy, una sola intermedia. El lector usa el DNS cuando cada borde tiene su IP. El directorio es el atajo de la corrida local con una sola IP, no el de Docker. La casilla sigue abierta hasta que Samy la lea.

## Todo lo nuevo corre en Docker y admite particiones de red

Antes de seguir implementando, el tablero deja una regla para los dos: lo que hagan Rubén y Samy, en la exposición y en el resto del proyecto, tiene que funcionar con los nodos definidos en Docker. Cada nodo es un `docker run`, con su IP y el JSON de esa red. Ensayar en `127.0.0.1` sigue valiendo para probar la página; no cierra la pieza.

En esa misma red tiene que ser posible partirla. Una partición deja los programas vivos y corta el camino: el origen y el borde siguen encendidos, y el mensaje no pasa. `docker stop` apaga el nodo; eso es otra cosa. El diseño ya lo distingue en `docs/fase2/diseno-nativo.md`, sección 7. F2-J05 hizo ese corte con cables TCP en una máquina. En Docker el corte es `iptables` dentro de cada contenedor: `docker/expo.sh partir borde-origen`, `partir ciudad N`, `partir lados`, y `reparar`. En esta máquina el `iptables` del anfitrión pide root; el del contenedor, con `NET_ADMIN`, no.

La ficha F3-R05 usa esa partición. El núcleo de orígenes no se parte con esas órdenes. La decisión está en `docs/fase2/decisiones.md`, entrada «Todo lo nuevo corre en Docker y admite particiones de red».

## La exposición prueba los fallos que internet puede provocar

La red Docker de la exposición ensaya lo que pasaría si estas mismas máquinas estuvieran en internet. En internet una máquina puede caerse, y dos máquinas vivas pueden dejar de alcanzarse. El programa ve las dos cosas igual: el otro no contestó. Por eso la exposición tiene que provocar las dos, y mirar qué recibe el lector y quien publica.

Hoy se puede apagar un borde, el origen que escribe y una réplica. También se puede cortar un borde del origen, una ciudad, o el núcleo de las ciudades. Esas órdenes no parten el núcleo por dentro. En internet los tres orígenes y los tres directorios podrían estar en sitios distintos, y un corte ahí sí puede pasar.

Tampoco se mira todavía, en esos tres cortes, qué entrega el lector. La corrida del 1 ene comprobó que el proceso seguía vivo y que el ping fallaba. Falta ver el archivo, la publicación y la vuelta del camino.

Hay cortes de un solo sentido: un lado manda y la vuelta no llega. En internet eso pasa. El diseño lo nombra. La red Docker de la exposición no tiene orden para provocarlo.

Hay retrasos: el mensaje llega, pero tarde, más allá del plazo de 2 segundos. El que llama puede tratarlo como silencio. Un directorio puede retirar a una máquina que sigue viva. Eso tampoco se ha corrido en esta red.

Las casillas nuevas están en `schedule.md`, EXP-J17–J32. EXP-J17 pide las órdenes. Las demás son las corridas. El código de hoy no cambia. La decisión está en `docs/fase2/decisiones.md`, entrada «La exposición prueba los fallos que internet puede provocar».

