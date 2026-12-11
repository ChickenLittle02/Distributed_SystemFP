# Código de la fase 2

Mapa del código nativo. Cada pieza dice qué es, dónde está, qué hace, por qué lo hace y para qué se usa. Quien implementa actualiza esta página en la misma sentada en que agrega o cambia código. Si el código cambió y esta página no, la tarea sigue abierta. El porqué largo está en `docs/fase2/decisiones.md`; aquí se resume y se cita esa entrada.

La fase 1 no se describe aquí. Su mapa es `docs/codigo.md`. Sus decisiones son `docs/decisiones.md`. Lo visible desde fuera sigue en `docs/contrato.md`. Qué hacía Ray está en `docs/mapa-ray.md`.

Los comentarios de cada archivo siguen siendo obligatorios. Esta página no los sustituye.

## Cómo se mantiene

- Archivo nuevo o código nuevo de esta fase: se agrega o se actualiza la entrada aquí el mismo día. No se agrega en `docs/codigo.md`. La entrada dice qué hace, por qué lo hace y para qué se usa.
- Cada decisión de ese código se escribe el mismo día en `docs/fase2/decisiones.md`. Esta página cita esa entrada y no la copia entera.
- Si el texto necesita un hecho de la fase 1, cita el archivo y la sección o la entrada. No lo copies.
- Cada vez que se ejecuta código o una prueba, esta página anota el mismo día tres cosas: qué hace el código que se corrió, qué comprueba la prueba, y por qué el resultado favorable demuestra lo que la prueba pedía. Una línea `ok` sola no basta. La regla está en `schedule.md`, «Reglas que cierran el trabajo». El ejemplo es la sección `fase2/transporte` de esta página.

## Árbol actual

```text
fase2/
  transporte/           TCP en claro: Marcar, Enviar y Recibir, un solo intento (F2-R02)
  registro/             historial compartido, logs/<nodo>.log + consola (F2-S01)
  protocolo/            HTTP sobre transporte: Pedir y Servir, cabeceras y resultados (F2-S02)
  config/               arranque estático: N bordes, direcciones, TTL, STALE_LIMIT (F2-J01, J12)
  origen/               origen: GET, revalidación, PUT, DELETE, invalidación (F2-S04, S06, S07, S21)
  borde/                borde: copias, hit, miss, TTL, LRU, aviso y revalidación (F2-R03, F2-R04, F2-R05)
  cliente/              selector de fuente y cliente (F2-S08)
  cmd/origen, cmd/borde, cmd/cliente   ejecutables
  config.json           configuración de ejemplo (3 bordes, 4 clientes)
go.mod                  Módulo github.com/ChickenLittle02/Distributed_SystemFP
```

## fase2/transporte

- Qué es: el transporte TCP en claro. Es el único paquete que abre un socket.
- Dónde: `fase2/transporte/transporte.go`. Se prueba con `go test ./fase2/transporte`.
- Qué hace: `Marcar(destino, plazo)` hace un `Dial` a una IP literal. El plazo cuenta desde esa llamada y cubre `Enviar` y `Recibir`. `Enviar` escribe cuatro bytes con el largo y después el mensaje, una sola vez. Si el sistema acepta solo una parte, el ciclo termina ese mismo bloque y no abre otra conexión. `Recibir` lee el largo y luego exactamente esos bytes. `Escuchar` y `Aceptar` son el otro lado: al aceptar, el plazo de esa conexión empieza de nuevo. Si la conexión se rechaza o se corta, el error es `Fallo` con clase `nodo_caido`. Si vence el plazo, la clase es `timeout`. Esas clases son las del historial de la fase 1 (`docs/codigo.md`, `fase1/borde.py` y `fase1/cliente.py`).
- Por qué: un segundo `Dial` escondería un nodo caído o un plazo vencido. Una IP literal evita que el resolver elija el nodo. El plazo distinto de cero evita una espera infinita. La decisión completa está en `docs/fase2/decisiones.md`, entrada «`enviar` y `recibir` marcan una sola vez».
- Para qué se usa: es el canal por el que el borde y el origen se hablan en esta fase. La caché no abre el socket: llama a estas operaciones. El `GET` HTTP del borde (F2-R03) y el HTTP de los dos canales (F2-S02) pasan por aquí.
- Qué no hace: no reintenta, no resuelve nombres, no cifra, no usa proxy, no sigue redirecciones y no interpreta HTTP ni la caché. No escribe `logs/`. Un plazo cero o un nombre (`localhost`) fallan antes de marcar. `Aceptar` puede quedarse esperando un cliente; esa espera no es el plazo del nodo de enfrente.

