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
  cliente/              selector de fuente y cliente (F2-S08)
  cmd/origen, cmd/cliente   ejecutables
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

Estas pruebas no cubren el `GET` del borde, el historial ni la caché. Eso es F2-S02 y F2-R03.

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
- Qué hace: direcciones del origen (`origen_http` para publicar, `origen_canal` para los bordes), lista de bordes con `direccion` (lector) y `canal` (avisos del origen), `clientes`, TTL, `STALE_LIMIT`, plazo. `P20_TTL` y `P20_STALE_LIMIT` los acortan. Rechaza `cifrado=true`.
- Por qué: arranque estático; N y M salen de aquí, no del código.

## fase2/origen

- Qué es: el origen nativo (F2-S04, S06, S07, S21). Un `http.Handler`.
- Dónde: `fase2/origen/origen.go`, ejecutable en `fase2/cmd/origen`.
- Qué hace: `GET /<recurso>` entrega el archivo con `X-Version`; con `X-Version-Local` igual responde `304` sin cuerpo (revalidación); `404` con `X-Resultado=file_doesnt_exist` si no existe. `PUT` crea o reemplaza y sube la versión (siempre, aunque el contenido sea igual); `DELETE` borra y la sube. Después de ambos avisa a todos los bordes de la lista en paralelo con `POST /_invalidar/<recurso>` y anota `invalidar … bordes=<aplicaron> perdido=<202> sin_respuesta=<sin contestar>`. La versión empieza en 1 y sube si el hash cambia en disco por fuera.
- Concurrencia: un cerrojo protege la tabla de versiones y la lectura de disco; no se sostiene mientras se envía el archivo ni mientras se avisa (propuesta de F2-J11).
- Qué no hace: no guarda copias, no aplica TTL ni `STALE_LIMIT`, no reintenta un aviso. Las versiones no sobreviven al reinicio. Nombres con `/`, `..` o que empiecen por `.` o `_` dan `400`.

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

Estas pruebas usan bordes falsos. La prueba con el borde real de Rubén (F2-R03, R05) y las pautas de F2-J13 todavía no corren.