### Qué comprueban las pruebas

Están en `fase2/transporte/transporte_test.go`. Cada una arma dos lados en `127.0.0.1` y exige un resultado. Si la exigencia no se cumple, `go test` no imprime `ok`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestUnEnvioYUnaRespuesta` | Un lado envía `hola`, un byte 0 y `borde`. El otro lee eso y contesta `listo`. | Los dos reciben exactamente esos bytes. | El largo y el cuerpo llegan enteros, también con un byte 0 en medio. |
| `TestRechazadaEsNodoCaidoYNoReintenta` | Se abre un puerto, se cierra, y se marca esa dirección con un plazo de 2 s. | El error es `nodo_caido` y la llamada vuelve en menos de 500 ms. | Nadie escucha y el sistema rechaza la conexión. Un reintento hasta agotar el plazo habría esperado cerca de 2 s. |
| `TestSilencioEsTimeoutYUnSoloAceptar` | El otro lado acepta y se queda callado 1 s. Quien marcó tiene un plazo de 200 ms y espera en `Recibir`. | El error es `timeout` y el oyente aceptó una sola conexión. | El plazo vence con el otro lado vivo, y no se abre una segunda conexión. |
| `TestCortarNoReabre` | El otro lado acepta y cierra enseguida. Quien marcó lee. | El error es `nodo_caido` y hubo una sola aceptación. | El corte a medias no es un plazo vencido, y no se vuelve a marcar. |
| `TestNoResuelveNombresNiPlazoCero` | `Marcar("localhost:9", …)` y `Marcar("127.0.0.1:9", 0)`. | `ErrDireccion` y `ErrPlazo`, en ese orden. | No se llega a marcar: un nombre no se resuelve y un plazo de cero no espera para siempre. |

Corrida del 4 dic, desde la raíz del repositorio, después de `gofmt -w fase2/transporte/*.go`:

```text
go test ./fase2/transporte -count=1
ok      github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte        0.306s
```

`ok` sale solo si las cinco pasaron. El proceso terminó sin error. 0,306 s alcanza para el silencio de 200 ms y no alcanza para un reintento que espere el plazo de 2 s de la conexión rechazada.

Estas pruebas no cubren el `GET` del borde, el historial ni la caché. El historial es F2-S01, el HTTP de los canales es F2-S02 y el `GET` del borde es F2-R03, probado en `fase2/borde`.

- Tareas: F2-R02 (Rubén; revisa Samy, pendiente). F2-S02 manda el HTTP por estas operaciones.


## fase2/registro

- Qué es: `Registrar(nodo, pedido_id, operacion, datos...)`, la única función que escribe el historial (F2-S01).
- Dónde: `fase2/registro/registro.go`.
- Qué hace: arma `hora nodo pedido=<id> operacion clave=valor...` con los pares en el orden dado, lo agrega a `<logs>/<nodo>.log` y lo repite en consola. Un cerrojo evita que dos goroutines mezclen líneas.
- Por qué: el README exige un solo punto de escritura y el mismo formato que `fase1/registro.py`.
- Qué no hace: no decide nada ni guarda contenido.

## fase2/protocolo

- Qué es: los nombres de las cabeceras y resultados, y cómo un mensaje HTTP viaja por `transporte` (F2-S02).
- Dónde: `fase2/protocolo/protocolo.go`.
- Qué hace: `Pedir` arma una petición con `net/http` (`Request.Write`) y la manda con `Marcar`/`Enviar`/`Recibir`; lee la respuesta con `http.ReadResponse`. `Servir` acepta conexiones del oyente, una goroutine por conexión, y pasa cada mensaje a un `http.Handler`.
- Por qué: el tablero dice que el `GET` borde→origen sale por `enviar/recibir`. Así el mismo manejador atiende el canal de los bordes y el `net/http` de quien publica. Decisión: «HTTP sobre `enviar/recibir`; el origen tiene dos oyentes».
- Qué no hace: no abre sockets, no reintenta, no usa proxy ni sigue redirecciones.

## fase2/config

- Qué es: lectura de `fase2/config.json` (F2-J01, F2-J12).
- Qué hace: direcciones del origen (`origen_http` para publicar, `origen_canal` para los bordes), lista de bordes con `direccion` (lector) y `canal` (avisos del origen), `clientes`, TTL, `STALE_LIMIT`, `capacidad` (copias por borde; vacía queda en 2), `expulsion` (solo `LRU`; `FIFO` se rechaza), plazo. `P20_TTL`, `P20_STALE_LIMIT` y `P20_CAPACIDAD` los cambian en una corrida. Rechaza `cifrado=true`.
- Por qué: arranque estático; N y M salen de aquí, no del código.

## fase2/origen

- Qué es: el origen nativo (F2-S04, S06, S07, S21). Un `http.Handler`.
- Dónde: `fase2/origen/origen.go`, ejecutable en `fase2/cmd/origen`.
- Qué hace: `GET /<recurso>` entrega el archivo con `X-Version`; con `X-Version-Local` igual responde `304` sin cuerpo (revalidación); `404` con `X-Resultado=file_doesnt_exist` si no existe. `PUT` crea o reemplaza y sube la versión (siempre, aunque el contenido sea igual); `DELETE` borra y la sube. Después de ambos avisa a todos los bordes de la lista en paralelo con `POST /_invalidar/<recurso>` y anota `invalidar … bordes=<aplicaron> perdido=<202> sin_respuesta=<sin contestar>`. La versión empieza en 1 y sube si el hash cambia en disco por fuera.
- Concurrencia: un cerrojo protege la tabla de versiones y la lectura de disco; no se sostiene mientras se envía el archivo ni mientras se avisa (propuesta de F2-J11).
- Qué no hace: no guarda copias, no aplica TTL ni `STALE_LIMIT`, no reintenta un aviso. Las versiones no sobreviven al reinicio. Nombres con `/`, `..` o que empiecen por `.` o `_` dan `400`.

## fase2/borde

- Qué es: el borde nativo (F2-R03, F2-R04, F2-R05). Un `http.Handler` para el lector y otro para el canal de avisos. La función de caché no ve el HTTP.
- Dónde: `fase2/borde/borde.go`. El ejecutable es `fase2/cmd/borde` (`-nombre borde-1` elige la fila de `fase2/config.json`: el lector en `direccion`, los avisos en `canal`). Se prueba con `go test ./fase2/borde`.
- Qué hace: `Pedir(pedido, recurso)` mira el mapa. Si la copia está fresca (no venció el TTL y no está marcada), la pasa al final del orden, anota `hit estado=fresca` y devuelve esos bytes; no llama al origen. Si no hay copia, anota `miss causa=no_esta` y baja el archivo entero, sin `X-Version-Local`. Si está marcada, anota `miss causa=invalidada estado=invalidada` y también baja el archivo entero, sin `X-Version-Local`. Si venció el TTL y no está marcada, anota `miss causa=expirada estado=obsoleta` y revalida: el `GET` lleva `X-Version-Local` con la versión guardada, un intento, por `protocolo.Pedir`. `304` con `X-Misma=si` y sin cuerpo vuelve a contar el TTL desde ahora, pasa la copia al final del orden, anota `revalida … renovo=si expira=…` y luego `hit estado=fresca`; no hay otra línea `guarda`. `200` anota `revalida … renovo=no` y, si el número cambió, `bajo_otra=si`, guarda y el lector ve `miss`. Si el origen dice que no existe, el resultado es `file_doesnt_exist` y, si había copia, anota `borra`. Si no contesta, anota `timeout` o `nodo_caido` y el resultado es `rechaza`; la copia se queda y no se entrega. `Avisos` atiende `POST /_invalidar/<recurso>` en el canal: si aplica, marca y no borra, responde 200 y anota `invalidacion_recibida` con `habia_copia=si|no`; un aviso con `file_doesnt_exist` también marca y no borra, y el `GET` siguiente es quien borra si el origen responde 404. `PerderAvisos(true)` no marca, responde 202 y anota `invalidacion_perdida`; no reintenta, y si la copia sigue fresca el pedido siguiente es `hit`. Si el nombre es nuevo y ya hay `capacidad` copias, antes de `guarda` anota `expulsion … politica=LRU` y saca la del frente. Reemplazar un nombre que ya está no expulsa. `MarcarInvalidada` pone la marca y no llama a nadie. El `GET` del lector escribe `X-Resultado`, `X-Version` y `X-Pedido-Id`. `PUT` y `DELETE` responden 405.
- Por qué: el lector abre una URL y la caché no tiene que conocer el mensaje. El aviso no entra por esa dirección: el origen lo manda al `canal`. La fase 1 ya marcaba sin borrar, ya tenía el caso en que el aviso no se aplica y ya trataba la misma versión como `hit` (`docs/decisiones.md`, «El aviso recibido marca la copia, no la borra», «Cómo se simula una invalidación que un borde no aplica» y «Misma versión en la revalidación es hit»; el código está en `fase1/borde.py`). Las decisiones de esta fase están en `docs/fase2/decisiones.md`, entradas «Borde: hit, miss, TTL y cerrojo de la lista», «Expulsión LRU, capacidad 2, y los tres estados de la copia» y «El borde aplica el aviso y revalida la copia obsoleta».
- Para qué se usa: es el nodo al que el cliente de F2-S08 le hace `GET`, y el nodo al que el origen de F2-S06 le manda el aviso.
- Concurrencia: `Borde.mu` cubre el mapa, el orden y la marca. Se suelta antes de `protocolo.Pedir` y antes de escribir la respuesta del lector o la del aviso. Un `hit` de otro archivo no espera a un origen lento.
- Qué no hace: no sirve una copia vencida cuando el origen no contesta (`sirve_obsoleta` y `STALE_LIMIT` son F2-R06), no abre sockets y no implementa FIFO. La copia se pierde al reiniciar. Un nombre con `/`, que empiece por `.` o por `_`, en el `GET` del lector responde 400 y no llama al origen. El `POST` de invalidación no se atiende en esa dirección.

### Qué comprueban las pruebas

Están en `fase2/borde/borde_test.go`. El origen de cada prueba es falso y habla por `protocolo.Servir`. El reloj del borde se mueve a mano, así que el TTL de 30 s no se espera de verdad. Si una exigencia no se cumple, `go test` no imprime `ok`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestMissLuegoHitNoVuelveAlOrigen` | `GET` de `apunte.txt` y, sin mover el reloj, otro `GET`. | 200 `miss` versión 1 con el cuerpo; luego 200 `hit` con el mismo cuerpo. El origen vio un solo `GET`, sin `X-Version-Local`. El log tiene `miss causa=no_esta`, `pide_origen`, `guarda` y `hit estado=fresca`. | Guardar y servir. El segundo pedido no baja otra vez. |
| `TestTTLVencidoVuelveABajar` | Tras el primer `guarda`, el reloj avanza 29 s y luego 1 s más. El origen falso contesta 200 con el archivo, no 304. | A los 29 s sigue `hit` y el origen sigue en un `GET`. A los 30 s el borde manda `X-Version-Local: 1`, el origen va por dos, la respuesta es `miss` y el log tiene `causa=expirada`, `estado=obsoleta` y `revalida … version_local=1 version_origen=1 renovo=no`, sin `bajo_otra`. | El TTL corta el `hit`. Un 200 no renueva: se anota la revalidación y se vuelve a guardar. El 304 está en otra prueba. |
| `TestNoExisteNoGuarda` | Dos `GET` de un recurso que el origen no tiene. | Los dos son 404 `file_doesnt_exist`, sin cuerpo y sin `X-Version`. El origen vio los dos. El log no tiene `guarda`. | No se guarda un archivo que no existe, y el siguiente pedido vuelve a preguntar. |
| `TestOrigenBorraCopiaVencida` | Hay una copia, vence el TTL y el origen deja de tener el archivo. | 404 y `borra` en el log. El pedido siguiente es `miss causa=no_esta`, no un `hit`. | Una copia que el origen ya no tiene se borra y no se vuelve a servir. |
| `TestPutYDeleteNoTocanLaCache` | `PUT` y `DELETE` contra el borde, y después un `GET`. | 405 los dos. El origen no vio nada hasta el `GET`, y ese `GET` es `miss` con el archivo real. | Quien publica no escribe la caché. El borde no reenvía esas dos operaciones. |
| `TestNombreInvalidoNoPide` | `GET` de `/_invalidar/...`, `/.oculto` y `/a/b` en la dirección del lector. | 400, y el origen en cero. | Esos nombres no son un recurso del lector. El aviso entra por el canal, no por esta dirección. |
| `TestOrigenCalladoEsRechazaYNoSirveLoVencido` | Copia guardada, TTL vencido, y el origen acepta y no contesta. El plazo es 200 ms. Luego el origen vuelve. | 503 `rechaza` en menos de 1 s, con `timeout` y `rechaza` en el log, sin cuerpo. Al volver el origen el pedido es `miss causa=expirada` y trae el archivo. | El silencio no se espera para siempre. La copia vencida no se entrega, y tampoco se tira. |
| `TestHitNoEsperaLaBajadaDeOtro` | `a.txt` ya está fresca. La bajada de `b.txt` se queda frenada en el origen. Mientras tanto se pide `a.txt`. | El `hit` de `a.txt` vuelve en menos de 200 ms, el origen no recibe un `GET` nuevo de `a.txt`, y al soltarlo `b.txt` es `miss`. | El cerrojo no se sostiene durante la bajada. |
| `TestHitDejaAlMenosUsadoParaLaExpulsion` | Capacidad 2. Se guardan `a.txt` y `b.txt`, se pide otra vez `a.txt` y luego entra `c.txt`. | El log de `c.txt` tiene `expulsion recurso=b.txt politica=LRU entra=c.txt` antes de `guarda`. Al pedir `b.txt` es `miss causa=no_esta` y sale `a.txt`. | Un `hit` cambia quién es la menos usada. La expulsión se ve y el archivo que salió ya no está. |
| `TestReemplazoNoExpulsa` | `a.txt` y `b.txt` ocupan el borde. Vence el TTL y `a.txt` baja como versión 2. | No hay línea `expulsion`. `b.txt` sigue y el pedido es `miss causa=expirada`. | Reemplazar un nombre que ya está no le quita el sitio a otro. |
| `TestInvalidadaNoEsHitYLRUNoLaPrefiere` | Se marca `a.txt`. Luego, con el borde lleno, `a.txt` queda la más usada y otra vez marcada, y entra `c.txt`. | El primer pedido marcado es `miss causa=invalidada`, no `hit`, y no lleva `X-Version-Local`. Al entrar `c.txt` el log dice `expulsion recurso=b.txt`, no de `a.txt`. `a.txt` sigue y otro pedido repite `causa=invalidada`. | La marca impide el `hit`. LRU no la usa para elegir quién sale. |
| `TestAvisoAplicadoDejaDeSerHit` | Hay una copia fresca. El canal recibe `POST /_invalidar/apunte.txt` con versión 2. Luego otro `GET`. También un aviso de un nombre que no está en el borde. | El canal responde 200 sin cuerpo. El log tiene `invalidacion_recibida … version_local=1 version=2 habia_copia=si` y no tiene `borra` en ese pedido. El `GET` es `miss causa=invalidada` y los dos `GET` al origen van sin `X-Version-Local`. El aviso del ausente es 200 con `habia_copia=no`. | Aplicar el aviso quita el `hit` y no borra la copia. El pedido siguiente baja el archivo entero. Sin copia, el aviso igual se acepta. |
| `TestAvisoNoAplicadoSigueSiendoHit` | Hay una copia fresca, `PerderAvisos(true)`, y el canal recibe el mismo `POST`. Luego otro `GET`. | El canal responde 202. El log tiene `invalidacion_perdida … version_local=1 version=2` y no tiene `invalidacion_recibida`. El `GET` es `hit` y el origen sigue en un solo `GET`. | El aviso llegó y no se aplicó. La copia fresca se sigue sirviendo. No hay otro intento. |
| `TestAvisoDeBorradoMarcaYElOrigenBorra` | Hay una copia. El aviso trae `X-Resultado=file_doesnt_exist`. Después el origen deja de tener el archivo y se pide otra vez. | El canal responde 200 y ese pedido no tiene `borra`. El `GET` no lleva `X-Version-Local`, el log tiene `miss causa=invalidada` y luego `borra … causa=file_doesnt_exist`, y la respuesta es 404. | El aviso de borrado marca y deja la copia. La borra el `GET`, cuando el origen dice que no existe. |
| `TestRevalidaMismaVersionEsHitSinBytes` | `a.txt` y `b.txt` ocupan el borde. Vence el TTL. El origen responde 304 sin cuerpo si la versión local es la suya. Se pide `a.txt`, luego entra `c.txt`. | El lector recibe `hit` versión 1 con el cuerpo que ya estaba. El origen no escribió bytes en ese 304. El log tiene `revalida … renovo=si expira=13:01:00` y `hit estado=fresca`, y no tiene `guarda` en ese pedido. Al entrar `c.txt` sale `b.txt`. Un `GET` siguiente de `a.txt` es `hit` y el origen no ve otro `GET`. | La misma versión renueva el TTL, no vuelve a guardar el archivo y deja esa copia al final del orden. El lector ve `hit`. |
| `TestRevalidaOtraVersionGuardaYEsMiss` | Hay versión 1. Vence el TTL. El origen pasa a versión 2 y responde 200 con el archivo nuevo. | `miss` versión 2 con el cuerpo nuevo. El `GET` al origen llevó `X-Version-Local: 1`. El log tiene `revalida … renovo=no bajo_otra=si` y `guarda … version=2 bytes=8`. | Otra versión no se toma por `hit`: se anota, se guarda y el lector ve `miss`. |
| `TestCopiaInvalidadaNoMandaVersionLocal` | Hay una copia, vence el TTL y el canal aplica el aviso. Luego se pide. | `miss` con el archivo. Los `GET` al origen van sin `X-Version-Local`. El log tiene `causa=invalidada` y no tiene `revalida`. | Una copia invalidada no se revalida, aunque el TTL ya venció. |

Corrida del 10 dic, desde la raíz del repositorio, después de `gofmt -w fase2/borde/*.go fase2/cmd/borde/main.go`:

```text
go test ./fase2/borde -race -count=1
ok      github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde     1.262s
```

`ok` sale solo si las ocho pasaron, y `-race` no encontró un acceso a la lista sin cerrojo en esa corrida. 1,262 s alcanza para el silencio de 200 ms y no alcanza para un `hit` que se hubiera quedado esperando la bajada frenada. La misma tarde, `go test ./fase2/... -race -count=1` dejó `ok` también en `cliente` (3,053 s), `origen` (1,121 s), `protocolo` (1,026 s), `registro` (1,022 s) y `transporte` (1,319 s): el borde nuevo no rompió esas pruebas. `go build ./fase2/cmd/borde` terminó sin error.

Segunda corrida del 10 dic, después de la expulsión, desde la raíz:

```text
go test ./fase2/borde ./fase2/config -race -count=1
ok      github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde     1.279s
ok      github.com/ChickenLittle02/Distributed_SystemFP/fase2/config    1.016s
```

`ok` sale solo si pasaron las once del borde y las tres de la configuración. 1,279 s sigue alcanzando para el silencio de 200 ms. En `fase2/config`, `TestCapacidadYPoliticaPorDefecto` carga un JSON sin `capacidad` ni `expulsion` y obtiene 2 y `LRU`; `TestP20Capacidad` con `P20_CAPACIDAD=4` obtiene 4; `TestFIFONoEntra` rechaza `expulsion=FIFO` antes de arrancar. Esa misma tarde `go test ./fase2/... -race -count=1` dejó `ok` también en `cliente` (3,053 s), `origen` (1,057 s), `protocolo` (1,021 s), `registro` (1,023 s) y `transporte` (1,322 s).

Tercera corrida del 10 dic, después del aviso y la revalidación, desde la raíz, tras `gofmt -w fase2/borde/*.go fase2/cmd/borde/main.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.298s
```

`ok` sale solo si pasaron las diecisiete: las once de antes y las seis de aviso y revalidación. `-race` no encontró un acceso a la lista ni a la marca sin cerrojo. 1,298 s alcanza para el silencio de 200 ms y no alcanza para un `hit` que se hubiera quedado esperando la bajada frenada. La misma tarde, la corrida de todo el módulo:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.327s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.066s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.025s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.067s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.029s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.028s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.322s
```

`ok` en los siete paquetes que tienen pruebas: el borde nuevo no rompió cliente, origen, protocolo, registro ni transporte. `go build ./fase2/cmd/borde` terminó sin error. El `?` de los tres `cmd` quiere decir que no tienen archivo de pruebas; el ejecutable del borde sí compiló, y al arrancar escucha `canal` y anota `listo` con `direccion` y `canal`.

Estas pruebas usan un origen falso. Cubren el aviso `POST /_invalidar` (aplicado, no aplicado y el de borrado) y la revalidación (`304` sin cuerpo, y `200` con otra versión). No cubren `sirve_obsoleta` ni `STALE_LIMIT`: eso es F2-R06. La corrida del borde real contra el origen real, y F2-J13, siguen sin hacerse.

## fase2/cliente

- Qué es: selector y cliente (F2-S08).
- Dónde: `fase2/cliente/selector.go`, `cliente.go`, ejecutable en `fase2/cmd/cliente`.
- Qué hace: el selector da el orden fijo de la configuración y deja al final, `evitar_borde_segundos`, al borde que no respondió. El cliente hace `GET` con un `http.Client` propio (un intento, plazo, sin proxy, sin redirección, sin keep-alive). Si hay `timeout`, `nodo_caido`, un estado no definido (también un 302) o `rechaza`, prueba el siguiente borde; `rechaza` final solo si ninguno entrega. `file_doesnt_exist` es final. Anota `solicitud` y `respuesta`.
- Qué no hace: no habla con el origen (el contrato lo prohíbe; el tablero lo nombra en la lista de fuentes y lo dejé fuera, ver decisiones), no guarda caché.

### Qué comprueban las pruebas

Corrida del 6 dic: `go test ./fase2/... -race -count=1`, todos los paquetes `ok`. Cada prueba arma sus nodos en `127.0.0.1` con puertos del sistema y carpetas temporales.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `registro` `TestFormatoYArchivo` | Registra una línea con tres pares. | Coincide con el formato del README y está en `<nodo>.log`. | Formato y destino únicos. |
| `registro` `TestLineasNoSeMezclan` | 50 goroutines registran a la vez. | 50 líneas, cada una con un solo `pedido=`. | El cerrojo evita líneas mezcladas. |
| `protocolo` `TestIdaYVueltaConCuerpoYCabeceras` | `PUT` con cuerpo con byte 0 por transporte. | Método, ruta, cuerpo, estado 201 y cabeceras iguales de ida y vuelta. | Un mensaje HTTP completo viaja sin perderse. |
| `protocolo` `TestSinCuerpo304` | El manejador responde 304. | Estado 304, sin cuerpo, `X-Misma=si`. | La revalidación sin bytes cruza el canal. |
| `protocolo` `TestNodoCaidoNoReintenta` | Se cierra un oyente y se pide. | Error `nodo_caido`. | El fallo de `transporte` llega tal cual a quien llama. |
| `origen` `TestGetRevalidaYNoExiste` | GET, GET con versión local, cambio de disco, recurso ausente, ruta `..`. | 200 v1; 304; 200 v2 con `misma=no`; 404; 400. | Versión, revalidación y no-existencia, y que no se sale de `contenido/`. |
| `origen` `TestPutDeleteInvalidanAlosBordes` | `PUT` nuevo, `PUT` igual, `DELETE`; dos bordes falsos que contestan 200. | Versiones 1, 2, 3; cada borde recibe tres avisos y el último marca `file_doesnt_exist`; `X-Bordes-Avisados=borde-1,borde-2`. | `PUT` siempre sube la versión; la invalidación recorre la lista entera. |
| `origen` `TestInvalidacionPerdidaYBordeQueNoEsta` | Un borde contesta 200, otro 202, otro está cerrado. | `bordes=borde-1 perdido=borde-2 sin_respuesta=borde-3` y `nodo_caido destino=borde-3` en `origen.log`. | El caso de invalidación perdida y el de borde que no está quedan distintos en el historial. |
| `origen` `TestVariosBordesAlaVezCadaUnoElSuyo` | 3 «bordes» × 20 pedidos a la vez, cada borde su archivo. | Cada pedido recibe los bytes de su archivo, versión 1, 60 líneas `responde` con su `pedido_id`; sin carreras con `-race`. | F2-S21: ningún pedido recibe el archivo de otro ni se queda sin respuesta. |
| `cliente` `TestBordeCaidoPasaAlOtro` | `borde-1` cerrado, `borde-2` vivo; dos pedidos. | El primero termina en `borde-2` tras `nodo_caido`; el segundo va directo a `borde-2`. | El cambio de borde lo decide el selector y recuerda al caído. |
| `cliente` `TestSilencioEsTimeout` | `borde-1` tarda 2 s, plazo de 0,5 s. | `timeout` anotado, `hit` de `borde-2` en menos de 1,5 s. | El plazo corta la espera y no se reintenta el mismo borde. |
| `cliente` `TestRechazaNoEsFinalYRedireccionNoSeSigue` | Un borde `rechaza`, otro redirige con 302; luego `rechaza` + borde que sirve. | `rechaza` final con `fuente=ninguna` y `causa=estado_302`; en el segundo caso, `sirve_obsoleta` de `borde-2`. | El `rechaza` del borde no es final y la redirección no se sigue. |
| `cliente` `TestFileDoesntExistEsFinal` | `borde-1` dice `file_doesnt_exist`. | Resultado final y `borde-2` no recibe nada. | Es respuesta del origen, no fallo de fuente. |
| `cliente` `TestPedidosJuntosNoSeCruzan` | 30 pedidos a la vez de un cliente. | Cada uno recibe el cuerpo con su ruta y su `pedido_id`. | Pedidos juntos no se cruzan en el cliente. |
| `cliente` `TestSelectorCastigaYPerdona` | Reloj falso. | `[b c a]`, luego `[a b c]` al vencer, y `Respondio` perdona. | Política de selección. |

Corrida manual del 6 dic: origen real con `curl`. `PUT` devolvió `200 X-Version: 1`; `GET` con `X-Version-Local: 1` devolvió `304`; `DELETE` y luego `GET` dieron `404`. Como los bordes todavía no existen, el historial muestra `nodo_caido destino=borde-N` y `invalidar … bordes=- sin_respuesta=borde-1,borde-2,borde-3`, que es lo que debe pasar sin bordes.

Estas pruebas usan bordes falsos. El borde real se prueba en la sección `fase2/borde`, contra un origen falso: ahí está la revalidación y el aviso de F2-R05. La corrida de ese borde contra este origen real, y las pautas de F2-J13, todavía no corren.
