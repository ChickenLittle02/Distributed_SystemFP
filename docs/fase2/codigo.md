# Código de la fase 2

Mapa del código nativo. Cada pieza dice qué es, dónde está, qué hace, por qué lo hace y para qué se usa. Quien implementa actualiza esta página en la misma sentada en que agrega o cambia código. Si el código cambió y esta página no, la tarea sigue abierta. El porqué largo está en `docs/fase2/decisiones.md`; aquí se resume y se cita esa entrada.

La fase 1 no se describe aquí. Su mapa es `docs/codigo.md`. Sus decisiones son `docs/decisiones.md`. Lo visible desde fuera sigue en `docs/contrato.md`. Qué hacía Ray está en `docs/mapa-ray.md`.

Los comentarios de cada archivo siguen siendo obligatorios. Esta página no los sustituye.

## Cómo se mantiene

- Archivo nuevo o código nuevo de esta fase: se agrega o se actualiza la entrada aquí el mismo día. No se agrega en `docs/codigo.md`. La entrada dice qué hace, por qué lo hace y para qué se usa.
- Cada decisión de ese código se escribe el mismo día en `docs/fase2/decisiones.md`. Esta página cita esa entrada y no la copia entera.
- Si el texto necesita un hecho de la fase 1, cita el archivo y la sección o la entrada. No lo copies.
- Cada vez que se ejecuta código o una prueba, esta página anota el mismo día tres cosas: qué hace el código que se corrió, qué comprueba la prueba, y por qué el resultado favorable demuestra lo que la prueba pedía. Una línea `ok` sola no basta. La regla está en `schedule.md`, «Reglas que cierran el trabajo». El ejemplo es la sección `fase2/transporte` de esta página.
- Al escribir una prueba de esta fase hay que tener en cuenta la cantidad de nodos. Una corrida con un solicitante y un pedido puede pasar aunque el código esté escrito para un solo nodo. Donde el mecanismo atiende a varios, la prueba lanza n solicitantes (2, 3 y 4) y cada uno hace m pedidos (4). La decisión está en `docs/fase2/decisiones.md`, entrada del 20 dic «Las pruebas corren con n solicitantes y m pedidos cada uno». Nota del 21 dic: el objetivo es la escala de la entrega: n clientes, N bordes, un origen primario, y cada nodo haciendo y recibiendo varios pedidos. La ampliación de origen, cliente e invalidación propuesta para el 22 dic está en «Pruebas abarcadoras de origen, cliente e invalidación».

Las notas para decir con palabras propias el `canal`, los dos canales HTTP y `Pedir` / `Servir` están en `docs/fase2/explicaciones.md`. Ahí también están las notas de Go del 21 dic: pánico, `defer`, slice, `nil`, mapa y struct. El 22 dic se agregó la diferencia entre `:=` y `=`. El mismo archivo explica cuándo entra el colapso (solo si la copia no se puede servir: no está, invalidada o vencida) y por qué `TestColapsaCopiaVencidaUnSoloGet` frena el origen. El 22 dic se agregó qué significa un `304` de `siguiente`, por qué el hash solo se comparaba en el `200`, y los códigos HTTP de esta fase. El mismo día se agregó qué es `volcar` y por qué el `hit` y la marca vencida tienen que llamarlo. El mismo día se agregó qué hace el nodo pegado al origen cuando el primario no contesta: un intento al respaldo, la ventana de 2 s, y por qué un `404` no se prueba en el otro. El mismo día se agregó por qué el plazo y la ventana son dos claves, y por qué un JSON sin `ventana_primario_segundos` no arranca con ventana 0. El mismo día se agregó cómo entra `STALE_LIMIT`: la edad se cuenta desde el vencimiento, el límite es 60 s, y una copia invalidada no se sirve por ese camino. El 30 dic se agregó que un mensaje ilegible no entra en esa regla. El mismo día se agregó que un `503 rechaza` de `siguiente` sí aplica el límite. El mismo día se agregó que al cargar el volumen se recalcula el hash, y que un `sirve_obsoleta` en la reconciliación no tira la copia. El mismo día se agregó que la sección 5 nombra hasta cuándo el primario está apartado. El mismo día se agregó que la sección 7 nombra la copia marcada, las cinco ramas y `respaldo_no_confirma`. El mismo día se agregó que la sección 8 separa el mensaje ilegible del aviso y el del `GET`. El 31 dic se agregó que F2-R17 nombra `arriba()`, prueba el `500` del primario y deja el límite de los 150 ms. El mismo día se agregó que la receta de Docker usa `config.docker.json`, nombra tres ejecutables y dice que el origen escribe `.estado.json`. El mismo día se agregó que `Recibir` aparta el largo anunciado, que eso queda como límite, y las pruebas de `ErrGrande` y del `timeout` dentro de `Marcar`. El mismo día se agregó que el aviso no anota un nombre nunca pedido, y que un `X-Version` ilegible responde 400 y no aplica. El mismo día se confirmó F2-S01: el historial nativo, y que un fallo al escribir el `.log` se ve. El mismo día se confirmó F2-S02: el HTTP de los dos canales, y que un puerto cerrado no reintenta. El mismo día se confirmó F2-S03: el borrador de la tabla nativa cita `docs/mapa-ray.md` y no lo copia. El mismo día se confirmó F2-S04: el origen HTTP, y que el `DELETE` de un archivo que no existe deja su línea. El mismo día se confirmó F2-S05: el navegador abre el archivo en un borde fijo, y el historial anota el pedido. El mismo día se confirmó F2-S06: el aviso de invalidación, y que si el estado no se guarda el aviso sale igual. El mismo día se confirmó F2-S07: la revalidación por HTTP, y que el `304` lleva `X-Version`. El mismo día se confirmó F2-S08: el selector de fuente, y que el cliente no habla con el origen. El mismo día se confirmó F2-S09: las pruebas del origen, y que el `timeout` queda distinto de `nodo_caido`. El mismo día el tablero suma la sección «Exposición — después de la entrega del 1 de enero»: pantallas y operación manual de la red Docker, sin código nuevo ese día y sin entrar en la entrega del 1. El mismo día se revisó F2-S10: el diagrama nativo, y las dos observaciones que lo dejan en `[~]`. El mismo día el tablero suma EXP-S06 y EXP-J05: el diagrama y el informe finales, con el sistema de después del 1 de enero. El mismo día, más tarde, esas casillas pasan a FIN-S01 y FIN-J01: van después de la entrega del 1 y antes de la exposición. El mismo día, más tarde aún, el informe final incluye el DNS, la intermedia, la réplica, el proceso para modificar la arquitectura y el código nuevo de la exposición; esas casillas van después de ese código y antes de la demostración. El mismo día se revisó F2-S12: el protocolo de la sección 1, y las cuatro observaciones que lo dejan en `[~]`. El mismo día se revisó F2-S13: la identidad, el `pedido_id` y la lista de la sección 2, y las tres observaciones que la dejan en `[~]`. El 1 ene se re-revisó esa casilla: las tres observaciones quedan cerradas. El mismo día se revisó F2-S14: reintentos y duplicados de la sección 3, y las tres observaciones que la dejan en `[~]`. El 1 ene se re-revisó esa casilla: las tres observaciones quedan cerradas. El mismo día se revisó F2-S15: aviso perdido, vuelta y confianza de la sección 4, y las cuatro observaciones que la dejan en `[~]`. El 1 ene se re-revisó esa casilla: las cuatro observaciones quedan cerradas. El mismo día se revisó F2-S19: el DNS da varias IP, Chromium abre el nombre, y las piezas opcionales ya probadas se quedan hasta el informe y la demostración finales. El mismo día el tablero suma EXP-J05: cuando se agreguen las pruebas opcionales y las manuales, se agrega también una prueba para agregar y quitar ciudades, si se puede y no complica de más. No se corrió código para esa nota. El mismo día se revisó F2-S20: Chromium abre `http://cdn.ejemplo.com/<recurso>` con solo `--dns`; la URL no nombra al borde; el `hit` no deja línea en el origen. El mismo día se confirmó F2-S21: varios bordes piden a la vez, el mismo nombre lo reciben todos, y cada `pedido_id` queda junto a su recurso. El mismo día se confirmó F2-S22: el respaldo es el mismo programa, no publica, y `config.docker.json` sigue sin nombrarlo. El 1 ene se llenó `config.docker.json` con el respaldo en `172.28.0.11`, y la receta plana de Docker levanta ese proceso. El mismo día se confirmó F2-S23: quien publica entrega la línea al respaldo, y el `GET` del respaldo cumple el contrato. El mismo día se revisó F2-S24: la versión, el hash y la bitácora sobreviven al proceso, y las cuatro observaciones que la dejan en `[~]`. El mismo día se revisó F2-S11: las filas de Samy de la tabla nativa, y las observaciones que la dejan en `[~]`. El mismo día se confirmó F2-S16: el disclosure de la fase 2 nombra Claude Code y Cursor. El mismo día se confirmó F2-J09: las dos ciudades en Docker, el `hit` no llega al origen, y al apagar el borde de una ciudad el pedido sale del otro. El mismo día se revisó F2-J14: las seis decisiones que el README dejó abiertas, y la observación de que el `hit` no mueve la copia al frente. El mismo día se decidió que la anotación del aviso se queda mientras la bajada suelta no vuelve: si LRU expulsa la versión nueva, la vieja no queda como `hit`. El mismo día, más tarde, el tablero pone el código de la exposición después de la fase 2 y antes de la fase 3, para que la campaña, la comparación y el informe cubran ese código. No se corrió código para esa nota. El mismo día, más tarde aún, ese bloque suma las pruebas manuales obligatorias EXP-J05–J15: ciudades, nodos, origen, réplica y los casos ya probados, hechos a mano para enseñar el funcionamiento. No se corrió código para esa nota. El mismo día, más tarde, el tablero deja escrito que todo lo que implementen Rubén y Samy corre en los nodos Docker y que esa red admite particiones (EXP-J16). No se corrió código para esa nota: `docker/expo.sh` sigue sin órdenes de corte. El 30 dic se agregó qué cubre el juego de pruebas de F2-R07: hit, miss, expulsión, y las dos ramas de `STALE_LIMIT`. El mismo día se agregó qué hace `:=` y qué hace `=`. El mismo día se agregó qué cubre el juego de pruebas de F2-R18: primario callado, los dos callados, revalidación contra el respaldo y la ventana de 2 s. El 26 dic se completaron las filas de Rubén de la tabla nativa (F2-R08): la tabla vigente está en `docs/fase2/decisiones.md`, entrada «Filas de Rubén de la tabla nativa». El mismo día se redactó la sección 5 de `docs/fase2/diseno-nativo.md` (F2-R09): qué estado hay y quién es dueño. El 30 dic esa sección nombra `primarioHasta`: hasta cuándo el primario está apartado, en la memoria del nodo pegado al origen. El mismo día se redactó la sección 6 (F2-R10): cuándo una lectura está completa, y por qué guardar en caché no es un acuse durable del origen. El mismo día se redactó la sección 7 (F2-R11): partición, `STALE_LIMIT`, y qué cambia cuando el origen vuelve. El 30 dic esa sección dice que la copia marcada baja el archivo entero, sin `X-Version-Local`; que las ramas son cinco; y que un `404` del respaldo que no confirma el borrado anota `respaldo_no_confirma` y aplica el límite. El mismo día se redactó la sección 8 (F2-R12): cómo se detecta un nodo que no responde (`timeout` o `nodo_caido`). El 30 dic esa sección separa el mensaje ilegible del aviso (`nodo_caido causa=mensaje_ilegible`) y el del `GET` hacia `siguiente` (`respuesta_invalida`). El mismo día se recorrió F2-J06: cada archivo nativo tiene cabecera de responsabilidad y de lo que no hace; cada función o tipo público tiene la línea de qué entra, qué sale y qué hace si el otro nodo no contesta. El mismo día se escribió el arranque de F2-J12: N y M salen de la configuración y cada nodo es un proceso. El mismo día se corrió F2-J01: un proceso manda una línea a otro y los dos la anotan, con `cifrado=false` y la dirección de la configuración. El mismo día `TestVariosClientesAlaVezCadaUnoElSuyo`, `TestAvisoVersionMenorNoPisaAnotacion` y `TestColapsaMismoNombreAusente` frenan el origen hasta ver los n−1 `espera_bajada`, igual que `TestColapsaCopiaVencidaUnSoloGet`. El mismo día se corrió F2-J02: miss, bajada y hit con origen, borde y cliente en procesos separados. El mismo día se corrió F2-J10: publicar en el origen, leer por el borde, y el borde rechaza `PUT` y `DELETE`. El mismo día se corrió F2-J03: se congela el texto de invalidar y de revalidar, y la expulsión LRU se ve en el log. El mismo día se dejó escrito qué significa que una invalidación perdida quede en el historial: las tres huellas, y que el origen anota lo que volvió por el socket. El mismo día se corrió F2-J04: un borde apagado no impide el pedido, y la invalidación perdida queda en `logs/`. El mismo día se corrió F2-J05: partición de `borde-1` contra el origen, `sirve_obsoleta` dentro de `STALE_LIMIT` y `rechaza` fuera. El mismo día `TestIntermediaColapsaPaqueteUnSoloGet` frena el origen hasta ver los n−1 `espera_bajada`. El mismo día se corrió F2-J13: las tres pautas con N=3, M=4 y procesos separados. El 1 ene se recorrió F2-J08: el checklist de la fase 2, del lado de Rubén. El mismo día, después de EXP-J16, se dejó escrita la idea de conservar la versión más alta al sincronizar, con un solo escritor, y EXP-R06 anota que hay que revisarla cuando vuelve a haber origen. El mismo día se dejó escrito que el núcleo de orígenes no se parte, salieron EXP-R07 y EXP-R08, y EXP-R06 pasa a ser la caída, la asunción y la vuelta. No se cambió código. El mismo día, más tarde, el `PUT` espera a una réplica, el origen busca en las réplicas si no tiene el archivo, y al volver ofrece lo que el escritor no tiene. El mismo día, más tarde aún, el `DELETE` de un nombre que nadie vivo tiene deja el borrado anotado. El mismo día, después, al ponerse al día un `DELETE` borra el archivo aunque la versión no suba. El 2 ene se añadieron las pruebas de la vuelta con un archivo modificado y de la oferta de una versión más alta, con corrida en la red Docker de la exposición. El mismo día, más tarde, el puerto publicado volvió a entregar la página cuando Windscribe dejó de tirar `172.28.0.0/16`. El mismo día Rubén revisó EXP-S01 en esa red y la casilla quedó en `[x]`. El mismo día, más tarde, se recorrió el Lector de EXP-S02 en esa red y Rubén lo dio por revisado; la casilla quedó en `[x]`.

## Códigos HTTP de esta fase

El número HTTP dice cómo terminó el mensaje. `X-Resultado` (`hit`, `miss`, `file_doesnt_exist`, `rechaza`) dice qué decidió la caché. El detalle, con palabras propias, está en `docs/fase2/explicaciones.md`, «Códigos HTTP de la fase 2».

| Código | Quién lo manda | Qué significa aquí |
| --- | --- | --- |
| 200 | Origen, borde, intermedia, réplica, aviso aplicado | Hay archivo, o el aviso se aplicó, o la línea de réplica se aplicó. En el lector va `hit`, `miss` o `sirve_obsoleta`. |
| 202 | Borde o intermedia, aviso | El aviso llegó y no se aplicó (`PerderAvisos`). |
| 304 | Origen, respaldo, intermedia | `X-Version-Local` coincide. Sin cuerpo. El lector no lo recibe. Desde el 22 dic `Reconciliar` no lo pide. |
| 400 | Origen, borde, directorio | Nombre que no es recurso, o réplica mal formada, o falta `X-Desde`. Desde el 26 dic: `PUT` o `DELETE` de `indice.txt` (nombre reservado) y, en el directorio, un latido mal formado. Desde el 31 dic: aviso con `X-Version` ausente, ilegible o menor que 1. |
| 403 | Origen | El respaldo no publica; el primario no recibe réplica. |
| 404 | Origen, borde, intermedia | El archivo no existe. `X-Resultado: file_doesnt_exist`. |
| 405 | Origen, borde | Método que esa puerta no atiende (`PUT`/`DELETE` en el borde, etc.). |
| 409 | Respaldo, directorio | Hueco en la bitácora: hay que pedir `GET /_bitacora`. En el directorio: el latido es de un arranque anterior. |
| 413 | Origen | El `PUT` pasa de 2 GiB. No se escribe un archivo recortado. |
| 500 | Origen | No se pudo escribir, borrar o guardar `.estado.json`. |
| 503 | Borde, intermedia | `rechaza`: `siguiente` calló, la respuesta no se pudo leer, o `siguiente` contestó `rechaza` y este nodo no tiene copia usable. |

El cliente trata un `302` como fallo de ese borde (`estado_302`) y no lo sigue. `timeout` y `nodo_caido` no son códigos HTTP: no hubo respuesta.

## Árbol actual

```text
fase2/
  transporte/           TCP en claro: Marcar, Enviar y Recibir, un solo intento (F2-R02)
  registro/             historial compartido, logs/<nodo>.log + consola (F2-S01)
  protocolo/            HTTP sobre transporte: Pedir y Servir, cabeceras y resultados (F2-S02)
  config/               arranque estático: N bordes, direcciones, TTL, STALE_LIMIT, ttl de ausencia, capacidad en bytes, siguiente, respaldo, ventana del primario, volumen y escucha (F2-J01, J12, F2-R06, F2-R15, F2-R17, F2-R22, F2-R23, F2-R24)
  origen/               origen: GET, revalidación, PUT, DELETE, invalidación (F2-S04, S06, S07, S21); estado en disco y bitácora (F2-S24); primario y respaldo con un solo escritor (F2-S22, S23)
  borde/                borde: copias, hit, miss, TTL, LRU por bytes, aviso, revalidación, varios clientes, colapso de la bajada, aviso en vuelo, marca de ausencia, azar del TTL, caché intermedia, volumen, failover al respaldo y STALE_LIMIT (F2-R03, F2-R04, F2-R05, F2-R06, F2-R16, F2-R17, F2-R19, F2-R20, F2-R21, F2-R22, F2-R23, F2-R24)
  directorio/           registro de nodos vivos: latido, concesión, encarnación y foto (26 dic)
  dns/                  contesta cdn.ejemplo.com con los bordes vivos, y lo pregunta (F2-S19, 26 dic)
  miembros/             el lado del nodo: late y guarda la lista viva (26 dic)
  cliente/              selector de fuente y cliente (F2-S08)
  demo/                 guion de la demostración: un lector por DNS mientras mueren y vuelven nodos (26 dic)
  arranque/             levanta origen, N bordes y M clientes en procesos separados (F2-J12)
  linea/                un proceso manda una línea a otro y los dos la anotan (F2-J01)
  j02/                  miss, bajada y hit con origen, borde y cliente en procesos separados (F2-J02)
  j10/                  publicar en el origen; el borde lee y rechaza PUT/DELETE (F2-J10)
  j03/                  congela invalidar y revalidar; la expulsión LRU se ve en el log (F2-J03)
  j04/                  borde apagado e invalidación perdida, con evidencia en logs/ (F2-J04)
  j05/                  partición de borde-1 contra el origen; STALE_LIMIT dentro y fuera (F2-J05)
  j13/                  las tres pautas: N bordes, M clientes, pedidos a la vez (F2-J13)
  cmd/origen, cmd/borde, cmd/cliente, cmd/directorio, cmd/demo, cmd/dosfallos, cmd/panel, cmd/expo, cmd/arranque, cmd/linea, cmd/j01, cmd/j02, cmd/j03, cmd/j04, cmd/j05, cmd/j10, cmd/j13   ejecutables
  config.json           configuración de ejemplo (3 bordes, 4 clientes)
  config.directorio.json  la de ejemplo más tres directorios (26 dic)
  config.respaldo.json  la de ejemplo más el respaldo en 127.0.0.1:8110 y su carpeta (28 dic)
  config.docker.ciudades.json  para Docker: respaldo, tres directorios con DNS en el 53 y tres bordes en el 80, uno por ciudad (28 dic; el tercero, 1 ene)
  config.dosfallos.json  tres orígenes (`origenes`), intermedia con `salto_al_origen`, tres bordes y tres directorios, en 127.0.0.1 (1 ene)
  dosfallos/            diez procesos; mata cada par de tipos de nodo y comprueba lectura, publicación y recuperación (1 ene)
  panel/                la página de la exposición: orígenes, cachés, directorios, lector, historial y nodos (1 ene)
  expo/                 la red de la exposición en esta máquina, sin Docker: once procesos y la página (1 ene)
  config.docker.expo.json  la red de la exposición en Docker: tres orígenes, intermedia con salto, tres ciudades (1 ene)
  config.docker.json    mismas piezas, IP de la red Docker 172.28.0.0/16, volumen escrito y respaldo en 172.28.0.11 (F2-R15, F2-S22)
Dockerfile              una imagen, un proceso por contenedor: origen, borde, directorio, panel o cliente (F2-R15; panel y cliente, 1 ene; iptables para EXP-J16)
docker/entrada.sh       elige el proceso; pone P20_ESCUCHA=0.0.0.0; no resuelve nombres
docker/expo.sh          la red de la exposición: un docker run, stop o start por orden; partir y reparar (EXP-R05, EXP-J16, 1 ene)
go.mod                  Módulo github.com/ChickenLittle02/Distributed_SystemFP
```

## fase2/transporte

- Qué es: el transporte TCP en claro. Es el único paquete que abre un socket.
- Dónde: `fase2/transporte/transporte.go`. Se prueba con `go test ./fase2/transporte`.
- Qué hace: `Marcar(destino, plazo)` hace un `Dial` a una IP literal. El plazo cuenta desde esa llamada y cubre `Enviar` y `Recibir`. `Enviar` escribe cuatro bytes con el largo y después el mensaje, una sola vez. Si el sistema acepta solo una parte, el ciclo termina ese mismo bloque y no abre otra conexión. `Recibir` lee el largo y luego exactamente esos bytes. Antes de leer el cuerpo, aparta un búfer del largo anunciado, hasta `MaxMensaje`. Esa reserva, y la copia entera de `Enviar`, quedan como límite desde el 31 dic (entrada «Recibir reserva el largo anunciado; queda como límite»). El tope de un envío es `MaxMensaje` (2 GiB + 1 MiB): cabe un cuerpo de 1 GB o más y las cabeceras que lo envuelven. Un largo mayor da `ErrGrande`. Los bytes no se interpretan. `Escuchar` y `Aceptar` son el otro lado: al aceptar, el plazo de esa conexión empieza de nuevo. Si la conexión se rechaza o se corta, el error es `Fallo` con clase `nodo_caido`. Si vence el plazo, la clase es `timeout`. Esas clases son las del historial de la fase 1 (`docs/codigo.md`, `fase1/borde.py` y `fase1/cliente.py`). `RenovarPlazo` vuelve a contar el plazo de esa conexión; lo llama quien atiende, antes de responder (26 dic). `IPLocalHacia` dice con qué IP sale este nodo hacia otro, sin mandar nada (26 dic). `udp.go` abre los sockets UDP del DNS: un datagrama y una respuesta, sin reintento (26 dic).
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
| `TestMensajeMayorQue16MiBViajaEntero` | Un lado envía 17 MiB con un 0 y un 0xff al inicio. El otro lee y contesta `listo`. | Llegan exactamente 17 MiB, con esos dos bytes. | El tope viejo de 16 MiB ya no corta, y el cuerpo no se trata como texto. 1 GB es F2-J17. |
| `TestLargoMayorQueMaxMensajeEsErrGrande` | El otro lado escribe cuatro bytes con largo `MaxMensaje+1` y no manda cuerpo. n=2, 3 y 4 conexiones a la vez. | Cada `Recibir` devuelve `ErrGrande`. | Un anuncio por encima del tope se rechaza al leer el largo, sin esperar el cuerpo. |
| `TestMarcarSinAceptarEsTimeout` | Un oyente en `127.0.0.1` con cola de aceptar 1 no acepta. Se llena esa cola. n=2, 3 y 4 `Marcar` a la vez, plazo 200 ms. | Cada llamada vuelve con `timeout`, en menos de 2 s. | El plazo de `Marcar` cubre el `Dial`. Un puerto cerrado da `nodo_caido`; aquí el saludo no se completa y vence el plazo. |

Corrida del 4 dic, desde la raíz del repositorio, después de `gofmt -w fase2/transporte/*.go`:

```text
go test ./fase2/transporte -count=1
ok      github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte        0.306s
```

`ok` sale solo si las seis pasaron. El proceso terminó sin error. 0,306 s alcanza para el silencio de 200 ms y no alcanza para un reintento que espere el plazo de 2 s de la conexión rechazada.

Estas pruebas no cubren el `GET` del borde, el historial ni la caché. El historial es F2-S01, el HTTP de los canales es F2-S02 y el `GET` del borde es F2-R03, probado en `fase2/borde`.

Corrida de Samy del 31 dic, en macOS. `TestMarcarSinAceptarEsTimeout` no compilaba ahí: `syscall.SOCK_CLOEXEC` solo existe en Linux, y con ese error no corría ninguna prueba del paquete. `escucharColaCorta` abre ahora el socket sin esa bandera y llama a `syscall.CloseOnExec`, que existe en los dos sistemas. La prueba comprueba lo mismo. `go test ./fase2/transporte -race -count=3` pasa en macOS, y `GOOS=linux go vet ./fase2/transporte` no da errores.

- Tareas: F2-R02 (Rubén; revisa Samy). El 31 dic se contestó la observación de la reserva: queda como límite, y las dos pruebas nuevas cubren `ErrGrande` en `Recibir` y el `timeout` dentro de `Marcar`. Samy re-revisó el 31 dic: cerrada. F2-S02 manda el HTTP por estas operaciones.


## fase2/registro

- Qué es: `Registrar(nodo, pedido_id, operacion, datos...)`, la única función que escribe el historial (F2-S01).
- Dónde: `fase2/registro/registro.go`. Se prueba con `go test ./fase2/registro`.
- Qué hace: arma `hora nodo pedido=<id> operacion clave=valor...` con los pares en el orden dado, lo agrega a `<logs>/<nodo>.log` y lo repite en consola. `Configurar` fija la carpeta; al arrancar, origen, borde y cliente le pasan `cfg.Logs` de `fase2/config.json`. `Consola(nil)` apaga la copia en pantalla (pruebas). Un `sync.Mutex` de paquete cubre `Configurar`, `Consola` y la escritura de `Registrar`: con el cerrojo tomado se crea la carpeta, se abre `<nodo>.log`, se agrega la línea, se cierra y se copia a consola. El armado de la línea ocurre antes de tomar el cerrojo. Cada llamada abre y cierra el archivo. Desde el 28 dic, si crear la carpeta, abrir, escribir o cerrar falla, la línea sale igual por consola, `stderr` anota `registro_fallo nodo=… error=… linea=…` y `Fallos()` cuenta esa línea. El nodo sigue atendiendo.
- Por qué: el README exige un solo punto de escritura y el mismo formato que `fase1/registro.py`. El cerrojo existe porque en esta fase varias goroutines pueden anotar a la vez. La decisión está en `docs/fase2/decisiones.md`, entrada «Historial nativo: una función, el mismo formato y un cerrojo». El fallo visible está en la entrada del 28 dic «El fallo de escritura del historial se ve y no detiene el nodo».
- Para qué se usa: seguir un pedido de punta a punta con `grep "pedido=<id>" logs/*.log`. Origen, borde, intermedia y cliente llaman a `Registrar`. El cliente crea el `pedido_id`; el borde y el origen lo copian.
- Qué no hace: no decide hit, miss ni invalidación, no abre sockets y no guarda el contenido de los archivos.

### Qué comprueban las pruebas

Están en `fase2/registro/registro_test.go`. Cada una escribe en una carpeta temporal y apaga la consola.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestFormatoYArchivo` | Registra una línea de `borde-1` con tres pares (`recurso`, `version`, `expira`). | La línea coincide con `hora borde-1 pedido=7d2 guarda recurso=a.txt version=1 expira=12:01:33` y el archivo `borde-1.log` contiene exactamente esa línea. | El formato del README y el destino `<nodo>.log`. |
| `TestLineasNoSeMezclan` | 50 goroutines registran a la vez en `origen`. | 50 líneas, cada una con un solo `pedido=`. | El cerrojo evita que dos escrituras partan o intercalen una línea. |
| `TestFalloDeEscrituraSeVe` | Pone un archivo donde iría la carpeta de logs y registra con n = 2, 3 y 4 goroutines, m = 4 líneas cada una. | 36 fallos contados, 36 líneas `registro_fallo` con la línea perdida, y las 36 líneas en la consola. | El fallo de disco se ve en el momento y el nodo sigue. |

Corrida del 20 dic, desde la raíz del repositorio:

```text
go test ./fase2/registro -race -count=1 -v
=== RUN   TestFormatoYArchivo
--- PASS: TestFormatoYArchivo (0.00s)
=== RUN   TestLineasNoSeMezclan
--- PASS: TestLineasNoSeMezclan (0.00s)
PASS
ok      github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro        1.018s
```

Qué hace el código que se corrió: `Registrar` arma la línea y, bajo el cerrojo, la agrega al archivo del nodo. Qué comprueban las pruebas: el formato y el archivo, y que 50 escrituras juntas dejen 50 líneas enteras. Por qué el `ok` lo demuestra: si faltara un campo fijo, si el archivo no tuviera la línea, o si dos goroutines mezclaran caracteres, alguna exigencia fallaría y `go test` no imprimiría `ok`. `-race` no vio un acceso al estado del paquete sin el cerrojo. Esta corrida no mira la consola: las pruebas la apagan.

Revisado por Rubén el 20 dic. F2-S01 sigue en `[~]`: faltan los comentarios de `Dato`, `D`, `Configurar` y `Consola`, y el fallo de escritura del `.log` se ignora. Las observaciones están en la entrada de decisiones citada arriba. Al 21 dic esos cuatro ya tienen comentario, pero no la línea del tablero: `Dato` y `D` solo dicen qué son; `Configurar` dice qué entra y qué sale, y no qué hace si el otro nodo no contesta; `Consola` no dice qué entra ni qué sale. El fallo de abrir o escribir el `.log` se sigue ignorando. El 26 dic, en F2-J06, `Dato`, `D`, `Configurar` y `Consola` quedaron con la línea del tablero. El fallo de escritura del `.log` se sigue ignorando: eso no lo cierra F2-J06. El 28 dic el fallo se ve por `stderr` y lo cuenta `Fallos()`. Revisado por Rubén el 31 dic: las dos observaciones están cerradas. F2-S01 queda en `[x]`.

### Corrida del 31 dic: F2-S01, el historial y el fallo de escritura

Desde la raíz:

```text
go test ./fase2/registro -race -count=1 -v
=== RUN   TestFormatoYArchivo
--- PASS: TestFormatoYArchivo (0.00s)
=== RUN   TestLineasNoSeMezclan
--- PASS: TestLineasNoSeMezclan (0.00s)
=== RUN   TestFalloDeEscrituraSeVe
--- PASS: TestFalloDeEscrituraSeVe (0.00s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.023s
```

Qué hace el código que se corrió: `Registrar` arma la línea y, bajo el cerrojo, la agrega al archivo del nodo y la copia a consola. Si el `.log` no se puede guardar, anota `registro_fallo` por `stderr` y sube `Fallos()`. `Dato`, `D`, `Configurar`, `Consola` y `Fallos` llevan la línea del tablero. Qué comprueban las pruebas: el formato y el archivo; que 50 escrituras juntas dejen 50 líneas enteras; y que, con n=2, 3 y 4 y m=4, cada línea que no llegó al disco quede contada, dicha por `stderr` y vista en consola. Por qué el `ok` lo demuestra: si faltara un campo fijo, si el archivo no tuviera la línea, si dos goroutines mezclaran caracteres, o si el fallo de disco siguiera mudo, alguna exigencia fallaría y `go test` no imprimiría `ok`. `-race` no vio un acceso al estado del paquete sin el cerrojo. F2-S01 queda en `[x]`.

## fase2/protocolo

- Qué es: los nombres de las cabeceras y resultados, y cómo un mensaje HTTP viaja por `transporte` (F2-S02).
- Dónde: `fase2/protocolo/protocolo.go`. Se prueba con `go test ./fase2/protocolo`.
- Qué hace: `Pedir` arma una petición con `net/http` (`Request.Write`) y la manda con `Marcar`/`Enviar`/`Recibir`; lee la respuesta con `http.ReadResponse`. Una conexión lleva un solo mensaje. `LeerCuerpo` lee el cuerpo como bytes hasta `MaxCuerpo` (2 GiB). Si pasa del tope, devuelve error y no recorta. `Servir` acepta conexiones del oyente, una goroutine por conexión, y pasa cada mensaje a un `http.Handler`. Cabeceras: `X-Pedido-Id`, `X-Version`, `X-Version-Local`, `X-Misma`, `X-Resultado`, `X-Bordes-Avisados`. El aviso es `POST /_invalidar/<recurso>`. `Servir` renueva el plazo de la conexión antes de mandar la respuesta: el manejador de la intermedia puede gastar el plazo entero esperando al origen (26 dic). `TestRespuestaSaleAunqueElManejadorTarde` lo prueba con un oyente de 200 ms y un manejador de 400 ms.
- Por qué: el tablero dice que el `GET` borde→origen sale por `enviar/recibir`. Así el mismo manejador atiende el canal de los bordes y el `net/http` de quien publica. Decisión: «HTTP sobre `enviar/recibir`; el origen tiene dos oyentes». El tope de 2 GiB y el cuerpo opaco están en `docs/fase2/decisiones.md`, entrada del 20 dic «Una imagen, un `docker run` por nodo, y el cuerpo viaja como bytes».
- Para qué se usa: el borde baja y revalida con `Pedir` hacia `siguiente`. El origen avisa con `Pedir` al `canal` de cada destino. El origen escucha `origen_canal` con `Servir`. El borde escucha su `canal` con `Servir` y `Avisos`: `200` si aplicó, `202` si recibió y no aplicó. El lector abre `GET` en la `direccion` del borde (`net/http`); quien publica abre `PUT`/`DELETE` en `origen_http`. Esos dos no pasan por `Pedir`.
- Qué no hace: no abre sockets, no reintenta, no usa proxy ni sigue redirecciones. No mira si el cuerpo es texto. No decide hit, miss ni invalidación.
- Explicación: qué son los dos canales HTTP, cómo `Pedir` / `Servir` llevan el mensaje sobre `transporte`, qué es el `canal` del borde y qué hacen estas pruebas, en `docs/fase2/explicaciones.md`.

### Qué comprueban las pruebas

Están en `fase2/protocolo/protocolo_test.go`. Cada una llama a `transporte.Escuchar("127.0.0.1:0", …)`: `127.0.0.1` es esta misma máquina y el puerto `0` pide al sistema un puerto libre. Encima arranca `Servir` con un manejador de prueba. Luego `Pedir` habla con la dirección que devolvió ese oyente. No hace falta un origen ni un borde reales. El detalle de ese armado está en `docs/fase2/explicaciones.md`, «Qué hacen las pruebas de `fase2/protocolo`».

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestIdaYVueltaConCuerpoYCabeceras` | `PUT` con un byte 0 en el cuerpo, por `Pedir`/`Servir`. | Método, ruta, cuerpo, estado 201 y cabeceras iguales de ida y vuelta. | Un mensaje HTTP completo cruza `transporte` sin perderse, también con un byte 0. |
| `TestSinCuerpo304` | El manejador responde 304 y `X-Misma=si`. | Estado 304, sin cuerpo, `X-Misma=si`. | La revalidación sin bytes cruza el canal. |
| `TestNodoCaidoNoReintenta` | Se cierra el oyente y se pide, con plazo de 2 s. Corre con n = 1, 2, 3 y 4 llamadores y m = 4. | Error `nodo_caido`, y cada `Pedir` vuelve en menos de 500 ms. | El fallo de `transporte` llega tal cual. Un reintento con pausa o una espera del plazo entero no pasa. |
| `TestCuerpoBinarioMayorQue16MiB` | `PUT` de 17 MiB con 0 y 0xff al inicio. | El manejador lee esos 17 MiB y la respuesta los devuelve iguales. | El canal ya no corta en 16 MiB y no trata el cuerpo como texto. |
| `TestLeerCuerpoNoRecorta` | Lee `abcd` con tope 3, y tres bytes con 0 y 0xff con tope 3. | El primero es `ErrCuerpoGrande`. El segundo devuelve los tres bytes. | Un cuerpo grande falla entero; uno que cabe llega con sus bytes. |
| `TestRespuestaSaleAunqueElManejadorTarde` | El oyente tiene plazo de 200 ms. El manejador duerme 400 ms y responde. | `Pedir` recibe el cuerpo `tarde`. | El plazo del envío se renueva después del manejador: la intermedia puede gastar el plazo esperando al origen. |

Corrida del 20 dic, desde la raíz del repositorio:

```text
go test ./fase2/protocolo -race -count=1 -v
=== RUN   TestIdaYVueltaConCuerpoYCabeceras
--- PASS: TestIdaYVueltaConCuerpoYCabeceras (0.00s)
=== RUN   TestSinCuerpo304
--- PASS: TestSinCuerpo304 (0.00s)
=== RUN   TestCuerpoBinarioMayorQue16MiB
--- PASS: TestCuerpoBinarioMayorQue16MiB (1.28s)
=== RUN   TestLeerCuerpoNoRecorta
--- PASS: TestLeerCuerpoNoRecorta (0.00s)
=== RUN   TestNodoCaidoNoReintenta
--- PASS: TestNodoCaidoNoReintenta (0.00s)
PASS
ok      github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo        2.319s
```

Qué hace el código que se corrió: `Pedir` serializa HTTP, lo manda por `transporte` y lee la respuesta; `Servir` entrega ese mensaje al manejador. Qué comprueban las pruebas: ida y vuelta con cuerpo y cabeceras, `304` sin cuerpo, `nodo_caido` si el oyente ya cerró, 17 MiB binarios, y que `LeerCuerpo` no recorta. Por qué el `ok` lo demuestra: si el mensaje se cortara, si el `304` trajera cuerpo, si un oyente cerrado no diera `nodo_caido`, si 17 MiB no llegaran o si un cuerpo grande se recortara, alguna exigencia fallaría y `go test` no imprimiría `ok`. El `GET` del lector, el `405` del borde y el `200`/`202` del `canal` se comprueban en `fase2/borde`.

Revisado por Rubén el 20 dic. El `canal` del borde queda confirmado: `direccion` para el lector, `canal` para el aviso, `200` aplicó, `202` no aplicó. F2-S02 sigue en `[~]`: faltan comentarios públicos en `protocolo.go`, y `TestNodoCaidoNoReintenta` no mide el tiempo. Las observaciones están en la entrada de decisiones citada arriba. Al 21 dic `Pedir`, `LeerCuerpo` y `Servir` siguen con la línea del tablero. `Respuesta`, `NuevoPedidoID` y `grabadora` tienen comentario, pero no esa línea. Las constantes de cabecera y resultado siguen agrupadas, sin comentario propio. `TestNodoCaidoNoReintenta` sigue sin medir el tiempo. El 26 dic, en F2-J06, `Respuesta`, `NuevoPedidoID`, `grabadora` y los grupos de cabeceras y resultados quedaron con la línea del tablero. `TestNodoCaidoNoReintenta` sigue sin medir el tiempo: eso no lo cierra F2-J06. El 28 dic esa prueba mide el tiempo. Revisado por Rubén el 31 dic: las dos observaciones están cerradas. F2-S02 queda en `[x]`.

### Corrida del 31 dic: F2-S02, HTTP de los canales y un solo intento

Desde la raíz:

```text
go test ./fase2/protocolo -race -count=1 -v
=== RUN   TestIdaYVueltaConCuerpoYCabeceras
--- PASS: TestIdaYVueltaConCuerpoYCabeceras (0.00s)
=== RUN   TestSinCuerpo304
--- PASS: TestSinCuerpo304 (0.00s)
=== RUN   TestCuerpoBinarioMayorQue16MiB
--- PASS: TestCuerpoBinarioMayorQue16MiB (1.40s)
=== RUN   TestLeerCuerpoNoRecorta
--- PASS: TestLeerCuerpoNoRecorta (0.00s)
=== RUN   TestNodoCaidoNoReintenta
--- PASS: TestNodoCaidoNoReintenta (0.00s)
=== RUN   TestRespuestaSaleAunqueElManejadorTarde
--- PASS: TestRespuestaSaleAunqueElManejadorTarde (0.40s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	2.845s
```

Qué hace el código que se corrió: `Pedir` serializa HTTP, lo manda por `Marcar`/`Enviar`/`Recibir` y lee la respuesta. No reintenta, no usa proxy y no sigue redirecciones. `Servir` entrega ese mensaje al manejador y renueva el plazo antes de enviar. Qué comprueban las pruebas: ida y vuelta con cuerpo y cabeceras, `304` sin cuerpo, 17 MiB binarios, que `LeerCuerpo` no recorta, que un puerto cerrado da `nodo_caido` en menos de 500 ms, y que un manejador de 400 ms responde aunque el oyente tenga plazo de 200 ms. Por qué el `ok` lo demuestra: si el mensaje se cortara, si el `304` trajera cuerpo, si un reintento o la espera del plazo entero pasara de 500 ms, si 17 MiB no llegaran, si un cuerpo grande se recortara, o si el plazo del oyente cortara la respuesta tardía, alguna exigencia fallaría y `go test` no imprimiría `ok`. `-race` no vio un acceso sin protección. F2-S02 queda en `[x]`.

## Revisión del 31 dic: F2-S03, borrador de la tabla nativa

No se corrió código: F2-S03 es una tabla en `docs/fase2/decisiones.md`. Qué se leyó: la entrada del 21 dic «Tabla nativa: qué hacía Ray y qué lo sustituye», `docs/mapa-ray.md` sección «Por requisito», y la tabla vigente del 26 dic «Filas de Rubén de la tabla nativa». Qué queda demostrado: el borrador cita el mapa y no lo copia; cada fila dice qué hacía Ray, qué opciones había, cuál se eligió y qué se pierde; Rubén completó sus filas el 26 dic. La fila de hit, miss y expulsión no estaba en el borrador y sí está en la tabla vigente. F2-S03 queda en `[x]`.

## Revisión del 1 ene: F2-S11, filas de Samy de la tabla nativa

No se corrió código: F2-S11 es una tabla en `docs/fase2/decisiones.md`. Qué se leyó: la tabla vigente del 26 dic «Filas de Rubén de la tabla nativa», el borrador del 21 dic, `docs/mapa-ray.md` sección «Por requisito», las secciones 1 a 4 de `docs/fase2/diseno-nativo.md`, y el código que cada fila de Samy nombra: `fase2/cmd/origen`, `fase2/cmd/borde`, `fase2/cmd/cliente`, `fase2/cmd/directorio`, `fase2/origen/origen.go` (`destinosAviso`, `invalidar`, `get`, `servir`), `fase2/origen/replica.go` (`PonerseAlDia`), `fase2/miembros/miembros.go`, `fase2/directorio/servidor.go`, `fase2/dns/servidor.go`, `fase2/dns/resolutor.go`, `fase2/cliente/cliente.go` y `fase2/registro/registro.go`.

| Fila de Samy | Qué dice la tabla vigente | Qué hace el código de hoy | Resultado |
| --- | --- | --- | --- |
| Varios procesos | `cmd/origen`, `borde`, `cliente`; un `docker run` por nodo | Esos tres, más `cmd/directorio`. `cmd/arranque` lanza y no es un nodo | Observación (1) |
| Cómo se hablan | HTTP/1.1 sobre `transporte` | Eso vale entre nodos y con el directorio. El DNS es UDP | Observación (2) |
| Quién sabe dónde está el otro | Lista estática; añadir un nodo pide editar el archivo | Sin `directorios`, sí. Con `directorios`, el borde nuevo se anuncia | Observación (3) |
| Elegir de qué borde | Selector en el cliente; el navegador depende del DNS | El selector sigue. Hay lista viva, `-dns` y varias IP, primero las de la red | Observación (4) |
| Versiones del origen | `.estado.json` con hash y bitácora | `cargar`, `persistir`, `escanear` | Coincide |
| Origen de respaldo | Un solo escritor; «F2-J15 abierta» | El respaldo da `403` siempre. F2-J15 se cerró el 21 dic | Observación (5) |
| Invalidar, lado origen | `POST /_invalidar` en paralelo, un intento | Eso, y con `jerarquia` solo la intermedia; con directorio, los vivos | Observación (6) |
| Varios pedidos a la vez | Goroutine por conexión y `sync.Mutex` | `Origen.mu`; `get` suelta el cerrojo antes de escribir el cuerpo | Coincide |
| Si un borde falla | `http.Client` propio y el siguiente borde | Eso en `cmd/cliente`. `-dns` pregunta al directorio siguiente; el navegador puede usar la segunda IP | Observación (7) |
| Repetir un pedido | Quien llama reintenta cambiando de destino; réplica por `seq` | El cliente sí. El latido y la puesta al día vuelven al mismo destino | Observación (8) |
| Historial | `registro.Registrar`, archivo y consola | Eso, y `registro_fallo` si el `.log` no se escribe | Coincide; nota |

Qué queda demostrado: las filas de versiones, de varios pedidos y de historial coinciden con el código. Las otras ocho describen el sistema del 21 dic y no nombran el directorio, el DNS ni la jerarquía en lo que toca a esas filas. El texto de las tablas no cambió. F2-S11 sigue en `[~]`. F2-S16, F2-J09, F2-J14 y F2-J16 se revisan aparte.

## Revisión del 1 ene: F2-S16, disclosure de la fase 2

No se corrió código: F2-S16 es `ai_use.md`. Qué se leyó: ese archivo, el bloque de la fase 1, el bloque «Fase 2» del 21 y 28 dic, la casilla F2-S16, y el formato de la metodología («Trabajo asistido por IA y disclosure»). Qué queda demostrado: el bloque tiene `used`, `tools`, `activities` y `verification`; `tools` nombra `Claude Code` y `Cursor`; las actividades cubren las dos partes; la verificación nombra `-race`, procesos reales, Docker con Chromium y `--dns`, y la revisión cruzada. F2-S16 queda en `[x]`. F3-S09 se escribe en la fase 3.

## Revisión del 1 ene: F2-J09, dos ciudades en Docker

Qué se leyó: la casilla F2-J09, `fase2/config.docker.ciudades.json`, la entrada del 28 dic «Docker: las dos ciudades son dos `/24` de una red enrutada», las corridas del 28 dic y las revisiones del 31 dic de F2-S19 y F2-S20. El lector de esta corrida es un navegador: abre `http://cdn.ejemplo.com/<recurso>` y no lleva `cliente -dns`. Qué se corrió:

```text
docker build -t p20:f2-j09 .
```

En Docker, red `p20`, `fase2/config.docker.ciudades.json` montada como `/app/fase2/config.json`, un `docker run` por nodo, sin compose: tres directorios con DNS en el 53, origen, respaldo, `borde-1` en `172.28.1.21:80` y `borde-2` en `172.28.2.22:80`. Chromium (`chromedp/headless-shell`, 160.0) en cada ciudad, con `--dns 172.28.0.31` y `--disable-http-cache`. El respaldo está levantado; mientras el primario contesta, no atiende al lector. Evidencia: `logs/j09-1ene/`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| DNS de la ciudad A (`172.28.1.50`) | `172.28.1.21`, luego `172.28.2.22` | Primero el borde de esa red; van las dos IP. |
| DNS de la ciudad B (`172.28.2.50`) | `172.28.2.22`, luego `172.28.1.21` | Cada ciudad recibe primero su borde. |
| Chromium A abre `http://cdn.ejemplo.com/apunte.txt` dos veces | la URL queda en `cdn.ejemplo.com`; conecta a `172.28.1.21:80`; `borde-1` `eb7ca6` `miss` y `2af951` `hit`; el origen tiene `eb7ca6` y no tiene `2af951` | El navegador de A abre el nombre, habla con el borde de su ciudad, y el `hit` no llega al origen. |
| Chromium B abre el mismo nombre dos veces | la URL queda en `cdn.ejemplo.com`; conecta a `172.28.2.22:80`; `borde-2` `ad0807` `miss` y `68abbd` `hit`; el origen tiene `ad0807` y no tiene `68abbd` | El navegador de B hace lo mismo con el borde de su red. |
| `docker stop j09-borde-1`; Chromium A pide `apunte-2.txt` | el archivo; conecta a `172.28.2.22:80`; `borde-2` `c0013f` `miss` | Con el borde de A parado, el navegador usa la otra IP y el pedido se resuelve. |
| Ocho segundos después, DNS de A y de B | las dos ciudades reciben solo `172.28.2.22`; el directorio anota `nodo_retirado nodo=borde-1` | Un borde que deja de latir sale de la respuesta al vencer la concesión. El DNS de esa red pasa a contestar la IP del borde vivo. |
| Chromium A abre `apunte-3.txt` dos veces | conecta a `172.28.2.22:80`; `borde-2` `c9c55e` `miss` y `577503` `hit`; el origen tiene `c9c55e` y no tiene `577503` | Tras el retiro, el pedido de A se resuelve en el otro borde, y el `hit` sigue sin llegar al origen. |
| `wget` de A pide `apunte-3.txt` | `Connecting to cdn.ejemplo.com (172.28.2.22:80)`; `1df155` `hit` en `borde-2` | Un cliente HTTP, sin código de la CDN, también abre el nombre y llega al borde vivo. |
| Chromium B pide `apunte-2.txt` dos veces, con `borde-1` parado | el archivo; `borde-2` atiende; `331f7f` `hit`; el origen no tiene `331f7f` | La otra ciudad sigue pidiendo. |

Qué hace el código que se corrió: el directorio contesta `cdn.ejemplo.com` con las IP de los bordes vivos, primero las de la red de quien pregunta. Chromium pregunta ese nombre, recibe las IP y hace `GET /<recurso>` al borde, en el puerto 80. El borde crea el `pedido_id`, sirve de caché si la copia está fresca, y solo entonces no habla con el origen. Si un borde deja de latir, a los 6 s sale de la respuesta DNS.

Qué comprueba la prueba: dos ciudades, dos bordes, un origen, el DNS y dos navegadores; un `docker run` por nodo; cada ciudad recibe primero su borde; un `hit` no deja línea en el origen; al apagar el borde de A, el DNS pasa a dar el otro y el pedido se resuelve.

Por qué ese resultado demuestra la casilla: la URL queda en el nombre; el DNS anotó la pregunta de cada ciudad antes del `GET`; el `hit` tiene `pedido_id` en el borde y no en el origen; tras parar `borde-1`, A recibe el archivo de `borde-2` y el DNS de A ya no nombra `172.28.1.21`. Las dos ciudades son dos `/24` de una red, como quedó el 28 dic: si Docker las aislara, A no llegaría al borde de B. El DNS da varias IP, como un DNS de caché. F2-J09 queda en `[x]`. F2-J14 y F2-J16 se revisan aparte.

## Revisión del 1 ene: F2-J14, las seis decisiones abiertas

No se cambió ni se ejecutó código: esta casilla lee una entrada de decisiones. Qué se leyó: la entrada del 28 dic «Las decisiones que el README dejó abiertas, juntas (F2-J14)»; las entradas que cita; `docs/contrato.md`; `fase2/config.json`; y el código de cada punto: `fase2/cliente/selector.go`, `fase2/cliente/cliente.go` (`Pedir`, `llamar`, `leer`), `fase2/cmd/cliente/main.go` (`-dns`), `fase2/dns/resolutor.go` (`Bordes`), `fase2/borde/borde.go` (`guardar`, `expulsarCuerpo`, `Pedir`, `aplicarLimite`, `sinOrigen`, `pedirArriba`, `PerderAvisos`), `fase2/config/config.go` (`ParaStale`, `Validar`), `fase2/cmd/borde/main.go` (`-perder-avisos`) y `fase2/origen/origen.go` (`invalidar`).

Qué se comprobó: el selector recorre el orden de la configuración, de la lista viva o de las IP del DNS; un borde que no responde pasa al final `evitar_borde_segundos` (10 s) y no se descarta; `rechaza` pasa al siguiente; `file_doesnt_exist` es final; el cliente no habla con el origen. `capacidad` es 160 bytes; `guardar` saca al menos usado hasta que quepa; un cuerpo mayor que el tope se entrega y no se guarda; `Validar` rechaza FIFO. El `hit` hace `MoveToBack` y `guardar` hace `PushBack`: el final es la más usada. `expulsarCuerpo` saca del frente, saltando las marcas de ausencia. `STALE_LIMIT` es 60 s desde `expira`, inclusivo; una invalidada no se sirve; el peor caso con TTL 30 y azar 3 es 93 s. `sinOrigen` aplica el límite solo si el error es silencio de transporte. Un `404` del primario es contestación. Un `503 rechaza` de `siguiente` aplica el límite. `-perder-avisos` llama `PerderAvisos(true)`; el borde anota `invalidacion_perdida` y contesta `202`; el origen lo pone en `perdido=`. Sin `directorios`, las direcciones son IP literales del JSON.

Qué no cierra la casilla: la línea de expulsión dice que un `hit` mueve la copia al frente. El código la pasa al final. F2-J14 sigue en `[~]`. Quedan como nota: esa línea cita `guardar` y no nombra el `MoveToBack` del `hit`; la de invalidación perdida no nombra la cuarta huella ni el borde fuera de la lista viva. F2-S11 y F2-J16 se revisan aparte.

## Revisión del 1 ene: F2-J16, corrida del respaldo

Qué se leyó: la casilla F2-J16; la nota del 21 dic «Un solo escritor: el respaldo no publica»; las corridas del 28 dic en `docs/fase2/codigo.md` («Corrida del respaldo con el JSON de la entrega» y «Corridas en Docker (28 dic)»); `fase2/config.docker.json`; `fase2/origen/replica.go` (`PonerseAlDia`, `unaPasada`); `fase2/borde/borde.go` (`pedirArriba`); `Dockerfile` y `docker/entrada.sh`. Los logs del 28 dic no están en esta máquina. Qué se corrió:

```text
go test ./fase2/origen -race -count=1 -run 'TestRespaldoVuelveYPideLaCola|TestRespaldoSinPrimarioAtiendeConLoCargado'
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.069s

docker build -t p20:f2-j16 .
```

La imagen quedó `c5b342cb6233` (28,2 MB). Docker 29.10.0, `linux/x86_64`. Red `p20`, `fase2/config.docker.json` montada como `/app/fase2/config.json`, un `docker run` por nodo, sin compose: origen `172.28.0.10`, respaldo `172.28.0.11`, `borde-2` `172.28.0.22`. Carpetas de trabajo aisladas en `logs/j16-1ene/`, con los tres apuntes y sin `.estado.json`. En esta máquina el puerto publicado del host no llega al proceso: los pedidos salieron desde un contenedor en la misma red, por las IP de `p20`. Evidencia: `logs/j16-1ene/`.

Al arrancar, el primario recorrió la carpeta (`indice version=1 nombres=3 seq=4`) y el respaldo pidió la cola: `pide_bitacora desde=0 lineas=4 archivos=4 aplicado_hasta=4 resultado=al_dia`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| `docker stop respaldo`; `PUT` de `nuevo.txt`; `PUT` de `apunte.txt` con cuerpo `dos`; `DELETE` de `apunte-2.txt` | Los tres cambios responden `200` y `X-Respaldo: sin_respuesta`. El `PUT` de `nuevo.txt` tardó 4,03 s y el `DELETE` 4,04 s: cada uno replica el archivo y `indice.txt`, y cada intento agota el plazo de 2 s. El `PUT` de `apunte.txt` tardó 2,02 s. Origen: `timeout destino=respaldo` y `replica … resultado=sin_respuesta` en `seq` 5 a 9. | Con el respaldo apagado la línea queda y el log dice que no se entregó. Un alta o una baja mueve también `indice.txt`. |
| `docker start respaldo` | `pide_bitacora desde=4 lineas=5 archivos=3 aplicado_hasta=9 resultado=al_dia`. El primario anotó `da_bitacora desde=4 lineas=5 seq_actual=9` y bajó `nuevo.txt`, `indice.txt` y `apunte.txt`. `apunte-3.txt` no viajó. | Al volver, el respaldo pide la cola desde `aplicado_hasta`. Las cinco líneas son los tres cambios más dos de `indice.txt`. Solo viajan los archivos que cambiaron. |
| `GET` al HTTP del respaldo (`8010`) | `nuevo.txt` `200` versión 1 cuerpo `alta-j16`; `apunte.txt` `200` versión 2 cuerpo `dos`; `apunte-2.txt` `404` con `X-Version: 2`; `apunte-3.txt` `200` versión 1 con el cuerpo original. Las dos carpetas quedan con `apunte-3.txt`, `apunte.txt`, `indice.txt` y `nuevo.txt`. Los dos `.estado.json` tienen `seq` 9. | Un `GET` al respaldo devuelve el alta, la versión modificada y `404` en el borrado. El cuarto archivo no se tocó. |
| `docker stop origen`; `borde-2`, sin copia, pide `nuevo.txt` | Pedido `41671a`: `miss causa=no_esta`, `pide_origen`, `timeout destino=siguiente` a los 2,00 s, `guarda recurso=nuevo.txt version=1 bytes=8`. El respaldo anota `41671a responde recurso=nuevo.txt version=1`. El lector recibió `miss`, versión 1, cuerpo `alta-j16`, en 2,02 s. | Primario apagado y respaldo vivo: un borde sin copia recibe el archivo. `logs/` muestra el fallo del primario y la respuesta del respaldo. |
| El mismo `GET` otra vez | `hit recurso=nuevo.txt version=1 estado=fresca` en 0,02 s. El respaldo no anota otro `responde` de ese pedido. | El segundo pedido se sirve de la copia. |
| `borde-2` pide `apunte-3.txt` | Pedido `4d1c52`: `primario_apartado recurso=apunte-3.txt destino=respaldo`; `guarda`; el respaldo anota `responde`. El lector recibió `miss` en 0,02 s. | Dentro de la ventana de 2 s el borde no vuelve a esperar al primario. |
| `PUT` de `no-publica.txt` al respaldo | `403`, `X-Resultado: rechaza`; `rechaza_publicacion … causa=respaldo_no_publica`. El archivo no quedó en `contenido-respaldo`. | El respaldo no publica. |
| `PUT` al primario apagado | El lector agotó 8 s sin respuesta. | Con un solo escritor, publicar con el primario caído falla. |

Un contenedor parado da `timeout`, no `nodo_caido`: su IP deja de existir y el intento agota el plazo. Con procesos en `127.0.0.1` el puerto cerrado contesta al instante; la corrida local del 28 dic anotó `nodo_caido`. F2-J09 no se tocó: esta corrida usa `config.docker.json`, un origen, el respaldo y un borde, sin DNS ni dos ciudades.

Qué hace el código que se corrió: `cmd/origen -rol respaldo` llama a `ParaRespaldo` y, al arrancar, a `PonerseAlDia`. `unaPasada` pide `GET /_bitacora` con `X-Desde` igual a su `seq`, baja la última versión de cada nombre que cambió, y avanza `aplicado_hasta`. `put` y `delete` guardan el cambio, llaman a `avisarYReplicar`, y si el respaldo no contesta anotan `sin_respuesta` y igual responden. El respaldo rechaza `PUT` y `DELETE` con `403`. Si este nodo está pegado al origen y el primario no contesta, `pedirArriba` pide al respaldo. Mientras la ventana de 2 s vive, los pedidos van al respaldo y anotan `primario_apartado`.

Qué comprueba la corrida: dos `docker run` del mismo programa con rol distinto; respaldo apagado, tres cambios en el primario y la vuelta desde `aplicado_hasta`; primario apagado, un borde sin copia lee del respaldo; el `PUT` al respaldo da `403`.

Por qué ese resultado demuestra la casilla: si la línea no se quedara, el `PUT` no habría respondido o el log no diría `sin_respuesta`; si al volver no pidiera desde `aplicado_hasta`, `desde` no sería 4 o `apunte-3.txt` habría viajado; si el `GET` al respaldo no tuviera los tres cambios, alguna de esas lecturas fallaría; si el borde no pasara al respaldo, el primer `GET` de `nuevo.txt` sería `rechaza` y el historial no tendría `timeout destino=siguiente` ni `responde` del respaldo; si el respaldo publicara, el `PUT` no sería `403`. Las pruebas `TestRespaldoVuelveYPideLaCola` y `TestRespaldoSinPrimarioAtiendeConLoCargado` pasan con `-race`. F2-J16 queda en `[x]`.

## Revisión del 1 ene: F2-R13, código de Samy

No se cambió ni se ejecutó código: esta casilla recorre archivos. Qué se leyó: los `.go` de `fase2/registro`, `protocolo`, `origen`, `cliente`, `config`, `directorio`, `dns`, `miembros` y `demo`, y los `cmd` de origen, cliente, directorio y demo. El código de Rubén no entra: eso lo recorrió Samy en F2-S17.

Cabeceras. Los archivos de producción de `registro`, `protocolo`, `origen`, `cliente` y `config` dicen qué hacen y qué no hacen. `cmd/origen`, `cmd/directorio`, `directorio/tabla.go`, `directorio/servidor.go`, `dns/mensaje.go`, `miembros.go`, `demo.go` y `origen/indice.go` también dicen lo que no hacen, aunque no usen la palabra «Responsabilidad». Faltan el «No hace» de `fase2/dns/servidor.go` (una línea: «Servidor DNS del nombre de la CDN. Corre dentro de cada directorio.») y el de `fase2/dns/resolutor.go` (dos líneas). Cuatro archivos de prueba no tienen cabecera: `cliente/vivos_test.go`, `config/directorio_test.go`, `config/plazos_test.go` y `demo/demo_test.go`. El resto de las pruebas de Samy tiene una cabecera corta; varias no dicen lo que no hacen.

Línea del tablero. Cada función, tipo y constante pública de esos paquetes dice qué entra, qué sale y qué hace si el otro nodo no contesta. No faltó ninguna.

Decisiones visibles en el código, con entrada incompleta o solo en el mapa:

| Qué se ve en el código | Dónde está escrito hoy |
| --- | --- |
| `recursoValido`: vacío, `/`, `\`, o empieza por `.` o `_`, da `400`. Se mira antes que el método: un `PUT` con nombre inválido da `400` y no `405`. | La revisión del 20 dic de F2-S04 y el mapa de `fase2/origen`. No hay entrada propia. F2-S17 anotó lo mismo en el borde. |
| El archivo de un `PUT` se escribe encima con `os.WriteFile`. `.estado.json` sí usa temporal y `rename`. Ninguno de los dos llama a `fsync`. | La entrada del 21 dic de `.estado.json` nombra el temporal y el `rename`. No nombra la escritura en sitio del recurso ni la falta de `fsync`. F2-S17 anotó `mapa.json` sin `fsync`. |
| `clienteHTTP` pone `FallbackDelay: -1` y `DisableKeepAlives`. | El mapa de `fase2/cliente` nombra el keep-alive. `DisableKeepAlives` quedó como nota de F2-S14. `FallbackDelay: -1` no tiene entrada; F2-S17 lo anotó en `transporte`. |
| `protocolo.Pedir`: un error de `http.ReadResponse` o de `LeerCuerpo` (`ErrCuerpoGrande`) no es `*transporte.Fallo`. | El comentario de `Pedir` dice que si el otro no contesta el error es `Fallo`. No dice qué es un mensaje ilegible o un cuerpo grande. |
| `NuevoPedidoID` ignora el error de `rand.Read`. | Sin entrada. |
| El resolutor DNS arma el identificador con `math/rand`. `Servir` atiende un datagrama detrás de otro. | El mapa del DNS nombra el plazo, las 16 IP y los códigos. No nombra el identificador ni el orden de atención. |
| Si el respaldo no tiene `respaldo_http`, `cmd/origen` atiende solo el canal y se queda en `select {}`. | El comentario de `main.go`. El mapa de `fase2/cmd` no nombra `cmd/directorio` ni `cmd/demo`. |

Qué queda demostrado: las funciones públicas de Samy llevan la línea del tablero. Faltan dos cabeceras de producción del DNS, cuatro cabeceras de prueba, y hay decisiones de escritura, de nombre válido, de errores de `Pedir` y del DNS que el código ya tomó. F2-R13 queda en `[x]`: la casilla pide señalarlas. El código no cambia. Quien escribió esos archivos decide si completa el comentario o la entrada.

## Revisión del 1 ene: F2-J08, checklist de la fase 2

Qué se leyó: las ocho secciones de `docs/fase2/diseno-nativo.md`; las casillas F2-S12 a F2-S15 y F2-R09 a F2-R12, todas en `[x]`; `go.mod`; los cinco JSON de `fase2/`; `fase2/config/config.go` (`Validar`); `fase2/cliente/cliente.go` (`Pedir`, `clienteHTTP`); `fase2/cmd/cliente/main.go`; `fase2/borde/borde.go` (cabecera: baja de `siguiente`); `fase1/interfaz.py`. Qué se buscó en `fase2/`: `ray`, `singleflight`, `httputil`, `ReverseProxy`. Qué se corrió, desde la raíz:

```text
go test ./fase2/j13 -race -count=1
go run ./fase2/cmd/j13 -config fase2/config.json
```

Las ocho respuestas. Cada sección tiene casilla cerrada: Samy revisó las de Rubén (F2-R09 a F2-R12, re-revisión del 31 dic) y Rubén las de Samy (F2-S12 a F2-S15, re-revisión del 1 ene). El texto de hoy:

| Sección | Qué responde |
| --- | --- |
| 1 | HTTP/1.1 en claro. El lector y quien publica usan `net/http`. Entre nodos, el mismo mensaje viaja por `transporte`. El cuerpo es el archivo. |
| 2 | Un recurso es su nombre. La versión es un entero en `.estado.json`. El `pedido_id` recorre el pedido. Sin `directorios`, las direcciones son IP literales y la lista no cambia en caliente. |
| 3 | El transporte no reintenta. Quien llama, si reintenta, cambia de destino. El duplicado de la réplica se reconoce por `seq`; el de un pedido, por el `pedido_id` en el historial. |
| 4 | El aviso sale una vez. Cada forma de no aplicarlo deja su huella. Sin volumen el borde arranca vacío; con volumen carga, recalcula el hash y reconcilia. El canal en claro deja publicar a quien alcance el primario. |
| 5 | El primario es dueño de la versión de referencia. El respaldo copia y no cambia. Cada borde es dueño solo de su copia. El cliente no guarda copias. |
| 6 | Una lectura está completa cuando el lector recibió el resultado. Guardar en caché no cierra la publicación. |
| 7 | La partición es un corte con los programas vivos. `STALE_LIMIT` entra si nadie de arriba contestó: 60 s desde el vencimiento, inclusivos. Al volver el origen, el siguiente pedido revalida. |
| 8 | «No responde» se decide en cada llamada: `timeout` o `nodo_caido`. Un `200`, un `304`, un `404` y un `202` son contestación. |

`cifrado`. Los cinco JSON (`config.json`, `config.respaldo.json`, `config.directorio.json`, `config.docker.json`, `config.docker.ciudades.json`) tienen `"cifrado": false`. `Validar` rechaza `true` con `cifrado=true todavía no está implementado`. La corrida de J13 imprimió `cifrado=false`.

Sin Ray. `go.mod` solo nombra el módulo y Go 1.22. No hay `go.sum`. `go list -deps` de los `cmd` de origen, borde, cliente y j13 no trae un módulo externo. Ningún `.go` de `fase2/` importa Ray. Ray sigue en `fase1/`.

Lector, borde, origen. `cmd/cliente` pide `GET` a `b.Direccion` del borde. `clienteHTTP` pone `Proxy: nil` y no sigue redirecciones. El borde baja de `siguiente`. En `fase2/` no hay `singleflight`, `httputil` ni `ReverseProxy`. Las pruebas que usan `http.DefaultClient` hablan con `httptest`; el sistema no.

La página de la fase 1. `fase1/interfaz.py` importa Ray y sirve la fase 1. `fase2/` no la nombra. Esta fase se pide con el navegador, `curl` o `cmd/cliente` contra un borde.

F2-J13, 1 ene, `fase2/config.json`, procesos en `127.0.0.1`. Evidencia: `logs/j08-1ene/`.

```text
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j13	16.018s
fbb010 resultado=miss version=1 fuente=borde-1 bytes=50
73f44e resultado=miss version=1 fuente=borde-2 bytes=73
baf901 resultado=miss version=1 fuente=borde-3 bytes=76
e88e44 resultado=hit version=1 fuente=borde-1 bytes=50
3af254 resultado=miss version=1 fuente=borde-1 bytes=73
j13 n=3 m=4 cifrado=false pauta_origen=fbb010,73f44e,baf901 pauta_borde=e88e44,3af254
```

En `logs/j08-1ene/origen.log`, `fbb010`, `baf901` y `73f44e` responden a las `17:23:22.837`, cada uno su archivo. `3af254` responde `apunte-2.txt` a las `17:23:22.843`. Los `hit` siguientes no suman otro `responde`. En `borde-1`, `fbb010` es miss y guarda de `apunte.txt`; `e88e44` es `hit` de `apunte.txt`; `3af254` es miss, `pide_origen` y guarda de `apunte-2.txt`. El historial de `e88e44` no nombra `apunte-2.txt`. El de `3af254` no nombra `apunte.txt`. `cliente-1` anota `fuente=borde-1`; `cliente-2` `fuente=borde-2`; `cliente-3` `fuente=borde-3`; `cliente-4` `fuente=borde-1`.

Qué hace el código que se corrió: `Arrancar` lee N=3 y M=4 del JSON. Los tres bordes piden al origen a la vez. Después `cliente-1` y `cliente-4` piden a `borde-1` archivos distintos. Luego cada cliente hace 4 `hit`.

Qué comprueba la corrida: las tres pautas con procesos separados; un `pedido_id` por pedido; sin cruce de archivos; `cifrado=false`.

Por qué ese resultado demuestra esa parte del checklist: si un borde no hubiera pedido al origen, faltaría un `responde`; si dos clientes del mismo borde se cruzaran, `e88e44` o `3af254` nombrarían el archivo del otro; si un `hit` volviera al origen, habría un quinto `responde` de los apuntes. F2-J08 queda en `[~]`: Rubén recorrió el checklist. Falta leer juntos las ocho respuestas.

## Revisión del 31 dic: F2-S10, diagrama nativo

No se corrió código: F2-S10 es `docs/fase2/diagrama.md`. Qué se leyó: ese archivo, `docs/diagrama.md`, la sección 1 de `docs/fase2/diseno-nativo.md`, y el arranque de `fase2/cmd/origen`, `fase2/cmd/borde`, `fase2/cmd/cliente` y `fase2/cmd/directorio`. Qué queda demostrado: el diagrama nativo existe, cita el de la fase 1 y no lo reescribe; las cajas dibujadas son procesos; `net/http` y el canal están en las flechas que el código usa; el cliente no habla con el origen; la jerarquía no deja al borde saltar al origen. Qué no cierra la casilla: en la corrida plana, `POST /_replica` y `GET /_bitacora` no llegan a la caja del respaldo; el directorio y el DNS del 26 dic no están dibujados. F2-S10 sigue en `[~]`. El diagrama y el informe finales, después del código de la exposición y antes de la demostración, son FIN-S01 y FIN-J01; ese día no hay código nuevo.

## Revisión del 31 dic: F2-S12, protocolo nativo

No se corrió código: F2-S12 es la sección 1 de `docs/fase2/diseno-nativo.md`. Qué se leyó: esa sección, `docs/contrato.md`, `fase2/protocolo/protocolo.go`, `fase2/origen/origen.go`, `fase2/origen/replica.go`, `fase2/borde/borde.go`, `fase2/directorio/servidor.go`, `fase2/dns/servidor.go`, `fase2/miembros/miembros.go` y el arranque de `fase2/cmd/origen`, `fase2/cmd/borde`, `fase2/cmd/cliente` y `fase2/cmd/directorio`. Qué queda demostrado: la sección separa `net/http` del canal; el lector y quien publica usan `net/http`; borde, intermedia, origen, respaldo y directorio hablan por el canal; el DNS es UDP; las filas del 21 dic y del 26 dic coinciden con esas cabeceras y esas respuestas en lo que nombran; el cuerpo es el archivo; `X-Resultado` usa las palabras del contrato; `304` es la misma versión; el borde responde `405` y el respaldo `403`. Qué no cierra la casilla: falta el `GET` al respaldo cuando el primario calla; falta el `GET /<recurso>` del respaldo al primario tras la bitácora; la regla del JSON contradice el latido y `GET /_nodos`; las rutas internas no nombran `/_latido` ni `/_nodos`. F2-S12 sigue en `[~]`. El 31 dic, más tarde, Samy corrigió la sección 1. El 1 ene Rubén la re-revisó y cerró la casilla: «Re-revisión del 1 ene: F2-S12».

## Re-revisión del 1 ene: F2-S12

No se cambió ni se ejecutó código: esta casilla revisa un documento. Qué se leyó: la sección 1 de `docs/fase2/diseno-nativo.md` completa, las observaciones de F2-S12 del 31 dic y sus respuestas; `docs/contrato.md`; y el código que mueve esos mensajes: `fase2/protocolo/protocolo.go`, `fase2/origen/origen.go` (`Handler`, `servir`, `get`, `put`, `delete`, `invalidar`), `fase2/origen/replica.go` (`CanalHandler`, `recibirLinea`, `darBitacora`, `PonerseAlDia`, `unaPasada`), `fase2/origen/indice.go`, `fase2/borde/borde.go` (`Handler`, `Canal`, `Avisos`, `pedirArriba`, `noExiste`, `siguienteRechazo`), `fase2/directorio/servidor.go`, `fase2/dns/servidor.go`, `fase2/miembros/miembros.go`, `fase2/transporte/udp.go`, y el arranque de `fase2/cmd/origen`, `fase2/cmd/borde` y `fase2/cmd/directorio`.

Qué se comprobó: el nodo pegado al origen manda el mismo `GET /<recurso>` al respaldo, con `X-Pedido-Id` y `X-Version-Local` si revalida, solo si el primario no contestó o está apartado; un `404` del respaldo sin `X-Version`, o con una menor que la conocida, no confirma un borrado (`pedirArriba`, `noExiste`). Tras `GET /_bitacora`, el respaldo baja cada nombre cuya última línea no sea un borrado con `GET /<recurso>` al primario; la bitácora lleva `seq`, recurso, versión, hash y borrado, y no lleva bytes (`unaPasada`). JSON hay en la respuesta de `/_bitacora`, en el cuerpo y la respuesta de `/_latido`, y en la respuesta de `/_nodos`. Las rutas internas son `/_invalidar` (canal del borde y de la intermedia), `/_replica` y `/_bitacora` (`CanalHandler` del origen; el puerto `net/http` de quien publica no las tiene), y `/_latido` y `/_nodos` (canal del directorio). El `GET` hacia arriba nombra el `503` con `X-Resultado: rechaza` de la intermedia. El `PUT` nombra el `500` si no se guarda `.estado.json`, y en ese caso el aviso y la réplica salen igual. El aviso nombra el `400` si `X-Version` falta, no es un entero o es menor que 1.

Qué cierra las cuatro observaciones: quien lee solo la sección 1 ve el `GET` al respaldo, el `GET` del archivo de la puesta al día, el JSON del latido y de `/_nodos`, y las cinco rutas internas. El resto de la tabla coincide con esas cabeceras y esas respuestas: lector y quien publica por `net/http`; borde, intermedia, origen, respaldo y directorio por el canal; DNS por UDP. Quedan como nota, sin exigir cambio: la fila de la réplica no nombra el `400` de la línea mal formada, el `403` si el primario recibe una réplica, ni el `500` si no se pudo aplicar; `GET /_bitacora` da `400` si falta `X-Desde`; el `404` de la intermedia al borde de abajo no lleva `X-Version`; el DNS también acepta una pregunta de tipo cualquiera. F2-S12 queda en `[x]`. F2-S13, F2-S14, F2-S15 y F2-J08 siguen abiertas.

## Revisión del 31 dic: F2-S13, identidad, `pedido_id` y lista

No se corrió código: F2-S13 es la sección 2 de `docs/fase2/diseno-nativo.md`. Qué se leyó: esa sección, `docs/contrato.md`, `fase2/origen/origen.go`, `fase2/origen/estado.go`, `fase2/origen/replica.go`, `fase2/protocolo/protocolo.go`, `fase2/config/config.go`, `fase2/miembros/miembros.go`, `fase2/borde/borde.go`, `fase2/cliente/cliente.go`, `fase2/registro/registro.go` y el arranque de `fase2/cmd/origen`, `fase2/cmd/borde`, `fase2/cmd/cliente` y `fase2/cmd/directorio`. Qué queda demostrado: un recurso es su nombre; la versión es un entero persistido; el hash detecta un cambio en disco; el `pedido_id` lo crea el cliente o el borde y el historial lo escribe `pedido=<id>`; el colapso anota `espera_bajada junto=`; sin directorio las direcciones son IP literales y la lista no cambia en caliente; con directorio el latido, la concesión, la última lista y el DNS coinciden con el código en lo que nombran. Qué no cierra la casilla: el recorrido del `pedido_id` no nombra el respaldo ni la puesta al día; no dice que con directorio un borde nuevo se anuncia sin estar en el JSON; no dice que el cliente consulta y no late. F2-S13 sigue en `[~]`. El 31 dic, más tarde, Samy corrigió la sección 2. El 1 ene Rubén la re-revisó y cerró la casilla: «Re-revisión del 1 ene: F2-S13».

## Re-revisión del 1 ene: F2-S13

No se cambió ni se ejecutó código: esta casilla revisa un documento. Qué se leyó: la sección 2 de `docs/fase2/diseno-nativo.md` completa, las observaciones de F2-S13 del 31 dic y sus respuestas; `docs/contrato.md`; y el código que esas correcciones tienen que cubrir: `fase2/origen/estado.go` (`escanear`), `fase2/origen/origen.go` (`leer`, `servir`, `get`), `fase2/origen/replica.go` (`unaPasada`, `PonerseAlDia`), `fase2/protocolo/protocolo.go` (`NuevoPedidoID`), `fase2/config/config.go` (`Validar`, `CadaLatido`, `Concesion`), `fase2/miembros/miembros.go`, `fase2/cliente/cliente.go` (`Pedir`), `fase2/dns/resolutor.go`, `fase2/borde/borde.go` (colapso), y el arranque de `fase2/cmd/origen`, `fase2/cmd/borde`, `fase2/cmd/cliente` y `fase2/cmd/directorio`.

Qué se comprobó: un recurso es su nombre en `contenido/`. La versión es un entero que empieza en 1; `PUT` y `DELETE` la suben; un hash distinto en disco la sube en `leer` y en `escanear`; vive en `.estado.json`; borrar no quita la entrada. `NuevoPedidoID` son tres bytes en hexadecimal. `cmd/cliente` lo crea; el borde lo crea si el navegador no manda `X-Pedido-Id`; quien publica sin esa cabecera recibe uno del origen. `pedirArriba` reenvía las mismas cabeceras, incluido `X-Pedido-Id`, en el `GET` al respaldo. `recibirLinea` arranca `PonerseAlDia` con el `pedido_id` de la publicación; `unaPasada` lo manda en `GET /_bitacora` y en cada `GET /<recurso>`. Al levantar el respaldo, `cmd/origen` llama `PonerseAlDia("arranque")`. `miembros.unaRonda` llama a `protocolo.Pedir` con cabeceras `nil`. El colapso anota `pide_origen` en quien baja y `espera_bajada junto=` en los demás. Sin `directorios`, `cmd/borde` exige que el nombre esté en la lista. Con `directorios`, si el nombre no está y vienen `-direccion` y `-canal`, acepta el borde nuevo. `cmd/cliente` crea `miembros.Nueva` con `yo` nulo, llama `Consultar` y `Seguir`. Con `-dns` usa `dns.NuevoResolutor` y no arma esa vista. `Validar` exige IP literal y puerto. El latido por defecto es 2 s; la concesión, tres latidos.

Qué cierra las tres observaciones: quien lee solo la sección 2 ve el `pedido_id` hasta el respaldo y la puesta al día, el alta de un borde con directorio, y que el cliente consulta y no se anuncia. El resto de la sección coincide con el código: identidad, versión persistida, arranque estático, lista que no cambia en caliente, latido, concesión y DNS para el lector. Quedan como nota, sin exigir cambio: quien publica sin `X-Pedido-Id` recibe uno del origen; `cmd/directorio` lee por defecto `fase2/config.directorio.json`; un cambio de hash en disco sube la versión y no manda aviso; la frase «el respaldo copia la suya (sección 3)» apunta a la réplica de la sección 1. F2-S13 queda en `[x]`. F2-S14, F2-S15 y F2-J08 siguen abiertas.

## Revisión del 31 dic: F2-S14, reintentos y duplicados

No se corrió código: F2-S14 es la sección 3 de `docs/fase2/diseno-nativo.md`. Qué se leyó: esa sección, `docs/contrato.md`, `fase2/transporte/transporte.go`, `fase2/cliente/cliente.go`, `fase2/borde/borde.go` (`pedirArriba`, `traer`, `aviso`), `fase2/origen/origen.go` (`put`, `invalidar`), `fase2/origen/replica.go`, `fase2/miembros/miembros.go` y `fase2/dns/resolutor.go`. Qué queda demostrado: `Marcar` hace un solo `Dial`; el cliente reintenta en otro borde con el mismo `pedido_id` y deja una `solicitud` por intento; `file_doesnt_exist` cierra el pedido; el nodo pegado al origen prueba el respaldo una vez; un `404` del primario no se prueba en el respaldo; el borde no repite contra `siguiente`; `respuesta_invalida` y el `503 rechaza` de `siguiente` coinciden con el texto; el aviso y la réplica son un intento; `seq` menor o igual es `duplicado`; `PUT` sube la versión aunque el contenido sea igual; ningún nodo guarda los `pedido_id` vistos. Qué no cierra la casilla: la regla «siempre cambiando de destino» no cubre el latido ni la puesta al día; no nombra que `file_doesnt_exist` es final; no nombra el DNS siguiente. F2-S14 sigue en `[~]`. El 31 dic, más tarde, Samy corrigió la sección 3. El 1 ene Rubén la re-revisó y cerró la casilla: «Re-revisión del 1 ene: F2-S14».

## Re-revisión del 1 ene: F2-S14

No se cambió ni se ejecutó código: esta casilla revisa un documento. Qué se leyó: la sección 3 de `docs/fase2/diseno-nativo.md` completa, las observaciones de F2-S14 del 31 dic y sus respuestas; `docs/contrato.md`; y el código que esas correcciones tienen que cubrir: `fase2/transporte/transporte.go` (`Marcar`), `fase2/protocolo/protocolo.go` (`Pedir`), `fase2/cliente/cliente.go` (`Pedir`, `leer`, `clienteHTTP`), `fase2/dns/resolutor.go` (`Bordes`, `orden`), `fase2/borde/borde.go` (`pedirArriba`, `traer`, `sinOrigen`, `aplicarLimite`, `noExiste`, `aviso`), `fase2/origen/origen.go` (`put`, `delete`, `leer`, `invalidar`), `fase2/origen/replica.go` (`replicar`, `recibirLinea`, `aplicar`, `darBitacora`, `PonerseAlDia`, `unaPasada`), `fase2/miembros/miembros.go` (`Seguir`, `unaRonda`), y el arranque de `fase2/cmd/cliente` (`-dns`).

Qué se comprobó: `Marcar` hace un solo `Dial`; `protocolo.Pedir` marca, envía y recibe una vez. El cliente deja una `solicitud` por intento y manda el mismo `pedido_id` al siguiente borde si uno calla o responde `rechaza`. `leer` trata `404` con `X-Resultado: file_doesnt_exist` como contestación; `Pedir` no sigue a otro borde. Con `-dns`, `cmd/cliente` llama `SeguirBordes` con `dns.NuevoResolutor(...).Bordes`; si un servidor calla, da error o no da IP, `Bordes` pregunta al siguiente y deja al que falló al final `evitar_borde_segundos`; si la lista queda vacía, `Pedir` anota `rechaza` con `fuente=ninguna`. El nodo pegado al origen prueba el primario y, si no hay `200`, `304` ni `404`, prueba el respaldo una vez; un `404` del primario no entra en ese camino. Mientras `primarioHasta` vive, el `GET` va al respaldo. Un `404` del respaldo sin versión, o con una menor que la conocida, anota `respaldo_no_confirma` y llama `aplicarLimite`. Si `siguiente` calla, `traer` no vuelve a pedirle: `sinOrigen` aplica `STALE_LIMIT` (60 s desde el vencimiento, copia no invalidada). Un mensaje ilegible anota `respuesta_invalida` y `rechaza`. Un `503` con `X-Resultado=rechaza` anota `siguiente_rechaza` y aplica el límite. `invalidar` y `replicar` son un intento. `put` sube la versión aunque el contenido sea igual. `delete` de un nombre ausente da `404`. `recibirLinea` con `seq <= o.seq` contesta `duplicado`. `aplicar` no toca un archivo cuya versión local ya es mayor o igual. `darBitacora` devuelve las líneas posteriores a `X-Desde`. Si `unaPasada` falla, `aplicado_hasta` no avanza y la siguiente ocasión pide otra vez al mismo primario. `Seguir` late cada 2 s a los mismos directorios; la ronda siguiente es otro latido. Ningún paquete de origen, borde o cliente guarda los `pedido_id` vistos. El origen toca versión y bitácora bajo `o.mu`.

Qué cierra las tres observaciones: quien lee solo la sección 3 ve que «siempre cambia de destino» vale dentro de un pedido, que el latido y la puesta al día vuelven al mismo destino y no son reintentos de un pedido, que `file_doesnt_exist` es final, y que el cliente con `-dns` pasa al siguiente directorio. El resto de la sección coincide con el código. Quedan como nota, sin exigir cambio: el cliente usa un `http.Transport` propio con `DisableKeepAlives`; `DELETE` repetido da `404` si el primero ya borró; si el primario contesta un estado que no es `200`, `304` ni `404`, `pedirArriba` también prueba el respaldo. F2-S14 queda en `[x]`. F2-S15 y F2-J08 siguen abiertas.

## Revisión del 31 dic: F2-S15, aviso perdido, vuelta y confianza

No se corrió código: F2-S15 es la sección 4 de `docs/fase2/diseno-nativo.md`. Qué se leyó: esa sección, `docs/contrato.md`, `fase2/origen/origen.go` (`invalidar`, `Abrir`), `fase2/origen/replica.go` (`recibirLinea`, `PonerseAlDia`), `fase2/borde/borde.go` (`Avisos`, `PerderAvisos`, `plazoFrescura`), `fase2/borde/volumen.go`, `fase2/cmd/borde/main.go`, `fase2/cmd/origen/main.go` y la entrada del 26 dic «Directorio propio de nodos vivos». Qué queda demostrado: el aviso es un intento; `nodo_caido`, `timeout` y `202` coinciden con las tres huellas; `invalidacion_perdida` solo la escribe `PerderAvisos`; el TTL más el azar da 33 s; sin volumen el borde arranca vacío; con volumen el hash se recalcula y `Reconciliar` corre antes de los oyentes; un `sirve_obsoleta` no confirma la copia; el primario escanea al arrancar; el respaldo se pone al día; el hash de la réplica detecta un cuerpo corrupto y no uno forjado. Qué no cierra la casilla: falta la huella del aviso ilegible o con otro estado; no nombra el directorio en el aviso perdido ni en la vuelta del borde; la confianza no nombra directorio ni DNS; la reconciliación puede probar el respaldo. F2-S15 sigue en `[~]`. El 31 dic, más tarde, Samy corrigió la sección 4. El 1 ene Rubén la re-revisó y cerró la casilla: «Re-revisión del 1 ene: F2-S15».

## Re-revisión del 1 ene: F2-S15

No se cambió ni se ejecutó código: esta casilla revisa un documento. Qué se leyó: la sección 4 de `docs/fase2/diseno-nativo.md` completa, las observaciones de F2-S15 del 31 dic y sus respuestas; `docs/contrato.md`; y el código que esas correcciones tienen que cubrir: `fase2/origen/origen.go` (`invalidar`, `destinosAviso`, `put`, `delete`, `leer`, `Abrir`, `servir`), `fase2/origen/estado.go` (`escanear`), `fase2/origen/replica.go` (`recibirLinea`, `aplicar`, `PonerseAlDia`, `unaPasada`), `fase2/borde/borde.go` (`aviso`, `PerderAvisos`, `plazoFrescura`, `pedirArriba`, `reenviarAviso`, `Handler`), `fase2/borde/volumen.go` (`cargarVolumen`, `Reconciliar`), `fase2/miembros/miembros.go` (`Consultar`, `Latir`, `aplicar`, `Canal`), `fase2/directorio/servidor.go` (`latido`, `valido`, `Vigilar`), `fase2/dns/servidor.go`, `fase2/cliente/selector.go`, `fase2/transporte/transporte.go`, `fase2/transporte/udp.go`, y el arranque de `fase2/cmd/borde` y `fase2/cmd/origen`.

Qué se comprobó: `invalidar` manda un `POST` por destino, en paralelo, con el plazo del aviso. Conexión rechazada: `nodo_caido destino=<borde>`. Plazo vencido: `timeout`. `202`: clase `perdido`. Mensaje ilegible: `nodo_caido` con `causa=mensaje_ilegible`. Otro estado: `nodo_caido` con `causa=estado_<código>`. En esos casos el nombre no entra en `bordes=`; el `202` entra en `perdido=` y el silencio en `sin_respuesta=`. `aviso` con `PerderAvisos` responde `202` y anota `invalidacion_perdida`; un `POST` que no llega no escribe esa línea. Un `X-Version` ilegible responde `400` y no aplica. `plazoFrescura` suma un azar de 0 a 3 s sobre el TTL de 30. Con `directorios`, `destinosAviso` usa `miembros.Bordes()`; el directorio anota `nodo_retirado` al vencer la concesión de 6 s; el origen anota `lista_viva` cuando cambia su foto; un borde nuevo entra en el siguiente latido del origen (2 s). Sin volumen, `Nuevo` no carga copias. Con volumen, `cargarVolumen` recalcula el hash y `cmd/borde` llama `Reconciliar` después de `Consultar` y antes de abrir el canal y de `Latir`. `Reconciliar` usa `pedirArriba`: si este nodo está pegado al origen y el primario no contestó, prueba el respaldo una vez; si el respaldo trae menos versión, o un `404` sin versión o con una menor, la copia se queda. Un `200` con `sirve_obsoleta` deja lo cargado. El primario, en `Abrir`, carga `.estado.json` y llama `escanear`; no pide nada a nadie. El respaldo, al arrancar, llama `PonerseAlDia("arranque")`; si el primario calla, atiende con lo que tenía. `recibirLinea` comprueba que `X-Hash` sea el hash del cuerpo y no comprueba quién manda la línea. `Handler` del borde da `405` a `PUT` y `DELETE`; el respaldo da `403`. `aviso` no mira quién manda el `POST`. `directorio.valido` comprueba nombre, rol, encarnación e IP literales, y no quién late. `aplicar` se queda, por rol, con la encarnación mayor; `Canal` devuelve esa dirección. El DNS contesta por UDP, sin firma. `escanear` y `leer` suben la versión si el hash del disco cambió, y no llaman a `invalidar`. Un `PUT` que crea o un `DELETE` también avisan `indice.txt`.

Qué cierra las cuatro observaciones: quien lee solo la sección 4 ve la cuarta huella (`nodo_caido` con causa), el directorio en el aviso perdido y en la vuelta del borde, la confianza del latido y del DNS, y que la reconciliación prueba el respaldo. El resto de la sección coincide con el código. Quedan como nota, sin exigir cambio: la lista del origen puede tardar un latido más (hasta 2 s) después de que el directorio retire a un borde; si ningún directorio contesta, vale la última lista; la reconciliación también tira una copia si la versión coincide y el hash no. F2-S15 queda en `[x]`. F2-J08 sigue abierta: falta leer juntos las ocho respuestas.

## Re-revisión del 1 ene: F2-S10

No se cambió ni se ejecutó código: esta casilla revisa un diagrama. Qué se leyó: `docs/fase2/diagrama.md` completo, las observaciones de F2-S10 del 31 dic y sus respuestas; para comprobar las flechas, `fase2/origen/replica.go`, `fase2/config/config.go` y el camino `arriba()` de `fase2/borde/borde.go`.

Qué se comprobó: en la corrida plana, el `POST /_replica/<recurso>` sale del primario y llega al respaldo; el `GET /_bitacora` y los `GET /<recurso>` de la puesta al día salen del respaldo y llegan al primario. La sección aparte dibuja los procesos de directorio con DNS y el lector que abre `cdn.ejemplo.com`; lo identifica como navegador o como `cmd/cliente -dns`. En la jerarquía, el `GET` de la intermedia puede ir al respaldo si el primario no contesta. Esto coincide con las rutas, roles y destinos de las funciones inspeccionadas.

Qué cierra las dos observaciones: ya no quedan flechas de réplica apuntando a cajas vacías ni faltan el directorio y el DNS. El lector está identificado como proceso aunque no tenga una caja independiente. El `GET` jerárquico al respaldo sí está dibujado. F2-S10 queda en `[x]`; FIN-S01 y FIN-J01 siguen siendo el diagrama y el informe finales de otra etapa.

## Revisión del 31 dic: F2-S19, DNS, directorio, `indice.txt` y demo

Qué se leyó: `fase2/dns` (`servidor.go`, `resolutor.go`, `dns_test.go`), `fase2/directorio`, `fase2/origen/indice.go`, `fase2/demo/demo.go`, `fase2/cmd/cliente` (`-dns`), `fase2/cmd/demo`, `fase2/config.docker.ciudades.json`, y las entradas del 26 y 28 dic. Qué se corrió:

```text
go test ./fase2/dns ./fase2/directorio ./fase2/demo ./fase2/origen ./fase2/miembros ./fase2/cliente -race -count=1
go run ./fase2/cmd/demo
docker build -t p20:f2-s19 .
```

Las pruebas pasan. La demo cumplió los siete pasos: 29 vueltas, 0 fallidas; el DNS retiró el borde a los 5,4 s; el respaldo contestó 12 veces; `directorio-3` resolvió 10 veces.

En Docker, red `p20`, `fase2/config.docker.ciudades.json`, un `docker run` por nodo, imagen `p20:f2-s19`. El lector no usó `cliente -dns`: Chromium y `wget` abrieron `http://cdn.ejemplo.com/<recurso>` con `--dns 172.28.0.31`. Evidencia: `logs/s19-31dic/`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| Ciudad A pregunta el nombre | DNS `172.28.1.21,172.28.2.22` | Primero el borde de esa red; van las dos IP. |
| Ciudad B pregunta el nombre | DNS `172.28.2.22,172.28.1.21` | Cada ciudad recibe primero su borde. |
| `wget` A, `apunte.txt` dos veces | `5ea43e` `miss` en `borde-1`; `7627ed` `hit`; el origen un solo `GET` | Un hit no llega al origen. El lector solo abrió el nombre. |
| Chromium A abre `apunte.txt` e `indice.txt` | el archivo y los tres nombres | El navegador no nombra al borde ni lleva código de la CDN. |
| Chromium B abre `apunte.txt` | `7d857a` `hit` en `borde-2`; el archivo | El navegador de B habla con la CDN. En ese momento `borde-1` ya había salido, así que el DNS dio solo `172.28.2.22`. Con los dos bordes vivos, `nslookup` de B había dado primero `172.28.2.22`. |
| `docker stop borde-1`; `wget` A enseguida | `Host is unreachable` | `wget` solo prueba la primera IP. |
| Chromium A, el mismo momento | el archivo; `b983ba` en `borde-2`; no hay `contesta_dns` nueva de `172.28.1.60` | Chromium guarda las dos IP y usa la segunda, como un navegador. |
| 8 s después, DNS de A | solo `172.28.2.22`; `wget` pide `apunte-2.txt` a `borde-2` | Un borde que deja de latir sale de la respuesta al vencer la concesión. |

Qué no cierra la casilla: `cmd/demo` y `cliente -dns` llevan resolutor y selector; la casilla y este mapa siguen diciendo «DNS mínimo» y «una sola IP»; la lista de la casilla es la de F2-J12 y con directorios el DNS da los vivos. F2-S19 sigue en `[~]`. F2-S20 y F2-J09 no se cierran aquí. El 31 dic, más tarde, Samy contestó las tres: `docs/fase2/decisiones.md`, entrada «Observaciones de Rubén sobre el diseño, el diagrama y el DNS: qué cambió». El 1 ene Rubén las re-revisó y cerró la casilla: «Re-revisión del 1 ene: F2-S19».

## Re-revisión del 1 ene: F2-S19

No se cambió código de producción. Qué se leyó: `fase2/dns/servidor.go` (`Contestar`, `elegir`), `fase2/cmd/cliente` (`-dns`), `fase2/demo/demo.go` (el lector usa `dns.Resolutor`), la sección `fase2/dns` de este mapa, el dibujo «Con directorios y DNS» de `docs/fase2/diagrama.md`, y la casilla F2-S19. Qué se corrió:

```text
go test ./fase2/dns -race -count=1
```

Salió `ok` en 1,2 s.

Qué hace el código que se corrió: `Contestar` arma la respuesta DNS de `cdn.ejemplo.com`. `elegir` toma los bordes vivos que atienden en el puerto del lector, pone primero los de la red de quien pregunta y rota dentro de cada grupo. El TTL de la respuesta es 1 s. No viaja el archivo. Qué comprueba la prueba: el paquete `fase2/dns` entero, con el detector de carreras. La tabla de arriba dice qué exige cada prueba: la primera IP es la de la red, salen todas, un borde en otro puerto no sale, el cliente DNS de Go lee esas IP, los códigos (`NOERROR`, `NXDOMAIN`, `FORMERR`, `NOTIMP`, `SERVFAIL`) coinciden, la respuesta cabe en 512 bytes, y un servidor mudo se prueba una sola vez. Por qué el `ok` lo demuestra: si el servidor devolviera una sola IP, `TestPrimeroElBordeDeLaRed` no vería las n; si no mirara la red, la primera IP no sería la de quien pregunta; si reenviara el archivo, la respuesta pasaría de 512 bytes.

Qué cierra las tres observaciones. El mapa de esta sección ya dice que `cliente -dns` es una herramienta de prueba y que el lector es un navegador. La frase «DNS mínimo» no está en esta sección: queda solo en el párrafo del 31 dic, que cuenta lo que ese día seguía abierto. La casilla conserva el título «una sola IP» y «la lista de F2-J12», y la nota del 26 dic, confirmada el 31, dice que eso vale como todas las IP de los bordes vivos. F2-S19 queda en `[x]`. No se volvió a levantar Docker: el código de `fase2/dns` no cambió desde la corrida de Chromium del 31 dic. F2-S10, F2-S12, F2-S13, F2-S14 y F2-S15 siguen en `[~]`.

## Revisión del 31 dic: F2-S20, el navegador abre el nombre de la CDN

Qué se leyó: la casilla F2-S20, `fase2/config.docker.ciudades.json`, `fase2/dns`, `fase2/cmd/directorio`, `fase2/cmd/borde`, y las corridas del 28 dic y de F2-S19. El lector de esta casilla es un navegador: abre el nombre y no lleva `cliente -dns`. Qué se corrió:

```text
docker build -t p20:f2-s20 .
```

En Docker, red `p20`, `fase2/config.docker.ciudades.json` montada como `/app/fase2/config.json`, un `docker run` por nodo: tres directorios con DNS en el 53, origen, respaldo, `borde-1` en `172.28.1.21:80` y `borde-2` en `172.28.2.22:80`. Chromium (`chromedp/headless-shell`, 160.0) en cada ciudad, con `--dns 172.28.0.31` y `--disable-http-cache`, para que el segundo pedido llegue al borde. Se lee lo que muestra por el puerto de depuración, desde otro contenedor de la misma red. El navegador no usó `cliente -dns`. Evidencia: `logs/s20-31dic/`.

Un `wget` de la ciudad A pidió antes `apunte.txt` para comprobar que el nombre llegaba al borde. Esa copia venció a los 30 s. El par limpio de miss y hit del navegador es `apunte-2.txt`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| Chromium A abre `http://cdn.ejemplo.com/apunte-2.txt` | la página muestra el archivo; `location.hostname` es `cdn.ejemplo.com`; conecta a `172.28.1.21:80`; DNS de `172.28.1.60` da `172.28.1.21,172.28.2.22`; `borde-1` `3528f3` `miss`; el origen un `GET` de ese pedido | El navegador abre el nombre. El DNS ya contestó la IP. La URL no nombra al borde. El archivo sale del borde de esa ciudad. |
| Chromium A recarga el mismo nombre, copia fresca | el mismo archivo; `borde-1` `ea569b` `hit ... estado=fresca`; el origen no tiene `ea569b` | Un `hit` del navegador no deja línea en el origen. |
| Chromium A abre `apunte.txt` dos veces | el archivo; `698510` revalida (la copia del `wget` ya había vencido) y `95a57d` `hit`; el origen tiene `698510` con `misma=si` y no tiene `95a57d` | El segundo pedido, ya fresco, tampoco llega al origen. |
| Chromium A abre `indice.txt` dos veces | los tres nombres; `98e8f5` `miss`; `f6bf5e` `hit`; el origen no tiene `f6bf5e` | `indice.txt` es un archivo más para el navegador. |
| Chromium B abre `http://cdn.ejemplo.com/apunte-2.txt` dos veces | el archivo; `location.hostname` es `cdn.ejemplo.com`; conecta a `172.28.2.22:80`; DNS de `172.28.2.60` da `172.28.2.22,172.28.1.21`; `borde-2` `42ede2` `miss` y `f395e2` `hit`; el origen tiene `42ede2` y no tiene `f395e2` | El navegador de la otra ciudad también abre solo el nombre, habla con el borde de su red, y el `hit` no llega al origen. |

Qué hace el código que se corrió: el directorio contesta `cdn.ejemplo.com` con las IP de los bordes vivos. Chromium pregunta ese nombre, recibe las IP y hace `GET /<recurso>` al borde, en el puerto 80, sin escribir la IP en la URL. El borde crea el `pedido_id`, sirve de caché si la copia está fresca, y solo entonces no habla con el origen.

Qué comprueba la prueba: que un navegador, con nuestro DNS y sin código de la CDN, abre `http://cdn.ejemplo.com/<recurso>`, ve el archivo, y que un `hit` no aparece en el historial del origen.

Por qué ese resultado demuestra la casilla: la URL que queda en el navegador es el nombre; el DNS anotó la pregunta de la IP de Chromium antes del primer `GET`; el `hit` tiene `pedido_id` en el borde y no en el origen. `cliente -dns` no entra en esta corrida.

Qué no cierra esta revisión: F2-J09 (las dos ciudades como corrida conjunta) se revisa aparte. El navegador de la máquina, fuera de Docker, sigue sin apuntar a nuestro DNS: eso pide permisos de administrador. F2-S20 queda en `[x]`.

## fase2/config

- Qué es: lectura de `fase2/config.json` (F2-J01, F2-J12, F2-R06, F2-R17, F2-R23, F2-R24). La corrida en contenedores usa `fase2/config.docker.json`, con las mismas claves e IP de la red Docker (F2-R15).
- Dónde: `fase2/config/config.go`. Se prueba con `go test ./fase2/config`. El JSON de ejemplo es `fase2/config.json`; el de Docker es `fase2/config.docker.json`. Desde el 1 ene ese JSON de Docker nombra `respaldo` `172.28.0.11:8110`, `respaldo_http` `172.28.0.11:8010` y `respaldo_contenido` `contenido-respaldo`. `TestConfigDockerNombraRespaldo` lo carga y pide `ParaRespaldo`.
- Qué hace: direcciones del origen (`origen_http` para publicar, `origen_canal` para el canal), `siguiente` (a quién pide el borde; vacía usa `origen_canal`), `respaldo` (canal del respaldo: F2-R17 lo lee y el primario le entrega cada línea, F2-S23), `respaldo_http` y `respaldo_contenido` (puerto `net/http` y carpeta del proceso respaldo; `ParaRespaldo` copia la configuración con esa carpeta), `jerarquia` e `intermedia` (`nombre`, `canal`, `siguiente`), lista de bordes con `direccion` (lector) y `canal` (avisos), `clientes`, TTL, `STALE_LIMIT` (`stale_limit_segundos`; vacía queda en 60), `ttl_ausencia_segundos` (marca de un 404; vacía queda en 10), `capacidad` (bytes por caché; vacía queda en 160), `expulsion` (solo `LRU`; `FIFO` se rechaza), plazo, `ventana_primario_segundos` (vacía queda igual que el plazo; F2-R17), `volumen` (carpeta del mapa; vacía arranca vacío). `HaciaArriba` es la dirección del `GET`. `SiguienteDelBorde` es la intermedia si `jerarquia`, si no `HaciaArriba`. `SiguienteDeIntermedia` es `intermedia.siguiente` o `origen_canal`. `DestinosAviso` es la intermedia sola si `jerarquia`; si no, la lista de bordes. `ParaBorde` y `ParaIntermedia` copian la configuración con `siguiente` ya resuelta. `DireccionEscucha` deja la IP de la configuración, o pone `P20_ESCUCHA` y conserva el puerto si esa variable es una IP literal. `P20_TTL`, `P20_STALE_LIMIT` y `P20_CAPACIDAD` los cambian en una corrida. Rechaza `cifrado=true`. `jerarquia` sin nombre y canal de la intermedia no arranca. `ParaTTLAusencia` devuelve ese plazo. `ParaVentanaPrimario` devuelve la ventana; vacía, el plazo. `ParaStale` devuelve el límite; vacía o ≤0, 60 s. `Plazo` es un intento. `PlazoArriba`, `PlazoCliente` y `PlazoAviso` salen de él: cada nivel espera más que el de abajo (26 dic; `TestPlazosPorNivel`, los cuatro casos con y sin respaldo e intermedia). `directorios` (nombre y canal de cada uno; vacía, arranque estático) y `latido_segundos` (vacía queda en 2). Con directorios, `bordes` y las direcciones del origen pueden faltar, y el plazo del cliente cuenta siempre el intento al respaldo. Para el DNS: `dns` en cada directorio, `nombre_cdn` (vacía, `cdn.ejemplo.com`), `puerto_lector` (0, 80) y `red_bits` (0, 24).
- Por qué: arranque estático; N y M salen de aquí, no del código. Cada caché tiene una sola dirección de arriba (`docs/fase2/decisiones.md`, «Caché intermedia: una `siguiente` por nodo» y «Cada caché pide a `siguiente` y la intermedia no atiende clientes»). En Docker el socket se abre en `0.0.0.0` y las llamadas siguen usando la IP literal (`docs/fase2/decisiones.md`, entrada del 20 dic «Una imagen, un `docker run` por nodo, y el cuerpo viaja como bytes»). El plazo y la ventana son dos claves: el plazo mide la espera de un `GET`; la ventana mide cuánto queda apartado el primario. Si la ventana saliera del plazo, subir uno movería el otro. Si la clave falta, `Cargar` copia el plazo: un JSON viejo no arranca con ventana 0. El detalle, con palabras propias, está en `docs/fase2/explicaciones.md`, «Si el primario no contesta, el nodo pegado al origen pide al respaldo».
- Qué comprueban las pruebas de esta pieza, además de las de capacidad: `TestCapacidadYPoliticaPorDefecto` carga un JSON sin `capacidad` y obtiene 160 y `LRU`, y sin `volumen` deja la carpeta vacía. `TestP20Capacidad` con `P20_CAPACIDAD=4` obtiene 4. `TestSiguienteYJerarquia` carga el JSON plano y obtiene `siguiente` = `origen_canal` y el aviso a `borde-1`; con `jerarquia`, el borde pide a `127.0.0.1:8104`, la intermedia al origen, y el aviso va a `intermedia`. `TestJerarquiaSinIntermediaNoArranca` rechaza `jerarquia` sin canal. `TestDireccionEscucha` sin variable deja `172.28.0.10:8000`; con `P20_ESCUCHA=0.0.0.0` obtiene `0.0.0.0:8000`; con `P20_ESCUCHA=origen` deja la IP, porque un nombre no es escucha. `TestCapacidadYPoliticaPorDefecto` también exige que, sin `ventana_primario_segundos`, la ventana quede igual que el plazo (`timeout_segundos` 1 en ese JSON), y que sin `stale_limit_segundos` el límite quede en 60. Si esas igualdades no se cumplen, `go test ./fase2/config` no imprime `ok`.

## fase2/origen

- Qué es: el origen nativo (F2-S04, S06, S07, S21, S22, S23, S24). Un `http.Handler`.
- Dónde: `fase2/origen/origen.go`, `fase2/origen/estado.go`, `fase2/origen/replica.go`, `fase2/origen/sucesion.go` y `fase2/origen/busca.go`; ejecutable en `fase2/cmd/origen`. Se prueba con `go test ./fase2/origen`. Arranque: `go run ./fase2/cmd/origen -config fase2/config.json` (primario, sin respaldo). Con respaldo: `fase2/config.respaldo.json`, el primario igual y el otro proceso con `-rol respaldo`. `-rol respaldo` con `config.json` no arranca: falta la dirección `respaldo`. En Docker, `config.docker.json` nombra el respaldo; el segundo contenedor es `origen -rol respaldo`.
- Qué hace: `GET /<recurso>` entrega el archivo con `X-Version`; con `X-Version-Local` igual responde `304` sin cuerpo (revalidación); `404` con `X-Resultado=file_doesnt_exist` si no existe. Desde el 1 ene, si el escritor no conoce el nombre, lo busca en las réplicas; el `404` sale cuando ninguna lo tiene. `PUT` crea o reemplaza y sube la versión (siempre, aunque el contenido sea igual); `DELETE` borra y la sube. Desde el 1 ene, el `DELETE` de un nombre que nadie vivo tiene contesta `404` y deja el borrado anotado (versión 1, `existe=false`, `causa=sin_copia_viva`); borrar otra vez lo ya borrado sigue siendo `404` sin cambiar nada. El `PUT` lee el cuerpo con `protocolo.LeerCuerpo`: un archivo de 1 GB o más entra entero; si pasa de 2 GiB responde 413 y no escribe un archivo recortado. El cuerpo no se mira para ver si es texto. Después de ambos avisa en paralelo con `POST /_invalidar/<recurso>` a `DestinosAviso`: la lista de bordes en la corrida plana, o solo la intermedia si `jerarquia`. Anota `invalidar … bordes=<aplicaron> perdido=<202> sin_respuesta=<sin contestar>`. El origen no ve la caché del borde: anota lo que volvió por el socket. Un mensaje que de verdad no llega deja `sin_respuesta=` y `timeout` o `nodo_caido`; `invalidacion_perdida` la escribe el borde solo con `PerderAvisos`. El detalle está en `docs/fase2/explicaciones.md`, «Invalidación perdida: qué queda en el historial». La versión empieza en 1 y sube si el hash cambia en disco por fuera. El mismo `Handler` atiende `origen_http` (publicar, `net/http`) y `origen_canal` (bordes, `protocolo.Servir`). Desde el 26 dic, el `404` de un archivo borrado lleva `X-Version` con la versión del borrado, en el primario y en el respaldo; el de un nombre desconocido no lleva ninguna (`Test404DiceEnQueVersionSeBorro`). Desde el 26 dic mantiene además `indice.txt`, la lista de archivos (sección «Lista de archivos»).
- Por qué: el origen es dueño de la versión de referencia (`docs/decisiones.md`, revisión de «Hash del contenido»). Publicar no pasa por la caché. Las decisiones de esta fase están en `docs/fase2/decisiones.md`, entradas «Origen: versión, `PUT` y aviso», «Pedidos simultáneos en el origen (propuesta para F2-J11)» y «HTTP sobre `enviar/recibir`; el origen tiene dos oyentes».
- Para qué se usa: el borde baja y revalida con `GET` al canal. Quien publica usa `PUT`/`DELETE` en el puerto HTTP. El lector no habla con el origen.
- Concurrencia: un cerrojo protege la tabla de versiones y la lectura de disco; no se sostiene mientras se envía el archivo ni mientras se avisa (propuesta de F2-J11).
- Estado en disco (F2-S24, desde el 21 dic, `fase2/origen/estado.go`): la tabla de versiones, `seq` y la bitácora se escriben en `<contenido>/.estado.json` en cada `PUT`, `DELETE` y subida de versión por cambio en disco (temporal y renombrar, bajo el cerrojo). Al arrancar se leen; el primario pasa además por cada archivo de la carpeta (`escanear`) para que un archivo nuevo o cambiado con el proceso caído suba de versión y deje su línea. Un `.estado.json` roto hace que `Abrir` devuelva error y `cmd/origen` no arranque. Decisión: entrada del 21 dic «La versión, el hash y la bitácora del origen viven en `.estado.json`».
- Primario y respaldo (F2-S22, S23, desde el 21 dic, `fase2/origen/replica.go`): `cmd/origen -rol primario|respaldo`. Solo el primario publica; el respaldo responde `403` con `X-Resultado: rechaza` a `PUT` y `DELETE` y anota `rechaza_publicacion`. Tras cada cambio, `avisarYReplicar` manda a la vez el aviso a los bordes y la línea al respaldo (`POST /_replica/<recurso>`, un intento); la respuesta lleva `X-Respaldo` (`aplicado`, `duplicado`, `hueco`, `sin_respuesta`, `sin_respaldo`) y el primario anota `replica … resultado=`. El respaldo aplica solo la línea siguiente a su `aplicado_hasta` (anota `aplica_bitacora`); si hay hueco contesta `409` y se pone al día con `GET /_bitacora` (`X-Desde`), bajando solo la última versión de cada nombre (`pide_bitacora … archivos=… aplicado_hasta=… resultado=al_dia`; el primario anota `da_bitacora`). Lo hace también al arrancar, un intento. El respaldo sirve `GET` con el mismo contrato (`200`, `304`, `404`) y no sube versiones por su cuenta. Las dos rutas internas solo existen en `CanalHandler`. Decisión: entrada del 21 dic «Un solo escritor: el respaldo no publica». El 21 dic Rubén la aceptó. El 1 ene, después de EXP-J16, se dejó la idea de conservar la versión más alta al sincronizar, con un solo escritor; EXP-R06 la revisa cuando vuelve a haber origen. El código de `aplicar`, `imponer` e `igualarCon` no cambió. Entrada «Al sincronizar, la versión más alta, con un solo escritor». El mismo día se dejó escrito que el núcleo no se parte y que `igualarCon` puede perder un archivo que solo tenía el origen caído. Entrada «El núcleo de orígenes no se parte; caída, asunción y vuelta». El mismo día, más tarde, `busca.go` hace que el `PUT` espere a una réplica, que un `GET` del escritor busque en las réplicas si no tiene el archivo, y que el que vuelve ofrezca antes de igualarse. Entrada «El `PUT` espera a una réplica; si el origen no tiene el archivo, lo busca». El mismo día, más tarde aún, el `DELETE` de un nombre que nadie vivo tiene deja el borrado anotado. Entrada «El `DELETE` sin copia viva deja el borrado anotado». El mismo día, después, `aplicar` borra el archivo cuando llega un `DELETE` aunque la versión local no sea menor. Entrada «Al ponerse al día, el `DELETE` borra el archivo aunque la versión no suba». El 2 ene se añadieron `TestVuelveYCopiaLaVersionQueElEscritorModifico` y `TestVuelveYOfreceVersionMasAlta`. Entrada «Pruebas de la vuelta: archivo modificado y versión más alta».
- Qué no hace: no guarda copias, no aplica TTL ni `STALE_LIMIT`, no reintenta un aviso ni una línea. El respaldo no se vuelve primario. Nombres con `/`, `..` o que empiecen por `.` o `_` dan `400`.
- Explicación: versión, `GET`, `PUT`, `DELETE` y el cerrojo, en `docs/fase2/explicaciones.md`.

### Qué comprueban las pruebas del estado y del respaldo

Están en `fase2/origen/replica_test.go`. Cada una arma uno o dos orígenes con su carpeta temporal y, si hace falta, el canal real de `transporte` en `127.0.0.1`. Si la igualdad no se cumple, `go test` no imprime `ok`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestEstadoSobreviveAlReiniciar` | `PUT a` dos veces, `PUT b`, `DELETE b`; reabre el primario sobre la misma carpeta. Después cambia `a.txt` en disco y vuelve a abrir. | `a.txt` v2 y `304` con `X-Version-Local: 2`; `b.txt` `404` y su nuevo `PUT` es v3; tras el cambio en disco, v3, la última línea es esa, y un borde con v2 recibe `200` con los bytes nuevos. | Un reinicio no vuelve a numerar desde 1 ni responde `304` con otros bytes. |
| `TestEstadoIlegibleEsError` | Escribe `{roto` en `.estado.json` y abre. | `Abrir` devuelve error. | Un estado roto no se ignora en silencio. |
| `TestRespaldoNoPublica` | `PUT` y `DELETE` contra el respaldo. | `403`, `X-Resultado: rechaza`, la línea `rechaza_publicacion`, y el archivo sigue igual. | Un solo escritor. |
| `TestReplicaVariosPublicadoresALaVez` | n = 2, 3 y 4 publicadores a la vez, m = 4 cambios cada uno (altas, reemplazos y un borrado). | La tabla y el `seq` del respaldo son iguales a los del primario; cada archivo vivo da sus bytes y cada borrado `404` en el respaldo. | Con líneas que llegan desordenadas, el hueco y la puesta al día dejan los dos almacenes iguales. |
| `TestRespaldoRevalidaComoElPrimario` | `PUT`, después `GET` al respaldo con `X-Version-Local` 1 y 0. | `X-Respaldo: aplicado`; `304` sin cuerpo y `200` con el archivo. | El respaldo cumple el contrato de lectura que usa F2-R17. |
| `TestRespaldoVuelveYPideLaCola` | Con el respaldo apagado: se crea uno, se modifica otro, se borra un tercero; un cuarto no se toca. Se levanta el respaldo. | `X-Respaldo: sin_respuesta`; `da_bitacora desde=7 lineas=5 seq_actual=12`; `pide_bitacora … archivos=3 aplicado_hasta=12 resultado=al_dia`; el cuarto no viaja; almacenes iguales. | La corrida de F2-J16, con el respaldo como el que vuelve. Las cinco líneas son los tres cambios y dos de `indice.txt`. |
| `TestHuecoDisparaPuestaAlDia` | El respaldo pierde una línea y vuelve sin la puesta al día de arranque; llega la siguiente. | `X-Respaldo: hueco` y, después, el archivo perdido está en el respaldo. | No hace falta reiniciar para recuperar una línea perdida. |
| `TestMismaLineaDosVecesNoDuplica` | Manda otra vez la línea 1. | `duplicado`; `seq` y la bitácora no cambian. | Aplicar una línea dos veces no cambia nada. |
| `TestLineaConHashDistintoNoSeAplica` | Una línea cuyo hash no es el del cuerpo. | `400` y ningún archivo escrito. | Un cuerpo corrupto no entra. |
| `TestArranqueEscaneaElContenido` | Dos archivos en la carpeta antes de arrancar; el respaldo se pone al día. | `seq` 3 y almacenes iguales. | Lo que había antes de arrancar también llega al respaldo. El `seq` 3 es los dos archivos y `indice.txt`. |
| `TestRespaldoSinPrimarioAtiendeConLoCargado` | La puesta al día contra una dirección muerta. | Vuelve en menos de 1,5 s, anota `pide_bitacora … resultado=nodo_caido` y sigue sirviendo lo que tenía. | Un primario apagado no congela al respaldo. |
| `TestJerarquiaAvisaSoloALaIntermedia` | Origen con `jerarquia=true`, una intermedia falsa y dos bordes falsos; `PUT` y `DELETE`. | `X-Bordes-Avisados=intermedia` las dos veces; la intermedia recibe `v=1` y `v=2 file_doesnt_exist`; los bordes nada. | La rama de `DestinosAviso` con jerarquía (pedida en la revisión de F2-R22). |
| `TestPuestaAlDiaBorraAunqueLaVersionNoSuba` | La réplica tiene `a.txt` en versión 1, o en versión 2; se apaga; el primario anota el borrado en versión 1; la réplica vuelve y se pone al día. | `GET a.txt` en la réplica `404` con `X-Version: 1`; el archivo no está en su disco. | Un `DELETE` de la bitácora borra el archivo aunque la versión local no sea menor. |

Corrida del 21 dic, desde la raíz, después de `gofmt`: `go test ./fase2/origen -race -count=5` dio las 17 pruebas del paquete en `PASS` las cinco veces (`ok … fase2/origen 1.885s`), y `go test ./fase2/... -race -count=1` dio `ok` en los siete paquetes con pruebas. `-count=5` importa porque las pruebas con varios publicadores dependen del orden en que llegan las líneas; cinco pasadas sin fallo dicen que la puesta al día no depende de un orden en particular.

Corrida con procesos reales del 21 dic (primario, respaldo y `borde-1`, carpetas en el scratchpad). La prueba hace estos pasos:

1. Un `PUT nuevo.txt` con el respaldo recién levantado responde `X-Respaldo: hueco`: el respaldo arrancó antes de que el primario escuchara (`pide_bitacora desde=0 resultado=nodo_caido`), y el hueco lo puso al día (`pide_bitacora desde=0 lineas=4 archivos=4 aplicado_hasta=4 resultado=al_dia`).
2. Se apaga el respaldo. `PUT apunte-2.txt` y `DELETE apunte-3.txt` responden `X-Respaldo: sin_respuesta`.
3. Se levanta el respaldo y anota `pide_bitacora desde=4 lineas=2 archivos=1 aplicado_hasta=6 resultado=al_dia`. Viaja un archivo, porque la otra línea es un borrado.
4. El `PUT` al respaldo es `403`. Sus `GET` dan `apunte.txt` v1, `apunte-2.txt` v2, `apunte-3.txt` `404` y `nuevo.txt` v1, y las dos carpetas tienen los mismos archivos.
5. Se reinicia el primario: `apunte-2.txt` sigue en v2.

Revisado por Rubén el 1 ene (F2-S24). La versión, el hash y la bitácora sobreviven al proceso. Las pruebas de persistencia, estado ilegible, escaneo, vuelta del respaldo, primario caído y línea repetida pasan con `-race`. F2-S24 sigue en `[~]` hasta que Samy decida qué hacer con las observaciones de la entrada «La versión, el hash y la bitácora del origen viven en `.estado.json`»: la casilla aún habla de pedir la cola antes de publicar, de igualar el cursor con la tabla de nombres, y de que el respaldo publique con el primario caído; y `escanear` deja la línea del cambio en disco sin entregarla al respaldo vivo.

- Nota de Samy (21 dic): la prueba de jerarquía quedó en `TestJerarquiaAvisaSoloALaIntermedia`.
- Nota para Samy (20 dic, F2-R22): `TestPutDeleteInvalidanAlosBordes` y `TestInvalidacionPerdidaYBordeQueNoEsta` arman el origen sin `jerarquia`. Cubren la lista plana. No cubren `DestinosAviso` con `jerarquia=true`. Hace falta una prueba de origen en esa rama: el aviso llega a la intermedia y no a los bordes. El 21 dic esa prueba quedó en `TestJerarquiaAvisaSoloALaIntermedia`.

### Qué comprueban las pruebas

Están en `fase2/origen/origen_test.go`. `montar` arma el origen con carpeta temporal y lo sirve con `httptest`. Las peticiones usan `http.DefaultClient` contra ese servidor. Los avisos van a bordes falsos que escuchan por `transporte`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestGetRevalidaYNoExiste` | `GET`, `GET` con versión local, cambio de disco, recurso ausente, ruta `..`. | 200 v1; 304; 200 v2 con `misma=no`; 404; 400. | Versión, revalidación y no-existencia, y que no se sale de `contenido/`. |
| `TestPutDeleteInvalidanAlosBordes` | `PUT` nuevo, `PUT` igual, `DELETE`; dos bordes falsos que contestan 200. | Versiones 1, 2, 3; cada borde recibe tres avisos y el último marca `file_doesnt_exist`; `X-Bordes-Avisados=borde-1,borde-2`. | `PUT` siempre sube la versión; la invalidación recorre la lista entera. El aviso es F2-S06. |
| `TestInvalidacionPerdidaYBordeQueNoEsta` | Un borde contesta 200, otro 202, otro está cerrado. | `bordes=borde-1 perdido=borde-2 sin_respuesta=borde-3` y `nodo_caido destino=borde-3` en `origen.log`. | El caso de invalidación perdida y el de borde que no está quedan distintos. F2-S06. |
| `TestVariosBordesAlaVezCadaUnoElSuyo` | 3 «bordes» × 20 pedidos a la vez, cada borde su archivo. | Cada pedido recibe los bytes de su archivo, versión 1, 60 líneas `responde` con su `pedido_id`; sin carreras con `-race`. | El cerrojo sostiene pedidos juntos. F2-S21 pide además bordes reales (F2-J13). |
| `TestPutYGetBinarioNoSeTrataComoTexto` | `PUT` de bytes con 0 y 0xff, luego `GET`. | El disco y el `GET` devuelven exactamente esos bytes. | El origen guarda y entrega un cuerpo que no es texto. |

Corrida del 20 dic, desde la raíz del repositorio:

```text
go test ./fase2/origen -race -count=1 -v
=== RUN   TestGetRevalidaYNoExiste
--- PASS: TestGetRevalidaYNoExiste (0.01s)
=== RUN   TestPutDeleteInvalidanAlosBordes
--- PASS: TestPutDeleteInvalidanAlosBordes (0.01s)
=== RUN   TestInvalidacionPerdidaYBordeQueNoEsta
--- PASS: TestInvalidacionPerdidaYBordeQueNoEsta (0.01s)
=== RUN   TestVariosBordesAlaVezCadaUnoElSuyo
--- PASS: TestVariosBordesAlaVezCadaUnoElSuyo (0.02s)
=== RUN   TestPutYGetBinarioNoSeTrataComoTexto
--- PASS: TestPutYGetBinarioNoSeTrataComoTexto (0.00s)
PASS
ok      github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen        1.064s
```

Qué hace el código que se corrió: el `Handler` del origen atiende `GET`, `PUT` y `DELETE`; `leer` deja la versión al día con el hash; `put` y `delete` escriben o borran y suben la versión; `mu` cubre esa tabla. Qué comprueban las pruebas: versión y `304`, `PUT`/`DELETE`, aviso a bordes falsos, 60 `GET` juntos y un cuerpo binario. Por qué el `ok` lo demuestra: si el primer `GET` no trajera versión 1, si la misma versión local no diera `304`, si un `PUT` igual no subiera la versión, si un pedido concurrente recibiera el archivo de otro, o si el 0 o el 0xff cambiaran, alguna exigencia fallaría y `go test` no imprimiría `ok`. Estas pruebas no levantan `cmd/origen` ni hablan por `8100`. Nota del 21 dic: esa corrida de 5 pruebas se queda. La del mismo día, con las 17 del paquete, está más abajo.

Revisado por Rubén el 20 dic (F2-S04). El `GET`, el `PUT`, el `DELETE` y el cerrojo cumplen. F2-S04 sigue en `[~]`: faltan comentarios públicos en `origen.go`, y el `DELETE` de un archivo ausente no anota `responde`. F2-S06 y F2-J11 no se cierran con esta revisión. Las observaciones están en las entradas de decisiones citadas arriba. El 21 dic Rubén cerró F2-J11. Al 21 dic `Abrir` ya lleva la línea del tablero. `Nombre`, `Origen`, `Nuevo` y `Handler` tienen comentario, pero no esa línea completa. El `DELETE` de un archivo ausente sigue respondiendo `404` sin anotar `responde`. El 28 dic el `DELETE` ausente anota `responde ... metodo=DELETE`, y `Nombre`, `Origen`, `Nuevo` y `Handler` llevan la línea del tablero. Revisado por Rubén el 31 dic: las dos observaciones están cerradas. F2-S04 queda en `[x]`. Esta revisión no cierra F2-S06, F2-S07, F2-S09 ni F2-S21.

### Corrida del 31 dic: F2-S04, origen HTTP y el `DELETE` de un archivo que no existe

Desde la raíz:

```text
go test ./fase2/origen -race -count=1 -v
=== RUN   TestCanalVariosBordesRespuestaRevalidacionYMismoNombre
--- PASS: TestCanalVariosBordesRespuestaRevalidacionYMismoNombre (0.08s)
=== RUN   TestCanalRevalidaTrasPutIgualYTrasDelete
--- PASS: TestCanalRevalidaTrasPutIgualYTrasDelete (0.01s)
=== RUN   TestInvalidacionListaEnteraConTimeout
--- PASS: TestInvalidacionListaEnteraConTimeout (4.87s)
=== RUN   TestSiElEstadoNoSeGuardaElAvisoSaleIgual
--- PASS: TestSiElEstadoNoSeGuardaElAvisoSaleIgual (0.01s)
=== RUN   TestPrimarioYRespaldoConLectoresALaVez
--- PASS: TestPrimarioYRespaldoConLectoresALaVez (0.12s)
=== RUN   TestIndiceSigueALosNombres
--- PASS: TestIndiceSigueALosNombres (0.06s)
=== RUN   TestIndiceVacioYNombreReservado
--- PASS: TestIndiceVacioYNombreReservado (0.00s)
=== RUN   TestIndiceLlegaAlRespaldo
--- PASS: TestIndiceLlegaAlRespaldo (0.02s)
=== RUN   TestIndiceSobreviveAlReinicio
--- PASS: TestIndiceSobreviveAlReinicio (0.00s)
=== RUN   TestGetRevalidaYNoExiste
--- PASS: TestGetRevalidaYNoExiste (0.00s)
=== RUN   TestPutDeleteInvalidanAlosBordes
--- PASS: TestPutDeleteInvalidanAlosBordes (0.01s)
=== RUN   TestInvalidacionPerdidaYBordeQueNoEsta
--- PASS: TestInvalidacionPerdidaYBordeQueNoEsta (0.00s)
=== RUN   TestVariosBordesAlaVezCadaUnoElSuyo
--- PASS: TestVariosBordesAlaVezCadaUnoElSuyo (0.02s)
=== RUN   TestPutYGetBinarioNoSeTrataComoTexto
--- PASS: TestPutYGetBinarioNoSeTrataComoTexto (0.00s)
=== RUN   TestEstadoSobreviveAlReiniciar
--- PASS: TestEstadoSobreviveAlReiniciar (0.02s)
=== RUN   TestEstadoIlegibleEsError
--- PASS: TestEstadoIlegibleEsError (0.00s)
=== RUN   TestRespaldoNoPublica
--- PASS: TestRespaldoNoPublica (0.01s)
=== RUN   TestReplicaVariosPublicadoresALaVez
--- PASS: TestReplicaVariosPublicadoresALaVez (0.17s)
=== RUN   TestRespaldoRevalidaComoElPrimario
--- PASS: TestRespaldoRevalidaComoElPrimario (0.01s)
=== RUN   TestRespaldoVuelveYPideLaCola
--- PASS: TestRespaldoVuelveYPideLaCola (0.03s)
=== RUN   TestHuecoDisparaPuestaAlDia
--- PASS: TestHuecoDisparaPuestaAlDia (0.03s)
=== RUN   TestMismaLineaDosVecesNoDuplica
--- PASS: TestMismaLineaDosVecesNoDuplica (0.01s)
=== RUN   TestLineaConHashDistintoNoSeAplica
--- PASS: TestLineaConHashDistintoNoSeAplica (0.00s)
=== RUN   TestArranqueEscaneaElContenido
--- PASS: TestArranqueEscaneaElContenido (0.01s)
=== RUN   TestRespaldoSinPrimarioAtiendeConLoCargado
--- PASS: TestRespaldoSinPrimarioAtiendeConLoCargado (0.01s)
=== RUN   TestJerarquiaAvisaSoloALaIntermedia
--- PASS: TestJerarquiaAvisaSoloALaIntermedia (0.01s)
=== RUN   Test404DiceEnQueVersionSeBorro
--- PASS: Test404DiceEnQueVersionSeBorro (0.01s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.545s
```

Qué hace el código que se corrió: el `Handler` atiende `GET`, `PUT` y `DELETE`. `get` entrega el archivo, confirma la misma versión sin cuerpo, o dice que no existe. `put` escribe y sube la versión. `delete` borra y sube la versión; si el archivo no estaba, responde `404` y anota `responde ... metodo=DELETE`. `Nombre`, `Origen`, `Nuevo` y `Handler` llevan la línea del tablero. Qué comprueban las pruebas: `TestGetRevalidaYNoExiste` cubre versión, `304` y ausencia. `TestPutDeleteInvalidanAlosBordes` cubre que `PUT` y `DELETE` suben la versión. `TestCanalRevalidaTrasPutIgualYTrasDelete` entra por el canal: tras un `PUT` del mismo contenido la versión vieja ya no revalida; tras un `DELETE` la revalidación es `404` con la versión del borrado; borrar otra vez, y borrar lo que nunca existió, deja exactamente una línea `responde ... metodo=DELETE`. Las pruebas con n = 2, 3 y 4 y m = 4 cubren varios pedidos a la vez. Por qué el `ok` lo demuestra: si el `GET` no trajera versión, si la misma versión local no diera `304`, si un `PUT` igual no subiera la versión, si el `DELETE` ausente no dejara su línea, o si un pedido concurrente recibiera el archivo de otro, alguna exigencia fallaría y `go test` no imprimiría `ok`. `-race` no vio un acceso sin protección. F2-S04 queda en `[x]`. Esta corrida no cierra F2-S06, F2-S07, F2-S09 ni F2-S21.

Nota del 1 ene: el contrato del `DELETE` de un nombre desconocido cambió. Sigue contestando `404`, y ahora deja el borrado anotado. Borrar otra vez lo ya borrado sigue siendo `404` y una línea `responde`. Entrada «El `DELETE` sin copia viva deja el borrado anotado».

Revisado por Rubén el 21 dic (F2-S06). El aviso tras `PUT`/`DELETE` sale al `canal` de `DestinosAviso`, en paralelo, un intento, y distingue `200`, `202` y sin respuesta. `go test ./fase2/origen -race -count=1` pasa. F2-S06 sigue en `[~]` hasta que Samy decida qué hacer con las observaciones de la entrada «Origen: versión, `PUT` y aviso»: avisos del mismo archivo que pueden llegar al revés, cambio a mano en disco sin aviso, fallo al persistir sin aviso, pruebas con `httptest`, falta de prueba de `timeout`, y el texto de la decisión que aún habla solo de la lista de bordes. El 28 dic esas observaciones tienen respuesta. Revisado por Rubén el 31 dic: las seis están cerradas o aceptadas como límite. F2-S06 queda en `[x]`. Esta revisión no cierra F2-S07, F2-S09 ni F2-S21.

### Corrida del 31 dic: F2-S06, aviso de invalidación

Desde la raíz:

```text
go test ./fase2/origen -race -count=1 -v
=== RUN   TestInvalidacionListaEnteraConTimeout
--- PASS: TestInvalidacionListaEnteraConTimeout (4.87s)
=== RUN   TestSiElEstadoNoSeGuardaElAvisoSaleIgual
--- PASS: TestSiElEstadoNoSeGuardaElAvisoSaleIgual (0.01s)
=== RUN   TestPutDeleteInvalidanAlosBordes
--- PASS: TestPutDeleteInvalidanAlosBordes (0.01s)
=== RUN   TestInvalidacionPerdidaYBordeQueNoEsta
--- PASS: TestInvalidacionPerdidaYBordeQueNoEsta (0.01s)
=== RUN   TestJerarquiaAvisaSoloALaIntermedia
--- PASS: TestJerarquiaAvisaSoloALaIntermedia (0.01s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.576s
```

El paquete entero pasó; arriba van las pruebas del aviso. Además:

```text
go test ./fase2/borde -race -count=1 -run TestAvisoVersionMenorNoPisaAnotacion -v
=== RUN   TestAvisoVersionMenorNoPisaAnotacion
--- PASS: TestAvisoVersionMenorNoPisaAnotacion (0.07s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.090s
```

Qué hace el código que se corrió: tras un `PUT` o un `DELETE`, `invalidar` manda `POST /_invalidar/<recurso>` al `canal` de cada destino, en paralelo, un intento. Si `.estado.json` no se puede guardar, anota `no_persiste` y avisa igual. El borde escribe `avisos[recurso]` solo si la versión nueva es mayor. Qué comprueban las pruebas: la lista entera con n = 2, 3 y 4; un `202`, un `timeout` y un `nodo_caido` fuera de `bordes=`; que un fallo al persistir no deja al borde sin aviso; que con jerarquía solo avisa a la intermedia; y que un aviso de versión menor no pisa la anotación. Por qué el `ok` lo demuestra: si un destino de la lista no recibiera el aviso, si el `timeout` no quedara en el historial, si un fallo al guardar el estado cortara el aviso, o si un aviso viejo bajara la anotación, alguna exigencia fallaría y `go test` no imprimiría `ok`. `-race` no vio un acceso sin protección. F2-S06 queda en `[x]`.

Revisado por Rubén el 21 dic (F2-S07). El `GET` con `X-Version-Local` responde `304` sin cuerpo si la versión coincide, y `200` con el archivo si cambió. `go test ./fase2/origen -race -count=1` pasa. Una corrida con `cmd/origen` el mismo día confirmó el mismo contrato en `8000` y en `8100`. F2-S07 sigue en `[~]` hasta que Samy decida qué hacer con las observaciones de la entrada «Origen: versión, `PUT` y aviso»: comentario de `get`, prueba de origen más corta que el contrato, y el párrafo de Decisión que no escribe el `304`. El 28 dic esas observaciones tienen respuesta. Revisado por Rubén el 31 dic: las tres están cerradas. F2-S07 queda en `[x]`. Esta revisión no cierra F2-S09 ni F2-S21.

### Corrida del 31 dic: F2-S07, revalidación por HTTP

Desde la raíz:

```text
go test ./fase2/origen -race -count=1 -v
=== RUN   TestCanalVariosBordesRespuestaRevalidacionYMismoNombre
--- PASS: TestCanalVariosBordesRespuestaRevalidacionYMismoNombre (0.08s)
=== RUN   TestCanalRevalidaTrasPutIgualYTrasDelete
--- PASS: TestCanalRevalidaTrasPutIgualYTrasDelete (0.01s)
=== RUN   TestGetRevalidaYNoExiste
--- PASS: TestGetRevalidaYNoExiste (0.01s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.582s
```

El paquete entero pasó; arriba van las pruebas de la revalidación.

Qué hace el código que se corrió: `get` lee el archivo y la versión. Sin `X-Version-Local` responde `200` con el cuerpo. Si la versión local coincide, `304` sin cuerpo, `X-Version` y `X-Misma: si`. Si no coincide, `200` con el archivo y `X-Misma: no`. Si no está, `404`. Qué comprueban las pruebas: `TestGetRevalidaYNoExiste` cubre `304` y el cambio en disco. `TestCanalRevalidaTrasPutIgualYTrasDelete` entra por el canal: el `304` trae `X-Version: 1`; tras un `PUT` del mismo contenido la versión 1 ya no revalida y llega el archivo con versión 2; tras un `DELETE` la revalidación es `404` con `X-Version: 3`. `TestCanalVariosBordesRespuestaRevalidacionYMismoNombre` revalida con n = 2, 3 y 4 y m = 4: `304` sin cuerpo, `X-Version` y `X-Misma: si`. Por qué el `ok` lo demuestra: si el `304` trajera cuerpo, si no llevara `X-Version`, si un `PUT` del mismo contenido dejara revalidar con la versión vieja, o si un `DELETE` confirmara la copia, alguna exigencia fallaría y `go test` no imprimiría `ok`. `-race` no vio un acceso sin protección. F2-S07 queda en `[x]`.

Corrida del 21 dic, desde la raíz: `go test ./fase2/origen -race -count=1 -v` dio las 17 pruebas del paquete en `PASS` (`ok … fase2/origen 1.229s`). Qué hace el código: el mismo `Handler`, más el estado en disco y el respaldo. Qué comprueban: respuesta, aviso, invalidación perdida, borde que no está, 60 `GET` juntos, cuerpo binario, persistencia, réplica y jerarquía. Por qué el `ok` lo demuestra: si alguna de esas igualdades fallara, `go test` no imprimiría `ok`. Las de `origen_test.go` siguen sin levantar `cmd/origen` y el `GET`/`PUT` sigue por `httptest`.

Revisado por Rubén el 21 dic (F2-S09). Las tres pruebas de la casilla corren solas. F2-S09 sigue en `[~]` hasta que Samy decida qué hacer con las observaciones de la entrada «Origen: versión, `PUT` y aviso»: falta `timeout`, el `GET`/`PUT` no pasa por `8100`, la nota del 20 dic quedó corta, y no hay n=2, 3 y 4 con m=4. La ampliación propuesta para el 22 dic está en «Pruebas abarcadoras de origen, cliente e invalidación». El 28 dic esas observaciones tienen respuesta. Revisado por Rubén el 31 dic: las cuatro están cerradas. F2-S09 queda en `[x]`. Esta revisión no cierra F2-S21 ni F2-J13.

### Corrida del 31 dic: F2-S09, pruebas del origen

Desde la raíz:

```text
go test ./fase2/origen -race -count=1 -v
=== RUN   TestCanalVariosBordesRespuestaRevalidacionYMismoNombre
--- PASS: TestCanalVariosBordesRespuestaRevalidacionYMismoNombre (0.08s)
=== RUN   TestInvalidacionListaEnteraConTimeout
--- PASS: TestInvalidacionListaEnteraConTimeout (4.86s)
=== RUN   TestGetRevalidaYNoExiste
--- PASS: TestGetRevalidaYNoExiste (0.00s)
=== RUN   TestPutDeleteInvalidanAlosBordes
--- PASS: TestPutDeleteInvalidanAlosBordes (0.01s)
=== RUN   TestInvalidacionPerdidaYBordeQueNoEsta
--- PASS: TestInvalidacionPerdidaYBordeQueNoEsta (0.00s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.595s
```

El paquete entero pasó; arriba van las pruebas de la casilla y las que cierran las observaciones.

Qué hace el código que se corrió: el `Handler` atiende `GET`, `PUT` y `DELETE`. Tras publicar, `invalidar` avisa a cada destino: `200` entra en `bordes=`, `202` en `perdido=`, y el silencio en `sin_respuesta=`, con `timeout` o `nodo_caido`. Qué comprueban las pruebas: `TestGetRevalidaYNoExiste` cubre `200`, `304` y `404`. `TestPutDeleteInvalidanAlosBordes` cubre el aviso a la lista. `TestInvalidacionPerdidaYBordeQueNoEsta` cubre `202` y un canal cerrado. `TestCanalVariosBordesRespuestaRevalidacionYMismoNombre` entra por el canal con n = 2, 3 y 4 y m = 4: cada borde pide su archivo, lo revalida, pide un ausente y pide `comun.txt`. `TestInvalidacionListaEnteraConTimeout` pone n bordes que aplican, uno que contesta `202`, uno que acepta y calla, y uno cerrado: el historial anota `timeout destino=` y `nodo_caido destino=` cada uno con su nodo, y la publicación tarda menos de dos plazos. Por qué el `ok` lo demuestra: si el `GET` no entregara el archivo, si un `202` entrara en `bordes=`, si un canal cerrado no fuera `nodo_caido`, si un borde mudo no fuera `timeout`, si dos pedidos cruzaran el cuerpo, o si la publicación esperara un plazo por destino, alguna exigencia fallaría y `go test` no imprimiría `ok`. `-race` no vio un acceso sin protección. F2-S09 queda en `[x]`.

Revisado por Rubén el 21 dic (F2-S21). Varios `GET` entran a la vez; `get` suelta el cerrojo antes de escribir el cuerpo. `go test ./fase2/origen -race -count=1 -run TestVariosBordesAlaVezCadaUnoElSuyo` pasa: 3×20 pedidos, cada uno su archivo. F2-S21 sigue en `[~]` hasta que Samy decida qué hacer con las observaciones de la entrada «Pedidos simultáneos en el origen (propuesta para F2-J11)»: falta el caso de dos `GET` del mismo nombre, el historial no se mira pedido a pedido, los `GET` no pasan por `8100`, y no corre n=2, 3 y 4 con m=4. F2-J13 sigue siendo la corrida con bordes reales. El 28 dic esas observaciones tienen respuesta. Revisado por Rubén el 31 dic: las cuatro están cerradas. F2-S21 queda en `[x]`. Esta revisión no cierra F2-J13.

### Corrida del 31 dic: F2-S21, varios bordes a la vez

Desde la raíz:

```text
go test ./fase2/origen -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.757s

go test ./fase2/origen -race -count=1 -v -run 'TestVariosBordesAlaVezCadaUnoElSuyo|TestCanalVariosBordesRespuestaRevalidacionYMismoNombre'
=== RUN   TestCanalVariosBordesRespuestaRevalidacionYMismoNombre
=== RUN   TestCanalVariosBordesRespuestaRevalidacionYMismoNombre/n=2
=== RUN   TestCanalVariosBordesRespuestaRevalidacionYMismoNombre/n=3
=== RUN   TestCanalVariosBordesRespuestaRevalidacionYMismoNombre/n=4
--- PASS: TestCanalVariosBordesRespuestaRevalidacionYMismoNombre (0.11s)
=== RUN   TestVariosBordesAlaVezCadaUnoElSuyo
--- PASS: TestVariosBordesAlaVezCadaUnoElSuyo (0.03s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.164s
```

Qué hace el código que se corrió: `get` toma `mu`, lee el archivo y la versión, suelta el cerrojo y después escribe la respuesta. Varios `GET` entran a la vez. El canal usa el mismo `get` que el HTTP de publicar. Qué comprueban las pruebas: `TestVariosBordesAlaVezCadaUnoElSuyo` lanza 3×20 `GET` de archivos distintos por `httptest`; cada uno recibe su cuerpo. `TestCanalVariosBordesRespuestaRevalidacionYMismoNombre` entra por el canal con `protocolo.Pedir`, con n = 2, 3 y 4 y m = 4: cada borde pide su archivo, lo revalida, pide un ausente y pide `comun.txt` a la vez que los demás, mientras se publica `otro.txt`. Cada `pedido_id` tiene exactamente una línea `responde` junto al recurso de ese pedido. Por qué el `ok` lo demuestra: si un pedido recibiera el archivo de otro, si dos `GET` de `comun.txt` no recibieran `de-todos`, si un `pedido_id` faltara o se mezclara con otro recurso, o si atender a uno dejara a otro sin respuesta, alguna exigencia fallaría y `go test` no imprimiría `ok`. `-race` no vio un acceso sin protección. F2-S21 queda en `[x]`. F2-J13 sigue siendo la corrida con `cmd/borde`.

Revisado por Rubén el 21 dic (F2-S22). El mismo programa arranca con `-rol`; el respaldo rechaza `PUT` y `DELETE` siempre. Rubén aceptó un solo escritor ese día. F2-S22 sigue en `[~]` hasta que Samy decida qué hacer con las observaciones de la entrada «Un solo escritor: el respaldo no publica»: JSON de la entrega sin direcciones del respaldo, Docker igual, carpeta compartida si `respaldo_contenido` está vacía, `Validar` sin IP del respaldo, prueba del `403` por `httptest`, y sin corrida de `-rol respaldo` con el JSON de la entrega. El 28 dic esas observaciones tienen respuesta. Revisado por Rubén el 31 dic: (1), (3), (4), (5) y (6) están cerradas. La (2) queda como límite: `config.docker.json` sigue sin respaldo. F2-S22 queda en `[x]`. Esta revisión no cierra F2-S23. El 1 ene se cerró ese límite: `config.docker.json` nombra `172.28.0.11`, y la receta plana levanta `origen -rol respaldo`.

### Corrida del 31 dic: F2-S22, rol del respaldo

Desde la raíz:

```text
go test ./fase2/config ./fase2/origen -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.029s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.745s
```

`TestConfiguracionDeEjemploConRespaldo`, `TestSinRespaldoNoHayRolRespaldo`, `TestRespaldoNoComparteCarpetaEnLaMismaMaquina`, `TestDireccionesSonIPLiteral`, `TestRespaldoNoPublica` y `TestPrimarioYRespaldoConLectoresALaVez` pasan.

Procesos reales con `fase2/config.respaldo.json`. Las carpetas `contenido`, `contenido-respaldo` y `logs` se apuntaron a `/tmp/p20-s22`; las direcciones y los puertos son los del JSON. Evidencia: `logs/s22-31dic/`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| `-rol respaldo` con `config.json` | `el rol respaldo pide la dirección respaldo`; no arranca | Sin `respaldo` en el JSON, ese rol no existe. |
| Primario y respaldo con `config.respaldo.json` | primario `8000`/`8100`; respaldo `8010`/`8110`; carpetas distintas | El mismo programa, dos roles, dos carpetas. |
| `PUT` y `DELETE` a `http://127.0.0.1:8010/s22.txt` | `403`, `X-Resultado: rechaza`; el historial `rechaza_publicacion … causa=respaldo_no_publica`; `s22.txt` del respaldo sigue `publicado-en-primario` | El respaldo no publica. |
| Tras el `PUT` al primario, `GET` al respaldo | `s22.txt` y `apunte.txt` salen del respaldo | El rol respaldo sirve lecturas. |

Qué hace el código que se corrió: `cmd/origen -rol respaldo` llama a `ParaRespaldo`, escucha en `respaldo` y `respaldo_http`, y `servir` rechaza `PUT` y `DELETE`. Qué comprueba la corrida: el rol, el rechazo y las carpetas separadas, con el JSON de la entrega. Por qué eso cierra F2-S22: la casilla pide configuración y rol; el rechazo siempre ya estaba aceptado el 21 dic. F2-S23 (la línea que viaja) se revisa aparte.

Revisado por Rubén el 21 dic (F2-S23). Tras cada cambio el primario entrega la línea al respaldo; `X-Respaldo` dice qué pasó. Las pruebas de réplica, hueco, duplicado, hash distinto, revalidación y vuelta del respaldo pasan con `-race`. F2-S23 sigue en `[~]` hasta que Samy decida qué hacer con las observaciones de la entrada «Un solo escritor: el respaldo no publica»: la casilla aún habla del cuerpo solo si falta el hash, el `PUT` de las pruebas entra por `httptest`, la revalidación del respaldo no mira `X-Version` ni `X-Misma`, el JSON de la entrega no nombra al respaldo, y la corrida real no usa ese JSON. El 28 dic esas observaciones tienen respuesta. Revisado por Rubén el 1 ene: las cinco están cerradas. F2-S23 queda en `[x]`. Esta revisión no cierra F2-S24 ni F2-J16.

## fase2/borde

- Qué es: el borde nativo (F2-R03, F2-R04, F2-R05, F2-R06, F2-R16, F2-R17, F2-R19, F2-R20, F2-R21, F2-R22, F2-R23, F2-R24). Un `http.Handler` para el lector y otro para el canal. La intermedia usa el mismo paquete: `Canal` atiende el `GET` de los bordes y el aviso, y no abre dirección de lector. La función de caché no ve el HTTP.
- Dónde: `fase2/borde/borde.go` y `fase2/borde/volumen.go`. El ejecutable es `fase2/cmd/borde` (`-nombre borde-1` elige la fila de `fase2/config.json`: el lector en `direccion`, los avisos en `canal`; `-nombre intermedia` escucha el canal de la intermedia y reenvía el aviso al paquete; `-perder-avisos` deja el aviso sin aplicar, F2-J04). Se prueba con `go test ./fase2/borde`.
- Qué hace: `Pedir(pedido, recurso)` mira el mapa. Si la copia está fresca (no venció su vencimiento, TTL más el azar, y no está marcada), la pasa al final del orden, llama a `volcar`, anota `hit estado=fresca` y devuelve esos bytes; no llama al origen. Si no hay copia, anota `miss causa=no_esta` y baja el archivo entero, sin `X-Version-Local`. Si está marcada, anota `miss causa=invalidada estado=invalidada` y también baja el archivo entero, sin `X-Version-Local`. Si venció el TTL y no está marcada, anota `miss causa=expirada estado=obsoleta` y revalida: el `GET` lleva `X-Version-Local` con la versión guardada, un intento, por `protocolo.Pedir`. `304` con `X-Misma=si` y sin cuerpo vuelve a contar el TTL, con el mismo azar que al guardar, desde ahora, pasa la copia al final del orden, anota `revalida … renovo=si expira=…` y luego `hit estado=fresca`; no hay otra línea `guarda`. Con TTL de 30 s ese vencimiento cae entre 30 y 33 s. Con TTL de 3 s no se suma azar. Si al volver el `304` la copia ya no está, está marcada o tiene otra versión, anota `revalida … renovo=no causa=revalida_sin_copia`, baja el archivo entero sin `X-Version-Local` y el lector ve `miss`. `200` anota `revalida … renovo=no` y, si el número cambió, `bajo_otra=si`, guarda y el lector ve `miss`. Si el origen dice que no existe, el resultado es `file_doesnt_exist` y, si había copia, anota `borra`. Deja una marca de ausencia sin bytes, `guarda_ausencia`, con `ttl_ausencia_segundos` (10). Mientras esa marca vive, el pedido es `hit estado=ausente` con `file_doesnt_exist`, llama a `volcar` y no llama al origen. Vencida, se saca, se llama a `volcar` y el pedido vuelve a ser `miss causa=no_esta`. Al guardar, y al volcar el volumen, también se sacan las marcas de ausencia cuyo vencimiento ya pasó, aunque nadie haya vuelto a pedir ese nombre. El `GET` sale a `HaciaArriba()` (`siguiente`). Si este nodo está pegado al origen (`siguiente` es `origen_canal` y `respaldo` está escrita) y el primario no contesta, `pedirArriba` anota el fallo con `destino=siguiente`, aparta al primario `ventana_primario_segundos` y hace un `GET` al respaldo, un intento. Un `200`, un `304` o un `404` del primario son contestación: no se llama al respaldo. Mientras la ventana vive, se anota `primario_apartado` y se pide al respaldo sin pagar el plazo. Pasada la ventana, el siguiente `GET` prueba el primario; si contesta, se anota `primario_de_vuelta`. Si el respaldo contesta, se guarda, se revalida o se responde `file_doesnt_exist`, igual que con el primario. Un borde detrás de la intermedia no lee `respaldo`. Si no hay respaldo y `siguiente` no contesta, o si callan los dos, anota `timeout` o `nodo_caido` y aplica `STALE_LIMIT` (`aplicarLimite`): `origen_no_responde` y, si hay copia no invalidada cuya edad desde el vencimiento cabe en 60 s, `sirve_obsoleta`. Sin copia, invalidada o edad mayor que el límite: `rechaza`. La copia no se borra. El lector recibe 200 con versión y cuerpo. En el canal de la intermedia, `sirve_obsoleta` también sale 200 con cuerpo: no es 304, porque esa copia no está confirmada. Si `siguiente` contestó 200 con `X-Resultado=sirve_obsoleta`, el de abajo la entrega (`pasarObsoleta`) y no la guarda ni renueva el TTL. Un 304 sin `X-Misma=si`, un 200 sin versión u otro estado se anotan `respuesta_invalida` y `rechaza`: no son silencio, así que no entra `STALE_LIMIT`. Desde el 30 dic, un error del intento que no es fallo de transporte tampoco entra: bytes que no son HTTP (`causa=mensaje_ilegible`), marco o cuerpo más grande que el tope (`cuerpo_grande`), dirección que no es IP literal (`direccion`) o plazo de cero (`plazo`). Se anota `respuesta_invalida` con `destino`, `causa` y `detalle`, y `rechaza`. La copia se queda. Si hay respaldo, el primario que devolvió ese error sigue pasando al respaldo; el final, si el último destino también devolvió un error que no es de transporte, es `rechaza`. Desde el 30 dic, si `siguiente` contesta `503` con `X-Resultado=rechaza`, se anota `siguiente_rechaza` y se aplica `STALE_LIMIT` con la copia local: esa fuente no entregó el archivo. Un `503` sin esa cabecera sigue siendo `respuesta_invalida`. `Avisos` atiende `POST /_invalidar/<recurso>` en el canal: un `X-Version` ausente, ilegible o menor que 1 responde 400 y no aplica; si había bajada en vuelo, esa bajada no guarda. Si aplica, anota la versión solo si hay copia, bajada en vuelo, anotación previa o marca de ausencia, y solo si esa versión es mayor que la ya anotada (un aviso de versión menor no baja el número; igual marca la copia). Un nombre que este nodo nunca pidió responde 200 y no deja entrada. Si aplica, borra la marca de ausencia si la había, marca la copia con cuerpo y no la borra, responde 200 y anota `invalidacion_recibida` con `habia_copia=si|no`; un aviso con `file_doesnt_exist` también marca y no borra, y el `GET` siguiente es quien borra si el origen responde 404. `PerderAvisos(true)` no marca, no anota la versión, responde 202 y anota `invalidacion_perdida`; no reintenta, y si la copia sigue fresca el pedido siguiente es `hit`. En la intermedia, tras aplicar, `reenviarAviso` manda el mismo `POST` a cada borde del paquete, un intento, y anota `invalidar`. En el canal, un `GET` con `X-Version-Local` igual a la versión resuelta responde `304` sin cuerpo; el lector, en su dirección, sigue recibiendo el cuerpo. Si `guardar` ve que el aviso anotó una versión mayor que la bajada, o que esa bajada quedó con `noGuardar` por un aviso sin versión usable, el cliente recibe esos bytes, se anota `no_guarda causa=aviso_en_vuelo` y no queda `hit`. Si ya hay una copia de versión mayor, tampoco se reemplaza: se anota `no_guarda causa=version_menor`. Desde el 1 ene, al aplicar el aviso la bajada que estaba en `enVuelo` queda `soltada` y `sueltas` de ese nombre sube. `guardar` y `noExiste` no borran la anotación mientras ese conteo no llegue a cero. Así, si LRU expulsa la versión nueva antes de que vuelva la bajada vieja, esa bajada todavía ve el número anotado y no deja la versión vieja como `hit`. Si la bajada suelta trae la versión anotada o una mayor, sí se guarda. `cerrarBajada` baja el conteo; al llegar a cero, si la copia ya alcanza esa versión, se borra la anotación. Si un `PUT` avisó mientras bajaba un 404, no se deja la marca. La capacidad cuenta bytes del cuerpo. `ocupados` suma esos bytes; la marca de ausencia ocupa 0. Si el cuerpo es mayor que el tope, el cliente recibe los bytes, se anota `no_guarda causa=no_cabe bytes=… capacidad=…` y no se expulsa nada; si era un reemplazo, la copia vieja tampoco se queda (`borra … causa=no_cabe`). Si cabe, se resta lo que ocupaba el mismo nombre y se expulsan las menos usadas hasta que `ocupados()+len(datos) <= capacidad`. Cada `expulsion` lleva `bytes` de la que sale y `entra_bytes` de la que entra, antes de `guarda`. Reemplazar un nombre que ya está no trata ese nombre como una entrada nueva; si el cuerpo nuevo crece y no cabe con las demás, sí puede expulsar a otra. `MarcarInvalidada` pone la marca y no llama a nadie. El `GET` del lector escribe `X-Resultado`, `X-Version` y `X-Pedido-Id`. `PUT` y `DELETE` responden 405. Varios lectores pueden pedir a la vez: cada uno recibe el archivo de su `GET` y el historial anota ese pedido con su `pedido_id`. Si varios piden el mismo nombre mientras esa bajada no ha vuelto, `enVuelo` los junta: el primero baja, los demás anotan `espera_bajada junto=<pedido>` y reciben la misma entrega. Hay una sola línea `pide_origen`. El colapso entra solo si la copia no se puede servir: no está, está invalidada o venció el TTL. En esos casos hay que bajar o revalidar, y juntarlos evita que cada pedido mande su propio `GET`. Una copia fresca es `hit` y no entra en `enVuelo`. Un pedido que llega después de que la revalidación ya renovó el TTL también es `hit`. Archivos distintos no se juntan. Al aplicar un aviso, esa entrada sale de `enVuelo`: quien ya esperaba recibe esa entrega, y un pedido posterior abre otra bajada. Un aviso perdido no saca la entrada. Quien disparó la bajada solo la borra del mapa si sigue siendo la suya. Si el líder sale sin cerrar la bajada, un `defer` la cierra con `rechaza` y saca la entrada. El cerrojo se suelta con `defer`: un pánico no deja el nodo colgado. Si `volumen` está escrita, `Nuevo` carga `mapa.json` a memoria y `Reconciliar` hace un `GET` a `siguiente` por cada nombre, un intento, sin `X-Version-Local`. Al cargar, el hash se recalcula sobre los bytes; si el JSON trae otro, esa copia no entra y se anota `volumen_error causa=hash`. `siguiente` manda el archivo. Misma versión y mismo hash: la copia se queda; si el vencimiento ya pasó, el primer pedido revalida. Versión mayor, otro hash o un borrado: se tira y no sale como `hit`. Un `304` en ese pase no confirma la copia. Un `200` con `X-Resultado=sirve_obsoleta` tampoco: se deja lo cargado y se anota `reconcilia resultado=sirve_obsoleta`. Si `siguiente` calla, se deja lo cargado y el pase termina. Si este nodo está pegado al origen y el primario calla, ese pase pregunta al respaldo. En cada `guarda`, cada expulsión, cada aviso aplicado, cada `noExiste`, cada `304` que renueva, cada `hit` y cada marca de ausencia vencida que `Pedir` saca, el mapa se escribe otra vez. Sin volumen, el nodo arranca vacío. Desde el 26 dic, `noExiste` recibe la bajada, quién contestó y la versión del borrado. Un `404` del respaldo sin versión, o con una menor que la de la copia o la del último aviso, anota `respaldo_no_confirma` y pasa a `aplicarLimite`. Un `404` de una bajada que un aviso ya sacó de `enVuelo` anota `no_guarda causa=aviso_en_vuelo resultado=file_doesnt_exist`: ese lector recibe el `404`, y ni se borra la copia ni se deja marca. `Reconciliar` sigue la misma regla con el respaldo: la copia cargada se queda (`resultado=respaldo_no_confirma`).
- Por qué: el lector abre una URL y la caché no tiene que conocer el mensaje. El aviso no entra por esa dirección: el origen lo manda al `canal`. La fase 1 ya marcaba sin borrar, ya tenía el caso en que el aviso no se aplica y ya trataba la misma versión como `hit` (`docs/decisiones.md`, «El aviso recibido marca la copia, no la borra», «Cómo se simula una invalidación que un borde no aplica» y «Misma versión en la revalidación es hit»; el código está en `fase1/borde.py`). Las decisiones de esta fase están en `docs/fase2/decisiones.md`, entradas «Borde: hit, miss, TTL y cerrojo de la lista», «Expulsión LRU, capacidad 2, y los tres estados de la copia», «El borde aplica el aviso y revalida la copia obsoleta», «Si el 304 llega y la copia ya no sirve, se baja el archivo entero», «Varios clientes a la vez en el mismo borde, cada uno con su archivo», «Colapsar la bajada del mismo nombre», «El mapa enVuelo junta la bajada del mismo nombre», «Al aplicar el aviso, el pedido siguiente no se une a la bajada anterior», «Un pánico con el cerrojo tomado no deja el nodo colgado», «La prueba de la copia vencida espera a quien se une a la revalidación», «Aviso en vuelo y marca de ausencia de 10 segundos», «El aviso anota la versión y el 404 deja marca de 10 s», «Un aviso de versión menor no baja la anotación», «Las marcas de ausencia vencidas se purgan al guardar o al volcar», «El vencimiento suma como mucho la décima parte del TTL», «El vencimiento suma el azar al guardar y al renovar», «Caché intermedia: una `siguiente` por nodo», «Cada caché pide a `siguiente` y la intermedia no atiende clientes», «La capacidad es 160 bytes, y en Docker se transfiere 1 GB o más», «La capacidad cuenta bytes y un cuerpo mayor que el tope no se guarda», «Versión, hash y bitácora sobreviven al proceso; la caché se recarga de un volumen», «El volumen vuelve a llenar la memoria y se reconcilia con `siguiente`», «La reconciliación baja el archivo y compara el hash», «El hit y la marca vencida que saca Pedir se vuelcan», «El nodo pegado al origen pide al respaldo si el primario no contesta», «Si siguiente calla, STALE_LIMIT decide si se entrega la copia vencida», «Un mensaje ilegible no entra en STALE_LIMIT», «Un 503 rechaza de siguiente aplica STALE_LIMIT», «El hash del volumen se recalcula y un sirve_obsoleta no confirma la copia», «Pruebas del borde: hit, miss, expulsión y STALE_LIMIT», «Pruebas del respaldo en el borde», «El aviso no anota un nombre nunca pedido, y un X-Version ilegible no aplica» y «La anotación del aviso se queda mientras la bajada suelta no vuelve».
- Para qué se usa: es el nodo al que el cliente de F2-S08 le hace `GET`, y el nodo al que el origen de F2-S06 le manda el aviso. F2-R16 es la pauta de varios clientes en ese mismo nodo; F2-J13 la vuelve a correr con N=3 y M=4. F2-R19 evita que esos clientes del mismo nombre disparen cada uno su `GET` al origen. F2-R20 evita que una bajada que vuelve después del aviso quede como `hit` de la versión vieja, y evita que un 404 repetido vuelva a salir al origen mientras la marca de 10 s vive. F2-R21 evita que los tres bordes que guardaron el mismo archivo en el mismo instante revaliden juntos. F2-R22 hace que un paquete de bordes hable con una intermedia: el origen ve un fallo, no N, y el borde no conoce otra dirección si `siguiente` calla. F2-R23 hace que el tope mida el cuerpo: un apunte y un binario ocupan lo que pesan, y un archivo mayor que el tope se entrega sin vaciar la caché. F2-R24 hace que un reinicio con volumen no arranque vacío: la memoria se llena del disco y `siguiente` decide si esa copia todavía puede ser `hit`. F2-R17 hace que, si el primario no contesta, el nodo pegado al origen pida el archivo al respaldo, y que la ráfaga no pague el plazo en cada pedido. F2-R06 hace que, si nadie de arriba contesta, el lector reciba la copia vencida mientras la edad desde el vencimiento no pase de 60 s.
- Concurrencia: `Borde.mu` cubre el mapa, el orden, la marca, `enVuelo`, `avisos` y `sueltas`. Se suelta antes de `protocolo.Pedir`, antes de esperar una bajada ajena y antes de escribir la respuesta del lector o la del aviso. Un `defer` lo suelta si hay pánico con el cerrojo tomado. Si el líder sale sin cerrar `listo`, otro `defer` deja `rechaza`, saca la entrada y despierta a quien esperaba. Un `hit` de otro archivo no espera a un origen lento. Quien espera una bajada del mismo nombre tampoco toma el cerrojo. Cada pedido clona los bytes que entrega, así que el cuerpo de un cliente no es el buffer de otro.
- Qué no hace: no salta al origen si la intermedia calla, no abre sockets y no implementa FIFO. Una copia invalidada no se sirve por `STALE_LIMIT`. Una respuesta ilegible de `siguiente` no entra en esa regla. Tampoco entra un mensaje que llegó y no se puede leer, un cuerpo o un marco más grande que el tope, ni una dirección que no es una IP literal. Un `503` con `X-Resultado=rechaza` sí entra: esa fuente no entregó el archivo. Un borde detrás de la intermedia no lee `respaldo`. Un `404` del primario no se prueba en el respaldo. Sin volumen, la copia se pierde al reiniciar. El volumen no atiende pedidos. Desde el 21 dic el origen persiste versión, hash y bitácora en `.estado.json` (F2-S24). Un nombre con `/`, que empiece por `.` o por `_`, en el `GET` del lector responde 400 y no llama al origen. El `POST` de invalidación no se atiende en esa dirección. La marca de ausencia no sustituye al aviso: si el aviso no llega, el archivo nuevo puede quedar escondido esos 10 s. Qué es `copias`, qué es una marca sin bytes, por qué ocupa 0 y por qué LRU no la sacaba está en `docs/fase2/explicaciones.md`, «Las marcas de ausencia vencidas no se quedan para siempre». Qué significa un `304` de `siguiente`, y por qué la reconciliación baja el archivo, está en el mismo archivo, «Qué significa un 304 de `siguiente`» y «La reconciliación baja el archivo y compara el hash». El 30 dic se agregó ahí que al cargar se recalcula el hash, y que un `sirve_obsoleta` en ese pase no tira la copia. Qué es `volcar`, por qué un `hit` sin volcar deja mal quién sale primero, y qué significa sacar una marca vencida sin volcar, está en «Qué es volcar, y por qué el hit y la marca vencida tienen que llamarlo». Cómo entra `STALE_LIMIT`, por qué la edad se cuenta desde el vencimiento y por qué una respuesta ilegible no es silencio, está en «Si siguiente calla, STALE_LIMIT decide si se entrega la copia vencida». El 30 dic se agregó ahí que un mensaje que llegó y no se puede leer tampoco entra, y que un `503 rechaza` de `siguiente` sí aplica el límite. Qué comprueban las pruebas de hit, miss, expulsión y las dos ramas del límite está en «Qué comprueban las pruebas de F2-R07». Qué comprueban las pruebas del respaldo está en «Qué comprueban las pruebas de F2-R18».

### Qué comprueban las pruebas

Están en `fase2/borde/borde_test.go`. El origen de cada prueba es falso y habla por `protocolo.Servir`. El reloj del borde se mueve a mano, así que el TTL de 30 s no se espera de verdad. Donde el mecanismo atiende a varios, la prueba lanza n solicitantes (2, 3 y 4) y cada uno hace m pedidos (4). Si una exigencia no se cumple, `go test` no imprime `ok`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestMissLuegoHitNoVuelveAlOrigen` | `GET` de `apunte.txt` y, sin mover el reloj, otro `GET`. | 200 `miss` versión 1 con el cuerpo; luego 200 `hit` con el mismo cuerpo. El origen vio un solo `GET`, sin `X-Version-Local`. El log tiene `miss causa=no_esta`, `pide_origen`, `guarda` y `hit estado=fresca`. | Guardar y servir. El segundo pedido no baja otra vez. |
| `TestTTLVencidoVuelveABajar` | Tras el primer `guarda`, el reloj avanza 29 s y luego 4 s más. El origen falso contesta 200 con el archivo, no 304. | A los 29 s sigue `hit` y el origen sigue en un `GET`. A los 33 s el borde manda `X-Version-Local: 1`, el origen va por dos, la respuesta es `miss` y el log tiene `causa=expirada`, `estado=obsoleta` y `revalida … version_local=1 version_origen=1 renovo=no`, sin `bajo_otra`. | El TTL, más el azar de hasta 3 s, corta el `hit`. Un 200 no renueva: se anota la revalidación y se vuelve a guardar. El 304 está en otra prueba. |
| `TestNoExisteNoGuarda` | Dos `GET` de un recurso que el origen no tiene. | Los dos son 404 `file_doesnt_exist`, sin cuerpo y sin `X-Version`. El origen vio un solo `GET`. El log no tiene `guarda` de bytes; tiene `guarda_ausencia` y, en el segundo pedido, `hit estado=ausente`. | No se guardan los bytes de un archivo que no existe. La ausencia sí se recuerda: el segundo pedido no vuelve a preguntar. |
| `TestOrigenBorraCopiaVencida` | Hay una copia, vence el TTL y el origen deja de tener el archivo. | 404 y `borra` en el log. El pedido siguiente es `hit estado=ausente`, y el origen sigue en dos `GET`. | Una copia que el origen ya no tiene se borra y no se vuelve a servir. El 404 deja la marca, así que el tercer pedido no llama otra vez. |
| `TestPutYDeleteNoTocanLaCache` | `PUT` y `DELETE` contra el borde, y después un `GET`. | 405 los dos. El origen no vio nada hasta el `GET`, y ese `GET` es `miss` con el archivo real. | Quien publica no escribe la caché. El borde no reenvía esas dos operaciones. |
| `TestNombreInvalidoNoPide` | `GET` de `/_invalidar/...`, `/.oculto` y `/a/b` en la dirección del lector. | 400, y el origen en cero. | Esos nombres no son un recurso del lector. El aviso entra por el canal, no por esta dirección. |
| `TestOrigenCalladoEsRechazaYNoSirveLoVencido` | Copia guardada, azar 0, TTL vencido a los 33 s, y `siguiente` acepta y no contesta. El plazo es 200 ms. Luego `siguiente` vuelve. | 200 `sirve_obsoleta` con `hola` en menos de 1 s, con `timeout destino=siguiente`, `origen_no_responde` y `sirve_obsoleta`. Al volver, el pedido es `miss causa=expirada` y trae el archivo. | El silencio no se espera para siempre. Dentro del límite se entrega la copia vencida, y no se tira. El fallo se anota contra `siguiente`. |
| `TestHitNoEsperaLaBajadaDeOtro` | Corre con n=2, 3 y 4. Se guardan n archivos. La bajada de otro nombre se queda frenada en el origen. Mientras tanto, n clientes hacen 4 `hit` cada uno, cada cliente de su archivo. | Los n×4 `hit` vuelven en menos de 1 s, cada uno con el cuerpo de su archivo, el origen no recibe un `GET` nuevo de esos nombres, y al soltarlo el nombre frenado es `miss`. | El cerrojo no se sostiene durante la bajada, tampoco con varios clientes y varios pedidos cada uno. |
| `TestHitDejaAlMenosUsadoParaLaExpulsion` | Tope de 2 bytes. Se guardan `a.txt` y `b.txt` (1 byte cada uno), se pide otra vez `a.txt` y luego entra `c.txt`. | El log de `c.txt` tiene `expulsion recurso=b.txt politica=LRU entra=c.txt` antes de `guarda`. Al pedir `b.txt` es `miss causa=no_esta` y sale `a.txt`. | Un `hit` cambia quién es la menos usada. La expulsión se ve y el archivo que salió ya no está. |
| `TestReemplazoNoExpulsa` | Tope de 3 bytes. `a.txt` (1) y `b.txt` (1) están guardados. Vence el TTL y `a.txt` baja como versión 2 (`A2`, 2 bytes). | No hay línea `expulsion`. `b.txt` sigue y el pedido es `miss causa=expirada`. | Reemplazar un nombre que ya está no le quita el sitio a otro. |
| `TestInvalidadaNoEsHitYLRUNoLaPrefiere` | Tope de 2 bytes. Se marca `a.txt`. Luego, con el borde lleno, `a.txt` queda la más usada y otra vez marcada, y entra `c.txt`. | El primer pedido marcado es `miss causa=invalidada`, no `hit`, y no lleva `X-Version-Local`. Al entrar `c.txt` el log dice `expulsion recurso=b.txt`, no de `a.txt`. `a.txt` sigue y otro pedido repite `causa=invalidada`. | La marca impide el `hit`. LRU no la usa para elegir quién sale. |
| `TestAvisoAplicadoDejaDeSerHit` | Hay una copia fresca. El canal recibe `POST /_invalidar/apunte.txt` con versión 2. Luego otro `GET`. También un aviso de un nombre que no está en el borde. | El canal responde 200 sin cuerpo. El log tiene `invalidacion_recibida … version_local=1 version=2 habia_copia=si` y no tiene `borra` en ese pedido. El `GET` es `miss causa=invalidada` y los dos `GET` al origen van sin `X-Version-Local`. El aviso del ausente es 200 con `habia_copia=no`. | Aplicar el aviso quita el `hit` y no borra la copia. El pedido siguiente baja el archivo entero. Sin copia, el aviso igual se acepta. |
| `TestAvisoNoAplicadoSigueSiendoHit` | Hay una copia fresca, `PerderAvisos(true)`, y el canal recibe el mismo `POST`. Luego otro `GET`. | El canal responde 202. El log tiene `invalidacion_perdida … version_local=1 version=2` y no tiene `invalidacion_recibida`. El `GET` es `hit` y el origen sigue en un solo `GET`. | El aviso llegó y no se aplicó. La copia fresca se sigue sirviendo. No hay otro intento. |
| `TestAvisoDeBorradoMarcaYElOrigenBorra` | Hay una copia. El aviso trae `X-Resultado=file_doesnt_exist`. Después el origen deja de tener el archivo y se pide otra vez. | El canal responde 200 y ese pedido no tiene `borra`. El `GET` no lleva `X-Version-Local`, el log tiene `miss causa=invalidada` y luego `borra … causa=file_doesnt_exist`, y la respuesta es 404. | El aviso de borrado marca y deja la copia. La borra el `GET`, cuando el origen dice que no existe. |
| `TestRevalidaMismaVersionEsHitSinBytes` | Tope de 3 bytes. `a.txt` (1) y `b.txt` (2) ocupan el borde. Vence el TTL, con el azar. El origen responde 304 sin cuerpo si la versión local es la suya. Se pide `a.txt`, luego entra `c.txt` (1). | El lector recibe `hit` versión 1 con el cuerpo que ya estaba. El origen no escribió bytes en ese 304. El log tiene `revalida … renovo=si` y `hit estado=fresca`, el `expira` cae entre 30 y 33 s desde ese instante, y no tiene `guarda` en ese pedido. Al entrar `c.txt` sale `b.txt`. Un `GET` siguiente de `a.txt` es `hit` y el origen no ve otro `GET`. | La misma versión renueva el TTL, con el azar, no vuelve a guardar el archivo y deja esa copia al final del orden. El lector ve `hit`. |
| `TestRevalidaOtraVersionGuardaYEsMiss` | Hay versión 1. Vence el TTL. El origen pasa a versión 2 y responde 200 con el archivo nuevo. | `miss` versión 2 con el cuerpo nuevo. El `GET` al origen llevó `X-Version-Local: 1`. El log tiene `revalida … renovo=no bajo_otra=si` y `guarda … version=2 bytes=8`. | Otra versión no se toma por `hit`: se anota, se guarda y el lector ve `miss`. |
| `TestCopiaInvalidadaNoMandaVersionLocal` | Hay una copia, vence el TTL y el canal aplica el aviso. Luego se pide. | `miss` con el archivo. Los `GET` al origen van sin `X-Version-Local`. El log tiene `causa=invalidada` y no tiene `revalida`. | Una copia invalidada no se revalida, aunque el TTL ya venció. |
| `TestRevalidaAvisoDuranteEsperaBajaEntero` | Corre con n=2, 3 y 4. Copia vencida. El origen confirma la misma versión y se queda frenado. El primero revalida; los demás se anotan en `espera_bajada`. Antes de soltarlo, el origen pasa a versión 2 y el canal aplica el aviso. Después, cada cliente hace 4 `hit`. | Los n lectores reciben 200 `miss` con el archivo. El origen vio tres `GET`: el primero sin versión local, la revalidación con `X-Version-Local: 1`, y la bajada otra vez sin versión local. El log de quien bajó tiene `revalida … renovo=no causa=revalida_sin_copia` y `guarda … version=2`, y no tiene `rechaza` ni `hit` en ese pedido. Los `hit` posteriores no suman `GET`. | El origen contestó. Perder la copia usable durante la espera no es `rechaza`, tampoco si esperan varios: se baja el archivo entero una vez y todos ven `miss`. La versión guardada es la del aviso, no la anterior. |
| `TestRevalidaExpulsionDuranteEsperaBajaEntero` | Corre con n=2, 3 y 4. Tope de 1 byte. Copia vencida de `a.txt`. El origen se queda frenado en la revalidación. El primero revalida; los demás esperan esa bajada. Mientras tanto se pide `b.txt`, que expulsa `a.txt`. Luego se suelta el origen. Después, cada cliente hace 4 `hit` de `a.txt`. | `b.txt` es `miss` y el log tiene `expulsion recurso=a.txt`. Los n pedidos de `a.txt` terminan en 200 `miss` con `A`. La revalidación llevó versión local; la bajada posterior no. El log de quien bajó tiene `revalida_sin_copia` y `guarda` de `a.txt`, sin `rechaza` ni `hit` en ese pedido. | Expulsar la copia mientras se revalida tampoco es `rechaza` con el origen vivo, y los que esperaban reciben el mismo `miss`. |
| `TestVariosClientesAlaVezCadaUnoElSuyo` | Tope de 4096 bytes. Corre con n=2, 3 y 4. n `GET` a la vez, cada cliente su archivo. Luego cada cliente hace 4 `hit` de su archivo. Luego esos mismos `hit` mientras otro nombre sigue frenado en el origen. Luego, con el origen frenado en el nombre que todavía no está, el primero pide; cuando el origen ya recibió ese `GET`, se lanzan los demás y se espera a ver sus `espera_bajada`; recién entonces se suelta. Luego cada cliente hace 4 `hit` de ese nombre. | Cada respuesta es 200, con el `X-Pedido-Id` de quien pidió y el cuerpo de ese archivo. Los n primeros son `miss` y el origen ve n `GET`. Los `hit` no suman `GET`. Los `hit` durante el `miss` frenado traen el archivo de quien pidió. Los n del mismo nombre son `miss` y comparten una bajada: el origen pasa a n+2. Los `hit` siguientes de ese nombre no suman `GET`. En el log, las líneas de cada `pedido_id` nombran solo su recurso. | Varios clientes coinciden en el mismo borde, cada uno con varios pedidos. Un `hit` no sale con el archivo del `miss` de al lado. Pedidos de archivos distintos no se cruzan. Si varios piden el mismo, todos lo reciben. El historial se sigue por `pedido_id`. Frenar el origen hasta ver esas esperas deja a los n dentro de la ventana en que el nombre todavía no está. Un pedido que llegara después de guardar sería `hit` y no entraría en esta cuenta. |
| `TestColapsaMismoNombreAusente` | La misma corrida con 2, con 3 y con 4 clientes. El origen se queda frenado en `apunte.txt`, que todavía no está. El primero pide. Cuando el origen ya recibió ese `GET`, se lanzan los demás y la prueba espera a ver sus `espera_bajada`. Recién entonces se suelta el origen. | Todos reciben 200 `miss` con `hola`. El origen vio un solo `GET`. Entre esos pedidos hay una sola línea `pide_origen`. Quien esperó tiene `miss causa=no_esta` y `espera_bajada … junto=<quien bajó>`, y no tiene `pide_origen`. | El mismo nombre ausente no dispara una bajada por cliente, tampoco con tres ni con cuatro. Cada `pedido_id` sigue en el historial. Frenar el origen hasta ver esas esperas deja a los n dentro de la ventana en que el nombre todavía no está. Un pedido que llegara después de guardar sería `hit` y no entraría en esta cuenta. |
| `TestColapsaCopiaVencidaUnSoloGet` | Copia guardada, TTL vencido, origen que confirma la misma versión y se queda frenado. El primero revalida. Cuando el origen ya recibió ese `GET`, se lanzan los demás (1, 2 o 3) y la prueba espera a ver sus `espera_bajada`. Recién entonces se suelta el origen. | Todos reciben `hit` con `hola`. Tras el miss inicial, el origen vio un solo `GET` más, con `X-Version-Local: 1`. Quien esperó tiene `miss causa=expirada`, `espera_bajada` y `hit`, sin `pide_origen`. | La revalidación también se colapsa con 2, 3 y 4 clientes: n pedidos sobre la copia vencida no disparan n `GET`. Los que esperan reciben el `hit` renovado. Frenar el origen hasta ver esas esperas deja a los n dentro de la ventana en que la copia sigue vencida. Un pedido que llegara después de renovar sería `hit` y no entraría en esta cuenta. |
| `TestColapsaFalloTodosRechazan` | Origen frenado, plazo 200 ms. La misma corrida con 2, con 3 y con 4 `GET` a la vez de un nombre ausente. | Todos son 503 `rechaza`, sin cuerpo. El origen vio un solo `GET`. Quien esperó tiene `espera_bajada` y `rechaza`. | Si la bajada falla, no se relanza: los 2, los 3 o los 4 reciben ese `rechaza`. |
| `TestBajadaSigueSiElPrimeroCierra` | El origen se frena en `apunte.txt`. El primer cliente dispara la bajada. Luego se anotan 1, 2 o 3 clientes más (total 2, 3 o 4). Se cancela el contexto del primero y se suelta el origen. | Quienes esperaban reciben el archivo. El pedido siguiente es `hit`. El origen vio un solo `GET`. Cada espera tiene `espera_bajada … junto=k1`. | Cerrar el socket de quien disparó no cancela la bajada, tampoco si esperan dos o tres. La copia queda guardada. |
| `TestAvisoDuranteBajadaNoGuardaVersionVieja` | Corre con n=2, 3 y 4. El origen tiene versión 1 y se queda frenado. n clientes piden ese nombre; uno baja y los demás esperan. Antes de soltarlo, el origen pasa a versión 2 y llega el aviso. Después un `GET` más, y luego cada cliente hace 4 `hit`. | Los n de la bajada reciben 200 `miss` con `viejo`. El log tiene `no_guarda causa=aviso_en_vuelo` y no tiene `guarda` en ese pedido. El origen vio un solo `GET` de esa bajada. El pedido siguiente es `miss` versión 2 con `nuevo`. Los n×4 `hit` posteriores traen `nuevo` y no suman `GET`. | El aviso llegó durante la bajada. El cliente recibe los bytes que ya venían, y esa versión vieja no queda como `hit`. El pedido siguiente baja la versión nueva. |
| `TestBajadaSueltaTrasExpulsionNoGuardaVersionVieja` | Corre con n=2, 3 y 4. Tope de 5 bytes. El origen tiene `a.txt` versión 1 y se queda frenado solo en el primer `GET` de ese nombre. n clientes piden `a.txt`; uno baja y los demás esperan. El origen pasa a versión 2 y llega el aviso. Los `GET` siguientes de ese origen ya contestan; `p1` sigue frenado. `p2` pide `a.txt` y baja `nuevo`. Se pide `b.txt` de 5 bytes, que expulsa `a.txt`. Recién entonces se suelta `p1`. Después un `GET` más de `a.txt`, y cada cliente hace 4 `hit`. | Los n de la bajada anterior reciben 200 `miss` con `viejo`. Tras `p2`, y otra vez tras la expulsión, la anotación sigue en 2. El log de `a1` tiene `no_guarda causa=aviso_en_vuelo` y no tiene `guarda`. El log tiene `expulsion recurso=a.txt`. El pedido siguiente es `miss` versión 2 con `nuevo`, no `hit` de `viejo`. Los n×4 `hit` posteriores traen `nuevo`. El origen vio cuatro `GET`: `a1`, `p2`, `b.txt` y el de después de soltar `p1`. | La bajada que el aviso soltó puede volver después de que otra guardó la versión nueva y LRU expulsó esa copia. La anotación sigue, así que la versión vieja no queda como `hit`. |
| `TestAvisoVersionMenorNoPisaAnotacion` | Corre con n=2, 3 y 4. Hay copia de versión 1. Llega el aviso de versión 3 y después el de versión 2. Luego un aviso sin `X-Version`. El origen queda en versión 2 y se queda frenado. El primero pide; cuando el origen ya recibió ese `GET`, se lanzan los demás y se espera a ver sus `espera_bajada`; recién entonces se suelta. Después un `GET` más. El origen pasa a versión 3, se pide, y cada cliente hace 4 `hit`. | Tras el aviso de versión 2 la anotación sigue en 3. El aviso sin `X-Version` responde 400 y la anotación sigue en 3. Los n reciben `miss` con `dos`. El log tiene `no_guarda causa=aviso_en_vuelo` y no tiene `guarda` de la versión 2. El origen vio un solo `GET` de esa bajada. El pedido siguiente no es `hit`: es `miss causa=invalidada` y vuelve a bajar. La versión 3 sí se guarda. Los n×4 `hit` posteriores traen `tres` y no suman `GET`. | Un aviso de versión menor no baja el número anotado. Un aviso sin `X-Version` no aplica. `guardar` sigue mirando el 3, así que una bajada de versión 2 no queda como `hit`. El aviso de versión menor igual marca la copia. Frenar el origen hasta ver esas esperas deja a los n dentro de la ventana en que esa bajada no ha vuelto. Un pedido que llegara después abriría otro `GET`, porque la versión 2 no se guarda. |
| `TestAvisoDeNombreNuncaPedidoNoAnota` | Corre con n=2, 3 y 4. El borde no tiene copias. Llegan n avisos de nombres distintos que nunca se pidieron. Luego un `GET` de uno de esos nombres, y n×4 `hit`. | Cada aviso responde 200. `avisos` queda en 0. El `GET` es `miss` con `visto`. Los n×4 `hit` no vuelven al origen. | Un aviso de un nombre nunca pedido se acepta y no deja entrada. El mapa no crece con nombres que este borde no guarda. |
| `TestAvisoSinVersionDuranteBajadaNoGuarda` | Corre con n=2, 3 y 4. El origen tiene versión 1 y se queda frenado. n clientes piden ese nombre; uno baja y los demás esperan. Antes de soltarlo, llega un aviso con `X-Version` ilegible. Después un `GET` más, y luego cada cliente hace 4 `hit`. | El aviso responde 400. Los n de la bajada reciben 200 `miss` con `viejo`. El log tiene `no_guarda causa=aviso_en_vuelo` y no tiene `guarda` en ese pedido. El pedido siguiente es `miss` otra vez. Los n×4 `hit` posteriores traen `viejo` y no suman `GET`. | Un aviso sin versión usable no aplica, y la bajada que ya estaba en vuelo no deja `hit`. |
| `TestAvisoSinVersionDuranteBajada404NoDejaMarca` | Corre con n=2, 3 y 4. El origen no tiene el archivo y se queda frenado. n clientes piden ese nombre. Antes de soltarlo, llega un aviso sin `X-Version`. Después un `GET` más. | El aviso responde 400. Los n reciben 404 `file_doesnt_exist`. El log tiene `no_guarda causa=aviso_en_vuelo` y no tiene `guarda_ausencia` en ese pedido. El pedido siguiente vuelve a preguntar al origen. | Un 404 que vuelve después de un aviso ilegible no deja marca de 10 s. |
| `TestAvisoSinVersionConCopiaNoMarca` | Corre con n=2, 3 y 4. Hay copia fresca. Llega un aviso sin `X-Version`. Luego cada cliente hace 4 `hit`. | El aviso responde 400. Los n×4 pedidos son `hit` con `hola` y el origen sigue en un `GET`. | Un aviso sin versión usable no marca la copia. El pedido siguiente sigue siendo `hit`. |
| `TestPedidoTrasAvisoNoSeUneALaBajadaVieja` | Corre con n=2, 3 y 4. El origen tiene versión 1 y se queda frenado. n clientes piden ese nombre; uno baja y los demás esperan. Antes de soltarlo, el origen pasa a versión 2 y se aplica el aviso. Luego otros n clientes piden el mismo nombre, todavía con el origen frenado. | Los n de la bajada anterior reciben `viejo`. Los n posteriores no anotan `junto=a1`, comparten una bajada nueva y reciben `nuevo` versión 2. El origen vio dos `GET`. Quien bajó primero anota `no_guarda` y no `guarda` de la versión 1. El `GET` siguiente es `hit` de `nuevo` y no suma otro `GET`. | Un pedido que llega después del aviso no se une a la bajada vieja. Quien ya esperaba sí recibe esa entrega. La versión vieja no pisa a la nueva. |
| `TestAvisoPerdidoNoSacaLaBajada` | Corre con n=2, 3 y 4. Origen frenado, n clientes en la misma bajada, `PerderAvisos(true)` y un aviso que responde 202. Luego otro cliente pide el mismo nombre. | Ese cliente anota `espera_bajada junto=a1`. Todos reciben `hola`. El origen vio un solo `GET` y hay una sola línea `pide_origen`. | Un aviso que no se aplica no saca la bajada en curso. El pedido siguiente sigue colapsando. |
| `TestPanicoAlGuardarSueltaElCerrojo` | El reloj entra en pánico en la segunda lectura, cuando `guardar` tiene el cerrojo. Luego el reloj vuelve y se pide otra vez. | El primer `GET` se corta. El segundo, con plazo de 1 s, es `miss` con `hola`. | Un pánico en `guardar` suelta el cerrojo. El nodo sigue atendiendo. |
| `TestPanicoAlRenovarSueltaElCerrojo` | Copia guardada, TTL vencido, origen que confirma la misma versión. El reloj entra en pánico en `renovar`. Luego el reloj vuelve y se pide otra vez. | El `GET` de la revalidación se corta. El siguiente, con plazo de 1 s, es `hit` con `hola`. | Un pánico en `renovar` suelta el cerrojo. La copia vencida se puede revalidar después. |
| `TestPanicoAlNoExisteSueltaElCerrojo` | El origen no tiene el archivo. El reloj entra en pánico en `noExiste`. Luego el reloj vuelve y se pide otra vez. | El primer `GET` se corta. El segundo, con plazo de 1 s, es 404 `file_doesnt_exist`. | Un pánico en `noExiste` suelta el cerrojo. El 404 siguiente no se cuelga. |
| `TestPanicoDelLiderDespiertaAQuienEspera` | Corre con n=2, 3 y 4. Origen frenado, n clientes en la misma bajada. Antes de soltarlo, el reloj queda listo para entrar en pánico. Al volver la bajada, `guardar` entra en pánico. Luego el reloj vuelve y se pide otra vez. | El `GET` del líder se corta. Los n−1 que esperaban reciben 503 `rechaza` y anotan `rechaza`. El pedido siguiente, con plazo de 1 s, es `miss` con `hola`. | Si el líder sale sin cerrar `listo`, el `defer` despierta a quien esperaba con `rechaza`. El nodo no queda colgado. |
| `TestMarcaAusenciaNoLlamaAlOrigen` | Corre con n=2, 3 y 4. n clientes piden a la vez un nombre que el origen no tiene. Luego cada uno hace 4 pedidos de ese nombre. El reloj avanza 9 s y se pide otra vez; avanza 1 s más y se pide otra vez. | Los n primeros son 404 y el origen vio un solo `GET`. Los n×4 siguientes también son 404 y el origen sigue en uno. El log tiene `guarda_ausencia` y `hit estado=ausente`. A los 9 s sigue sin llamar. A los 10 s el pedido es `miss causa=no_esta` y el origen pasa a dos. | Mientras la marca vive, un 404 repetido no llama al origen, tampoco con varios clientes y varios pedidos. A los 10 s la marca ya no está. |
| `TestAvisoBorraMarcaAusencia` | Corre con n=2, 3 y 4. Un 404 deja la marca. Un aviso de `DELETE` la borra y el `GET` siguiente vuelve a preguntar. Luego el origen tiene el archivo, llega el aviso de `PUT`, y el `GET` baja el archivo. Después cada cliente hace 4 `hit`. | Tras el `DELETE`, el origen pasa a dos `GET`. Tras el `PUT`, el pedido es `miss` con `ahora` y el origen pasa a tres. Los n×4 `hit` no suman `GET`. | Un `PUT` o un `DELETE` borra la marca. El camino normal no espera los 10 s. |
| `TestAusenciaNoExpulsaCopia` | Tope de 2 bytes. Se guardan `a.txt` y `b.txt` y se pide un nombre ausente. Corre con n=2, 3 y 4: cada cliente hace 4 `hit` de `a.txt` y 4 de `b.txt`. | El log no tiene `expulsion`. Los n×4 de cada archivo son `hit` y el origen sigue en tres `GET`. | La marca de ausencia ocupa 0: no echa a una copia con cuerpo, tampoco cuando varios clientes piden esas copias. |
| `TestAusenciasVencidasSePurganAlGuardarOVolcar` | Corre con n=2, 3 y 4. En la rama `guardar`, n+1 nombres distintos dan 404. El reloj avanza 11 s. Se guarda `apunte.txt`. Luego n clientes piden a la vez uno de esos nombres. En la rama `volcar`, lo mismo con volumen: tras los 11 s se llama a `volcar`, sin pedir otra vez esos nombres. | Tras los 404, el mapa tiene n+1 marcas. A los 11 s, sin guardar ni volcar, esas marcas siguen. Tras guardar, el mapa ya no las tiene. Tras volcar, ni el mapa ni `mapa.json` las tienen. El pedido posterior de uno de esos nombres es `miss causa=no_esta` y el origen ve un `GET` más; los n clientes comparten esa bajada. | Una marca vencida no se queda si nadie vuelve a pedir ese nombre. Guardar o volcar la saca. El pedido siguiente vuelve a preguntar. |
| `TestAzarTTLGuardaEntre30y33` | Corre con n=2, 3 y 4. n bordes guardan `apunte.txt` en el mismo instante. Luego, a los 29 s, n clientes hacen 4 `hit` cada uno contra el primer borde. | Cada `guarda` tiene `expira` entre 30 y 33 s. El origen vio n `GET`. A los 29 s los n×4 son `hit` y el origen no suma `GET`. | Con TTL de 30 s el vencimiento no sale de 30–33, tampoco si guardan varios bordes. A los 29 s nadie vence: el azar solo suma. |
| `TestAzarTTLRenovar304SumaOtraVez` | Corre con n=2, 3 y 4. Copia vencida, origen que confirma la misma versión. Tras el `304`, n clientes hacen 4 `hit`. | El lector ve `hit`. El log tiene `revalida … renovo=si` y el `expira` cae entre 30 y 33 s desde ese instante. Los n×4 `hit` no suman `GET`. | El `304` vuelve a sumar el azar. No deja a todos renovados exactamente a 30 s. |
| `TestTTLDe3SegundosNoSumaAzar` | Corre con n=2, 3 y 4. TTL de 3 s. A los 2 s, n clientes hacen 4 `hit`. A los 4 s se pide otra vez. | El `guarda` vence a los 3 s. A los 2 s los n×4 son `hit`. A los 4 s el pedido es `miss causa=expirada`. | Con TTL de 3 s no se suma nada. El escenario que espera 4 s sigue viendo la copia obsoleta. |
| `TestIntermediaColapsaPaqueteUnSoloGet` | Corre con n=2, 3 y 4 bordes. Cada borde tiene `siguiente` = canal de la intermedia y `origen_canal` vacío. El origen se frena en `apunte.txt` hasta ver los n−1 `espera_bajada`. Los n bordes piden a la vez. Luego cada borde hace 4 `hit`. | Los n reciben `miss` con `hola`. El origen vio un solo `GET`. La intermedia tiene una sola línea `pide_origen` y, si n>1, `espera_bajada`. Los n×4 `hit` no suman `GET`. | El paquete no dispara un `GET` por borde. El borde no necesita la dirección del origen. El hit sigue saliendo de cada borde. |
| `TestIntermediaCaidaNoSaltaAlOrigen` | Corre con n=2, 3 y 4. La intermedia no escucha. Cada borde hace 4 `GET` de `apunte.txt`. | Cada pedido es 503 `rechaza`. El log tiene `nodo_caido destino=siguiente` o `timeout destino=siguiente`. El origen vio 0 `GET`. | Si `siguiente` calla, el borde no salta al origen, tampoco con varios bordes y varios pedidos. |
| `TestIntermediaRevalida304SinCuerpo` | Corre con n=2, 3 y 4. Primera bajada. Se vence el TTL solo en los bordes; la intermedia sigue fresca. Los n revalidan a la vez. Luego 4 `hit` cada uno. | Todos reciben `hit` con `hola`. El origen sigue en un `GET`. Cada borde anota `revalida … renovo=si`. | El `304` vale en el salto a la intermedia. El origen no ve la revalidación del paquete. |
| `TestAvisoPasaPorIntermedia` | Corre con n=2, 3 y 4. Copias guardadas. El origen pasa a versión 2 y el aviso llega al canal de la intermedia. Luego cada borde pide y hace 4 `hit`. | La intermedia anota `invalidacion_recibida`. Cada borde anota `invalidacion_recibida` y el pedido es `miss causa=invalidada` con `nuevo`. Los `hit` posteriores traen `nuevo`. | El aviso baja de la intermedia al paquete. Un borde no depende de que el origen le hable directo. |
| `TestLectorNoRecibe304` | Tras un `miss`, el lector pide otra vez con `X-Version-Local: 1`. | 200 `hit` con el cuerpo. | El `304` queda en el canal entre cachés. El lector sigue recibiendo el archivo entero. |
| `TestApuntesParCabeYTrioExpulsa` | Tope por defecto 160. Lee `contenido/apunte.txt` (50), `apunte-2.txt` (73) y `apunte-3.txt` (76). Prueba cada par. Luego, con n=2, 3 y 4, guarda los dos primeros, pide otra vez el primero y entra el tercero. Después cada cliente hace 4 `hit` de los dos que quedaron. | Cada par queda sin `expulsion` y los dos `hit`. El trío anota `expulsion recurso=apunte-2.txt … bytes=73 entra_bytes=76`. Los n×4 `hit` de `apunte.txt` y de `apunte-3.txt` traen el archivo. | Cualquier par cabe en 160 y los tres, 199, no. El `hit` deja al primero al final, así que sale el segundo. |
| `TestCuerpoMayorQueTopeNoGuardaNiExpulsa` | Tope de 10 bytes. Se guardan `a.txt` y `b.txt` (4 cada uno) y se pide `grande.txt` (11). El segundo `GET` de `grande.txt` vuelve a bajar. Corre con n=2, 3 y 4: cada cliente hace 4 `hit` de `a.txt` y 4 de `b.txt`. | El lector recibe los 11 bytes como `miss`. El log tiene `no_guarda … causa=no_cabe bytes=11 capacidad=10` y no tiene `expulsion` ni `guarda` en ese pedido. El origen vio 4 `GET`. Los n×4 de cada copia son `hit`. | Un cuerpo mayor que el tope se entrega y no vacía la caché. El pedido siguiente no lo encuentra guardado. |
| `TestReemplazoMayorQueTopeBorraCopiaVieja` | Tope de 10 bytes. `a.txt` y `b.txt` están guardados. Se marca `a.txt` y el origen pasa a un cuerpo de 11. Corre con n=2, 3 y 4: cada cliente hace 4 `hit` de `b.txt`. | El lector recibe los 11 bytes, versión 2. El log tiene `borra … causa=no_cabe` y `no_guarda … causa=no_cabe`, sin `expulsion`. El `GET` siguiente de `a.txt` es `miss`. Los n×4 de `b.txt` son `hit` y el origen sigue en 4 `GET`. | Si el reemplazo no cabe, la copia vieja tampoco se queda, y la otra copia no sale. |
| `TestExpulsionPorBytesSacaHastaQueQuepa` | Tope de 5 bytes. `a.txt` y `b.txt` pesan 2 cada uno. Entra `c.txt` de 4. Corre con n=2, 3 y 4: cada cliente hace 4 `hit` de `c.txt`. | El log tiene dos `expulsion` de ese pedido, `a.txt` y `b.txt`, con `bytes=2 entra_bytes=4`. Los n×4 de `c.txt` son `hit`. | Si una sola expulsión no alcanza, salen las menos usadas hasta que el cuerpo quepa. |
| `TestSinVolumenArrancaVacio` | Se guarda `apunte.txt` sin carpeta de volumen. Se crea otro borde con la misma configuración. | El segundo arranque es `miss` y el origen ve un segundo `GET`. | Sin volumen, el nodo arranca vacío. |
| `TestVolumenMismaVersionEsHit` | Con volumen, se guarda `apunte.txt`. Otro borde carga el mapa y reconcilia; `siguiente` confirma la misma versión y el mismo hash. Corre con n=2, 3 y 4: cada cliente hace 4 `hit`. | El log tiene `carga_volumen` y `reconcilia … resultado=misma`. El `GET` de reconciliar no lleva `X-Version-Local`. Los n×4 son `hit` y el origen no suma `GET` después de reconciliar. | Misma versión, mismo hash y TTL vigente pueden ser `hit` tras el reinicio. |
| `TestVolumenMismaVersionOtroHashNoEsHit` | Corre con n=2, 3 y 4. Se guarda versión 1 con `viejo`. El origen queda otra vez en versión 1, ahora con `nuevo`, y confirma `304` si le llega la versión local. Otro borde carga y reconcilia. Luego n clientes hacen 4 `hit` de `nuevo`. | El `GET` de reconciliar no lleva `X-Version-Local`. El log tiene `reconcilia … resultado=tira`. El primer `GET` no es `hit` de `viejo`: es `miss` con `nuevo`. Los `hit` posteriores traen `nuevo`. | El mismo número de versión con otros bytes no deja el contenido viejo como `hit`. |
| `TestVolumenVersionMayorNoEsHit` | Se guarda versión 1. El origen pasa a versión 2. Otro borde carga y reconcilia. Luego n clientes hacen 4 `hit` de la versión nueva. | El log tiene `reconcilia … resultado=tira`. El primer `GET` es `miss` con `nuevo`, no `hit` de `hola`. Los `hit` posteriores traen `nuevo`. | Una versión mayor arriba no deja la copia vieja como `hit`. |
| `TestVolumenBorradoNoEsHit` | Se guarda `apunte.txt`. El origen lo borra. Otro borde carga y reconcilia. | El log tiene `resultado=tira causa=borrado`. El `GET` siguiente es `file_doesnt_exist`. | Un borrado mientras el nodo no atendía no sale como `hit`. |
| `TestVolumenSiguienteCallaDejaCargado` | Se guarda la copia, se cierra `siguiente` y otro borde carga y reconcilia. Corre con n=2, 3 y 4: cada cliente hace 4 `hit`. | El log tiene `reconcilia … resultado=calla`. Los n×4 son `hit` con `hola`. | Si `siguiente` calla en ese pase, mandan el TTL: la copia fresca se sirve. |
| `TestVolumenVencidaRevalida` | Se guarda, se avanza 33 s y otro borde carga y reconcilia. Luego se pide. | El pedido es `miss causa=expirada` y el log tiene `revalida`. El lector recibe `hit` con el cuerpo. | Vencida, el primer pedido revalida. El TTL guardado no se toma por fresco. |
| `TestVolumenExpulsionSobrevive` | Tope de 2 bytes. Entran `a.txt`, `b.txt` y `c.txt`; sale `a.txt`. Otro borde carga y reconcilia. | `b.txt` y `c.txt` son `hit`. `a.txt` es `miss`. | La expulsión quedó en el volumen. |
| `TestVolumenAvisoSobrevive` | Se guarda, llega el aviso y el origen pasa a versión 2. Otro borde carga y reconcilia. | El `GET` no es `hit` de `hola`. Trae `nuevo`. | El aviso quedó en el volumen. La copia marcada no se sirve. |
| `TestVolumenHitConservaOrdenLRU` | Corre con n=2, 3 y 4. Tope de 2 bytes. Se guardan `a.txt` y `b.txt`. Un `hit` de `a.txt`. Otro borde carga y reconcilia. Entra `c.txt`. Luego n clientes hacen 4 `hit` de `a.txt` y 4 de `c.txt`. | Tras el `hit`, `mapa.json` tiene el orden `b.txt`, `a.txt`. Tras el reinicio, al entrar `c.txt` el log expulsa `b.txt`. `a.txt` sigue siendo `hit`. Los n×4 de `a.txt` y de `c.txt` traen su archivo. | El `hit` dejó el orden en el disco. Tras el reinicio sale la menos usada de ahora, no la de cuando se guardó. |
| `TestVolumenPedirSacaMarcaVencidaDelDisco` | Corre con n=2, 3 y 4. Un 404 deja la marca de `nada.txt` en `mapa.json`. El reloj avanza 11 s. Se cierra `siguiente`. n clientes piden `nada.txt`. Luego otro borde carga el mapa. | Los n pedidos son `rechaza`. Ni el mapa ni `mapa.json` tienen la marca. Tras rearrancar, tampoco. | `Pedir` sacó la marca de memoria y volcó. El disco no la arrastra, aunque `siguiente` no contestó. |
| `TestVolumenHashDistintoNoCarga` | Corre con n=2, 3 y 4. Se guarda `apunte.txt` con `hola`. En `mapa.json` se cambian los bytes a `cambiado` y se deja el hash. Otro borde carga y reconcilia. Luego n clientes hacen 4 `hit` de `hola`. | El log tiene `volumen_error causa=hash recurso=apunte.txt`. El primer `GET` no es `hit` de `cambiado`: es `miss` con `hola`. Los n×4 posteriores son `hit` con `hola`. | Un cuerpo que no coincide con el hash escrito no entra al cargar, y no sale como `hit`. |
| `TestVolumenSirveObsoletaNoTiraCopia` | Corre con n=2, 3 y 4 bordes, cada uno con volumen. Se guarda v1, se vence el TTL y se baja v2. La intermedia queda con v1 vencida. El origen calla. Cada borde rearranca y reconcilia. Luego cada uno hace 4 `hit` de `nuevo`. | El log de cada borde tiene `reconcilia … resultado=sirve_obsoleta` y no tiene `tira` ni `misma` de ese pase. Los n×4 son `hit` con `nuevo`. | Un `200` con `sirve_obsoleta` de la intermedia no tira la copia local ni la toma como autoridad. |
| `TestPrimarioCalladoPideAlRespaldo` | Corre con n=2, 3 y 4. Primario cerrado. El respaldo tiene n archivos. n clientes piden a la vez, cada uno el suyo. Luego cada uno hace 4 `hit`. | Cada primero es `miss` con el cuerpo del respaldo. El respaldo vio n `GET`. El log tiene el fallo del primario con `destino=siguiente`. Los n×4 `hit` no suman `GET`. | Si el primario no contesta, el lector recibe el archivo del respaldo, también con varios clientes. El `hit` siguiente no vuelve a bajar. |
| `TestVentanaNoPagaPlazoDelPrimario` | Primario que acepta y no contesta, plazo 200 ms. Primer `GET` de `apunte.txt`. Luego `otro.txt`, con el primario todavía frenado. | El primero es `miss` con el cuerpo del respaldo y el log tiene `timeout destino=siguiente`. El segundo vuelve en menos de 150 ms, es `miss` del respaldo, anota `primario_apartado`, y el primario sigue en un `GET`. | Dentro de la ventana no se paga otra vez el plazo del primario. El tope de 150 ms es reloj real: con la máquina cargada puede fallar. El conteo del `GET` ya demuestra la ventana. |
| `Test404DelPrimarioNoPruebaRespaldo` | Corre con n=2, 3 y 4. El primario no tiene `nada.txt`. El respaldo sí. n clientes piden ese nombre a la vez. | Los n son 404 `file_doesnt_exist`. El primario vio un `GET`. El respaldo vio 0. El log no tiene `primario_apartado`. | Un 404 es contestación: no se pregunta al respaldo y no se aparta al primario. |
| `TestEstadoRaroDelPrimarioPideAlRespaldo` | Corre con n=2, 3 y 4. El primario responde `500`. El respaldo tiene n archivos. n clientes piden a la vez, cada uno el suyo. Luego cada uno hace 4 `hit`. | Cada primero es `miss` con el cuerpo del respaldo. El respaldo vio n `GET`. El log tiene `nodo_caido destino=siguiente causa=estado_500`. Los n×4 `hit` no suman `GET`. | Un estado que no es `200`, `304` ni `404` no es contestación: se pide al respaldo. |
| `TestPasadaVentanaPrimarioDeVuelta` | Primario cerrado. El primer pedido baja `apunte.txt` del respaldo. Se vuelve a abrir el primario, el reloj avanza 2 s y se pide `otro.txt`, que solo tiene el primario. | El segundo es `miss` con el cuerpo del primario. El log tiene `primario_de_vuelta`. El respaldo sigue en un `GET`. | Pasada la ventana, el primario que ya contesta vuelve a ser el destino. |
| `TestInvalidadaPideEnteroAlRespaldo` | Copia guardada, aviso aplicado, primario cerrado, respaldo con versión 2. | `miss causa=invalidada` con `nuevo`. El `GET` al respaldo no lleva `X-Version-Local`. | Una copia invalidada no se revalida contra el respaldo. |
| `TestRevalidaContraRespaldoEsHit` | Copia guardada, TTL vencido, primario cerrado, respaldo que confirma la misma versión. | `hit` con `hola`. El respaldo vio `X-Version-Local: 1`. El log tiene `revalida … renovo=si` y no tiene `guarda` en ese pedido. | El respaldo revalida igual que el primario: misma versión, sin volver a guardar. |
| `TestLosDosCalladosEsRechaza` | Primario y respaldo cerrados, sin copia. | 503 `rechaza`. El log tiene `destino=siguiente` y `destino=respaldo`. | Si callan los dos y no hay copia, `STALE_LIMIT` no tiene nada que entregar. |
| `TestStaleDentroDelLimite` | Corre con n=2, 3 y 4. Azar 0. n archivos guardados, reloj a 33 s, origen callado. Cada cliente hace 4 pedidos de su archivo. | Los n×4 son 200 `sirve_obsoleta` con el cuerpo de ese archivo. El log tiene `origen_no_responde` y cada pedido anota `sirve_obsoleta`. | Dentro del límite, el silencio entrega la copia vencida, también con varios clientes y varios pedidos. |
| `TestStaleEnElLimiteSirve` | Azar 0. Copia guardada, reloj a 90 s (edad 60), origen callado. | 200 `sirve_obsoleta` y `edad_segundos=60`. | El límite es inclusivo: 60 s todavía se entrega. |
| `TestStaleFueraDelLimite` | Corre con n=2, 3 y 4. Azar 0. Reloj a 91 s (edad 61), origen callado. Cada cliente hace 4 pedidos. Luego el origen vuelve. | Los n×4 son 503 `rechaza`. El log tiene `causa=supera_limite` y no tiene `sirve_obsoleta`. Al volver, `miss causa=expirada`. | Fuera del límite no se entrega. La copia no se borra. |
| `TestStaleSinCopiaEsRechaza` | Corre con n=2, 3 y 4. Origen callado, sin haber guardado. Cada cliente hace 4 pedidos. | Los n×4 son 503 `rechaza`. El log tiene `edad_segundos=sin_copia` y `causa=no_esta`. | Sin copia no hay nada que servir. |
| `TestStaleInvalidadaNoSeSirve` | Corre con n=2, 3 y 4. Copias guardadas y aviso aplicado. Origen callado. Cada cliente hace 4 pedidos. | Los n×4 son 503 `rechaza`. El log tiene `causa=invalidada` y no tiene `sirve_obsoleta`. | Una invalidada no entra en `STALE_LIMIT`, aunque la edad quepa. |
| `TestColapsaStaleTodosSirvenObsoleta` | Corre con n=2, 3 y 4. Copia vencida, origen frenado. n clientes piden el mismo nombre. | Todos reciben `sirve_obsoleta` con `hola`. El origen vio el miss inicial y un solo `GET` más. Quien esperó anota `espera_bajada` y `sirve_obsoleta`. | El colapso entrega a todos el mismo `sirve_obsoleta`. |
| `TestMensajeIlegibleNoSirveObsoleta` | Copia vencida dentro del límite. El origen escribe bytes que no son HTTP. | 503 `rechaza`. El log tiene `respuesta_invalida causa=mensaje_ilegible` y `rechaza`, y no tiene `sirve_obsoleta`, `origen_no_responde` ni `nodo_caido`. | Bytes que llegaron y no se pueden leer no son silencio. |
| `TestRespuestaInvalidaNoSirveObsoleta` | Copia vencida. El origen contesta 200 sin `X-Version`. | 503 `rechaza`. El log tiene `respuesta_invalida` y no tiene `sirve_obsoleta` ni `origen_no_responde`. | Una respuesta ilegible no es silencio. |
| `TestLosDosCalladosDentroDelLimiteSirveObsoleta` | Corre con n=2, 3 y 4. Copias guardadas, TTL vencido, primario y respaldo cerrados. Cada cliente hace 4 pedidos. | Los n×4 son `sirve_obsoleta`. El log tiene `destino=siguiente` y `destino=respaldo`. | `STALE_LIMIT` entra después del respaldo, no antes. |
| `TestIntermediaCaidaDentroDelLimiteSirveObsoleta` | Corre con n=2, 3 y 4 bordes. Copias guardadas, TTL vencido en bordes e intermedia, intermedia cerrada. Cada borde hace 4 pedidos. | Cada pedido es `sirve_obsoleta`. El origen no suma `GET`. | Si calla `siguiente` y el borde no tiene otra dirección, vale el mismo límite. |
| `TestJerarquiaPasaObsoletaSinGuardar` | Jerarquía de un borde. Copias vencidas, origen callado. El borde pide. Luego pide otra vez. | Los dos son `sirve_obsoleta`. El borde no anota `guarda` en el primero. El segundo es `miss causa=expirada`. La intermedia anota `sirve_obsoleta`. | El de abajo entrega lo obsoleto y no lo toma por fresco. |
| `TestIntermediaVivaRechazaDentroDelLimiteSirveObsoleta` | Corre con n=2, 3 y 4 bordes. Copias guardadas, TTL vencido, origen callado. El límite de la intermedia queda en 1 s, así que ella rechaza. Cada borde hace 4 pedidos. | Cada pedido es `sirve_obsoleta` con `hola`. El historial del borde tiene `siguiente_rechaza`, `origen_no_responde` y `sirve_obsoleta`, y no tiene `respuesta_invalida` ni `estado_503`. La intermedia anota `causa=supera_limite`. | Si la intermedia viva rechaza y el borde tiene copia dentro de su límite, entrega esa copia. |
| `TestR07MissYHitVariosClientes` | Corre con n=2, 3 y 4. n clientes piden n archivos a la vez. Luego cada uno hace 4 `hit` de su archivo. | Los n primeros son `miss` con el cuerpo de ese archivo. El origen vio n `GET`. Los n×4 son `hit` y el origen no suma `GET`. Cada historial nombra solo su recurso, con `miss causa=no_esta`, `guarda` y `hit`. | El miss baja y guarda. El hit sirve la copia y no llama al origen. Con varios clientes, nadie recibe el archivo de otro. |
| `TestR07ExpulsionVariosClientes` | Corre con n=2, 3 y 4. Tope de 2 bytes. Se guardan `a.txt` y `b.txt`, se pide otra vez `a.txt` y entra `c.txt`. Luego n clientes hacen 4 `hit` de `a.txt` y 4 de `c.txt`. Después se pide `b.txt`. | El log de `c.txt` tiene `expulsion recurso=b.txt politica=LRU entra=c.txt` antes de `guarda`. Los n×4 de `a.txt` y de `c.txt` son `hit` y el origen sigue en 3 `GET`. `b.txt` es `miss causa=no_esta`. | LRU saca a la menos usada. Lo que quedó se sirve a varios clientes. Lo expulsado ya no está. |
| `TestR07StaleDentroYFuera` | Corre con n=2, 3 y 4. Azar 0. n archivos guardados. Reloj a 33 s, origen callado, n×4 pedidos. Reloj a 91 s, otros n×4. Luego el origen vuelve y se pide cada archivo. | A los 33 s los n×4 son `sirve_obsoleta`. A los 91 s son `rechaza` y el log tiene `causa=supera_limite`. Al volver, cada uno es `miss causa=expirada`. | La misma copia recorre las dos ramas del límite. Fuera no se entrega, y tampoco se borra. |
| `TestR18PrimarioCalladoVariosClientes` | Corre con n=2, 3 y 4. Primario cerrado. El respaldo tiene n archivos. n clientes piden a la vez, cada uno el suyo. Luego cada uno hace 4 `hit`. | Los n primeros son `miss` con el cuerpo del respaldo. El respaldo vio n `GET`. El log tiene el fallo del primario con `destino=siguiente`. Cada historial nombra el fallo o `primario_apartado`. Los n×4 son `hit` y el respaldo no suma `GET`. | Si el primario no contesta, el lector recibe el archivo del respaldo, también con varios clientes. El `hit` siguiente no vuelve a bajar. |
| `TestR18LosDosCallados` | Corre con n=2, 3 y 4. Primario y respaldo cerrados, sin copia: n×4 pedidos. Otro banco: n copias, azar 0, reloj a 33 s, los dos cerrados, n×4. Reloj a 91 s, otros n×4. Se reabre el primario, el reloj avanza 2 s y se pide cada archivo. | Sin copia, los n×4 son `rechaza` y el log nombra `destino=siguiente` y `destino=respaldo`. A los 33 s son `sirve_obsoleta`. A los 91 s son `rechaza causa=supera_limite`. Al volver, `miss causa=expirada`. | Si callan los dos y no hay copia, `rechaza`. Con copia, entra `STALE_LIMIT`. Fuera del límite no se entrega, y la copia no se borra. |
| `TestR18RevalidaRespaldoVariosClientes` | Corre con n=2, 3 y 4. n copias guardadas, azar 0, reloj a 33 s, primario cerrado, respaldo que confirma la misma versión. n clientes revalidan a la vez. Luego cada uno hace 4 `hit`. | Los n primeros son `hit` con el cuerpo de ese archivo. El respaldo vio n `GET` con `X-Version-Local: 1`. Cada historial tiene `revalida … renovo=si` y no tiene `guarda`. Los n×4 `hit` no suman `GET`. | El respaldo revalida igual que el primario: misma versión, sin volver a guardar. El `hit` siguiente no vuelve a bajar. |
| `TestR18VentanaVariosClientes` | Corre con n=2, 3 y 4. Primario que acepta y no contesta, plazo 200 ms. Primer `GET` de `semilla.txt`. Luego n clientes piden n archivos a la vez y cada uno hace 4 `hit`. | El primero es `miss` del respaldo y el log tiene `timeout destino=siguiente`. Los n siguientes son `miss` del respaldo, anotan `primario_apartado`, y el primario sigue en un `GET`. Los n×4 `hit` no llaman al primario. El respaldo vio n+1 `GET`. | Dentro de la ventana no se paga otra vez el plazo del primario, también con varios clientes. |
| `TestBordeDetrasDeIntermediaNoLeeRespaldo` | Corre con n=2, 3 y 4. Intermedia caída. Cada borde tiene `respaldo` escrita y hace 4 `GET`. | Cada pedido es `rechaza`. El origen vio 0 `GET`. El respaldo vio 0. | El borde detrás de la intermedia no lee `respaldo`, aunque la clave esté escrita. |
| `TestIntermediaPideAlRespaldoSiPrimarioCalla` | Jerarquía viva. Primario frenado. Intermedia con `origen_canal` y `respaldo`. Un borde pide `apunte.txt`. | `miss` con el cuerpo del respaldo. El respaldo vio un `GET`. La intermedia anota `timeout destino=siguiente`. El borde no nombra `destino=respaldo`. | Quien está pegado al origen, con jerarquía, es la intermedia. El borde de abajo no conoce esa dirección. |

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

Cuarta corrida del 20 dic, después de bajar el archivo entero cuando el `304` llega y la copia ya no sirve, desde la raíz, tras `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.303s
```

`ok` sale solo si pasaron las diecinueve: las diecisiete de antes y las dos de `revalida_sin_copia`. `-race` no encontró un acceso a la lista ni a la marca sin cerrojo. 1,303 s alcanza para las dos esperas frenadas y no alcanza para un pedido que se hubiera quedado en `rechaza` o colgado. La misma mañana, la corrida de todo el módulo:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.340s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.064s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.029s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.090s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.032s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.023s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.319s
```

`ok` en los siete paquetes que tienen pruebas: el arreglo no rompió cliente, origen, protocolo, registro ni transporte. `go build ./fase2/cmd/borde` terminó sin error.

Las dos pruebas nuevas frenan el origen en la revalidación. En una, el aviso marca la copia antes del `304`. En la otra, capacidad 1 y un `GET` de otro nombre expulsan la copia. Las dos exigen `miss` con el archivo, un `GET` posterior sin `X-Version-Local` y la línea `revalida_sin_copia`. Si `renovar` siguiera devolviendo `rechaza`, `go test` no imprimiría `ok`. Siguen usando un origen falso. F2-R05 queda abierta hasta que Samy revise este arreglo.

Quinta corrida del 20 dic, después de la prueba de varios clientes a la vez, desde la raíz, tras `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.305s
```

`ok` sale solo si pasaron las veinte: las diecinueve de antes y `TestVariosClientesAlaVezCadaUnoElSuyo`. `-race` no encontró un acceso a la lista ni a la marca sin cerrojo. 1,305 s alcanza para los `GET` concurrentes y para el `miss` de `d.txt` frenado; no alcanza para un pedido que se hubiera quedado esperando al de al lado. La misma mañana, la corrida de todo el módulo:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.341s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.064s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.025s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.072s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.027s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.022s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.320s
```

`ok` en los siete paquetes que tienen pruebas. `go build ./fase2/cmd/borde` terminó sin error.

Qué hace el código que se corrió: `Handler` acepta cada `GET` en su goroutine; `Pedir` mira el mapa bajo el cerrojo, suelta el cerrojo para bajar o para escribir, y devuelve los bytes clonados de ese recurso, con el `pedido_id` de esa llamada. Qué comprueba la prueba: tres misses distintos a la vez, tres hits a la vez, un hit mientras otro archivo baja, y dos clientes pidiendo el mismo nombre ausente; cada respuesta trae su `pedido_id` y su cuerpo; el historial de cada `pedido_id` no nombra el recurso de otro. Por qué el `ok` lo demuestra: si un hit se contestara con el cuerpo del miss de al lado, si dos archivos distintos se cruzaran, si el segundo cliente del mismo archivo no lo recibiera, o si el historial mezclara un `pedido_id` con otro recurso, alguna exigencia fallaría y `go test` no imprimiría `ok`. Sigue siendo un origen falso. La corrida con N=3 y M=4 en procesos separados es F2-J13. F2-R16 queda abierta hasta que Samy revise. Desde F2-R19, los dos `GET` de `e.txt` de esa prueba comparten una bajada: el origen pasa de cuatro a cinco, no a seis.

Sexta corrida del 20 dic, después de colapsar la bajada del mismo nombre, desde la raíz, tras `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.535s
```

`ok` sale solo si pasaron las veinticuatro: las veinte de antes y las cuatro del colapso. `-race` no encontró un acceso al mapa, a `enVuelo` ni a la marca sin cerrojo. 1,535 s alcanza para las esperas frenadas y para el plazo de 200 ms del fallo compartido; no alcanza para un segundo `GET` que se hubiera quedado esperando otro plazo. La misma mañana, la corrida de todo el módulo:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.564s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.060s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.034s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.071s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.025s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.029s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.319s
```

`ok` en los siete paquetes que tienen pruebas. `go build ./fase2/cmd/borde` terminó sin error.

Qué hace el código que se corrió: `Pedir` mira el mapa y `enVuelo` bajo el cerrojo. Un hit fresco sale sin juntarse. Si ya hay bajada de ese nombre, anota `miss` y `espera_bajada`, suelta el cerrojo y espera el canal. Si no, crea la entrada, hace un solo `traer` y reparte la entrega. Qué comprueban las pruebas: dos clientes del mismo nombre ausente, el origen ve un `GET`; lo mismo con la copia vencida y un `GET` con `X-Version-Local`; si la bajada falla, los dos reciben `rechaza` y no hay segundo intento; si el primero cierra el socket, la bajada termina y el siguiente pedido es `hit`. `TestHitNoEsperaLaBajadaDeOtro` y `TestVariosClientesAlaVezCadaUnoElSuyo` siguen pasando. Por qué el `ok` lo demuestra: si el mismo nombre disparara dos `GET`, si quien esperó bajara otra vez, si el hit de otro archivo se quedara en el cerrojo, o si cancelar al primero dejara la copia sin guardar, alguna exigencia fallaría y `go test` no imprimiría `ok`. Sigue siendo un origen falso. F2-R19 queda abierta hasta que Samy revise.

Séptima corrida del 20 dic, después de repetir el colapso con 2, 3 y 4 clientes, desde la raíz, tras `gofmt -w fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.983s
```

`ok` sale solo si pasaron las veinticuatro pruebas, y las cuatro del colapso corrieron cada una con 2, con 3 y con 4. `-race` no encontró un acceso al mapa, a `enVuelo` ni a la marca sin cerrojo. 1,983 s alcanza para las esperas frenadas y para los tres plazos de 200 ms del fallo compartido; no alcanza para un segundo `GET` que se hubiera quedado esperando otro plazo. La misma mañana, la corrida de todo el módulo:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.016s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.049s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.027s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.066s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.025s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.022s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.320s
```

`ok` en los siete paquetes que tienen pruebas. `go build ./fase2/cmd/borde` terminó sin error.

Qué hace el código que se corrió: el mismo `Pedir` y el mismo `enVuelo` de la sexta corrida. El cambio está en las pruebas: cada caso de colapso lanza 2, 3 y 4 clientes del mismo nombre. Qué comprueban: con cada cantidad, el origen ve un solo `GET` de esa bajada; uno anota `pide_origen` y los demás `espera_bajada junto=` ese pedido; todos reciben el mismo cuerpo, o el mismo `rechaza` si el origen calla; si el primero cierra el socket, los que esperaban (uno, dos o tres) reciben el archivo y el pedido siguiente es `hit`. Por qué el `ok` lo demuestra: si con tres o con cuatro el origen viera más de un `GET`, si un tercero bajara por su cuenta, si quien esperó recibiera otro cuerpo, o si cancelar al primero dejara sin archivo a los que esperaban, alguna exigencia fallaría y `go test` no imprimiría `ok`. Sigue siendo un origen falso. F2-R19 queda abierta hasta que Samy revise.

Octava corrida del 20 dic, después de ampliar las pruebas a n solicitantes y m pedidos cada uno, desde la raíz, tras `gofmt -w fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.160s
```

`ok` sale solo si pasaron las veinticuatro. `TestHitNoEsperaLaBajadaDeOtro`, `TestRevalidaAvisoDuranteEsperaBajaEntero`, `TestRevalidaExpulsionDuranteEsperaBajaEntero` y `TestVariosClientesAlaVezCadaUnoElSuyo` corrieron cada una con 2, con 3 y con 4, y cada solicitante hizo 4 pedidos donde la prueba pide m. `-race` no encontró un acceso al mapa, a `enVuelo` ni a la marca sin cerrojo. 2,160 s alcanza para las esperas frenadas y para los `GET` concurrentes; no alcanza para un `hit` que se hubiera quedado esperando la bajada de otro archivo. La misma mañana, la corrida de todo el módulo:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.169s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.055s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.026s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.081s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.022s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.020s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.319s
```

`ok` en los siete paquetes que tienen pruebas. `go build ./fase2/cmd/borde` terminó sin error.

Qué hace el código que se corrió: el mismo `Handler`, el mismo `Pedir` y el mismo `enVuelo`. El cambio está en las pruebas. Qué comprueban: con 2, 3 y 4 clientes, cada uno con 4 pedidos, un `hit` no espera la bajada de otro archivo; si el aviso o la expulsión llegan durante la revalidación, todos los que esperaban reciben `miss` y el origen ve una sola bajada extra; varios clientes de archivos distintos reciben cada uno el suyo, y varios del mismo nombre ausente comparten una bajada. Por qué el `ok` lo demuestra: si el código solo atendiera bien a un cliente, si al pasar a 3 o a 4 un `hit` saliera con el cuerpo de otro, si la revalidación disparara un `GET` por cada espera, o si el historial cruzara un `pedido_id` con otro recurso, alguna exigencia fallaría y `go test` no imprimiría `ok`. Sigue siendo un origen falso. La corrida con procesos separados, N=3 y M=4, sigue siendo F2-J13. F2-R05, F2-R16 y F2-R19 quedan abiertas hasta que Samy revise.

Novena corrida del 20 dic, después del aviso en vuelo y la marca de ausencia, desde la raíz, tras `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go fase2/config/config.go fase2/config/config_test.go`:

```text
go test ./fase2/borde ./fase2/config -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.256s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.014s
```

`ok` sale solo si pasaron las veintiocho del borde y las tres de la configuración. `TestAvisoDuranteBajadaNoGuardaVersionVieja`, `TestMarcaAusenciaNoLlamaAlOrigen`, `TestAvisoBorraMarcaAusencia` y `TestAusenciaNoExpulsaCopia` corrieron cada una con 2, con 3 y con 4, y cada solicitante hizo 4 pedidos donde la prueba pide m. `-race` no encontró un acceso al mapa, a `enVuelo`, a `avisos` ni a la marca sin cerrojo. 2,256 s alcanza para las esperas frenadas y para los `GET` concurrentes; no alcanza para un `hit` de ausencia que se hubiera quedado esperando otro `GET` al origen. En esa misma corrida, `TestRevalidaAvisoDuranteEsperaBajaEntero` falló la primera vez: el aviso decía versión 2 y el origen seguía en versión 1, así que `guardar` anotó `no_guarda causa=aviso_en_vuelo` y la prueba, que esperaba `guarda` de la versión 1, no pasó. Se actualizó el origen a versión 2 al mandar el aviso, que es lo que hace un `PUT`, y la prueba pasó a exigir `guarda … version=2`. La misma tarde, la corrida de todo el módulo:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.298s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.049s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.019s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.063s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.021s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.017s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.318s
```

`ok` en los siete paquetes que tienen pruebas. `go build ./fase2/cmd/borde` terminó sin error.

Qué hace el código que se corrió: `aviso` anota la versión en `avisos` aunque no haya copia, y borra la marca de ausencia. `guardar` compara esa versión con la bajada: si la bajada es anterior, entrega los bytes y anota `no_guarda causa=aviso_en_vuelo`. `noExiste` deja `copia.ausente` 10 s, salvo que un `PUT` haya avisado durante esa bajada. `Pedir` sirve la marca viva como `hit estado=ausente` y no llama al origen. `conCuerpo` y `expulsarCuerpo` dejan la marca fuera del tope. `ParaTTLAusencia` lee `ttl_ausencia_segundos`. Qué comprueban las pruebas: con 2, 3 y 4 clientes, el aviso durante la bajada deja a todos con los bytes viejos y sin `hit` de esa versión; un 404 repetido no llama al origen mientras la marca vive, y a los 10 s sí llama; un `DELETE` y un `PUT` borran la marca; la marca no expulsa `a.txt` ni `b.txt`, y n clientes hacen 4 `hit` de cada uno. `TestNoExisteNoGuarda` exige ahora un solo `GET` y el `hit` de ausencia. `TestCapacidadYPoliticaPorDefecto` exige `ttl_ausencia=10` cuando el JSON no lo trae. Por qué el `ok` lo demuestra: si la versión vieja quedara guardada, si el pedido siguiente fuera `hit` de `viejo`, si el 404 repetido volviera al origen, si a los 10 s la marca siguiera cortando el `GET`, si el aviso no borrara la marca, o si la ausencia echara una copia con cuerpo, alguna exigencia fallaría y `go test` no imprimiría `ok`. Sigue siendo un origen falso. F2-R20 queda abierta hasta que Samy revise.

Décima corrida del 20 dic, después del azar del TTL, desde la raíz, tras `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.336s
```

`ok` sale solo si pasaron las treinta y una. `TestAzarTTLGuardaEntre30y33`, `TestAzarTTLRenovar304SumaOtraVez` y `TestTTLDe3SegundosNoSumaAzar` corrieron cada una con 2, con 3 y con 4, y cada solicitante hizo 4 pedidos donde la prueba pide m. `-race` no encontró un acceso al mapa ni al vencimiento sin cerrojo. 2,336 s alcanza para las esperas frenadas y para los `GET` concurrentes. Las pruebas que antes avanzaban 30 s para ver la copia obsoleta avanzan ahora 33 s: con el azar, a los 30 s la copia puede seguir fresca. La misma tarde, la corrida de todo el módulo:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.344s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.049s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.024s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.067s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.026s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.036s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.320s
```

`ok` en los siete paquetes que tienen pruebas. `go build ./fase2/cmd/borde` terminó sin error.

Qué hace el código que se corrió: `plazoFrescura` suma al TTL un entero uniforme entre 0 y `ttl/10` segundos. `guardar` y `renovar` usan ese plazo. Con TTL de 30 s el vencimiento cae entre 30 y 33. Con TTL de 3 s no se suma nada. La marca de ausencia no lleva ese azar. Qué comprueban las pruebas: n bordes guardan el mismo archivo y cada `expira` cae entre 30 y 33; a los 29 s n clientes hacen 4 `hit` y nadie revalida; un `304` vuelve a dejar el vencimiento entre 30 y 33 desde ese instante; con TTL de 3 s el `guarda` vence a los 3 s y a los 4 s la copia está obsoleta. `TestTTLVencidoVuelveABajar` espera a los 33 s. Por qué el `ok` lo demuestra: si el vencimiento saliera de 30–33, si a los 29 s ya fuera obsoleta, si el `304` renovara siempre a 30 s, si con TTL de 3 s se sumara azar, o si a los 4 s la copia de 3 s siguiera fresca, alguna exigencia fallaría y `go test` no imprimiría `ok`. Sigue siendo un origen falso. F2-R21 queda abierta hasta que Samy revise.

Corrida del 20 dic de F2-R22, desde la raíz, después de `gofmt`:

```text
go test ./fase2/... -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.483s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.057s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.033s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.069s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.027s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.033s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.319s
```

`ok` en los siete paquetes que tienen pruebas. `go build ./fase2/cmd/borde ./fase2/cmd/origen` terminó sin error.

Qué hace el código que se corrió: cada caché hace el `GET` a `siguiente`. La intermedia atiende ese `GET` en su canal, responde `304` si la versión local coincide, y reenvía el aviso al paquete. Si `siguiente` calla, el log dice `destino=siguiente` y no se prueba otra dirección. En la corrida plana `siguiente` sigue siendo el primario. Qué comprueban las pruebas: n bordes sin la dirección del origen fallan el mismo nombre, el origen ve un `GET` y la intermedia colapsa; con la intermedia caída, n bordes hacen 4 pedidos y el origen ve 0 `GET`; con la copia vencida solo en los bordes, la intermedia responde `304` y el origen no suma `GET`; el aviso llega a la intermedia y cada borde del paquete marca la copia; el lector que manda `X-Version-Local` sigue recibiendo el cuerpo. `TestSiguienteYJerarquia` fija las direcciones de la configuración. Por qué el `ok` lo demuestra: si un borde saltara al origen, si la intermedia no colapsara, si el canal devolviera siempre el cuerpo, si el aviso no llegara al paquete, o si el lector recibiera `304`, alguna exigencia fallaría y `go test` no imprimiría `ok`. Sigue siendo un origen falso y puertos locales, no F2-J13. F2-R22 queda abierta hasta que Samy revise.

Corrida del 20 dic de F2-R23, desde la raíz, después de `gofmt`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.600s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.054s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.031s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.068s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.032s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.028s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.330s
```

`ok` en los siete paquetes que tienen pruebas. `go build ./fase2/cmd/borde ./fase2/cmd/origen` terminó sin error.

Qué hace el código que se corrió: `capacidad` es un tope de bytes. `Cargar` y `Nuevo` dejan 160 si el valor viene vacío. `guardar` suma `len(datos)`. Si el cuerpo es mayor que el tope, entrega los bytes, anota `no_guarda causa=no_cabe` y no expulsa; si había copia de ese nombre, la borra. Si cabe, resta el mismo nombre y expulsa LRU hasta que quepa; el log de cada salida lleva `bytes` y `entra_bytes`. `ocupados` no cuenta la marca de ausencia. Qué comprueban las pruebas: `TestCapacidadYPoliticaPorDefecto` carga un JSON sin `capacidad` y obtiene 160; los tres pares de apuntes caben en el tope por defecto y el trío saca `apunte-2.txt`; un cuerpo de 11 con tope 10 se entrega, no se guarda y no echa a `a.txt` ni a `b.txt`; el reemplazo de 11 borra la copia vieja y deja `b.txt`; con tope 5, un cuerpo de 4 saca las dos copias de 2; las pruebas de LRU que antes llenaban 2 copias fijan ahora un tope chico en bytes. Donde varios clientes leen las copias que quedaron, n=2, 3 y 4 y cada uno hace 4 `hit`. Por qué el `ok` lo demuestra: si el tope siguiera contando copias, el par de apuntes de 50 y 73 expulsaría; si el trío de 199 cupiera, no habría `expulsion`; si el cuerpo grande se guardara o vaciara la caché, `no_guarda` o los `hit` posteriores fallarían; si una sola expulsión no bastara y el código se detuviera, `c.txt` no quedaría. Sigue siendo un origen falso. La transferencia de 1 GB es F2-J17. F2-R23 queda abierta hasta que Samy revise.

Corrida del 20 dic de F2-R24, desde la raíz, después de `gofmt`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.588s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.045s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.023s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.060s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	1.017s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.019s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.319s
```

`ok` en los siete paquetes que tienen pruebas. `go build ./fase2/cmd/borde ./fase2/cmd/origen` terminó sin error.

Qué hace el código que se corrió: `volumen` vacía deja el arranque sin copias. Con carpeta, `Nuevo` lee `mapa.json` y `Reconciliar` pregunta a `siguiente` por cada nombre. Misma versión y mismo hash dejan la copia. Versión mayor, otro hash o 404 la tiran. Si `siguiente` calla, el pase termina y lo cargado se queda. `volcar` escribe el mapa en cada guarda, expulsión, aviso aplicado, ausencia y renovación por `304`. `fase2/cmd/borde` usa `volumen/<nombre>` y reconcilia antes de atender. Qué comprueban las pruebas: sin volumen el segundo arranque es `miss`; con la misma versión, n clientes hacen 4 `hit` y esos `hit` no vuelven a `siguiente`; una versión mayor y un borrado no salen como `hit` de la copia vieja; si `siguiente` calla, la copia fresca sigue siendo `hit`; una copia vencida revalida; la expulsión y el aviso sobreviven al rearranque. Por qué el `ok` lo demuestra: si el volumen no se leyera, la misma versión bajaría otra vez; si no se reconciliara, la versión 2 o el borrado saldrían como `hit` de `hola`; si el silencio tirara lo cargado, los `hit` con `siguiente` cerrado fallarían; si la expulsión o el aviso no se volcaran, `a.txt` o `hola` reaparecerían. Sigue siendo un origen falso. El volumen del origen es F2-S24. F2-R24 queda abierta hasta que Samy revise.

Corrida del 21 dic del punto (1) de la revisión de F2-R19, desde la raíz, después de `gofmt`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	5.063s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.068s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.033s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.339s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.252s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.040s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.836s
```

`ok` en los siete paquetes que tienen pruebas. La misma noche, `go test ./fase2/borde -race -count=20 -run 'TestPedidoTrasAvisoNoSeUneALaBajadaVieja|TestAvisoPerdidoNoSacaLaBajada|TestAvisoDuranteBajadaNoGuardaVersionVieja|TestColapsa'` también terminó en `ok` (18.408 s).

Qué hace el código que se corrió: al aplicar el aviso, `aviso` borra `enVuelo` de ese nombre. La bajada que ya salió sigue y cierra su canal. Un pedido posterior no encuentra la entrada y abre otra bajada. Un aviso perdido no borra la entrada. Al volver, el líder solo borra la entrada si sigue siendo la suya. `guardar` no reemplaza una copia de versión mayor y no borra la anotación del aviso si la versión que llega es menor. Qué comprueban las pruebas: con n=2, 3 y 4, quien ya esperaba recibe `viejo`; los n que piden después del aviso no se unen a `a1`, comparten una bajada nueva, reciben `nuevo` y el origen ve dos `GET`; el `hit` siguiente es de la versión 2. Con el aviso perdido, el pedido posterior sí se une a `a1` y el origen sigue en un `GET`. Las pruebas de colapso y `TestAvisoDuranteBajadaNoGuardaVersionVieja` siguen pasando. Por qué el `ok` lo demuestra: si el pedido posterior se uniera a la bajada vieja, tendría `junto=a1` y recibiría `viejo`; si cada uno de los posteriores bajara por su cuenta, el origen vería más de dos `GET`; si la bajada vieja guardara la versión 1 después de la 2, el `hit` final no sería `nuevo`; si el aviso perdido sacara la entrada, el pedido posterior abriría otro `GET`. Sigue siendo un origen falso. F2-R19 sigue en `[~]`: faltan el punto (2), el pánico con el cerrojo, y el punto (3), la prueba de la copia vencida.

Corrida del 21 dic del punto (2) de la revisión de F2-R19, desde la raíz, después de `gofmt`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	4.540s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.049s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.028s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.266s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	2.834s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.025s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.740s
```

`ok` en los siete paquetes que tienen pruebas. La misma noche, `go test ./fase2/borde -race -count=20 -run 'TestPanico|TestPedidoTrasAvisoNoSeUneALaBajadaVieja|TestAvisoPerdidoNoSacaLaBajada|TestAvisoDuranteBajadaNoGuardaVersionVieja|TestColapsa'` también terminó en `ok` (20.051 s).

Qué hace el código que se corrió: cada toma de `b.mu` que puede coincidir con un pánico suelta el cerrojo con `defer`. `guardar`, `renovar` y `noExiste` sueltan antes de `volcar` y del registro; `renovar` también suelta antes de la segunda bajada. El líder de `Pedir` tiene un `defer` que llama a `cerrarBajada`: si todavía no hay entrega, queda `rechaza`; saca `enVuelo` solo si la entrada sigue siendo esa bajada; cierra `listo` una sola vez. Qué comprueban las pruebas: un pánico en `guardar`, en `renovar` y en `noExiste` corta ese `GET`, y el pedido siguiente vuelve en menos de 1 s. Con n=2, 3 y 4, si el líder entra en pánico al guardar, quien esperaba recibe `rechaza` y el pedido siguiente es `miss`. Las pruebas del punto (1) y las de colapso siguen pasando. Por qué el `ok` lo demuestra: si el pánico dejara `b.mu` tomado, el pedido siguiente se colgaría y el plazo de 1 s fallaría; si el líder no cerrara `listo`, quien esperaba no terminaría; si el `defer` pisara una entrega ya puesta, el camino normal del colapso fallaría. Sigue siendo un origen falso. F2-R19 sigue en `[~]`: falta el punto (3), la prueba de la copia vencida.

Corrida del 21 dic del punto (3) de la revisión de F2-R19, desde la raíz, después de `gofmt`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	5.229s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.064s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.034s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.348s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.275s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.025s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.864s
```

`ok` en los siete paquetes que tienen pruebas. La misma noche, `go test ./fase2/borde -race -count=30 -run TestColapsaCopiaVencidaUnSoloGet` también terminó en `ok` (2.663 s).

Qué hace el código que se corrió: el mismo `Pedir` y el mismo `enVuelo`. El cambio está en la prueba. El origen se frena en la revalidación. El primero pide. Cuando el origen ya recibió ese `GET`, se lanzan los demás y se espera a ver los n−1 `espera_bajada`. Recién entonces se suelta el origen. Qué comprueba: con n=2, 3 y 4, todos reciben `hit` con `hola`; tras el miss inicial el origen vio un solo `GET` más, con `X-Version-Local: 1`; quien esperó tiene `miss causa=expirada`, `espera_bajada` y `hit`, sin `pide_origen`. Por qué el `ok` lo demuestra: si un pedido tardío llegara después de renovar, sería `hit` sin `espera_bajada` y `comprobarColapso` fallaría; si la revalidación no se colapsara, el origen vería más de un `GET` con versión local; si quien esperó no recibiera el `hit` renovado, la exigencia del cuerpo fallaría. Sigue siendo un origen falso. Los tres puntos de la revisión del 21 dic quedaron aplicados. F2-R19 sigue en `[~]` hasta que Samy vuelva a revisar.

Corrida del 21 dic del punto (1) de la revisión de F2-R20, desde la raíz, después de `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	5.546s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.067s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.030s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.315s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.301s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.027s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.899s
```

`ok` en los siete paquetes que tienen pruebas.

Qué hace el código que se corrió: al aplicar el aviso, `aviso` escribe `avisos[recurso]` solo si todavía no había anotación, o si la versión nueva es mayor que la ya anotada. Un aviso de versión 2 que llega después de uno de versión 3 deja el 3. Un aviso sin `X-Version` deja `version` en 0 y tampoco pisa. El aviso igual marca la copia, borra la marca de ausencia si la había y saca de `enVuelo` la bajada de ese nombre. `guardar` sigue rechazando una bajada cuya versión es menor que la anotada (`no_guarda causa=aviso_en_vuelo`) y sigue sin reemplazar una copia cuya versión ya es mayor. Qué comprueba la prueba: `TestAvisoVersionMenorNoPisaAnotacion` corre con n=2, 3 y 4. Tras el aviso de versión 3 y el de versión 2, la anotación sigue en 3. Un aviso sin `X-Version` tampoco la baja. n clientes piden a la vez con el origen en versión 2: reciben `miss` con `dos`, el log tiene `no_guarda causa=aviso_en_vuelo` y no tiene `guarda` de la versión 2, y el origen vio un solo `GET` de esa bajada. El pedido siguiente no es `hit`: es `miss causa=invalidada` y vuelve a bajar. La versión 3 sí se guarda, y los n×4 `hit` posteriores traen `tres`. `TestAvisoDuranteBajadaNoGuardaVersionVieja` sigue pasando. Por qué el `ok` lo demuestra: si el aviso de versión 2 pisara la anotación, `guardar` compararía con 2, guardaría `dos` y el pedido siguiente sería `hit`; si el aviso sin `X-Version` dejara 0, esa misma bajada también se guardaría; si el aviso dejara de marcar, el pedido siguiente podría ser `hit` de `uno`; si la versión 3 no se guardara, los `hit` posteriores fallarían. Sigue siendo un origen falso. F2-R20 sigue en `[~]`: falta el punto (2), la purga de marcas de ausencia, y que Samy vuelva a revisar.

Corrida del 22 dic del punto (2) de la revisión de F2-R20, desde la raíz, después de `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go fase2/borde/volumen.go`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	5.618s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.074s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.031s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.268s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.131s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.026s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.831s
```

`ok` en los siete paquetes que tienen pruebas.

Qué hace el código que se corrió: `purgarAusenciasVencidas` recorre el mapa y saca las marcas de ausencia cuyo `expira` ya pasó. Una marca viva se queda. Una copia con cuerpo no sale por este camino. `guardar` llama a esa purga al tomar el cerrojo. `volcar` la llama antes de copiar el mapa para escribir `mapa.json`. `Pedir` sigue sacando la marca vencida del nombre que se pidió. Un aviso sigue borrando la marca. La marca ocupa 0. Mientras vive, un 404 repetido no llama al origen. Qué comprueba la prueba: `TestAusenciasVencidasSePurganAlGuardarOVolcar` corre con n=2, 3 y 4. En la rama `guardar`, n+1 nombres distintos dan 404 y el mapa tiene esas marcas. A los 11 s, sin guardar ni volcar, las marcas siguen. Tras guardar `apunte.txt`, el mapa ya no las tiene. n clientes piden a la vez uno de esos nombres: 404, `miss causa=no_esta`, y el origen ve un `GET` más. En la rama `volcar`, lo mismo con volumen: tras los 11 s se llama a `volcar`, y ni el mapa ni `mapa.json` tienen esas marcas; el pedido posterior también es `miss causa=no_esta`. `TestMarcaAusenciaNoLlamaAlOrigen`, `TestAvisoBorraMarcaAusencia` y `TestAusenciaNoExpulsaCopia` siguen pasando. Por qué el `ok` lo demuestra: si guardar no purgara, el mapa seguiría teniendo las marcas tras guardar `apunte.txt`; si volcar no purgara, `mapa.json` las arrastraría; si la purga sacara una marca todavía viva, `TestMarcaAusenciaNoLlamaAlOrigen` fallaría a los 9 s; si la marca pasara a ocupar bytes, `TestAusenciaNoExpulsaCopia` vería una expulsión; si el aviso dejara de borrar la marca, `TestAvisoBorraMarcaAusencia` no vería el `GET` siguiente; si el pedido posterior siguiera siendo `hit estado=ausente`, no habría `miss causa=no_esta` ni el `GET` extra. Sigue siendo un origen falso. Los dos puntos de la revisión del 21 dic quedaron aplicados. F2-R20 sigue en `[~]` hasta que Samy vuelva a revisar.

Corrida del 22 dic del punto (1) de la revisión de F2-R24, desde la raíz, después de `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go fase2/borde/volumen.go fase2/cmd/borde/main.go`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	4.725s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.047s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.029s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.263s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	2.678s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.043s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.756s
```

`ok` en los siete paquetes que tienen pruebas.

Qué hace el código que se corrió: `Reconciliar` hace un `GET` a `siguiente` por cada nombre cargado, un intento, sin `X-Version-Local`. `siguiente` manda el archivo (`200`) o dice que no está (`404`). Un `304` no confirma la copia: cae en la rama de respuesta no usable y se anota `calla`. En el `200` se comparan la versión y el SHA-256 del cuerpo con los de la copia cargada. Misma versión y mismo hash: la copia se queda. Otra versión, otro hash o un `404` de una copia con cuerpo: se tira. La revalidación de un pedido con TTL vencido sigue mandando `X-Version-Local` y sigue aceptando `304`. Qué comprueba la prueba: `TestVolumenMismaVersionOtroHashNoEsHit` corre con n=2, 3 y 4. Se guarda versión 1 con `viejo`. El origen queda otra vez en versión 1, ahora con `nuevo`, y confirmaría `304` si le llegara `X-Version-Local`. Tras cargar y reconciliar, el `GET` de ese pase no lleva versión local, el log tiene `resultado=tira`, y el primer pedido no es `hit` de `viejo`: es `miss` con `nuevo`. Los n×4 `hit` posteriores traen `nuevo`. `TestVolumenMismaVersionEsHit` ahora exige que el `GET` de reconciliar no lleve `X-Version-Local`, y los n×4 siguen siendo `hit` sin sumar `GET` después de ese pase. Las demás pruebas de volumen siguen pasando. Por qué el `ok` lo demuestra: si `Reconciliar` siguiera mandando `X-Version-Local`, el origen de la prueba nueva contestaría `304`, la copia `viejo` se quedaría y el primer pedido sería `hit` de `viejo`; si el hash no se comparara, la misma versión 1 con otros bytes también dejaría `viejo`; si la misma versión y el mismo hash tiraran la copia, `TestVolumenMismaVersionEsHit` no vería `resultado=misma` ni los `hit`; si la revalidación de un pedido vencido dejara de mandar versión local, `TestVolumenVencidaRevalida` no vería `revalida`. Sigue siendo un origen falso. F2-R24 sigue en `[~]`: falta el punto (2), el `MoveToBack` del `hit` y la marca vencida que se saca en `Pedir`, y que Samy vuelva a revisar.

Corrida del 22 dic del punto (2) de la revisión de F2-R24, desde la raíz, después de `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go fase2/borde/volumen.go`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	4.711s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.051s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.028s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.257s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	2.831s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.025s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.862s
```

`ok` en los siete paquetes que tienen pruebas.

Qué hace el código que se corrió: un `hit` de copia fresca, y un `hit estado=ausente`, hacen `MoveToBack` y llaman a `volcar`. Si `Pedir` saca una marca de ausencia vencida, llama a `volcar` al soltar el cerrojo, aunque `siguiente` no conteste después. `volcar` escribe `mapa.json` con el orden de ahora y sin esa marca. Sin volumen, `volcar` no hace nada. Qué comprueban las pruebas: `TestVolumenHitConservaOrdenLRU` corre con n=2, 3 y 4. Tope de 2 bytes. Se guardan `a.txt` y `b.txt`. Un `hit` de `a.txt` deja en `mapa.json` el orden `b.txt`, `a.txt`. Tras rearrancar, entra `c.txt` y el log expulsa `b.txt`. `a.txt` sigue siendo `hit`. Los n×4 de `a.txt` y de `c.txt` traen su archivo. `TestVolumenPedirSacaMarcaVencidaDelDisco` corre con n=2, 3 y 4. Un 404 deja la marca de `nada.txt` en `mapa.json`. A los 11 s se cierra `siguiente` y n clientes piden ese nombre: `rechaza`. Ni el mapa ni `mapa.json` tienen la marca. Tras rearrancar, tampoco. `TestHitDejaAlMenosUsadoParaLaExpulsion` y las demás de volumen siguen pasando. Por qué el `ok` lo demuestra: si el `hit` no volcara, `mapa.json` seguiría con `a.txt`, `b.txt`, al reiniciar LRU echaría `a.txt` y la expulsión de `b.txt` no aparecería; si `Pedir` sacara la marca solo de memoria, `mapa.json` la seguiría llevando tras el `rechaza` y tras rearrancar; si el `hit` dejara de mover la copia al final, `TestHitDejaAlMenosUsadoParaLaExpulsion` echaría `a.txt` en vez de `b.txt`. Sigue siendo un origen falso. Los dos puntos de la revisión del 21 dic quedaron aplicados. F2-R24 sigue en `[~]` hasta que Samy vuelva a revisar.

Corrida del 22 dic de F2-R17, desde la raíz, después de `gofmt -w fase2/borde/*.go fase2/config/*.go fase2/cmd/borde/main.go`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	4.700s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.042s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.019s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.213s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	2.335s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.015s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.606s
```

`ok` en los siete paquetes que tienen pruebas.

Qué hace el código que se corrió: `pedirArriba` hace el `GET` a `siguiente`. Si este nodo está pegado al origen y el primario no contesta, anota el fallo, aparta al primario 2 s y pide al respaldo. Un `200`, un `304` o un `404` del primario no llaman al respaldo. En la ventana se anota `primario_apartado`. Pasada la ventana, si el primario contesta, se anota `primario_de_vuelta`. Un borde detrás de la intermedia no lee `respaldo`. Qué comprueban las pruebas: `TestPrimarioCalladoPideAlRespaldo` corre con n=2, 3 y 4: primario cerrado, n clientes piden n archivos, cada uno recibe el del respaldo, y los n×4 `hit` no suman `GET`. `TestVentanaNoPagaPlazoDelPrimario` deja al primario callado 200 ms; el segundo pedido, dentro de la ventana, vuelve en menos de 150 ms y anota `primario_apartado`. `Test404DelPrimarioNoPruebaRespaldo` corre con n=2, 3 y 4: el primario dice que no está, el respaldo tiene el archivo, y el respaldo vio 0 `GET`. `TestPasadaVentanaPrimarioDeVuelta` reabre el primario, adelanta 2 s y pide un archivo que solo él tiene: `miss` y `primario_de_vuelta`. `TestInvalidadaPideEnteroAlRespaldo` exige que el `GET` al respaldo no lleve `X-Version-Local`. `TestRevalidaContraRespaldoEsHit` exige `304`, `renovo=si` y `hit` sin `guarda`. `TestLosDosCalladosEsRechaza` exige `rechaza` y los dos destinos en el log. `TestBordeDetrasDeIntermediaNoLeeRespaldo` corre con n=2, 3 y 4: intermedia caída, `rechaza`, respaldo en 0. `TestIntermediaPideAlRespaldoSiPrimarioCalla` deja al primario frenado: la intermedia anota el timeout y el borde recibe el archivo del respaldo. Por qué el `ok` lo demuestra: si el primario callado no pasara al respaldo, el primer pedido sería `rechaza`; si la ventana no apartara, el segundo pedido esperaría otros 200 ms y el primario vería un segundo `GET`; si un `404` se tratara como caída, el respaldo entregaría `en-respaldo`; si pasada la ventana no se probara el primario, `otro.txt` no llegaría o no habría `primario_de_vuelta`; si la invalidada se revalidara, el respaldo vería `X-Version-Local`; si el borde detrás de la intermedia leyera `respaldo`, ese origen falso vería `GET`; si la intermedia no pidiera al respaldo, el borde no recibiría `hola`. Sigue siendo un origen falso. F2-R17 queda en `[~]` hasta que Samy revise. El 22 dic F2-R06 cubre el caso en que callan los dos: la corrida de esa pieza está más abajo.

Corrida del 22 dic de F2-R06, desde la raíz, después de `gofmt -w fase2/borde/*.go fase2/config/*.go fase2/cmd/borde/main.go`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	8.922s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.052s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.029s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.250s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	2.529s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.034s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.696s
```

`ok` en los siete paquetes que tienen pruebas.

Qué hace el código que se corrió: si `siguiente` calla, y si este nodo está pegado al origen también calla el respaldo, `aplicarLimite` mira la copia. La edad es el tiempo desde el vencimiento. Dentro de 60 s, y si no está invalidada, entrega `sirve_obsoleta`. Fuera, sin copia o invalidada, `rechaza`. El lector recibe 200 con el cuerpo. La intermedia no responde 304 de una copia obsoleta. El de abajo no guarda lo que llegó como `sirve_obsoleta`. Una respuesta ilegible es `respuesta_invalida`, no silencio. Qué comprueban las pruebas: `TestStaleDentroDelLimite` corre con n=2, 3 y 4 y m=4: a los 33 s, origen callado, todos reciben `sirve_obsoleta`. `TestStaleFueraDelLimite` corre igual a los 91 s: todos `rechaza causa=supera_limite`, y al volver el origen la copia sigue, vencida. `TestStaleEnElLimiteSirve` exige edad 60. `TestStaleSinCopiaEsRechaza` y `TestStaleInvalidadaNoSeSirve` cubren las otras dos ramas. `TestColapsaStaleTodosSirvenObsoleta` exige que los que esperan reciban el mismo `sirve_obsoleta`. `TestLosDosCalladosDentroDelLimiteSirveObsoleta` cierra primario y respaldo con copia dentro del límite. `TestIntermediaCaidaDentroDelLimiteSirveObsoleta` cierra la intermedia: el borde sirve su copia y el origen no ve el `GET`. `TestJerarquiaPasaObsoletaSinGuardar` exige que el de abajo no anote `guarda`. `TestRespuestaInvalidaNoSirveObsoleta` manda un 200 sin versión. `TestOrigenCalladoEsRechazaYNoSirveLoVencido` ahora espera `sirve_obsoleta`. `TestLosDosCalladosEsRechaza` sigue sin copia. Por qué el `ok` lo demuestra: si el silencio siguiera siendo siempre `rechaza`, las pruebas de dentro del límite fallarían; si se sirviera fuera de 60 s o una invalidada, fallarían las de rechazo; si la copia se borrara, al volver el origen el pedido sería `miss causa=no_esta`; si el colapso relanzara, el origen vería más de un `GET` de esa revalidación; si el borde saltara al origen con la intermedia caída, el origen sumaría `GET`; si el de abajo guardara lo obsoleto, el pedido siguiente sería `hit`; si un 200 sin versión se tratara como silencio, el lector recibiría `sirve_obsoleta` con el origen vivo. Sigue siendo un origen falso. F2-R06 queda en `[~]` hasta que Samy revise.

Corrida del 22 dic de F2-R07, desde la raíz, después de `gofmt -w fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1 -run 'TestR07'
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	2.357s

go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	10.224s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.048s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.026s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.254s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	2.548s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.021s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.693s
```

`ok` en el juego `TestR07` y en los siete paquetes que tienen pruebas.

Qué hace el código que se corrió: el borde guarda, sirve `hit` dentro del TTL, baja en `miss`, expulsa por LRU cuando no cabe, y si `siguiente` calla aplica `STALE_LIMIT`. Qué comprueban las pruebas: `TestR07MissYHitVariosClientes` corre con n=2, 3 y 4: n miss a la vez, cada uno con su archivo, y n×4 hit que no suman `GET`. `TestR07ExpulsionVariosClientes` llena un tope de 2 bytes, un hit de `a.txt` deja a `b.txt` como la menos usada, entra `c.txt` y sale `b.txt`; los n×4 hit de lo que quedó no bajan, y `b.txt` vuelve como miss. `TestR07StaleDentroYFuera` recorre la misma copia: a los 33 s, origen callado, `sirve_obsoleta`; a los 91 s, `rechaza causa=supera_limite`; al volver el origen, `miss causa=expirada`. Las pruebas de un solo `GET` (`TestMissLuegoHitNoVuelveAlOrigen`, `TestHitDejaAlMenosUsadoParaLaExpulsion`) y las de F2-R06 (`TestStaleDentroDelLimite`, `TestStaleFueraDelLimite`) siguen en la misma suite. Por qué el `ok` lo demuestra: si el hit volviera a bajar, el origen sumaría `GET`; si un cliente recibiera el archivo de otro, el cuerpo o el historial no coincidirían; si LRU no sacara a `b.txt`, el log no tendría esa expulsión o `b.txt` seguiría siendo hit; si dentro del límite se rechazara, o fuera se sirviera, alguna de las dos ramas fallaría; si al pasar el límite se borrara la copia, al volver el origen el pedido sería `miss causa=no_esta`. `-run 'TestR07'` muestra que esas tres corren solas, sin el resto de la suite. Sigue siendo un origen falso. F2-R07 queda en `[~]` hasta que Samy revise.

Corrida del 22 dic de F2-R18, desde la raíz, después de `gofmt -w fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1 -run 'TestR18'
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	1.833s

go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	12.176s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.068s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.038s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.385s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.281s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.033s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.878s
```

`ok` en el juego `TestR18` y en los siete paquetes que tienen pruebas.

Qué hace el código que se corrió: si este nodo está pegado al origen y el primario no contesta, `pedirArriba` pide al respaldo. Mientras la ventana de 2 s vive, los pedidos van al respaldo y anotan `primario_apartado`. Si el respaldo confirma la misma versión, `304`, `revalida renovo=si` y `hit`. Si callan los dos, entra `STALE_LIMIT`. Qué comprueban las pruebas: `TestR18PrimarioCalladoVariosClientes` corre con n=2, 3 y 4: primario cerrado, n miss a la vez desde el respaldo, y n×4 hit que no suman `GET`. `TestR18LosDosCallados` corre igual: sin copia, `rechaza`; con copia a los 33 s, `sirve_obsoleta`; a los 91 s, `rechaza causa=supera_limite`; al volver el primario, `miss causa=expirada`. `TestR18RevalidaRespaldoVariosClientes` exige `304`, `renovo=si` y `hit` sin `guarda`, y n×4 hit que no vuelven al respaldo. `TestR18VentanaVariosClientes` deja al primario callado; el primer pedido paga el plazo; los n siguientes anotan `primario_apartado` y el primario sigue en un `GET`. Las pruebas de F2-R17 (`TestPrimarioCalladoPideAlRespaldo`, `TestVentanaNoPagaPlazoDelPrimario`, `TestRevalidaContraRespaldoEsHit`, `TestLosDosCalladosEsRechaza`) siguen en la misma suite. En la misma sentada, `TestJerarquiaPasaObsoletaSinGuardar` sube el plazo del borde a 1 s: con 200 ms en los dos nodos, el borde cortaba mientras la intermedia todavía esperaba al origen. Por qué el `ok` lo demuestra: si el primario callado no pasara al respaldo, el primer pedido sería `rechaza`; si un cliente recibiera el archivo de otro, el cuerpo o el historial no coincidirían; si el hit volviera a bajar, el respaldo sumaría `GET`; si callaran los dos y se sirviera sin copia, o se rechazara dentro del límite, alguna de esas ramas fallaría; si el `304` volviera a guardar, el historial tendría `guarda`; si la ventana no apartara, el primario vería más de un `GET`. `-run 'TestR18'` muestra que esas cuatro corren solas. Sigue siendo un origen falso y un respaldo falso. F2-R18 queda en `[~]` hasta que Samy revise.

## Dockerfile y `docker run` (F2-R15)

- Qué es: la imagen de un nodo de esta fase. El mismo `Dockerfile` construye tres ejecutables: `origen`, `borde` y `directorio`. `docker/entrada.sh` arranca uno de los tres. Un `docker run` es un nodo. No hay compose.
- Dónde: `Dockerfile`, `docker/entrada.sh`, `.dockerignore`, `fase2/config.docker.json`. Los ejecutables son `fase2/cmd/origen`, `fase2/cmd/borde` y `fase2/cmd/directorio`. `config.DireccionEscucha` elige el host del socket.
- Qué hace: la imagen copia `config.json` y `config.docker.json`. `entrada.sh` pone `P20_ESCUCHA=0.0.0.0`, así el proceso abre el puerto en todas las interfaces del contenedor. Si no se pasa `-config`, el proceso lee `fase2/config.json`, cuyas direcciones son `127.0.0.1`. En la red `p20` el `docker run` monta `config.docker.json` encima de `/app/fase2/config.json`, o pasa `-config fase2/config.docker.json`. Las direcciones de ese JSON son IP literales (`172.28.0.10`, `172.28.0.11`, `172.28.0.21`, …): el borde pide a `siguiente=172.28.0.10:8100` y el origen avisa a `172.28.0.21:8101` y a los otros canales. El primario entrega cada línea a `respaldo=172.28.0.11:8110`. La caché no resuelve el nombre del contenedor. `-v` monta `contenido`, `contenido-respaldo`, `logs` y `volumen`. En el borde, `volumen` es la carpeta de F2-R24 (`volumen/<nombre>/mapa.json`). En el origen, el mismo `-v` cubre F2-S24: el origen lee `contenido/` y escribe versión, hash y bitácora en `contenido/.estado.json`. El respaldo escribe en `contenido-respaldo`. El cuerpo del `GET` y del `PUT` viaja como bytes, con tope de 2 GiB.
- Por qué: F2-J09, F2-J16 y F2-J17 piden un `docker run` por nodo, sin compose. Una IP literal cumple «la lógica de caché no resuelve nombres». El socket se abre en `0.0.0.0` para que el puerto publicado y un cliente dentro del contenedor lleguen al proceso; las llamadas a otro nodo siguen usando la IP de la configuración. El volumen montado es el de F2-R24 y el de F2-S24. La decisión está en `docs/fase2/decisiones.md`, entrada del 20 dic «Una imagen, un `docker run` por nodo, y el cuerpo viaja como bytes». La receta del 31 dic está en la entrada «La receta de Docker usa config.docker.json y nombra tres ejecutables».
- Para qué se usa: levantar origen, bordes y, si hace falta, directorios en contenedores, cada uno en su puerto. F2-J16 reusa esta imagen con dos roles del origen. F2-J17 corre aquí el archivo de 1 GB o más.
- Qué no hace: no usa compose, no usa el DNS de Docker para hablar entre nodos y no corre el archivo de 1 GB (F2-J17). El plazo por defecto sigue en 2 s: esa corrida grande tendrá que subirlo. `docker run IMAGEN borde -nombre borde-1`, sin red, sin IP y sin el JSON de Docker, no es el arranque de la red `p20`.

Cómo se construye y se arranca, desde la raíz, sin compose:

```text
docker build -t p20:f2-r15 .
docker network create --subnet 172.28.0.0/16 p20
mkdir -p logs volumen contenido contenido-respaldo

docker run -d --restart=no --name origen --network p20 --ip 172.28.0.10 \
  -p 8000:8000 \
  -v "$PWD/fase2/config.docker.json:/app/fase2/config.json:ro" \
  -v "$PWD/contenido:/app/contenido" \
  -v "$PWD/contenido-respaldo:/app/contenido-respaldo" \
  -v "$PWD/logs:/app/logs" \
  -v "$PWD/volumen:/app/volumen" \
  p20:f2-r15 origen -config fase2/config.json

docker run -d --restart=no --name respaldo --network p20 --ip 172.28.0.11 \
  -p 8010:8010 \
  -v "$PWD/fase2/config.docker.json:/app/fase2/config.json:ro" \
  -v "$PWD/contenido:/app/contenido" \
  -v "$PWD/contenido-respaldo:/app/contenido-respaldo" \
  -v "$PWD/logs:/app/logs" \
  -v "$PWD/volumen:/app/volumen" \
  p20:f2-r15 origen -rol respaldo -config fase2/config.json

docker run -d --restart=no --name borde-1 --network p20 --ip 172.28.0.21 \
  -p 8001:8001 \
  -v "$PWD/fase2/config.docker.json:/app/fase2/config.json:ro" \
  -v "$PWD/logs:/app/logs" \
  -v "$PWD/volumen:/app/volumen" \
  p20:f2-r15 borde -nombre borde-1 -config fase2/config.json
```

`borde-2` y `borde-3` son el mismo `docker run` con `--ip 172.28.0.22` / `172.28.0.23`, `-p 8002:8002` / `-p 8003:8003` y `-nombre borde-2` / `borde-3`. `--restart=no` deja el contenedor parado si se detiene. El respaldo monta las dos carpetas: `ParaRespaldo` deja `contenido` en `contenido-respaldo`. Si el JSON nombra `172.28.0.11` y ese contenedor no está, cada `PUT` espera el plazo y anota `sin_respuesta`. Dentro de la red `p20`, el lector abre `http://172.28.0.21:8001/<recurso>` y quien publica habla con `http://172.28.0.10:8000/<recurso>`. El `GET` del respaldo es `http://172.28.0.11:8010/<recurso>`. En una máquina donde el reenvío de Docker llega al contenedor, esos mismos pedidos salen por `http://127.0.0.1:8001/<recurso>`, `http://127.0.0.1:8000/<recurso>` y `http://127.0.0.1:8010/<recurso>`.

El montaje de `config.docker.json` es lo que pone las IP de `172.28.0.0/16`. Sin ese montaje, `-config fase2/config.docker.json` lee el mismo archivo, que la imagen también copia. `docker run IMAGEN borde -nombre borde-1` deja `-config` en `fase2/config.json`: dentro del contenedor `127.0.0.1` es el propio contenedor, y en la red `p20` el borde no llega a `172.28.0.10`. Ese comando, sin `--network p20` ni `--ip`, tampoco deja al nodo en la fila de la corrida. La receta de arriba es la que hay que usar. El 31 dic `entrada.sh`, los comentarios de los tres `cmd` y esta sección lo dicen así. El 1 ene esa receta suma el `docker run` del respaldo. El código de la caché no cambió.

### Qué comprueban las pruebas de esta pieza

Corrida del 20 dic de F2-R15, desde la raíz, después de `gofmt` y de `DireccionEscucha`:

```text
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	3.984s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.048s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.023s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.076s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	2.435s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.023s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.668s
```

`ok` en los siete paquetes que tienen pruebas. `TestDireccionEscucha` está en `fase2/config`.

Qué hace el código que se corrió: `MaxMensaje` y `MaxCuerpo` dejan pasar un cuerpo de 1 GB o más. `LeerCuerpo` no recorta. El origen y el borde leen y escriben `[]byte`. `DireccionEscucha` cambia solo el host del socket. La imagen arranca un proceso: origen, borde o directorio. Qué comprueban las pruebas: 17 MiB con un 0 y un 0xff cruzan transporte, protocolo y el borde; un cuerpo que pasa del tope de `LeerCuerpo` falla sin recortarse; un `PUT` binario queda igual en disco y en el `GET`; el borde sirve esos bytes en el `miss` y en el `hit`; sin `P20_ESCUCHA` se escucha en la IP de la configuración, con `0.0.0.0` se conserva el puerto, y un nombre no se acepta como escucha. Por qué el `ok` lo demuestra: si el tope siguiera en 16 MiB, los 17 MiB no llegarían; si el cuerpo se tratara como texto, el 0 o el 0xff cambiarían; si `LeerCuerpo` recortara, `abcd` con tope 3 devolvería `abc`; si `DireccionEscucha` resolviera un nombre o cambiara el puerto, las tres igualdades fallarían. La transferencia de 1 GB es F2-J17.

Corrida de proceso del mismo día, con los ejecutables que la imagen empaqueta, origen real y `borde-1`, volumen montado en una carpeta temporal: el primer `GET` de `apunte.txt` fue `miss` y `guarda`; el siguiente, `hit`. `bloque.bin` (`P20BIN`, un 0, 0xff, 0xfe y un salto de línea) volvió entero (`cmp` igual). Tras matar el borde y levantarlo otra vez, el log dijo `carga_volumen copias=2` y `reconcilia … resultado=misma` para los dos nombres, y los dos `GET` fueron `hit`. Eso demuestra que el volumen de F2-R24 llena la memoria y que el binario no se trata como texto. No sustituye `docker build` ni `docker run`.

### Corrida de contenedores del 20 dic

`docker build -t p20:f2-r15 .` corrió dos veces. La primera, la de las 14:36, dejó la imagen `88cbcef7ecf8` (22,9 MB) con el código que escuchaba solo en la IP del contenedor. Esa corrida levantó `origen`, `borde-1`, `borde-2` y `borde-3`. Los logs dijeron `listo` y `siguiente=172.28.0.10:8100`. Desde otro contenedor, `GET http://172.28.0.10:8000/apunte.txt` devolvió 200. Desde esta máquina, `curl http://127.0.0.1:8000/apunte.txt` conectó al puerto publicado y se quedó sin bytes: el proceso escuchaba solo `172.28.0.10:8000`, y dentro del contenedor `wget http://127.0.0.1:8000/apunte.txt` era conexión rechazada.

Después de `P20_ESCUCHA`, `docker build -t p20:f2-r15 .` dejó la imagen `efda6a25c94f` (22,9 MB). Se recrearon los cuatro nodos con `--restart=no`. `docker inspect` dio origen `172.28.0.10`, `borde-1` `172.28.0.21`, `borde-2` `172.28.0.22`, `borde-3` `172.28.0.23`. `docker ps` publicó `8000`, `8001`, `8002` y `8003`. Dentro de cada contenedor, `netstat` mostró el puerto del lector y el del canal en `:::`, que es la escucha en todas las interfaces. Los logs de arranque:

```text
19:39:48.092 origen pedido=arranque listo http=172.28.0.10:8000 escucha=0.0.0.0:8000 canal=[::]:8100 bordes=3
19:39:49.070 borde-1 pedido=arranque listo direccion=172.28.0.21:8001 escucha=0.0.0.0:8001 canal=172.28.0.21:8101 escucha_canal=[::]:8101 siguiente=172.28.0.10:8100 capacidad=160 expulsion=LRU volumen=volumen/borde-1
19:39:50.082 borde-2 pedido=arranque listo direccion=172.28.0.22:8002 escucha=0.0.0.0:8002 canal=172.28.0.22:8102 escucha_canal=[::]:8102 siguiente=172.28.0.10:8100 capacidad=160 expulsion=LRU volumen=volumen/borde-2
19:39:51.399 borde-3 pedido=arranque listo direccion=172.28.0.23:8003 escucha=0.0.0.0:8003 canal=172.28.0.23:8103 escucha_canal=[::]:8103 siguiente=172.28.0.10:8100 capacidad=160 expulsion=LRU volumen=volumen/borde-3
```

Qué hace el código que se corrió: cada `docker run` arranca un proceso. Ese proceso escucha en `0.0.0.0` y en el puerto de su fila. El `GET` del borde sale a `172.28.0.10:8100`. El aviso del `PUT` sale a las IP de canal de la lista. El cuerpo se lee y se escribe como bytes. El mapa se vuelca a `volumen/<nombre>/mapa.json`.

Qué se comprobó, desde un contenedor cliente en la misma red `p20`, con `curl` a esas IP literales:

1. `GET http://172.28.0.10:8000/apunte.txt` devolvió 200, `X-Version: 1` y el texto de `contenido/apunte.txt` (50 bytes).
2. El primer `GET http://172.28.0.21:8001/apunte.txt` devolvió `X-Resultado: miss`. El log de `borde-1` anotó `miss causa=no_esta`, `pide_origen` y `guarda … bytes=50`. El segundo `GET` devolvió `X-Resultado: hit` y el mismo cuerpo (`cmp` igual). El origen no recibió otro `GET` de ese nombre entre esos dos pedidos del mismo borde: el hit no volvió a bajar.
3. `borde-2` en `172.28.0.22:8002` y `borde-3` en `172.28.0.23:8003` devolvieron cada uno `miss` y el mismo `apunte.txt`. Cada nodo atendió en su puerto.
4. `PUT http://172.28.0.10:8000/bloque.bin` con `P20BIN`, un 0, `0xff`, `0xfe` y un salto de línea (10 bytes) devolvió 200, `X-Version: 1` y `X-Bordes-Avisados: borde-1,borde-2,borde-3`. El archivo en disco quedó igual (`xxd`: `5032 3042 494e 00ff fe0a`). El `GET` del origen y el `miss` y el `hit` de `borde-1` devolvieron esos mismos 10 bytes. El log de `borde-1` anotó `guarda … bytes=10` y luego `hit`.
5. `docker stop borde-1` y `docker start borde-1`: el log dijo `carga_volumen copias=2`, `reconcilia recurso=apunte.txt resultado=misma` y lo mismo para `bloque.bin`. Los dos `GET` siguientes fueron `hit` y el binario volvió entero.

Por qué ese resultado demuestra F2-R15: hay una imagen y un `docker run` por nodo, sin compose. Cada nodo escucha en su puerto. `siguiente` y los avisos usan IP literales, así que la caché no resolvió el nombre del contenedor. `-v` montó el volumen de F2-R24: al volver, las dos copias salieron del disco y `siguiente` confirmó la misma versión. El `PUT` y el `GET` de `bloque.bin` conservaron el 0 y el `0xff`, así que el cuerpo no se trató como texto. El hit después del miss demuestra que el borde de la imagen guarda y sirve. La transferencia de 1 GB sigue siendo F2-J17.

En esta máquina, después de esa corrida, `curl http://127.0.0.1:8001/apunte.txt` sigue conectando al puerto publicado y se queda sin bytes. `ping` y `nc` desde el host a `172.28.0.10` no llegan, y entre contenedores el ping sí llega. El proceso ya escucha en `0.0.0.0`; el corte está en el reenvío del host hacia el puente de Docker. La comprobación de miss, hit, binario y volumen se hizo por las IP de la red `p20`. F2-R15 queda en `[~]` hasta que Samy revise.

## fase2/directorio

- Qué es: el registro de nodos vivos. Es un programa aparte y se arrancan varios, cada uno con su fila en `directorios`. No se hablan entre sí.
- Dónde: `fase2/directorio/tabla.go` (la tabla) y `servidor.go` (el HTTP del canal). El ejecutable es `fase2/cmd/directorio`. Se prueba con `go test ./fase2/directorio`.
- Qué hace: `POST /_latido/<nombre>` guarda o renueva la entrada de un nodo: nombre, rol, dirección del lector, canal y encarnación. La entrada vale una concesión, que son tres latidos (6 s). La encarnación es el instante en que arrancó ese proceso: si llega un latido con una encarnación menor que la vigente, la respuesta es `409` y la entrada no cambia. `400` si el latido está mal formado o trae una dirección que otro nodo no puede marcar (un nombre, `0.0.0.0`, puerto 0). `GET /_nodos` consulta sin anunciarse. Las tres respuestas traen la foto en JSON, así que el latido ya devuelve la lista. `Vigilar` barre cada segundo, saca las entradas vencidas y anota `nodo_retirado`.
- La foto dice `completa=false` hasta que el directorio lleva una concesión entera escuchando: puede que falten nodos que todavía no latieron ahí. Si el proceso estuvo parado más de media concesión, no vence a nadie por ese rato: da a todos una concesión nueva y vuelve a empezar como incompleto.
- Por qué: un nodo que cambia de dirección, o uno nuevo, se encuentra sin editar el JSON de los demás ni reiniciarlos. La decisión está en `docs/fase2/decisiones.md`, entrada del 26 dic «Directorio propio de nodos vivos».
- Para qué se usa: lo consultan `fase2/miembros` (origen, respaldo, intermedia, bordes y cliente) y `fase2/dns`, que corre en el mismo programa.
- Qué no hace: no llama a ningún nodo, no habla con otros directorios, no distingue caído de incomunicado, no elige primario, no levanta nodos y no guarda la tabla en disco: se rehace con los latidos.

### Qué comprueban las pruebas

Están en `fase2/directorio/directorio_test.go`. El reloj de la tabla se mueve a mano, así que no dependen de la velocidad de la máquina.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestQuienCallaSaleALosSeisSegundos` | n=2, 3 y 4 nodos laten cada 2 s; el último calla. | A los 2 y 4 s no sale nadie. A los 6 s sale solo el que calló. | La concesión es de tres latidos y cada entrada vence por separado. |
| `TestLatidoDelArranqueAnterior` | Late la encarnación 10, luego la 20 con otro canal, luego otra vez la 10. | El tercer latido da `rechazado`, queda el canal nuevo, y la concesión del nuevo no se alarga. Con el nombre libre, la 10 vuelve a entrar. | Un latido demorado del proceso anterior no devuelve la dirección vieja ni mantiene viva la entrada. |
| `TestFotoCompletaYPausa` | Mira la foto a los 5 y a los 6 s, y después adelanta el reloj un minuto de golpe. | Incompleta a los 5 s, completa a los 6. Tras el salto no se retira a nadie y la foto vuelve a ser incompleta. | Un directorio recién arrancado o que estuvo parado lo dice, y no culpa a los nodos de su propia pausa. |
| `TestHTTPDelDirectorio` | Doce pedidos: latido bueno, encarnación anterior, nombre distinto al de la ruta, rol desconocido, canal con nombre, `0.0.0.0`, sin dirección, sin encarnación, basura, método equivocado, `/_nodos` y otra ruta. | `200`, `409`, siete `400`, `405`, `200`, `404`. El `200` y el `409` traen la foto con la entrada vigente. | El canal rechaza lo que otro nodo no podría marcar, y el rechazado recibe igual la lista. |

## fase2/miembros

- Qué es: el lado del nodo frente a los directorios. Late y guarda la lista viva.
- Dónde: `fase2/miembros/miembros.go`. Se prueba con `go test ./fase2/miembros`.
- Qué hace: cada `latido_segundos` (2 s) manda en paralelo un latido a todos los directorios, un intento por cada uno, con medio latido de plazo. Une las fotos que vuelven y, por nombre, se queda con la encarnación mayor. Reglas de la lista: un borde sale cuando ninguna foto lo trae y al menos una es completa; con fotos incompletas se suma y no se quita; si no contesta ningún directorio, vale la última lista. Del primario, el respaldo y la intermedia se recuerda la última dirección aunque el directorio los retire.
- Qué anuncia: un nodo que escucha en `0.0.0.0`, o con `P20_ESCUCHA` (Docker), anuncia la IP con la que sale hacia el directorio (`transporte.IPLocalHacia`). Si esa IP cambia con el proceso vivo, sube la encarnación.
- Qué anota, solo cuando cambia: `lista_viva`, `directorio_no_responde`, `directorio_de_vuelta` y `latido_rechazado`. Este último sale cuando un directorio contesta `409`: otro proceso late con el mismo nombre y una encarnación mayor.
- Por qué: los directorios no se coordinan, así que juntar sus respuestas le toca a quien pregunta. Decisión: «Directorio propio de nodos vivos».
- Para qué se usa: `origen.SeguirMiembros` (a quién avisa y dónde está el otro origen), `borde.SeguirMiembros` (primario, respaldo o intermedia, y a quién reenvía la intermedia) y `cliente.SeguirBordes`. El cliente consulta y no se anuncia. Orden de arranque de un nodo: consulta, reconcilia, abre su canal y recién entonces late, para que nadie lo marque antes de que escuche.
- Qué no hace: no abre sockets, no decide reintentos, no elige primario y no apaga al nodo desplazado.

### Qué comprueban las pruebas

Están en `fase2/miembros/miembros_test.go`. Usan directorios de verdad en puertos libres, con latido de 100 ms y concesión de 300 ms.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestAltaCambioDeDireccionYBaja` | Con n=2, 3 y 4 bordes: entran, el último vuelve en otro puerto y después calla. | La lista del origen sigue los tres cambios, y `directorio-1.log` tiene `nodo_retirado`. | El origen se entera de altas, mudanzas y bajas sin reiniciar y sin que nadie edite un JSON. |
| `TestCaidaDeDirectorios` | Caen dos directorios y entra un borde; cae el tercero; muere un borde; los tres directorios vuelven vacíos. | El borde nuevo aparece con un solo directorio. Sin ninguno, la lista no cambia. Al volver, el borde vivo no desaparece y el muerto sale después. `directorio_no_responde` sale una vez. | Basta un directorio; sin ninguno se sigue con lo último; y un directorio vacío no vacía la lista. |
| `TestSeRecuerdaLaDireccionDelPrimario` | El primario late, calla y vuelve en otro puerto. | Retirado, `Canal(primario)` sigue dando la dirección vieja; de vuelta, da la nueva. | El borde no se queda sin a quién pedir porque el directorio dejó de ver al primario. |
| `TestDirectorioColgado` | Un directorio acepta la conexión y no contesta. | La ronda termina en menos de un latido y la lista sale del otro. | Un directorio colgado no atrasa los latidos de los demás. |
| `TestAnunciaSuIPReal` | Un nodo configurado en `0.0.0.0`, y otro con `P20_ESCUCHA`. | Los dos anuncian `127.0.0.1`, la IP con la que llegan al directorio. | En un contenedor con IP al azar, el nodo anuncia la que tiene y no la del JSON. |
| `TestElDesplazadoLoAnota` | Dos procesos laten con el mismo nombre. | El viejo anota `latido_rechazado` una vez por directorio, y su lista da la dirección del nuevo. | El nodo desplazado deja rastro en su propio historial. |

Las conexiones con cada nodo se prueban en su paquete: `fase2/borde/miembros_test.go` (`TestBordeSigueAlPrimarioYAlRespaldoVivos`, `TestSoloLaIntermediaReenviaALosVivos`, `TestBordeDetrasDeIntermediaSigueALaViva`), `fase2/cliente/vivos_test.go` (`TestClienteSigueALosBordesVivos`), `fase2/config/directorio_test.go` y `fase2/arranque/directorio_test.go` (los directorios arrancan primero).

## fase2/dns

- Qué es: el servidor DNS del nombre de la CDN (F2-S19) y el lado de quien pregunta. Contesta con todas las IP vivas, no con una sola: lo aceptó Rubén el 31 dic.
- Dónde: `fase2/dns/mensaje.go` (los bytes de la RFC 1035, a mano), `servidor.go` y `resolutor.go`. El servidor corre dentro de `cmd/directorio` si la fila de ese directorio trae `dns`. Se prueba con `go test ./fase2/dns`.
- Qué hace el servidor: contesta por UDP registros A de `nombre_cdn` (`cdn.ejemplo.com`) con los bordes vigentes en la tabla de ese directorio, con TTL de 1 s. Van primero los bordes de la red de quien pregunta (comparte los primeros `red_bits` bits, 24) y después los demás; cada grupo rota para repartir. Salen como mucho 16 IP, para caber en 512 bytes. Otro tipo de registro, como AAAA: sin error y sin registros. Otro nombre: `NXDOMAIN`. Ningún borde vivo: `SERVFAIL`. Mensaje mal formado: `FORMERR`. Anota `contesta_dns`.
- Qué hace el resolutor: pregunta a los directorios en orden, un envío a cada uno, con medio `timeout_segundos` de plazo. El que calla, contesta con error o no da ninguna IP queda al final durante `evitar_borde_segundos`. Anota `resuelve` o `no_resuelve`. Lo usa `cmd/cliente -dns`: ese cliente conoce solo el nombre y los servidores DNS, y prueba las IP en el orden que llegan. Es una herramienta de prueba: hace sin navegador el camino del lector y deja `pedido_id` en el historial. El lector de verdad es un navegador, que usa el resolver del sistema y no lleva este código (corrida con Chromium, F2-S20).
- Por qué: un navegador no lleva la lista de bordes, solo un nombre. Decisión: entrada del 26 dic «El DNS vive en el directorio y da varias IP», que también explica por qué se dan todas las IP y no una sola.
- Qué no hace: no abre sockets (`transporte/udp.go`), no contesta por TCP, no reenvía preguntas de otros nombres y no guarda respuestas. Un registro A no lleva puerto: un borde que no atiende al lector en `puerto_lector` no se da por DNS.

### Qué comprueban las pruebas

Están en `fase2/dns/dns_test.go`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestPrimeroElBordeDeLaRed` | n=2, 3 y 4 bordes, uno por red; se pregunta cuatro veces desde cada red. | La primera IP es siempre la del borde de esa red, y están las n sin repetir. | La cercanía decide el primero, y la rotación no lo cambia. |
| `TestRotaYDescartaOtroPuerto` | Tres bordes en una red y un cuarto en otro puerto. | Tres preguntas empiezan por tres bordes distintos; el cuarto no sale nunca. | Los lectores de una red se reparten, y no se da una IP donde el lector no encontraría el puerto. |
| `TestLoEntiendeElClienteDeGo` | Pregunta el cliente DNS de la biblioteca de Go, que no es código nuestro. | Lee las dos IP, también cuando pide A y AAAA a la vez; otro nombre le da «no existe». | Los bytes son DNS de verdad, no un formato que solo entiende nuestro resolutor. |
| `TestCodigos` | A, AAAA, otro nombre, dos preguntas, mensaje cortado, puntero en la pregunta, operación que no es consulta, basura, una respuesta, y ningún borde. | `NOERROR` con una IP, `NOERROR` vacío, `NXDOMAIN`, tres `FORMERR`, `NOTIMP`, silencio dos veces y `SERVFAIL`. | Cada caso sin IP tiene su código, y el servidor no contesta a lo que no es una pregunta. |
| `TestCabeEnUnDatagrama` | 20 bordes vivos. | 16 IP y no más de 512 bytes. | La respuesta nunca necesita TCP. |
| `TestResolutorPruebaElSiguiente` | Un servidor mudo, uno sin bordes y uno bueno. | Resuelve con el tercero, y el segundo pedido no vuelve a esperar al mudo. | Un servidor DNS caído o vacío cuesta un plazo una sola vez. |
| `FuzzMensaje` | Bytes al azar contra el servidor y contra el lector de respuestas. | Ningún pánico ni respuesta de más de 512 bytes. 15 s, dos millones de entradas. | Un datagrama malicioso o roto no tumba al directorio. |

## Corrida del directorio y del DNS, 26 dic

Desde la raíz, después de `gofmt` y `go vet ./...`:

```text
go test -race ./...
go run ./fase2/cmd/arranque -config fase2/config.directorio.json -una-vez
```

Qué hace el código que se corrió: además de las pruebas, guiones con procesos separados: tres directorios, el primario, el respaldo y los bordes, con latido de 2 s. Ningún borde estaba escrito en la configuración, y la de los bordes y el cliente tampoco traía las direcciones del origen ni del respaldo: todo se encontró por los directorios. Los bordes nuevos se lanzaron con `-nombre`, `-direccion` y `-canal`. Para el DNS, dos bordes con el mismo puerto, uno en `127.0.0.1` y otro en la IP de la red local, y se preguntó con `dig` y con `cliente -dns`.

Qué comprueba la corrida:

| Ejemplo | Esperado | Salió |
| --- | --- | --- |
| `borde-2` vuelve en otra dirección | el origen la usa en 2 s | 1,30 a 1,47 s; el `PUT` avisó a los tres |
| Se mata `borde-2` | `nodo_retirado` en 7 s o menos; el `PUT` siguiente no lo intenta | 6,38 a 6,52 s; `bordes=borde-1,borde-3 sin_respuesta=-` |
| Entra `borde-4` sin tocar ningún JSON | el origen lo ve en 2 s | 1,08 a 1,47 s; el `PUT` lo avisó, y con los otros tres muertos el cliente leyó de él |
| `borde-2` congelado, otro toma su nombre y el viejo despierta | el directorio rechaza al viejo y manda el nuevo | `latido_rechazado` en el directorio y en `borde-2.log`; la lista da la dirección nueva |
| Caen dos directorios y entra `borde-3`; cae el tercero | se le avisa; después `PUT` y `GET` siguen con la última lista | así |
| Mueren a la vez el primario y `borde-1` | el cliente lee por otro borde, que pide al respaldo | `miss`, y 8 s después `hit` |
| Jerarquía: intermedia y dos bordes; entra un tercero; muere uno; muere la intermedia | el origen avisa solo a la intermedia y ella a los bordes vivos; sin intermedia, copia vieja | `bordes=intermedia`; la intermedia reenvió a 2, 3 y 2; `sirve_obsoleta` |
| DNS: se pregunta desde cada red | primero el borde de esa red | así, en las dos |
| DNS: muere el borde de la red | el cliente recibe el archivo por la otra IP; el DNS deja de darlo en 7 s o menos | `miss` al segundo intento; 4,72 a 5,06 s |
| DNS: entra un borde | aparece en 2 s | 0,01 a 0,02 s después de abrir su puerto |
| DNS: AAAA, otro nombre, ningún borde | vacío, `NXDOMAIN`, `SERVFAIL` | así; el cliente da `rechaza` |
| DNS: mueren dos directorios; uno queda colgado | resuelve otro | así; con el colgado, 1,70 a 2,01 s en total |

Por qué ese resultado demuestra lo que se pedía: las direcciones nuevas no estaban en ningún archivo, así que solo pudieron llegar por los latidos. Los tiempos están dentro de los que fija el diseño: un latido (2 s) para ver un alta y concesión más barrido (7 s) para ver una baja. Que el `PUT` posterior no deje `sin_respuesta` prueba que el origen dejó de intentar al borde muerto. El caso del nombre tomado prueba que la encarnación protege la entrada. Los casos de directorios caídos prueban que no hay un punto único de fallo y que, sin ninguno, el sistema sigue sirviendo. Con la configuración sin `directorios`, las corridas anteriores (los tres fallos del fallo parcial) dieron lo mismo que antes.

Qué no se probó: nada de esto corrió en Docker, porque esta máquina no lo tiene. El `Dockerfile` y `docker/entrada.sh` ya aceptan `directorio`, sin construir la imagen. Tampoco el puerto 53 ni un navegador (F2-S20), ni las dos ciudades (F2-J09). Con DNS se probaron dos bordes y no tres: un registro A no lleva puerto y esta máquina tiene dos IP.

## Lista de archivos: `indice.txt` (26 dic)

- Qué es: el recurso que dice qué archivos hay en la CDN. Es un archivo más: el lector lo pide como cualquier otro.
- Dónde: `fase2/origen/indice.go`; el nombre es `protocolo.RecursoIndice`. Se prueba con `go test ./fase2/origen`.
- Qué hace: `actualizarIndice` arma el texto con los nombres que existen, sin el propio índice, ordenados y uno por línea. Si el SHA-256 de ese texto es el guardado, no hace nada. Si cambió, escribe `contenido/indice.txt`, sube su versión y agrega su línea a la bitácora. Lo llaman `put`, `delete` y el escaneo del arranque, siempre en el primario. Cuando cambió, `put` y `delete` mandan un segundo aviso de invalidación y una segunda línea al respaldo, después de los del archivo, para que el respaldo reciba las líneas en orden de `seq`. Trae solo nombres: crear o borrar lo cambia, modificar no.
- Nombre reservado: `PUT` o `DELETE` de `indice.txt` responde `400` y anota `rechaza_publicacion causa=nombre_reservado`. Un `contenido/indice.txt` que ya existiera se reescribe.
- Por qué: al ser un recurso normal hereda todo lo que ya hace la caché, sin tocar el borde: `hit`, aviso, respaldo y copia vieja cuando el origen calla. Decisión: entrada del 26 dic «La lista de archivos es un recurso, `indice.txt`».
- Para qué se usa: `cmd/cliente -listar` lo pide e imprime los nombres; la demo lo pide en cada vuelta; un navegador abre `http://cdn.ejemplo.com/indice.txt`.
- Costo: O(n log n) por publicación, con n archivos. Crear o borrar manda dos avisos; si un borde calla, esa publicación tarda hasta un plazo más.
- Qué no hace: no lista versiones ni tamaños. No mira la carpeta: un archivo copiado a mano entra al índice cuando el primario reinicia, y ese cambio no manda aviso (los bordes lo ven al vencer el TTL). El respaldo no genera el índice: lo recibe.
- Efecto en lo que ya había: el índice vacío es la línea 1 de la bitácora de un origen nuevo, y cada alta o baja agrega una línea más. Por eso seis pruebas de `fase2/origen` que contaban líneas o avisos exactos cambiaron sus números (por ejemplo, la cola de `TestRespaldoVuelveYPideLaCola` pasó de tres líneas a cinco); lo que comprueban es lo mismo.

### Qué comprueban las pruebas

Están en `fase2/origen/indice_test.go`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestIndiceSigueALosNombres` | Con n=2, 3 y 4 archivos: los crea en orden inverso, modifica uno cuatro veces (m=4) y borra uno. | La lista trae los n nombres ordenados y versión 1+n. Tras modificar, misma lista y misma versión. Tras borrar, n-1 nombres y versión 2+n. El borde recibe n+1 avisos del índice. | La lista sigue a los nombres, y modificar un archivo no la invalida. |
| `TestIndiceVacioYNombreReservado` | Origen sin archivos; `PUT` y `DELETE` de `indice.txt`. | La lista existe, vacía, versión 1. Los dos dan `400`, nada cambia, ningún aviso, y el rechazo queda en el historial. | La lista solo la escribe el origen. |
| `TestIndiceLlegaAlRespaldo` | Tres altas y una baja con respaldo; después se apaga el primario. | El respaldo sirve `a.txt` y `c.txt` con versión 5, igual que el primario. | La lista sobrevive a la caída del primario sin que el respaldo la genere. |
| `TestIndiceSobreviveAlReinicio` | Reinicia el primario; copia un archivo a mano; reinicia otra vez. | El primer reinicio no cambia versión ni `seq`. El archivo copiado no aparece hasta el segundo reinicio, que sube la versión en 1. | Reiniciar no renumera, y el límite del archivo copiado a mano es el que se declara. |

## fase2/demo

- Qué es: el guion de la demostración con fallos. Un lector que solo conoce `cdn.ejemplo.com` lista los archivos y los pide mientras el guion mata y revive nodos.
- Dónde: `fase2/demo/demo.go`; ejecutable `fase2/cmd/demo`. Se corre con `go run ./fase2/cmd/demo` y se prueba con `go test ./fase2/demo`.
- Qué hace: arma su configuración en una carpeta temporal y lanza cada nodo en su proceso: tres directorios con DNS, el primario, el respaldo y un borde por cada IP local, todos en el mismo puerto y con TTL de 5 s. Los bordes no están en ningún JSON: se anuncian con `-direccion` y `-canal`. El lector corre dentro del guion con `dns.Resolutor` y `cliente.Pedir`: cada segundo pide `indice.txt` y un archivo de esa lista. Siete pasos: base; publicar `demo.txt`; matar el borde cercano; matar el primario; revivir el borde con otro canal; matar dos directorios; revivir el primario y publicar `otra.txt`. Cada paso anota esperado y salido; al final imprime la tabla y cuántas vueltas del lector fallaron. Devuelve error si un paso no cumple o si una sola vuelta falló.
- Por qué: enseña junto lo que las otras corridas prueban por separado: descubrimiento, DNS, respaldo y catálogo, visto desde el lector. Decisión: entrada del 26 dic «Demo con fallos: guion automático».
- Qué no hace: no usa Docker, no prueba la jerarquía y no mide rendimiento. Necesita dos IP locales (`ErrUnaSolaIP` si no las hay), porque un registro A no lleva puerto. No usa `fase2/arranque`: necesita matar y relanzar nodos por nombre.

### Qué comprueban las pruebas

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestDemoConTiemposCortos` | La demo entera con latido de 0,3 s, TTL de 1 s y un pedido cada 150 ms. Se salta si la máquina tiene una sola IP. | `Correr` no devuelve error y los siete pasos dicen `cumple`. | El guion no depende de los tiempos de la demo: con concesiones de 0,9 s sigue sin fallar ningún pedido. |

### Corrida del 26 dic

```text
go test -race -count=1 ./...
go run ./fase2/cmd/demo
```

Qué hace el código que se corrió: la suite completa, la demo con tiempos reales (dos bordes, en `127.0.0.1` y en la IP de la red local) y, aparte, procesos sueltos con `cliente -dns -listar`.

Qué comprueba la corrida:

| Ejemplo | Esperado | Salió |
| --- | --- | --- |
| `cliente -dns -listar` dos veces | la lista; `miss` y después `hit` sin `GET` nuevo en el origen | `miss`, `hit`, 0 `GET` nuevos |
| `PUT nuevo.txt`, otro `PUT nuevo.txt`, `DELETE nuevo.txt` | un nombre más y versión +1; sin cambio y `hit`; un nombre menos y versión +1 | versiones 3, 3 y 4; `miss`, `hit`, `miss` |
| `PUT` y `DELETE` de `indice.txt` | `400`; la lista no cambia | `400` y `400`; misma versión, `hit` |
| Primario muerto, con respaldo | un borde sin copia recibe la lista del respaldo, misma versión; `PUT` al respaldo `403` | `miss` versión 3 con los dos nombres; `403` |
| Origen muerto, sin respaldo, `stale_limit` de 6 s | `sirve_obsoleta` y, pasado el límite, `rechaza` | `sirve_obsoleta` a los 4 s; `rechaza` a los 12 s |
| Demo, siete pasos | ningún pedido del lector falla | 26 vueltas, 0 fallidas; 14 archivos por una IP y 12 por la otra |

En la demo: tras matar el borde cercano el lector siguió por la otra IP y el DNS dejó de darlo a los 3,9 s; con el primario muerto el respaldo contestó 6 veces; el borde volvió al DNS al terminar de arrancar; con dos directorios muertos resolvió `directorio-3`; al volver el primario, `otra.txt` apareció en la lista a los 0,3 s.

Por qué ese resultado demuestra lo que se pedía: el lector nunca recibió una dirección de borde, solo el nombre, y aun así cada vuelta tuvo respuesta mientras caían un borde, el primario y dos directorios. La lista cambió en la vuelta siguiente a cada publicación, lo que prueba que el aviso del índice llegó a los bordes.

Qué no se probó: Docker, y la demo con tres o más bordes (esta máquina tiene dos IP). En Linux `127.0.0.2` y `127.0.0.3` se pueden abrir y la demo usa tres.

## fase2/cliente

- Qué es: selector y cliente (F2-S08).
- Dónde: `fase2/cliente/selector.go`, `cliente.go`, ejecutable en `fase2/cmd/cliente`.
- Qué hace: el selector da el orden fijo de la configuración y deja al final, `evitar_borde_segundos`, al borde que no respondió. El cliente hace `GET` con un `http.Client` propio (un intento, plazo, sin proxy, sin redirección, sin keep-alive). Si hay `timeout`, `nodo_caido`, un estado no definido (también un 302) o `rechaza`, prueba el siguiente borde; `rechaza` final solo si ninguno entrega. `file_doesnt_exist` es final. Anota `solicitud` y `respuesta`. Su plazo es `PlazoCliente`, mayor que lo que el borde gasta en decidir (26 dic). `-listar` pide `indice.txt` e imprime los nombres (26 dic).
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
| `protocolo` `TestCuerpoBinarioMayorQue16MiB` | `PUT` de 17 MiB con 0 y 0xff al inicio, por transporte. | El manejador lee esos 17 MiB y la respuesta los devuelve iguales. | El canal ya no corta en 16 MiB y no trata el cuerpo como texto. |
| `protocolo` `TestLeerCuerpoNoRecorta` | Lee `abcd` con tope 3, y tres bytes con 0 y 0xff con tope 3. | El primero es `ErrCuerpoGrande`. El segundo devuelve los tres bytes. | Un cuerpo grande falla entero; uno que cabe llega con sus bytes. |
| `origen` `TestPutYGetBinarioNoSeTrataComoTexto` | `PUT` de bytes con 0 y 0xff, luego `GET`. | El disco y el `GET` devuelven exactamente esos bytes. | El origen guarda y entrega un cuerpo que no es texto. |
| `borde` `TestCuerpoBinarioNoSeTrataComoTexto` | El origen falso tiene `bloque.bin` con 0 y 0xff. Dos `GET` al borde. | El primero es `miss` y el segundo `hit`, los dos con esos bytes. | La caché guarda y sirve bytes, no texto. |
| `borde` `TestCuerpoMayorQue16MiBLlegaEntero` | Cuerpo de 17 MiB, capacidad de esa prueba 20 MiB. Dos `GET`. | `miss` y luego `hit`, los dos con los 17 MiB. El origen vio un `GET`. | El tope viejo de 16 MiB ya no corta. 1 GB es F2-J17. |
| `cliente` `TestBordeCaidoPasaAlOtro` | `borde-1` cerrado, `borde-2` vivo; dos pedidos. | El primero termina en `borde-2` tras `nodo_caido`; el segundo va directo a `borde-2`. | El cambio de borde lo decide el selector y recuerda al caído. |
| `cliente` `TestSilencioEsTimeout` | `borde-1` tarda 2 s, plazo de 0,5 s. | `timeout` anotado, `hit` de `borde-2` en menos de 1,5 s. | El plazo corta la espera y no se reintenta el mismo borde. |
| `cliente` `TestRechazaNoEsFinalYRedireccionNoSeSigue` | Un borde `rechaza`, otro redirige con 302; luego `rechaza` + borde que sirve. | `rechaza` final con `fuente=ninguna` y `causa=estado_302`; en el segundo caso, `sirve_obsoleta` de `borde-2`. | El `rechaza` del borde no es final y la redirección no se sigue. |
| `cliente` `TestFileDoesntExistEsFinal` | `borde-1` dice `file_doesnt_exist`. | Resultado final y `borde-2` no recibe nada. | Es respuesta del origen, no fallo de fuente. |
| `cliente` `TestPedidosJuntosNoSeCruzan` | 30 pedidos a la vez de un cliente. | Cada uno recibe el cuerpo con su ruta y su `pedido_id`. | Pedidos juntos no se cruzan en el cliente. |
| `cliente` `TestSelectorCastigaYPerdona` | Reloj falso. | `[b c a]`, luego `[a b c]` al vencer, y `Respondio` perdona. | Política de selección. |

Corrida manual del 6 dic: origen real con `curl`. `PUT` devolvió `200 X-Version: 1`; `GET` con `X-Version-Local: 1` devolvió `304`; `DELETE` y luego `GET` dieron `404`. Como los bordes todavía no existen, el historial muestra `nodo_caido destino=borde-N` y `invalidar … bordes=- sin_respuesta=borde-1,borde-2,borde-3`, que es lo que debe pasar sin bordes.

Estas pruebas usan bordes falsos. El borde real se prueba en la sección `fase2/borde`, contra un origen falso: ahí está la revalidación y el aviso de F2-R05. La corrida de ese borde contra este origen real, y las pautas de F2-J13, todavía no corren.

Nota del 20 dic: las pruebas de origen siguen sin `jerarquia`. F2-J13 es plana, así que ese camino tiene que seguir verde. La jerarquía cambia a quién avisa el origen. Esa rama está pedida a Samy en la nota de F2-R22: una prueba en `fase2/origen` con `jerarquia=true`. El reenvío de la intermedia a los bordes ya está en `TestAvisoPasaPorIntermedia`.

Revisado por Rubén el 21 dic (F2-S08). El selector y el cliente cambian de borde cuando uno no responde o `rechaza`; anotan `solicitud` y `respuesta`; no hablan con el origen. `go test ./fase2/cliente -race -count=1` pasa. Una corrida con origen y tres bordes reales el mismo día: al apagar `borde-1`, el cliente pasó a `borde-2`. F2-S08 sigue en `[~]` hasta que Samy decida qué hacer con las observaciones de la entrada «El cliente solo habla con bordes»: comentarios públicos incompletos, pruebas con bordes falsos, `Validar` sin IP literal en la `direccion`, y la cita del contrato que no está en `docs/contrato.md`. El 22 dic toca la prueba abarcadora de 3 bordes, 4 clientes y 4 pedidos cada uno (entrada «Pruebas abarcadoras de origen, cliente e invalidación»). El 26 dic, en F2-J06, `Nuevo`, `Respuesta`, `Cliente`, `Selector`, `NuevoSelector`, `Orden`, `NoRespondio` y `Respondio` quedaron con la línea del tablero. Las otras observaciones de F2-S08 se quedan. El mismo día, para F2-J13, `NuevoPrimero` pone un borde al frente del selector y `cmd/cliente -borde` usa esa función: el `GET` sale contra la dirección de ese borde. El 28 dic esas observaciones tienen respuesta. Revisado por Rubén el 31 dic: las cuatro están cerradas. F2-S08 queda en `[x]`. Esta revisión no cierra F2-S09, F2-S19, F2-S22 ni F2-J13.

### Corrida del 31 dic: F2-S08, selector de fuente y cliente

Desde la raíz:

```text
go test ./fase2/cliente -race -count=1 -v
=== RUN   TestTresBordesUnoCaidoVariosClientes
=== RUN   TestTresBordesUnoCaidoVariosClientes/n=2
=== RUN   TestTresBordesUnoCaidoVariosClientes/n=3
=== RUN   TestTresBordesUnoCaidoVariosClientes/n=4
--- PASS: TestTresBordesUnoCaidoVariosClientes (0.03s)
    --- PASS: TestTresBordesUnoCaidoVariosClientes/n=2 (0.01s)
    --- PASS: TestTresBordesUnoCaidoVariosClientes/n=3 (0.01s)
    --- PASS: TestTresBordesUnoCaidoVariosClientes/n=4 (0.01s)
=== RUN   TestBordeCaidoPasaAlOtro
--- PASS: TestBordeCaidoPasaAlOtro (0.00s)
=== RUN   TestSilencioEsTimeout
--- PASS: TestSilencioEsTimeout (2.00s)
=== RUN   TestRechazaNoEsFinalYRedireccionNoSeSigue
--- PASS: TestRechazaNoEsFinalYRedireccionNoSeSigue (0.01s)
=== RUN   TestFileDoesntExistEsFinal
--- PASS: TestFileDoesntExistEsFinal (0.00s)
=== RUN   TestPedidosJuntosNoSeCruzan
--- PASS: TestPedidosJuntosNoSeCruzan (0.01s)
=== RUN   TestSelectorCastigaYPerdona
--- PASS: TestSelectorCastigaYPerdona (0.00s)
=== RUN   TestClienteSigueALosBordesVivos
--- PASS: TestClienteSigueALosBordesVivos (0.00s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.077s
```

```text
go test ./fase2/config -race -count=1 -v
=== RUN   TestDireccionesSonIPLiteral
--- PASS: TestDireccionesSonIPLiteral (0.00s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.021s
```

El paquete de configuración entero pasó; arriba va la prueba de la IP literal.

Qué hace el código que se corrió: el selector da el orden de la lista y deja al final, `evitar_borde_segundos`, al borde que no respondió. `Pedir` hace un `GET` con plazo, sin proxy, sin redirección y sin keep-alive. `timeout`, `nodo_caido`, un 302 y `rechaza` pasan al siguiente. `file_doesnt_exist` es final. El cliente no tiene la dirección del origen. `Validar` exige IP literal y puerto en `direccion` y `canal`. Qué comprueban las pruebas: `TestBordeCaidoPasaAlOtro` cambia de borde y recuerda al caído. `TestSilencioEsTimeout` anota `timeout` y no espera los 2 s. `TestRechazaNoEsFinalYRedireccionNoSeSigue` no sigue el 302 y el `rechaza` de un borde no es final. `TestFileDoesntExistEsFinal` no pregunta al siguiente. `TestTresBordesUnoCaidoVariosClientes` levanta origen real y tres bordes reales, con n = 2, 3 y 4 y m = 4: `borde-1` apagado, cada cliente anota `nodo_caido destino=borde-1` una vez, todos reciben de `borde-2`, el origen responde una vez por archivo, y ningún log de cliente nombra al origen. `TestDireccionesSonIPLiteral` impide arrancar si la `direccion` del borde es `borde-1:8001` o el `canal` es `localhost:8102`. Por qué el `ok` lo demuestra: si el selector no cambiara de borde, si no recordara al caído, si siguiera un 302, si `file_doesnt_exist` preguntara al siguiente, si un cliente hablara con el origen, o si un nombre arrancara, alguna exigencia fallaría y `go test` no imprimiría `ok`. `-race` no vio un acceso sin protección. F2-S08 queda en `[x]`.

## fase2/arranque

- Qué es: el arranque de la topología nativa (F2-J12). Un origen, N bordes y M clientes, leídos de la configuración.
- Dónde: `fase2/arranque/arranque.go`. El ejecutable es `fase2/cmd/arranque`. Se prueba con `go test ./fase2/arranque`.
- Qué hace: `Plan` arma la lista de procesos: el primario, la intermedia si `jerarquia`, un proceso por cada nombre de `bordes`, y `cliente-1` … `cliente-M`. N es `len(bordes)`. M es `clientes`. `Arrancar` compila `origen`, `borde` y `cliente`, lanza cada uno en su proceso, espera `pedido=arranque listo` en `logs/<nodo>.log` y comprueba que las direcciones de escucha aceptan TCP. El orden es origen, intermedia si hay, bordes y clientes: el borde reconcilia con `siguiente` al arrancar. `cmd/cliente -esperar` anota `listo` y se queda vivo, para que los M clientes sean procesos y no un pedido que termina. `-una-vez` levanta, comprueba y para. Sin esa bandera, la topología sigue hasta Ctrl+C. `PararClientes` para solo los M clientes y deja origen y bordes: F2-J13 lo usa para que esos mismos nombres pidan archivos. Si hay `directorios`, los levanta primero (26 dic).
- Por qué: F2-J12 pide un guion que lea N y M de la configuración y no deje escrito que la red es de dos bordes y un cliente. Procesos separados cumplen «sin memoria compartida». La lista de `bordes` de este arranque es la que recorren la invalidación (F2-S06) y, cuando exista, el DNS (F2-S19). La decisión está en `docs/fase2/decisiones.md`, entrada del 26 dic «El arranque lee N y M de la configuración».
- Para qué se usa: dejar la red en marcha para F2-J13 y el checklist. F2-J02 levanta origen, bordes y un cliente que sí pide; no usa los M clientes en `-esperar`. F2-J13 usa esta misma pieza con N=3 y M=4.
- Qué no hace: no pide archivos, no arranca el respaldo (F2-J16), no implementa el DNS y no usa Docker. Un `docker run` por nodo sigue siendo F2-R15.

### Qué comprueban las pruebas

Están en `fase2/arranque/arranque_test.go`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestPlanLeeNYMDeLaConfiguracion` | Arma el plan con n=2, 3 y 4 bordes y m=4 clientes. | Hay 1+n+4 procesos; los bordes se llaman `borde-1`…`borde-n`; los clientes `cliente-1`…`cliente-4` llevan `-esperar`. | N y M salen de esa configuración. Un código escrito para un solo tamaño fallaría al pasar de 2 a 4. |
| `TestPlanNoDejaEscritoDosBordesYUnCliente` | Configuración con 2 bordes y 3 clientes. | El plan es origen, borde-1, borde-2, cliente-1, cliente-2, cliente-3. | No está fijo el par «dos bordes y un cliente» de la fase 1. |
| `TestPlanRechazaCeroClientes` | `clientes = 0`. | `Plan` devuelve error. | Sin M no hay topología de esta entrega. |
| `TestPlanJerarquiaSumaLaIntermedia` | `jerarquia = true`. | El segundo proceso es `intermedia`. | Si los bordes piden a la intermedia, el arranque la levanta. |
| `TestArranqueProcesosSeparados` | Compila los binarios y levanta n=2, 3 y 4 con m=4, puertos libres y logs propios. | Cada nodo tiene un pid distinto; cada log tiene `listo`; N y M coinciden. | Los nodos son procesos separados y el `listo` es de esta corrida. |

Corrida del 26 dic, desde la raíz, después de `gofmt`:

```text
go test ./fase2/arranque -race -count=1
go test ./fase2/... -race -count=1
go run ./fase2/cmd/arranque -config fase2/config.json -una-vez
```

Qué hace el código que se corrió: `Plan` lee `fase2/config.json` (3 bordes, 4 clientes). `Arrancar` lanza el primario en `8000`/`8100`, `borde-1` en `8001`/`8101`, `borde-2` en `8002`/`8102`, `borde-3` en `8003`/`8103`, y `cliente-1` … `cliente-4` con `-esperar`. Cada hijo es un proceso. `-una-vez` para al terminar.

Qué comprueba la corrida: `go test ./fase2/arranque -race -count=1` pasa, incluidas las de n=2, 3 y 4. `go test ./fase2/... -race -count=1` pasa. La corrida real imprime `origen listo`, los tres bordes, los cuatro clientes, `topologia origen=1 bordes=3 clientes=4 cifrado=false` y `arranque una-vez: N=3 M=4`. En `logs/` quedan `origen.log`, `borde-1.log`, `borde-2.log`, `borde-3.log` y `cliente-1.log` … `cliente-4.log`, cada uno con `pedido=arranque listo`. El origen anota `bordes=3`. Cada borde anota su `direccion`, su `canal` y `siguiente=127.0.0.1:8100`. Cada cliente anota `bordes=3 clientes=4`.

Por qué ese resultado demuestra F2-J12: hay un origen, N=3 bordes y M=4 clientes, y esos números salieron del JSON, no de constantes del arranque. Cada nodo escribió su propio `logs/<nodo>.log`, así que no compartían proceso. `cifrado=false` está en la configuración. La lista de tres bordes es la de `fase2/config.json`, la misma que usa la invalidación. Esta corrida no pide archivos: miss y hit en procesos separados es F2-J02; las tres pautas son F2-J13. F2-J12 queda en `[~]` hasta que Samy revise.

## fase2/linea

- Qué es: el primer intercambio entre dos procesos (F2-J01). Uno manda una línea, el otro la recibe, y los dos la anotan.
- Dónde: `fase2/linea/linea.go`. Los ejecutables son `fase2/cmd/linea` (`-rol escucha|envia`) y `fase2/cmd/j01` (lanza los dos). Se prueba con `go test ./fase2/linea`.
- Qué hace: `EscucharYAnotar` abre `origen_canal` de la configuración, espera una conexión, recibe la línea por `transporte` y anota `recibe linea=… cifrado=false destino=…`. `EnviarYAnotar` marca esa misma dirección, manda la línea y anota `envia linea=…`. `Correr` lanza los dos procesos, espera a que terminen y exige que `logs/j01-escucha.log` y `logs/j01-envia.log` tengan la misma línea, `cifrado=false` y la dirección del JSON. `config.Cargar` rechaza `cifrado=true`.
- Por qué: las pruebas de `fase2/transporte` mandan bytes dentro del mismo proceso y no escriben `logs/`. F2-J01 pide dos procesos, la misma línea en los dos historiales, `cifrado=false` en la configuración y direcciones del arranque estático. La decisión está en `docs/fase2/decisiones.md`, entrada del 26 dic «Una línea entre dos procesos, cifrado=false y arranque estático».
- Para qué se usa: dejar visto que dos programas distintos se hablan por la dirección escrita en el JSON, en claro, y que el historial de cada uno lo registra. El miss y el hit con origen, borde y cliente son F2-J02.
- Qué no hace: no habla HTTP, no pide archivos, no levanta N bordes ni M clientes y no cifra.

### Qué comprueban las pruebas

Están en `fase2/linea/linea_test.go`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestDosProcesosAnotanLaMismaLinea` | Con n=2, 3 y 4 bordes en el JSON, lanza los dos procesos y manda `hola-j01-nN`. | Los dos logs tienen esa línea, `cifrado=false` y el `origen_canal` de esa configuración. | Son procesos distintos: cada uno escribe su archivo. La línea es la misma. El tamaño de la lista de bordes no cambia el intercambio. |
| `TestCifradoTrueNoCorre` | JSON con `cifrado: true`. | `Correr` devuelve error. | Esta entrega sigue en claro. |
| `TestDireccionSaleDeLaConfiguracion` | `origen_canal` es un puerto libre, distinto de `8100`. | El log de `j01-envia` lleva `destino=` ese puerto. | La dirección no está escrita en el código: sale del JSON. |

Corrida del 26 dic, desde la raíz, después de `gofmt`:

```text
go test ./fase2/linea -race -count=1
go run ./fase2/cmd/j01 -config fase2/config.json -texto hola-j01
```

Qué hace el código que se corrió: `j01-escucha` abre `127.0.0.1:8100`, leído de `origen_canal` en `fase2/config.json`. `j01-envia` marca esa dirección, un intento, y manda `hola-j01`. Los dos anotan. `cifrado` del JSON es `false`.

Qué comprueba la corrida: `go test ./fase2/linea -race -count=1` pasa, incluidas n=2, 3 y 4. La corrida real deja:

```text
j01-escucha pedido=arranque listo cifrado=false escucha=127.0.0.1:8100 origen_canal=127.0.0.1:8100
j01-envia pedido=arranque listo cifrado=false destino=127.0.0.1:8100
j01-envia pedido=j01 envia linea=hola-j01 cifrado=false destino=127.0.0.1:8100
j01-escucha pedido=j01 recibe linea=hola-j01 cifrado=false destino=127.0.0.1:8100
j01-envia pedido=j01 recibe linea=recibido hola-j01 cifrado=false destino=127.0.0.1:8100
j01 linea=hola-j01 destino=127.0.0.1:8100 cifrado=false
```

Por qué ese resultado demuestra F2-J01: hay dos procesos (`j01-envia` y `j01-escucha`), cada uno con su log. Los dos anotaron `linea=hola-j01`. Los dos anotaron `cifrado=false`. Los dos anotaron `127.0.0.1:8100`, que es `origen_canal` del JSON, no un nombre ni una dirección escrita en el código. Esta corrida no pide un archivo: eso es F2-J02. F2-J01 queda en `[~]` hasta que Samy revise.

## fase2/j02

- Qué es: miss, bajada y hit con procesos separados (F2-J02). El mismo camino que `fase1/arrancar_sistema.py` en Ray: el primer `GET` es miss y baja; el siguiente del mismo nombre es hit.
- Dónde: `fase2/j02/j02.go`. El ejecutable es `fase2/cmd/j02`. Se prueba con `go test ./fase2/j02`.
- Qué hace: `Correr` lee la configuración, compila `origen`, `borde` y `cliente`, y lanza el primario, un proceso por cada borde de la lista, y `cliente-1`. Cada hijo es un binario. El cliente pide `apunte.txt` una vez (miss) y después m=4 veces (hit). Comprueba `logs/`: el primer `GET` es `miss` y `pide_origen`; los hit no suman otro `responde` en el origen. Las direcciones salen del JSON. `cifrado=true` no arranca.
- Por qué: las pruebas de `fase2/borde` montan un origen falso en el mismo proceso. F2-J02 pide origen, borde y cliente separados, sin memoria compartida, y el contrato de `docs/contrato.md`. Un solo cliente y pedidos en serie dejan esta casilla distinta de F2-J13. La decisión está en `docs/fase2/decisiones.md`, entrada del 26 dic «Miss, bajada y hit en procesos separados».
- Para qué se usa: dejar visto que, con nodos de verdad, el borde guarda la copia y el segundo pedido no vuelve al origen. Publicar es F2-J10. Las tres pautas con varios clientes y varios bordes a la vez son F2-J13.
- Qué no hace: no publica, no apaga un borde, no parte el origen, no arranca el respaldo y no lanza M clientes pidiendo a la vez.

### Qué comprueban las pruebas

Están en `fase2/j02/j02_test.go`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestMissLuegoHitProcesosSeparados` | Con n=2, 3 y 4 bordes, levanta origen, esos n bordes y un cliente. El cliente pide `apunte.txt` y después m=4 hit. | El primero es `miss`; los m son `hit`; `borde-1` anota un solo `pide_origen`; el origen ve un `GET`; `borde-2`…`borde-n` no bajan. | Son procesos distintos. El miss baja. El hit no vuelve al origen. El selector usa el primer borde de la lista. El tamaño de N no cambia ese camino. |
| `TestCifradoTrueNoCorre` | JSON con `cifrado: true`. | `Correr` devuelve error. | Esta entrega sigue en claro. |
| `TestDireccionSaleDeLaConfiguracion` | `borde-1` escucha un puerto libre, distinto de `8001`. | El log de `borde-1` lleva `direccion=` ese puerto; el cliente anota `fuente=borde-1`. | La dirección no está escrita en el código: sale del JSON. |

Corrida del 26 dic, desde la raíz, después de `gofmt`:

```text
go test ./fase2/j02 -race -count=1
go test ./fase2/... -race -count=1
go run ./fase2/cmd/j02 -config fase2/config.json
```

Qué hace el código que se corrió: `Correr` lee `fase2/config.json` (origen `8000`/`8100`, bordes `8001`/`8002`/`8003`, `cifrado=false`). Lanza el primario, los tres bordes y `cliente-1`. El cliente pide `apunte.txt` cinco veces: un miss y m=4 hit. Cada nodo es un proceso. Al terminar, para a los hijos.

Qué comprueba la corrida: `go test ./fase2/j02 -race -count=1` pasa, incluidas n=2, 3 y 4 y m=4. `go test ./fase2/... -race -count=1` pasa. La corrida real deja:

```text
4db500 resultado=miss version=1 fuente=borde-1 bytes=50
f8ca17 resultado=hit version=1 fuente=borde-1 bytes=50
f130f4 resultado=hit version=1 fuente=borde-1 bytes=50
5df698 resultado=hit version=1 fuente=borde-1 bytes=50
50428f resultado=hit version=1 fuente=borde-1 bytes=50
j02 recurso=apunte.txt miss=1 hit=4 origen_get=1 cifrado=false fuente=borde-1
```

En `logs/cliente-1.log`, `4db500` es `solicitud` a `borde-1` y `respuesta resultado=miss version=1`. Los cuatro siguientes son `hit`. En `logs/borde-1.log`, `4db500` anota `miss causa=no_esta`, `pide_origen recurso=apunte.txt` y `guarda version=1 bytes=50`. Los hit anotan `hit … estado=fresca`. En `logs/origen.log` hay una sola línea `4db500 responde recurso=apunte.txt version=1`. `logs/borde-2.log` y `logs/borde-3.log` solo tienen `listo`.

Por qué ese resultado demuestra F2-J02: origen, `borde-1` y `cliente-1` escribieron cada uno su log, así que no compartían proceso ni memoria. El primer `GET` fue `miss` y el borde pidió al origen: el archivo no estaba en la caché. El origen entregó la versión 1 y 50 bytes, el contrato de `docs/contrato.md` para un miss. Los cuatro `GET` siguientes fueron `hit` con la misma versión y los mismos 50 bytes, y el origen no anotó otro `responde` de `apunte.txt`. `borde-2` y `borde-3` no bajaron: el selector eligió el primero de la lista. Las direcciones son las de `fase2/config.json`. `cifrado=false`. Esta corrida no lanza M clientes pidiendo a la vez ni hace que los tres bordes pidan juntos: eso es F2-J13. F2-J02 queda en `[~]` hasta que Samy revise.

## fase2/j10

- Qué es: publicar sin pasar por la caché (F2-J10). El `PUT` y el `DELETE` van a `origen_http`. El cliente pide por el borde. El borde responde `405` a `PUT` y `DELETE`.
- Dónde: `fase2/j10/j10.go`. El ejecutable es `fase2/cmd/j10`. Se prueba con `go test ./fase2/j10`.
- Qué hace: `Correr` lee la configuración, lanza el primario, un proceso por cada borde de la lista, y pide con `cliente-1`. Publica `j10.txt` con `PUT` en `origen_http`. El primer `GET` por el borde es `miss` y `guarda`. Un segundo `PUT` sube la versión; el origen invalida; el `GET` siguiente es `miss causa=invalidada` con la versión nueva. Tras cada miss hay m=4 `hit`. Un `PUT` y un `DELETE` contra la dirección del borde responden `405` y el archivo del origen no cambia. El `DELETE` en el origen hace que el borde deje de servir la copia: `file_doesnt_exist` y `borra`. Las direcciones salen del JSON. `cifrado=true` no arranca.
- Por qué: `TestPutYDeleteNoTocanLaCache` y las pruebas del origen cubren el 405 y el aviso en el mismo proceso. F2-J10 pide la corrida con nodos separados y evidencia en `logs/`. El archivo es `j10.txt` para no pisar los apuntes. La decisión está en `docs/fase2/decisiones.md`, entrada del 26 dic «Publicar sin pasar por la caché».
- Para qué se usa: dejar visto que quien publica habla solo con el origen, que el aviso llega a los N bordes, y que el lector ve el archivo nuevo, la versión nueva y el borrado. Congelar el texto de invalidar es F2-J03. El aviso perdido es F2-J04.
- Qué no hace: no simula `PerderAvisos`, no apaga un borde, no corre las tres pautas y no arranca el respaldo.

### Qué comprueban las pruebas

Están en `fase2/j10/j10_test.go`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestPublicarSinPasarPorLaCache` | Con n=2, 3 y 4 bordes, publica, lee, reemplaza, intenta publicar en el borde, y borra. Tras cada miss, m=4 pedidos. | 2 `miss`, 8 `hit`, 5 `file_doesnt_exist`; cada borde anota `invalidacion_recibida`; `j10.txt` sale de `contenido/`. | Publicar no pasa por la caché. El reemplazo invalida. El DELETE deja de servir la copia. El tamaño de N no cambia el aviso. |
| `TestCifradoTrueNoCorre` | JSON con `cifrado: true`. | `Correr` devuelve error. | Esta entrega sigue en claro. |
| `TestDireccionSaleDeLaConfiguracion` | `borde-1` escucha un puerto libre, distinto de `8001`. | El log de `borde-1` lleva `direccion=` ese puerto. | La dirección no está escrita en el código: sale del JSON. |

Corrida del 26 dic, desde la raíz, después de `gofmt`:

```text
go test ./fase2/j10 -race -count=1
go test ./fase2/... -race -count=1
go run ./fase2/cmd/j10 -config fase2/config.json
```

Qué hace el código que se corrió: `Correr` lee `fase2/config.json` (`origen_http` `127.0.0.1:8000`, bordes `8001`/`8002`/`8003`, `cifrado=false`). Lanza el primario y los tres bordes. `PUT j10.txt` con `j10-v1` en `8000`. `cliente-1` pide por `borde-1`: un miss y m=4 hit. `PUT` con `j10-v2`. Otra vez miss y m=4 hit. `PUT` y `DELETE` contra `8001`: 405. `DELETE` en `8000`. El cliente pide: `file_doesnt_exist`. Cada nodo es un proceso. Al terminar, para a los hijos. `contenido/j10.txt` no queda.

Qué comprueba la corrida: `go test ./fase2/j10 -race -count=1` pasa, incluidas n=2, 3 y 4 y m=4. `go test ./fase2/... -race -count=1` pasa. La corrida real deja:

```text
put nuevo version=1 bordes=borde-1,borde-2,borde-3
c490cc resultado=miss version=1 fuente=borde-1 bytes=6
put reemplazo version=2 bordes=borde-1,borde-2,borde-3
97e02f resultado=miss version=2 fuente=borde-1 bytes=6
borde put=405 delete=405 archivo=j10-v2
delete version=3 bordes=borde-1,borde-2,borde-3
e27f60 resultado=file_doesnt_exist version= fuente=borde-1 bytes=0
j10 recurso=j10.txt version_nueva=1 version_reemplazo=2 cifrado=false fuente=borde-1
```

En `logs/origen.log`, `f5d02f` es `publica … version=1 metodo=PUT` e `invalidar … bordes=borde-1,borde-2,borde-3`. `c490cc` es `responde … version=1`. `bb4b7d` publica la versión 2 e invalida a los tres. `97e02f` responde versión 2. `45983c` es `DELETE` versión 3. `e27f60` responde `file_doesnt_exist`. En `logs/borde-1.log`, el alta es `miss causa=no_esta`, `pide_origen` y `guarda version=1 bytes=6`; el reemplazo es `invalidacion_recibida … version_local=1 version=2 habia_copia=si`, `miss causa=invalidada` y `guarda version=2`; el borrado es `miss causa=invalidada`, `borra … causa=file_doesnt_exist`. `borde-2` y `borde-3` anotan los tres `invalidacion_recibida` y no bajan el archivo.

Por qué ese resultado demuestra F2-J10: el `PUT` del archivo nuevo fue a `127.0.0.1:8000`, no al borde. El cliente lo recibió por `borde-1` como `miss` y el borde anotó `guarda`. El segundo `PUT` invalidó la copia; el `GET` siguiente trajo la versión 2, no la 1. El `PUT` y el `DELETE` contra `8001` respondieron `405` y el disco del origen siguió en `j10-v2`. El `DELETE` en el origen hizo que el borde borrara la copia vieja y el cliente viera `file_doesnt_exist`. Los tres bordes recibieron el aviso: la lista es la de `fase2/config.json`. `cifrado=false`. Esta corrida no congela el texto de invalidar (F2-J03) ni simula un aviso perdido (F2-J04). F2-J10 queda en `[~]` hasta que Samy revise.

## fase2/j03

- Qué es: la sesión de F2-J03. Se congela el texto de invalidar y de revalidar, y la expulsión LRU se ve en el log de una corrida con procesos separados.
- Dónde: `fase2/j03/j03.go`. El ejecutable es `fase2/cmd/j03`. Se prueba con `go test ./fase2/j03`.
- Qué hace: `Correr` lee la configuración, lanza el primario, un proceso por cada borde de la lista, y pide con `cliente-1`. Primero pide los tres apuntes: el par cabe en 160 bytes y el trío no; el log anota `expulsion … politica=LRU`. Después publica `j03.txt`, invalida con un segundo `PUT`, y el `GET` siguiente es `miss causa=invalidada`. Con `P20_TTL=3` espera 4 s: la copia vencida revalida; misma versión es `revalida renovo=si` y `hit`; el disco cambia sin `PUT` y, vencida otra vez, es `revalida renovo=no bajo_otra=si` y `miss`. Las direcciones salen del JSON. `cifrado=true` no arranca.
- Por qué: las pruebas de `fase2/borde` ya cubren el aviso, el `304` y el LRU contra un origen falso, en el mismo proceso. F2-J03 pide dejar el texto fijo y ver la expulsión en `logs/` con nodos de verdad. El texto congelado está en `docs/fase2/decisiones.md`, entrada del 26 dic «Texto congelado de invalidar y de revalidar».
- Para qué se usa: que los dos puedan decir, con las mismas palabras, qué hace un aviso, qué hace una revalidación y cómo se ve la expulsión. El aviso perdido es F2-J04. Las tres pautas son F2-J13.
- Qué no hace: no simula `PerderAvisos`, no apaga un borde, no parte el origen, no corre las tres pautas y no arranca el respaldo.

### Qué comprueban las pruebas

Están en `fase2/j03/j03_test.go`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestInvalidarRevalidarYExpulsion` | Con n=2, 3 y 4 bordes, expulsa, invalida y revalida las dos ramas. Tras el miss invalidado y tras la revalidación de la misma versión, m=4 `hit`. | `expulsion recurso=apunte-2.txt`; `causa=invalidada`; `renovo=si` y `bajo_otra=si`; cada borde anota `invalidacion_recibida`. | El texto congelado se cumple con procesos separados. El tamaño de N no cambia el aviso. La expulsión se ve en el log. |
| `TestCifradoTrueNoCorre` | JSON con `cifrado: true`. | `Correr` devuelve error. | Esta entrega sigue en claro. |
| `TestDireccionSaleDeLaConfiguracion` | `borde-1` escucha un puerto libre, distinto de `8001`. | El log de `borde-1` lleva `direccion=` ese puerto. | La dirección no está escrita en el código: sale del JSON. |

Corrida del 26 dic, desde la raíz, después de `gofmt`:

```text
go test ./fase2/j03 -race -count=1
go test ./fase2/... -race -count=1
go run ./fase2/cmd/j03 -config fase2/config.json
```

Qué hace el código que se corrió: `Correr` lee `fase2/config.json` (`origen_http` `127.0.0.1:8000`, bordes `8001`/`8002`/`8003`, capacidad 160, `cifrado=false`) y pone `P20_TTL=3` en los hijos. Lanza el primario y los tres bordes. `cliente-1` pide `apunte.txt`, `apunte-2.txt`, otra vez `apunte.txt` y `apunte-3.txt`: al entrar el tercero sale `apunte-2.txt`. `PUT j03.txt` con `j03-v1`, miss y m=4 hit. `PUT` con `j03-v2`: el `GET` siguiente es `miss causa=invalidada`. Espera 4 s: `revalida renovo=si` y `hit`. Escribe `j03-v3` en disco sin `PUT`, espera 4 s: `revalida renovo=no bajo_otra=si` y `miss` versión 3. Cada nodo es un proceso. Al terminar, para a los hijos. `contenido/j03.txt` no queda.

Qué comprueba la corrida: `go test ./fase2/j03 -race -count=1` pasa, incluidas n=2, 3 y 4 y m=4. `go test ./fase2/... -race -count=1` pasó en la segunda corrida; la primera falló en `TestIntermediaColapsaPaqueteUnSoloGet` (el origen se suelta antes de ver `espera_bajada`; no es de F2-J03). La corrida real deja:

```text
38ff65 resultado=miss version=1 fuente=borde-1 bytes=50
007126 resultado=miss version=1 fuente=borde-1 bytes=73
bd0ce8 resultado=hit version=1 fuente=borde-1 bytes=50
c49c02 resultado=miss version=1 fuente=borde-1 bytes=76
77c170 resultado=miss version=1 fuente=borde-1 bytes=73
a77c67 resultado=miss version=1 fuente=borde-1 bytes=6
9826ce resultado=miss version=2 fuente=borde-1 bytes=6
0b0ad1 resultado=hit version=2 fuente=borde-1 bytes=6
f0ddfd resultado=miss version=3 fuente=borde-1 bytes=6
j03 recurso=j03.txt expulsion=apunte-2.txt ttl=3 cifrado=false fuente=borde-1
```

En `logs/borde-1.log`, `c49c02` anota `expulsion recurso=apunte-2.txt version=1 politica=LRU entra=apunte-3.txt bytes=73 entra_bytes=76`. `124785` es `invalidacion_recibida recurso=j03.txt version_local=1 version=2 habia_copia=si`. `9826ce` es `miss causa=invalidada version=1 estado=invalidada` y `guarda version=2`. `0b0ad1` es `miss causa=expirada`, `revalida … renovo=si` y `hit`. `f0ddfd` es `miss causa=expirada`, `revalida … version_origen=3 renovo=no bajo_otra=si` y `guarda version=3`. En `logs/origen.log`, `0b0ad1` responde `misma=si` y `f0ddfd` responde `version=3 misma=no`. `borde-2` y `borde-3` anotan los dos `invalidacion_recibida` y no bajan el archivo.

Por qué ese resultado demuestra F2-J03: el texto de invalidar se ve en el aviso que marca y no borra, y en el `GET` siguiente que no sirve la versión 1. El texto de revalidar se ve en las dos ramas: misma versión, `304` y `hit`; otra versión, cuerpo nuevo y `miss`. La expulsión se ve en el log con `politica=LRU` cuando el trío de 50+73+76 no cabe en 160. Origen, `borde-1` y `cliente-1` escribieron cada uno su log. `cifrado=false`. Esta corrida no simula un aviso perdido (F2-J04). F2-J03 queda en `[~]` hasta que Samy revise.

## fase2/j04

- Qué es: borde apagado e invalidación perdida con procesos separados (F2-J04). Un borde caído no impide el pedido. El aviso que no llega, y el que llega y no se aplica, quedan en el historial.
- Dónde: `fase2/j04/j04.go`. El ejecutable es `fase2/cmd/j04`. Se prueba con `go test ./fase2/j04`.
- Qué hace: `Correr` lee la configuración, lanza el primario, un proceso por cada borde y `cliente-1`. `borde-2` arranca con `-perder-avisos`. El cliente pide `apunte.txt` a `borde-1`. Se apaga `borde-1`. El `GET` siguiente anota `nodo_caido destino=borde-1` y lo resuelve `borde-2`. `PUT j04.txt` con `borde-1` apagado: el origen anota `nodo_caido destino=borde-1` y `sin_respuesta=borde-1`; `borde-1` no escribe; `borde-2` anota `invalidacion_perdida` y el origen lo pone en `perdido=`. El cliente baja `j04.txt` por `borde-2`. Un segundo `PUT` sube a la versión 2; `borde-2` vuelve a perder el aviso; el `GET` es `hit` de la versión 1. Tras cada resolución hay m=4 `hit`. Hacen falta al menos dos bordes. `cifrado=true` no arranca.
- Por qué: `TestBordeCaidoPasaAlOtro` y `TestInvalidacionPerdidaYBordeQueNoEsta` cubren el selector y las tres columnas del origen, con nodos falsos o en el mismo proceso. F2-J04 pide procesos separados y evidencia en `logs/`. `-perder-avisos` en `cmd/borde` hace falta porque el interruptor vive en el proceso del borde. La decisión está en `docs/fase2/decisiones.md`, entrada del 26 dic «Borde apagado e invalidación perdida».
- Para qué se usa: dejar visto que el lector sigue recibiendo el archivo si un borde no está, y que cada forma de perder el aviso deja su huella. Partir el origen es F2-J05. Las tres pautas son F2-J13.
- Qué no hace: no espera el TTL para revalidar la copia vieja, no parte el origen, no corre las tres pautas y no arranca el respaldo.

### Qué comprueban las pruebas

Están en `fase2/j04/j04_test.go`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestBordeApagadoEInvalidacionPerdida` | Con n=2, 3 y 4 bordes, pide, apaga `borde-1`, vuelve a pedir, publica dos veces y pide otra vez. Tras cada resolución, m=4 `hit`. | El cliente anota el fallo de `borde-1` y resuelve en `borde-2`. El origen deja `sin_respuesta` con `borde-1` y `perdido=borde-2`. `borde-2` anota `invalidacion_perdida`. | Un borde apagado no corta el pedido. Las dos huellas de la invalidación perdida quedan en `logs/`. El tamaño de N no cambia ese camino. |
| `TestCifradoTrueNoCorre` | JSON con `cifrado: true`. | `Correr` devuelve error. | Esta entrega sigue en claro. |
| `TestHaceFaltaDosBordes` | JSON con un solo borde. | `Correr` devuelve error. | No se puede apagar el único borde y resolver en otro. |
| `TestDireccionSaleDeLaConfiguracion` | `borde-1` escucha un puerto libre, distinto de `8001`. | El log de `borde-1` lleva `direccion=` ese puerto. | La dirección no está escrita en el código: sale del JSON. |

Corrida del 26 dic, desde la raíz, después de `gofmt`:

```text
go test ./fase2/j04 -race -count=1
go test ./fase2/... -race -count=1
go run ./fase2/cmd/j04 -config fase2/config.json
```

Qué hace el código que se corrió: `Correr` lee `fase2/config.json` (`origen_http` `127.0.0.1:8000`, bordes `8001`/`8002`/`8003`, `cifrado=false`). Lanza el primario y los tres bordes; `borde-2` lleva `-perder-avisos`. `cliente-1` pide `apunte.txt`: miss por `borde-1`. Se apaga `borde-1`. El cliente pide otra vez: `nodo_caido`, miss por `borde-2`, m=4 hit. `PUT j04.txt` versión 1 y versión 2. Cada `GET` de `j04.txt` pasa por `borde-2` porque `borde-1` sigue apagado. Tras el segundo `PUT`, el `GET` es `hit` de la versión 1. Cada nodo es un proceso. Al terminar, para a los hijos. `contenido/j04.txt` no queda.

Qué comprueba la corrida: `go test ./fase2/j04 -race -count=1` pasa, incluidas n=2, 3 y 4 y m=4. `go test ./fase2/... -race -count=1` pasó en la segunda corrida; la primera falló en `TestArranqueProcesosSeparados` (`borde-3` no llegó a `listo`; no es de F2-J04). La corrida real deja:

```text
ea0ea5 resultado=miss version=1 fuente=borde-1 bytes=50
58c09c resultado=miss version=1 fuente=borde-2 bytes=50
9c96fd resultado=miss version=1 fuente=borde-2 bytes=6
d36ef4 resultado=hit version=1 fuente=borde-2 bytes=6
j04 recurso=j04.txt apagado=borde-1 pierde=borde-2 cifrado=false fuente=borde-2
```

En `logs/cliente-1.log`, `58c09c` anota `solicitud … fuente=borde-1`, `nodo_caido destino=borde-1`, `solicitud … fuente=borde-2` y `respuesta … fuente=borde-2`. En `logs/origen.log`, `6e49bb` y `266860` anotan `nodo_caido destino=borde-1` e `invalidar … bordes=borde-3 perdido=borde-2 sin_respuesta=borde-1`. En `logs/borde-2.log`, `6e49bb` es `invalidacion_perdida recurso=j04.txt version=1` y `266860` es `invalidacion_perdida … version_local=1 version=2`; `d36ef4` es `hit recurso=j04.txt version=1 estado=fresca`. `logs/borde-1.log` termina en el `guarda` de `ea0ea5`: no hay `invalidacion_perdida` ni aviso de `j04.txt`. `borde-3` anota `invalidacion_recibida` y no atiende al cliente.

Por qué ese resultado demuestra F2-J04: con `borde-1` apagado el cliente no se quedó sin archivo: anotó el fallo y `borde-2` entregó `apunte.txt`. El `PUT` con `borde-1` caído dejó en el origen la huella del aviso que no obtuvo respuesta; `borde-1` no escribió nada, porque no recibió el `POST`. El mismo `PUT` llegó a `borde-2`, que no aplicó el aviso, anotó `invalidacion_perdida` y siguió sirviendo la versión 1 cuando el origen ya tenía la 2. Origen, bordes y cliente escribieron cada uno su log. `cifrado=false`. Esta corrida no parte el origen (F2-J05). F2-J04 queda en `[~]` hasta que Samy revise.

## fase2/j05

- Qué es: partición de `borde-1` contra el origen, con procesos separados (F2-J05). Dentro de `STALE_LIMIT` se sirve la copia vencida. Fuera se rechaza.
- Dónde: `fase2/j05/j05.go`. El ejecutable es `fase2/cmd/j05`. Se prueba con `go test ./fase2/j05`.
- Qué hace: `Correr` lee la configuración, pone `P20_TTL=3` y `P20_STALE_LIMIT=4`, lanza el primario, un proceso por cada borde y `cliente-1`. Hacen falta al menos dos bordes. `borde-1` pide al origen por un cable TCP y el origen le avisa por otro. Cerrar esos cables deja origen y `borde-1` vivos: el mensaje no pasa. `PUT j05.txt` versión 1, `GET` miss y m=4 `hit`. Se corta. El `GET` con la copia aún fresca es `hit`. `PUT` versión 2: el origen anota `nodo_caido destino=borde-1` y `sin_respuesta=borde-1`; `borde-2` recibe el aviso. A los 4 s, `sirve_obsoleta` de la versión 1, edad 1. A los 5 s más, `borde-1` anota `rechaza causa=supera_limite` edad 6 y `borde-2` entrega la versión 2. Se reparan los cables: `borde-1` revalida, ve otra versión y guarda la 2. `cifrado=true` y `jerarquia=true` no arrancan.
- Por qué: `TestR07StaleDentroYFuera` cubre el límite con un origen falso en el mismo proceso. F2-J05 pide el corte de comunicación con los dos programas vivos (`docs/fase2/diseno-nativo.md`, sección 7). Matar el origen no es esa partición. `iptables` pide root. Los cables cierran el puerto y el mensaje deja de pasar. El `PUT` durante el corte muestra que el origen sigue publicando y que `borde-1` no se enteró. La decisión está en `docs/fase2/decisiones.md`, entrada del 26 dic «Partición: servir dentro de STALE_LIMIT y rechazar fuera».
- Para qué se usa: dejar visto, en `logs/`, las dos ramas del contrato cuando el origen no contesta. Las tres pautas son F2-J13.
- Qué no hace: no apaga el origen, no aísla a todos los bordes, no corre las tres pautas y no arranca el respaldo.

### Qué comprueban las pruebas

Están en `fase2/j05/j05_test.go`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestParticionStaleDentroYFuera` | Con n=2, 3 y 4 bordes, llena `borde-1`, corta el camino, pide dentro y fuera del límite. Tras el miss, el hit fresco y el `sirve_obsoleta` hay m=4 pedidos. | El cliente ve `sirve_obsoleta`. `borde-1` anota `causa=supera_limite`. El rechazo pasa a `borde-2`. | Con origen y borde vivos, la copia se entrega dentro del límite y se rechaza fuera. El tamaño de N no cambia ese camino. |
| `TestCifradoTrueNoCorre` | JSON con `cifrado: true`. | `Correr` devuelve error. | Esta entrega sigue en claro. |
| `TestHaceFaltaDosBordes` | JSON con un solo borde. | `Correr` devuelve error. | No se puede partir el único borde y resolver en otro. |
| `TestDireccionSaleDeLaConfiguracion` | `borde-1` escucha un puerto libre, distinto de `8001`. | El log de `borde-1` lleva `direccion=` ese puerto. | La dirección no está escrita en el código: sale del JSON. |

Corrida del 26 dic, desde la raíz, después de `gofmt`:

```text
go test ./fase2/j05 -race -count=1
go test ./fase2/borde -race -count=20 -run 'TestIntermediaColapsaPaqueteUnSoloGet'
go test ./fase2/... -race -count=1
go run ./fase2/cmd/j05 -config fase2/config.json
```

Qué hace el código que se corrió: `Correr` lee `fase2/config.json` (`origen_http` `127.0.0.1:8000`, bordes `8001`/`8002`/`8003`, `cifrado=false`). Lanza el primario y los tres bordes. `borde-1` anota `siguiente=` el cable de bajada. `PUT j05.txt` versión 1. `cliente-1` pide: miss por `borde-1`, m=4 hit. Se cierran los cables. Hit fresco. `PUT` versión 2. Espera 4 s: `sirve_obsoleta`. Espera 5 s: `borde-1` rechaza y `borde-2` entrega la versión 2. Se reparan los cables: `borde-1` revalida y guarda la 2. Cada nodo es un proceso. Al terminar, para a los hijos. `contenido/j05.txt` no queda.

Qué comprueba la corrida: `go test ./fase2/j05 -race -count=1` pasa, incluidas n=2, 3 y 4 y m=4. `go test ./fase2/borde -race -count=20 -run 'TestIntermediaColapsaPaqueteUnSoloGet'` pasa. `go test ./fase2/... -race -count=1` pasó después de ese arreglo; las dos corridas anteriores de todo el módulo fallaron en `TestIntermediaColapsaPaqueteUnSoloGet` (el origen se soltaba antes de ver `espera_bajada`). La primera de esas dos también falló en `TestParticionStaleDentroYFuera` n=4 (`PUT` v2 con plazo de 2 s); el cliente HTTP de la corrida usa ahora el plazo de `Correr`. La corrida real deja:

```text
e0cd6d resultado=miss version=1 fuente=borde-1 bytes=6
2303db resultado=hit version=1 fuente=borde-1 bytes=6
4edcd7 resultado=sirve_obsoleta version=1 fuente=borde-1 bytes=6
01e23c resultado=miss version=2 fuente=borde-2 bytes=6
f2fb1c resultado=miss version=2 fuente=borde-1 bytes=6
j05 recurso=j05.txt ttl=3 stale=4 cifrado=false fuente=borde-2
```

En `logs/borde-1.log`, `2303db` es `hit` con la partición ya cortada. `4edcd7` anota `nodo_caido destino=siguiente`, `origen_no_responde … edad_segundos=1 stale_limit=4` y `sirve_obsoleta … version=1`. `01e23c` anota `origen_no_responde … edad_segundos=6` y `rechaza causa=supera_limite`. `f2fb1c` anota `revalida … version_local=1 version_origen=2 renovo=no bajo_otra=si` y `guarda version=2`. En `logs/origen.log`, `f2ad75` publica la versión 2, anota `nodo_caido destino=borde-1` e `invalidar … bordes=borde-2,borde-3 perdido=- sin_respuesta=borde-1`; `514c6d` responde `version=2` al `GET` de quien publica. En `logs/borde-2.log`, `f2ad75` es `invalidacion_recibida recurso=j05.txt version=2` y `01e23c` es `miss` y `guarda version=2`. En `logs/cliente-1.log`, `01e23c` pide a `borde-1` y después a `borde-2`. `borde-1` no anota `invalidacion_recibida` de la versión 2. La copia no se borra.

Por qué ese resultado demuestra F2-J05: origen y `borde-1` siguieron escuchando (`8000`/`8100` y `8001`). El `PUT` de la versión 2 llegó al origen y no a `borde-1`. Dentro del límite el lector recibió la versión 1, que era la que el borde tenía. Fuera, ese borde rechazó y la copia siguió guardada; `borde-2`, que sí veía al origen, entregó la versión 2. Al volver el camino, el siguiente pedido puso la copia al día. Origen, bordes y cliente escribieron cada uno su log. `cifrado=false`. Esta corrida no cubre las tres pautas (F2-J13). F2-J05 queda en `[~]` hasta que Samy revise.

## fase2/j13

- Qué es: las tres pautas con procesos separados (F2-J13). Un origen, N bordes y M clientes. Varios clientes en un mismo borde, cada uno con su archivo. Varios bordes contra el origen a la vez, cada uno con el suyo.
- Dónde: `fase2/j13/j13.go`. El ejecutable es `fase2/cmd/j13`. Se prueba con `go test ./fase2/j13`.
- Qué hace: `Correr` llama a `arranque.Arrancar` (N y M del JSON). Para los clientes en `-esperar`. Cada cliente pide con `-borde` contra la dirección de su borde. Pauta del origen: N clientes, N bordes, N archivos distintos, a la vez. Pauta del borde: `cliente-1` y `cliente-M` van a `borde-1`, archivos distintos, a la vez. Después cada uno de los M clientes hace m=4 `hit`. Comprueba `pedido_id` único, el recurso en el historial de ese id y que no aparezca el archivo de otro. `cifrado=true` y `jerarquia=true` no arrancan. Hacen falta al menos dos bordes, dos clientes y M ≥ N.
- Por qué: `TestVariosClientesAlaVezCadaUnoElSuyo` y `TestVariosBordesAlaVezCadaUnoElSuyo` cubren las pautas con nodos falsos o en el mismo proceso. F2-J13 pide la corrida real, N=3 y M=4, evidencia en `logs/`. El arranque de F2-J12 deja los clientes en `-esperar`; hay que pararlos para que pidan. `-borde` hace falta porque el selector, sin esa bandera, empieza siempre por el primero de la lista. La decisión está en `docs/fase2/decisiones.md`, entrada del 26 dic «Las tres pautas con N=3 y M=4».
- Para qué se usa: dejar verdes, antes del congelado, las tres pautas de la entrega. F3-J05 las vuelve a correr sobre el sistema congelado.
- Qué no hace: no arranca el respaldo, no usa jerarquía, no parte el origen y no cifra.

### Qué comprueban las pruebas

Están en `fase2/j13/j13_test.go`.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestTresPautasProcesosSeparados` | Con n=2, 3 y 4 bordes y m=4 clientes, corre las dos pautas y m=4 hit por cliente. Archivos `j13-1.txt`… distintos. | El origen responde al menos n `GET`. `borde-1` atiende los dos archivos. `cliente-4` habla con `borde-1`. | Las pautas se cumplen con procesos separados. El tamaño de N no cambia ese camino. |
| `TestCifradoTrueNoCorre` | JSON con `cifrado: true`. | `Correr` devuelve error. | Esta entrega sigue en claro. |
| `TestHaceFaltaDosClientes` | JSON con un solo cliente. | `Correr` devuelve error. | No hay dos pedidos a la vez al mismo borde. |
| `TestDireccionSaleDeLaConfiguracion` | `borde-1` escucha un puerto libre, distinto de `8001`. | El log de `borde-1` lleva `direccion=` ese puerto. | La dirección no está escrita en el código: sale del JSON. |

Corrida del 26 dic, desde la raíz, después de `gofmt`:

```text
go test ./fase2/j13 -race -count=1
go test ./fase2/... -race -count=1
go run ./fase2/cmd/j13 -config fase2/config.json
```

Qué hace el código que se corrió: `Arrancar` lee `fase2/config.json` (3 bordes, 4 clientes, `cifrado=false`). Deja `listo` en origen, tres bordes y cuatro clientes. `PararClientes` deja origen y bordes. `cliente-1` pide `apunte.txt` a `borde-1`, `cliente-2` `apunte-2.txt` a `borde-2`, `cliente-3` `apunte-3.txt` a `borde-3`, a la vez. Después `cliente-1` pide `apunte.txt` y `cliente-4` `apunte-2.txt`, los dos a `borde-1`, a la vez. Luego cada cliente hace 4 `hit`. Cada nodo es un proceso. Al terminar, para a los hijos.

Qué comprueba la corrida: `go test ./fase2/j13 -race -count=1` pasa, incluidas n=2, 3 y 4 y m=4. `go test ./fase2/... -race -count=1` pasa. La primera prueba de J13 falló porque el `pedido_id` se leía de la primera línea del cliente, que es el `listo` del registro; ahora se lee la línea `resultado=`. La corrida real deja:

```text
0cb0cf resultado=miss version=1 fuente=borde-1 bytes=50
39f478 resultado=miss version=1 fuente=borde-2 bytes=73
fd1f83 resultado=miss version=1 fuente=borde-3 bytes=76
7b563b resultado=hit version=1 fuente=borde-1 bytes=50
51099b resultado=miss version=1 fuente=borde-1 bytes=73
j13 n=3 m=4 cifrado=false pauta_origen=0cb0cf,39f478,fd1f83 pauta_borde=7b563b,51099b
```

En `logs/origen.log`, `0cb0cf` responde `apunte.txt`, `39f478` responde `apunte-2.txt` y `fd1f83` responde `apunte-3.txt`, los tres a las `16:20:35.216`. En `logs/borde-1.log`, `0cb0cf` es miss y guarda de `apunte.txt`; `7b563b` es `hit` de `apunte.txt`; `51099b` es miss, `pide_origen` y guarda de `apunte-2.txt`. El historial de `7b563b` no nombra `apunte-2.txt`. El de `51099b` no nombra `apunte.txt`. `cliente-1` anota `fuente=borde-1`; `cliente-2` `fuente=borde-2`; `cliente-3` `fuente=borde-3`; `cliente-4` `fuente=borde-1`. Los hit siguientes no suman otro `responde` en el origen, salvo el miss de `51099b`.

Por qué ese resultado demuestra F2-J13: hay un origen, N=3 y M=4, leídos del JSON. Los tres bordes pidieron al origen a la vez y cada uno recibió su archivo: el origen anotó tres `responde` con tres `pedido_id` y tres recursos. Dos clientes coincidieron en `borde-1` y cada uno recibió el suyo: uno `hit` de 50 bytes y otro `miss` de 73. Cada cliente abrió el `GET` contra la dirección de su borde. El historial sigue cada pedido por su `pedido_id` y no lo cruza con el archivo de otro. `cifrado=false`. F2-J13 queda en `[~]` hasta que Samy revise.

## fase2/cmd

- Qué es: los ejecutables. Un proceso por nodo, más el arranque que los lanza y las corridas de F2-J01, F2-J02, F2-J03, F2-J04, F2-J05, F2-J10 y F2-J13.
- Dónde: `fase2/cmd/origen/main.go`, `fase2/cmd/borde/main.go`, `fase2/cmd/cliente/main.go`, `fase2/cmd/arranque/main.go`, `fase2/cmd/linea/main.go`, `fase2/cmd/j01/main.go`, `fase2/cmd/j02/main.go`, `fase2/cmd/j03/main.go`, `fase2/cmd/j04/main.go`, `fase2/cmd/j05/main.go`, `fase2/cmd/j10/main.go`, `fase2/cmd/j13/main.go`. No tienen pruebas propias: `go test ./fase2/cmd/...` imprime `?`. Se comprueba que compilan con `go build`.
- Qué hace: `cmd/origen` lee `-config` y `-rol`, abre el canal con `transporte.Escuchar` y `protocolo.Servir`, y el puerto `net/http` de quien publica. El respaldo, al arrancar, llama a `PonerseAlDia`. `cmd/borde -nombre borde-1` abre la dirección del lector y el canal de avisos; `-nombre intermedia` abre solo el canal, reconcilia y reenvía avisos; `-perder-avisos` deja el aviso sin aplicar. `cmd/cliente` pide cada recurso de la línea de órdenes y imprime el resultado; con `-esperar` anota `listo` y se queda vivo (F2-J12); con `-borde` ese nombre queda primero en el selector (F2-J13). `cmd/arranque` llama a `fase2/arranque`. `cmd/linea -rol escucha|envia` es un lado de F2-J01. `cmd/j01` lanza los dos. `cmd/j02` llama a `fase2/j02`. `cmd/j03` llama a `fase2/j03`. `cmd/j04` llama a `fase2/j04`. `cmd/j05` llama a `fase2/j05`. `cmd/j10` llama a `fase2/j10`. `cmd/j13` llama a `fase2/j13`.
- Por qué: la caché no abre sockets. El ejecutable lee la configuración, arma el nodo y escucha. En Docker, `docker/entrada.sh` llama a uno de estos programas.
- Qué no hace: no decide hit, miss, versión ni `STALE_LIMIT`. Eso vive en los paquetes. No resuelve nombres.

## F2-J06, corrida del 26 dic

Qué hace el código que se recorrió: cada archivo de `fase2/` tiene cabecera; cada función o tipo público dice qué entra, qué sale y qué hace si el otro nodo no contesta. El mapa de esta página nombra cada pieza: transporte, registro, protocolo, config, origen, borde, cliente, arranque, los `cmd` y la imagen de Docker.

Qué comprueba la corrida: `gofmt` y `go test ./fase2/... -race -count=1` desde la raíz. Los paquetes con pruebas imprimen `ok`. Los tres `cmd` imprimen `?` porque no tienen archivo de pruebas.

Por qué el `ok` lo demuestra: un comentario no cambia el comportamiento. Si al completar las cabeceras se hubiera roto un archivo, `gofmt` o `go test` no habrían terminado en `ok`. Esta corrida no sustituye la revisión de Samy ni F2-J13.

## Pruebas del colapso que esperan a quien se une, corrida del 26 dic

Desde la raíz, después de `gofmt -w fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=30 -run 'TestVariosClientesAlaVezCadaUnoElSuyo|TestAvisoVersionMenorNoPisaAnotacion|TestColapsaMismoNombreAusente'
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	7.227s
go test ./fase2/... -race -count=1
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/arranque	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/borde	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/cliente	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/j01	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/linea	[no test files]
?   	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cmd/origen	[no test files]
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque	4.415s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	11.459s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.080s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.029s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/linea	2.200s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	1.390s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	2.912s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.022s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	1.770s
go test ./fase2/borde -race -count=3
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	31.219s
```

Qué hace el código que se corrió: el mismo `Pedir` y el mismo `enVuelo`. El cambio está en las pruebas. En cada una, el origen se frena en el nombre que se quiere colapsar. El primero pide. Cuando el origen ya recibió ese `GET`, se lanzan los demás y se espera a ver los n−1 `espera_bajada`. Recién entonces se suelta el origen.

Qué comprueban las pruebas: `TestVariosClientesAlaVezCadaUnoElSuyo` corre con n=2, 3 y 4 y m=4. Los n del mismo nombre ausente son `miss`, comparten una bajada y el origen pasa a n+2. `TestColapsaMismoNombreAusente` corre con n=2, 3 y 4: todos `miss` con `hola` y un solo `GET`. `TestAvisoVersionMenorNoPisaAnotacion` corre con n=2, 3 y 4: tras los avisos la anotación sigue en 3; los n de la bajada de versión 2 reciben `miss` con `dos`; el log tiene `no_guarda causa=aviso_en_vuelo`; el origen vio un solo `GET` de esa bajada; el pedido siguiente vuelve a bajar.

Por qué el `ok` lo demuestra: si un pedido tardío llegara después de guardar el nombre ausente, sería `hit` y `comprobarTodosElMismo` fallaría; si la bajada invalidada de versión 2 no se colapsara, el origen vería más de un `GET` de esa bajada; si la anotación bajara a 2, esa versión se guardaría y el pedido siguiente sería `hit`. Antes de este cambio, `pedirJuntos` a veces dejaba a uno fuera de esa ventana: en F2-J01, `c4-2` recibió `hit` de `e.txt`; en 40 corridas, la bajada de versión 2 vio 3 `GET`; en la corrida de todo el módulo de esta sentada, `j3` recibió `hit` de `apunte.txt`. Sigue siendo un origen falso. F2-R19 y F2-R20 siguen en `[~]` hasta que Samy vuelva a revisar.

## Tres fallos del fallo parcial, corrida del 26 dic

Pruebas en `fase2/borde/fallos_test.go`. Con el código anterior fallan todas las de esta tabla.

| Prueba | Qué monta | Qué exige |
|---|---|---|
| `TestClienteEsperaSirveObsoletaConOrigenColgado` | Cliente real, copia vencida, origen que acepta y calla. | `sirve_obsoleta` del primer borde tras un plazo, sin `timeout` en el cliente. |
| `TestClienteEsperaDosIntentosConRespaldoColgado` | Lo mismo, con primario y respaldo callados. | `sirve_obsoleta` tras dos plazos. |
| `TestClienteEsperaSirveObsoletaConIntermedia` | Lo mismo, con intermedia y n=2, 3 y 4 bordes. | `sirve_obsoleta` a través de la intermedia. |
| `TestRespaldoVacioNoBorraLaCopia` | Primario muerto y respaldo que no conoce el archivo; m=4 pedidos. | Los cuatro `sirve_obsoleta`; un nombre sin copia es `rechaza`; no hay `borra` ni `guarda_ausencia`. |
| `TestBorradoDelRespaldoCuentaSegunSuVersion` | El respaldo sabe un borrado en versión 2; la copia es la 1 o la 3. | Con copia 1, `file_doesnt_exist`; con copia 3, `sirve_obsoleta`. |
| `TestReconciliarNoTiraPorRespaldoAtrasado` | Borde que rearranca con volumen, primario muerto, respaldo sin un archivo y con el otro atrasado. | Los dos siguen siendo `hit`. |
| `Test404ViejoNoBorraLaCopiaNueva` | El `404` de p1 queda retenido; llega el aviso de v1 y p2 la guarda; se suelta el `404`. | p1 recibe `file_doesnt_exist`; p3 y p4 son `hit` de v1; el origen vio 2 `GET`. |

Con procesos separados en una máquina, `timeout_segundos` 2 y copias v1 vencidas:

| Ejemplo | Antes | Ahora |
|---|---|---|
| Origen congelado con `SIGSTOP` | `rechaza` a los 6 s | `sirve_obsoleta` de `borde-1` en 2,01 s, una `solicitud` |
| Primario y respaldo congelados | no se midió | `sirve_obsoleta` en 4,01 s, una `solicitud` |
| Origen congelado, con intermedia | no se midió | `sirve_obsoleta` en 2,01 s, una `solicitud` |
| Primario muerto, respaldo recién arrancado y vacío | `file_doesnt_exist`, copia borrada | `sirve_obsoleta` dos veces seguidas; sin copia, `rechaza` |
| Primario muerto, el respaldo sabe el `DELETE` y el borde perdió el aviso | no se midió | `file_doesnt_exist` |
| `404` retenido hasta después de guardar v1 | no se midió | los dos pedidos siguientes, `hit` de v1 |

`go vet ./...` y `go test -race ./...` pasan. No se corrió en Docker.

## Cierre de observaciones y revisiones, corrida del 28 dic

- Qué es: los cambios que cierran las observaciones de Rubén sobre el código de Samy, las pruebas abarcadoras del 21 dic, y las corridas con las que Samy revisó el trabajo de Rubén.
- Dónde: `fase2/registro/registro.go`, `fase2/origen/origen.go`, `fase2/config/config.go`, `fase2/config.respaldo.json`, y las pruebas `fase2/origen/abarcadoras_test.go`, `fase2/cliente/abarcadora_test.go`, `fase2/config/respaldo_test.go`, más las añadidas en `registro_test.go` y `protocolo_test.go`.
- Qué hace: `Registrar` dice por `stderr` (`registro_fallo`) y cuenta en `Fallos()` cada línea que no llegó al `.log`. El `DELETE` de un nombre ausente anota `responde ... metodo=DELETE`. Si `.estado.json` no se puede guardar, el aviso y la réplica salen igual y la respuesta es `500`. `Validar` exige IP literal en todas las direcciones; `ParaRespaldo` no deja que primario y respaldo compartan carpeta en la misma IP.
- Por qué: entradas del 28 dic en `docs/fase2/decisiones.md`: «El fallo de escritura del historial se ve y no detiene el nodo», «Observaciones de Rubén sobre el origen: qué cambió y qué queda como límite» y «Toda dirección es una IP literal, y el respaldo no comparte carpeta en la misma máquina».
- Para qué se usa: cerrar F2-S01, S02, S04, S06 a S09 y S21 a S23, y dar a F2-J16 y F2-J17 su parte sin Docker.
- Qué no hace: no cambia el borde ni el transporte de Rubén. No corre nada en Docker.

### Qué comprueban las pruebas

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `registro` `TestFalloDeEscrituraSeVe` | Pone un archivo donde iría la carpeta de logs y registra con n = 2, 3 y 4 goroutines, m = 4 líneas cada una. | 36 fallos contados, 36 líneas `registro_fallo` con la línea perdida, y las 36 líneas en la consola. | El fallo de disco se ve en el momento y el nodo sigue. |
| `protocolo` `TestNodoCaidoNoReintenta` | `Pedir` a un puerto cerrado con plazo de 2 s; n = 1, 2, 3 y 4 llamadores, m = 4. | `nodo_caido` en menos de 500 ms cada vez. | No hay reintento con pausa ni espera del plazo entero. |
| `origen` `TestCanalVariosBordesRespuestaRevalidacionYMismoNombre` | Por el canal, n = 2, 3 y 4 bordes, m = 4: cada uno pide su archivo, lo revalida, pide un ausente y pide `comun.txt`, mientras se publica `otro.txt`. | Cada respuesta es la de su pedido; el `304` trae `X-Version` y `X-Misma: si`; cada `pedido_id` tiene exactamente una línea `responde` con su recurso. | F2-S21 y F2-S07 por el canal: ni cruce de archivos ni de `pedido_id`, también con el mismo nombre a la vez. |
| `origen` `TestCanalRevalidaTrasPutIgualYTrasDelete` | `PUT` del mismo contenido y revalidar con la versión vieja; `DELETE` y revalidar; `DELETE` de un ausente. | `200` con la versión 2 y `X-Misma: no`; `404` con `X-Version: 3`; borrar otra vez lo ya borrado: `404` y una línea `responde ... metodo=DELETE`. Desde el 1 ene, borrar lo que nunca existió deja `404` con `X-Version: 1`. | El contrato de la revalidación en los casos que faltaban, y el historial del `DELETE` ausente (F2-S04). El 1 ene el `DELETE` de un nombre desconocido anota el borrado. |
| `origen` `TestInvalidacionListaEnteraConTimeout` | n = 2, 3 y 4 bordes que aplican, uno que contesta `202`, uno que acepta y calla, y uno cerrado; `PUT` y `DELETE` con los n bordes leyendo. | `bordes=` solo los n; `perdido=`, `timeout destino=` y `nodo_caido destino=` cada uno con su nodo; la publicación tarda menos de dos plazos. | F2-S06 y F2-S09: la lista entera, las tres causas separadas y un solo intento por destino. |
| `origen` `TestSiElEstadoNoSeGuardaElAvisoSaleIgual` | Hace fallar la escritura de `.estado.json` y publica. | `500`, `X-Version: 2`, el borde recibe el aviso de la versión 2 y el historial dice `no_persiste`. | Un borde no se queda con la versión anterior como fresca. |
| `origen` `TestPrimarioYRespaldoConLectoresALaVez` | n = 2, 3 y 4 publicadores con m = 4 cambios, y n bordes leyendo el primario; después se pregunta al respaldo por el canal. | Los almacenes coinciden; `304` con `X-Version` y `X-Misma`; `404` sin `X-Version` de un nombre que nunca existió; `403` a `PUT` y `DELETE`. | F2-S22 y F2-S23 con lectores, y que el respaldo no publica tampoco por el canal. |
| `cliente` `TestTresBordesUnoCaidoVariosClientes` | Origen real, tres bordes reales, `borde-1` apagado; n = 2, 3 y 4 clientes, m = 4 archivos cada uno. | Todos reciben su archivo de `borde-2`; cada cliente anota `nodo_caido destino=borde-1` una vez; el origen responde 4 veces, una por archivo. | F2-S08 con nodos reales: el selector recuerda, y nadie llega al origen si no es por un borde. |
| `config` `respaldo_test.go` (cinco pruebas) | Carga `config.respaldo.json` y `config.docker.json`; prueba la misma carpeta en la misma IP y en otra; cambia cada dirección por un nombre. | El respaldo usa `contenido-respaldo`; el JSON de Docker nombra `172.28.0.11`; misma IP y misma carpeta no arranca; ningún nombre arranca. | Las observaciones (2), (3) y (4) de F2-S22 y la (3) de F2-S08. |

Corrida del 28 dic, desde la raíz: `gofmt -l fase2` sin salida, `go vet ./...` sin salida y `go test -race -count=1 ./...` con `ok` en los 19 paquetes.

Qué hace el código que se corrió: el origen atiende el canal con `CanalHandler`, y las pruebas le hablan con `protocolo.Pedir`, que es lo que usa un borde. Qué comprueban: lo de la tabla. Por qué el `ok` lo demuestra: cada prueba exige el cuerpo, la versión y la línea del historial de cada pedido por separado; si el origen cruzara dos respuestas, reintentara un aviso o dejara pasar un nombre, alguna exigencia fallaría. `-race` no marcó ningún acceso sin cerrojo.

### Corrida del respaldo con el JSON de la entrega (F2-S22, F2-S23 y la parte local de F2-J16)

Procesos reales con `fase2/config.respaldo.json`, sin cambiarlo: `origen -rol primario`, `origen -rol respaldo` y `borde -nombre borde-1`, en una carpeta de trabajo con una copia de `contenido/`.

1. Con el respaldo apagado se crea `nuevo.txt`, se modifica `a.txt` y se borra `apunte-2.txt`; `apunte-3.txt` no se toca. Las tres respuestas traen `X-Respaldo: sin_respuesta` y el historial del origen dice `nodo_caido destino=respaldo` y `replica ... resultado=sin_respuesta`.
2. Al levantar el respaldo: `pide_bitacora desde=6 lineas=5 archivos=3 aplicado_hasta=11 resultado=al_dia`. Son cinco líneas y no tres porque el alta y la baja mueven también `indice.txt`. `apunte-3.txt` no viaja.
3. `GET` al HTTP del respaldo (`8010`): `nuevo.txt` versión 1, `a.txt` versión 2 con el cuerpo nuevo, `apunte-2.txt` `404` con `X-Version: 2`. `PUT` al respaldo: `403`.
4. Con el primario apagado, `borde-1` sin copia pide `nuevo.txt`: `nodo_caido destino=siguiente`, y `guarda recurso=nuevo.txt version=1`; el respaldo anota `responde`. El pedido siguiente, de otro archivo, anota `primario_apartado ... destino=respaldo` y tarda 0,01 s.

Qué demuestra: la corrida simétrica de F2-J16 y su parte de lectura, con el archivo de configuración de la entrega y sin memoria compartida. Lo que la casilla dice de publicar con el primario caído no aplica desde «Un solo escritor». Falta la misma corrida en Docker.

### Prueba manual con el navegador (F2-S05)

Origen y `borde-1` con `fase2/config.json`. En el navegador, `http://127.0.0.1:8001/apunte.txt` muestra «Apunte de prueba para el origen. Version inicial.»; al recargar, lo mismo. `borde-1.log`: `miss`, `pide_origen` y `guarda` en la primera, `hit ... estado=fresca` en la segunda. `http://127.0.0.1:8001/no-existe.txt` da `404`, y `/indice.txt` muestra los tres nombres. Después `cliente -nombre cliente-1 apunte.txt`, cuatro veces: cuatro `hit` de `borde-1`, y el origen no anota otro `GET` de `apunte.txt` (tiene uno solo).

Una cosa que el navegador hace por su cuenta: pide `/favicon.ico`. El borde lo trata como cualquier nombre: `miss`, `404` del origen y marca de ausencia de 10 s, así que los siguientes son `hit estado=ausente` y no llegan al origen.

Qué demuestra: un lector que no es nuestro cliente recibe el archivo con un `GET` normal y el borde anota ese pedido. No es F2-S20: ahí el navegador tiene que resolver `cdn.ejemplo.com` con nuestro DNS, y eso pide cambiar el resolver del sistema.

Corrida del 31 dic, Rubén. Origen y `borde-1` con `fase2/config.json`. El navegador abre `http://127.0.0.1:8001/apunte.txt` y muestra «Apunte de prueba para el origen. Version inicial.»; al recargar, lo mismo. En `logs/borde-1.log`:

```text
12:07:05.224 borde-1 pedido=44b687 miss recurso=apunte.txt causa=no_esta
12:07:05.224 borde-1 pedido=44b687 pide_origen recurso=apunte.txt
12:07:05.226 borde-1 pedido=44b687 guarda recurso=apunte.txt version=1 bytes=50 expira=12:07:36
12:07:22.985 borde-1 pedido=986b11 hit recurso=apunte.txt version=1 estado=fresca
```

El origen, en `logs/origen.log`, anota un solo `responde recurso=apunte.txt` de ese archivo (`44b687`). Después `go run ./fase2/cmd/cliente -config fase2/config.json -nombre cliente-1 -borde borde-1 apunte.txt`, cuatro veces:

```text
40fafb resultado=hit version=1 fuente=borde-1 bytes=50
bf50d4 resultado=hit version=1 fuente=borde-1 bytes=50
72e6e8 resultado=hit version=1 fuente=borde-1 bytes=50
9c63e0 resultado=hit version=1 fuente=borde-1 bytes=50
```

`borde-1` anota esos cuatro como `hit ... estado=fresca`. El origen no anota otro `GET` de `apunte.txt`. En esta corrida el navegador no pidió `/favicon.ico`. Un `GET` de `/favicon.ico` y de `/no-existe.txt` responden `404` `file_doesnt_exist`; el borde anota `miss`, `pide_origen` y `guarda_ausencia`.

Qué hace el código que se corrió: `cmd/origen` y `cmd/borde -nombre borde-1` escuchan en las IP de `fase2/config.json`. El `GET` del lector entra por `net/http` en `8001`. Si no hay copia, el borde baja del origen, guarda y entrega. Si la copia está fresca, entrega sin llamar al origen. Si el navegador no manda `X-Pedido-Id`, el borde lo crea. `cmd/cliente` repite el mismo `GET` contra ese borde. Qué comprueba la corrida: el navegador ve el archivo; el historial del borde anota el primer pedido y el de la recarga; el cliente automático obtiene cuatro `hit`; el origen solo responde una vez por `apunte.txt`. Por qué ese resultado demuestra F2-S05: si el navegador no recibiera el archivo, si el borde no anotara el pedido, o si cada `GET` siguiente volviera a bajar del origen, alguna de esas igualdades fallaría. F2-S05 queda en `[x]`.

### Corridas conjuntas repetidas por Samy (F2-J01, J02, J03, J04, J05, J10, J12, J13)

`go run ./fase2/cmd/<corrida> -config fase2/config.json`, una detrás de otra. Las ocho terminaron con salida 0.

| Corrida | Lo que dejó |
| --- | --- |
| J01 | `linea=hola-j01` en `j01-envia` y `j01-escucha`, `cifrado=false`, destino `127.0.0.1:8100`. |
| J02 | `miss=1 hit=4 origen_get=1`; el origen tiene una sola línea `responde`. |
| J10 | Versión 1, versión 2 tras el reemplazo, `file_doesnt_exist` y `borra` tras el `DELETE`; `borde put=405 delete=405 archivo=j10-v2`. |
| J13 | `n=3 m=4`; el origen respondió 4 veces (tres archivos, y `apunte-2.txt` también por `borde-1`); ningún cliente recibió el archivo de otro. |
| J04 | `nodo_caido destino=borde-1` en el cliente; `invalidacion_perdida` en `borde-2`; `invalidar ... bordes=borde-3 perdido=borde-2 sin_respuesta=borde-1`. |
| J03 | `expulsion recurso=apunte-2.txt politica=LRU`; `miss causa=invalidada`; `revalida ... renovo=si`; `revalida ... renovo=no bajo_otra=si` y versión 3. |
| J05 | `sirve_obsoleta ... edad_segundos=1 stale_limit=4`; `rechaza causa=supera_limite ... edad_segundos=6`; `sin_respuesta=borde-1`. |
| J12 | `topologia origen=1 bordes=3 clientes=4 cifrado=false`. |

Qué demuestra: lo que Rubén anotó el 26 dic se repite en otra máquina y con el código de hoy (directorio, índice y los cambios del 28 dic incluidos). Diferencia con sus notas: cada alta o baja deja además una línea `invalidar recurso=indice.txt`.

### Revisión de las pruebas de cierre (F2-J17)

`go test -race -count=1 ./fase2/borde ./fase2/origen` pasó el 28 dic. Cada punto de la casilla y la prueba que lo cubre:

| Punto de F2-J17 | Pruebas |
| --- | --- |
| Mismo nombre ausente, copia vencida, el líder cierra | `TestColapsaMismoNombreAusente`, `TestColapsaCopiaVencidaUnSoloGet`, `TestBajadaSigueSiElPrimeroCierra`, `TestHitNoEsperaLaBajadaDeOtro`, `TestVariosBordesAlaVezCadaUnoElSuyo` |
| Aviso durante la bajada y marca de ausencia | `TestAvisoDuranteBajadaNoGuardaVersionVieja`, `TestBajadaSueltaTrasExpulsionNoGuardaVersionVieja`, `TestMarcaAusenciaNoLlamaAlOrigen`, `TestAvisoBorraMarcaAusencia` |
| Azar del TTL | `TestAzarTTLGuardaEntre30y33`, `TestAzarTTLRenovar304SumaOtraVez`, `TestTTLDe3SegundosNoSumaAzar` |
| Intermedia | `TestIntermediaColapsaPaqueteUnSoloGet`, `TestIntermediaCaidaNoSaltaAlOrigen`, `TestIntermediaCaidaDentroDelLimiteSirveObsoleta`, `TestIntermediaVivaRechazaDentroDelLimiteSirveObsoleta` |
| Primario callado, ventana, los dos callados | `TestPrimarioCalladoPideAlRespaldo`, `TestVentanaNoPagaPlazoDelPrimario`, `TestPasadaVentanaPrimarioDeVuelta`, `Test404DelPrimarioNoPruebaRespaldo`, `TestEstadoRaroDelPrimarioPideAlRespaldo`, `TestLosDosCalladosEsRechaza`, `TestLosDosCalladosDentroDelLimiteSirveObsoleta` |
| Bitácora | `TestRespaldoVuelveYPideLaCola`, `TestMismaLineaDosVecesNoDuplica`, y la corrida con procesos de arriba. Con un solo escritor solo queda la simétrica. |
| Reinicio y volumen | `TestEstadoSobreviveAlReiniciar`, `TestArranqueEscaneaElContenido`, `TestVolumenMismaVersionEsHit`, `TestVolumenVersionMayorNoEsHit`, `TestVolumenBorradoNoEsHit`, `TestSinVolumenArrancaVacio` |
| Capacidad | `TestCuerpoMayorQueTopeNoGuardaNiExpulsa`, `TestExpulsionPorBytesSacaHastaQueQuepa`, `TestApuntesParCabeYTrioExpulsa` |

El archivo de 1 GB, sin Docker: procesos reales en esta máquina, `timeout_segundos` subido a 60 en una copia del JSON, un binario de 1 153 433 600 bytes de `/dev/urandom`. Con el tope de 160 bytes: tres `GET` por `borde-1`, los tres `miss` con `no_guarda causa=no_cabe bytes=1153433600 capacidad=160`, y `apunte.txt` siguió en `hit` (la caché no se vació). Con `P20_CAPACIDAD=1300000000`: el primer `GET` fue `miss` y `guarda ... bytes=1153433600`, el segundo `hit`, los dos con el mismo SHA-256 que el archivo subido, y el origen no anotó otro `GET`.

Qué demuestra y qué no: el cuerpo de más de 1 GB cruza origen, transporte, borde y HTTP sin recortarse ni tratarse como texto, con y sin sitio en la caché. No demuestra nada de la imagen: en Docker sigue sin correrse. Con el plazo de 2 s de la entrega ese archivo no cruza; hay que subir `timeout_segundos`. En una de las corridas, dos `GET` seguidos terminaron en `nodo_caido destino=siguiente` sin causa anotada y no se pudo reproducir en seis corridas más; está en la entrada de decisiones del 28 dic «Revisión de Samy del trabajo de Rubén y de las corridas conjuntas».

### Pruebas de `RenovarPlazo` e `IPLocalHacia` (28 dic)

Están en `fase2/transporte/plazo_test.go`. Las pedía la revisión de F2-R02: las dos funciones entraron el 26 dic sin prueba propia.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestRenovarPlazoDejaResponderTrasDecidirTarde` | El oyente tiene un plazo de 150 ms y quien atiende tarda 250 ms en decidir. Se corre sin renovar y renovando, con n = 2, 3 y 4 llamadores y m = 4 pedidos. | Sin renovar, cada `Enviar` de quien atiende falla con `timeout`. Renovando, cada llamador recibe `tarde`. | `RenovarPlazo` es lo que deja contestar a un nodo que gastó su plazo esperando a otro (la intermedia esperando al origen). Sin él la respuesta se pierde. |
| `TestIPLocalHacia` | Pregunta la IP de salida hacia un oyente en `127.0.0.1` y hacia un nombre. | `127.0.0.1`; el oyente no recibe ninguna conexión; el nombre da `ErrDireccion`. | El nodo puede anunciar su IP real sin mandar nada al destino, y sin resolver nombres. |

`go test -race -count=3 ./fase2/transporte` pasó el 28 dic. Qué hace el código que se corrió: `RenovarPlazo` vuelve a poner el plazo de la conexión contado desde ahora; `IPLocalHacia` abre un UDP hacia el destino y lee la dirección local que eligió el sistema. Por qué el `ok` lo demuestra: la misma prueba, sin la llamada a `RenovarPlazo`, exige el `timeout`; si la función no hiciera nada, el caso con renovación fallaría igual que el otro.

### Corridas en Docker (28 dic): F2-R15, F2-J16, F2-J09, F2-S19, F2-S20 y F2-J17

Las hizo Samy en su máquina (Docker Desktop 29.10.2, `linux/arm64`). Hasta ese día no tenía Docker. La imagen es la de F2-R15, sin cambios: `docker build -t p20:f2 .` (44 MB). Un `docker run` por nodo, sin compose.

**Configuración.** `fase2/config.docker.ciudades.json`, montada como `/app/fase2/config.json`. Una red de Docker, `docker network create --subnet 172.28.0.0/16 p20`. Dentro de ella cada ciudad es un `/24` (`red_bits` 24): `172.28.1.0/24` es la ciudad A, con `borde-1` en `172.28.1.21:80`, y `172.28.2.0/24` es la ciudad B, con `borde-2` en `172.28.2.22:80`. El origen está en `172.28.0.10`, el respaldo en `172.28.0.11` y los tres directorios en `172.28.0.31` a `.33`, con el DNS en el puerto 53. Por qué una red con dos `/24` y no dos redes de Docker: está en `docs/fase2/decisiones.md`, entrada del 28 dic «Docker: las dos ciudades son dos `/24` de una red enrutada».

Nota del 1 ene: ese JSON tiene ahora un tercer borde, `borde-3`, en una tercera ciudad: `172.28.3.23:80` y canal `172.28.3.23:8103`. Se levanta igual que los otros dos, con `--ip 172.28.3.23` y `borde -nombre borde-3`. Lo que sigue es la corrida del 28 dic, hecha con dos bordes; no se repitió con el tercero. Con el JSON de hoy y solo dos bordes levantados, el origen anota `sin_respuesta` para `borde-3` en cada aviso hasta que ese contenedor exista. Por qué tres: entrada del 1 ene «Tres de cada cosa en toda configuración, y una corrida que mata cada par».

```text
docker run -d --restart=no --name directorio-1 --network p20 --ip 172.28.0.31 \
  -v "$PWD/fase2/config.docker.ciudades.json:/app/fase2/config.json:ro" -v "$PWD/logs:/app/logs" \
  p20:f2 directorio -nombre directorio-1 -config fase2/config.json
docker run -d --restart=no --name origen --network p20 --ip 172.28.0.10 -p 8000:8000 \
  (los mismos -v, más contenido, contenido-respaldo y volumen) p20:f2 origen -config fase2/config.json
docker run -d ... --name respaldo --ip 172.28.0.11 -p 8010:8010 ... p20:f2 origen -rol respaldo -config fase2/config.json
docker run -d ... --name borde-1 --ip 172.28.1.21 ... p20:f2 borde -nombre borde-1 -config fase2/config.json
docker run -d ... --name borde-2 --ip 172.28.2.22 ... p20:f2 borde -nombre borde-2 -config fase2/config.json

# un lector de la ciudad A, con nuestro DNS:
docker run --rm --network p20 --ip 172.28.1.50 --dns 172.28.0.31 --entrypoint wget p20:f2 \
  -q -S -O - http://cdn.ejemplo.com/apunte.txt
```

Con `--dns`, el resolver de Docker reenvía la pregunta a nuestro directorio desde la IP del contenedor, así que el DNS ve de qué ciudad viene. Los contenedores anotan la hora en UTC.

| Casilla | Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- | --- |
| F2-R15 | Con `config.docker.json`: origen y tres bordes. `GET` por el puerto publicado del host y desde dentro de la red; `PUT` y `GET` de un binario con `0x00` y `0xff`; `docker stop` y `start` de `borde-1`. | `miss` y luego `hit`; los tres bordes contestan `200`; el binario vuelve igual; al volver, `carga_volumen copias=1` y `hit`. | La imagen arranca origen y borde, el puerto publicado llega al proceso (`P20_ESCUCHA=0.0.0.0`), el cuerpo no se trata como texto y el volumen sobrevive al reinicio. Esa corrida montó el JSON de Docker; la receta corta sin ese JSON no es el arranque de la red `p20`. |
| F2-J16, respaldo apagado | `docker stop respaldo`; alta de `nuevo.txt`, cambio de `apunte.txt` y borrado de `apunte-2.txt` en el primario; `docker start respaldo`. | Los tres cambios responden `X-Respaldo: sin_respuesta`. Al volver: `pide_bitacora desde=4 lineas=5 archivos=3 aplicado_hasta=9 resultado=al_dia`. El respaldo da `nuevo.txt` v1, `apunte.txt` v2 con cuerpo `dos`, `404` con `X-Version: 2` en el borrado; `apunte-3.txt` no viajó. | La cola pendiente se pide desde `aplicado_hasta` y solo viajan los archivos que cambiaron. Las cinco líneas son los tres cambios más dos de `indice.txt`. |
| F2-J16, primario apagado | `docker stop origen`; `borde-2`, sin copia, pide `nuevo.txt` dos veces y luego `apunte-3.txt`; `PUT` al respaldo. | Pedido `f3d025`: `timeout destino=siguiente` a los 2 s, `respaldo … responde recurso=nuevo.txt`, `guarda`. Segundo pedido `hit`. `apunte-3.txt`: `primario_apartado destino=respaldo` y respuesta en 3 ms. `PUT`: `403 rechaza`. | El borde lee del respaldo cuando el primario calla, no vuelve a esperar al primario dentro de la ventana, y el respaldo no publica. |
| F2-J09 y F2-S19 | Un lector en cada ciudad pregunta `cdn.ejemplo.com` y pide `apunte.txt` dos veces. Luego `docker stop borde-1`. | Ciudad A recibe `172.28.1.21, 172.28.2.22`; ciudad B, `172.28.2.22, 172.28.1.21`. Cada una: `miss` y `hit` en su borde; el origen tiene dos líneas `responde`, una por `miss`. Ocho segundos después de parar `borde-1`, la ciudad A recibe solo `172.28.2.22` y `apunte-2.txt` sale de `borde-2` (`miss`, `hit`). | El DNS ordena por la red de quien pregunta, un `hit` no llega al origen, y un borde que deja de latir sale de la respuesta al vencer su concesión de 6 s. |
| F2-S20 | Un Chromium sin cabeza (`chromedp/headless-shell`, 160.0) en cada ciudad, con `--dns`, abre `http://cdn.ejemplo.com/ciudad.txt` y `…/indice.txt`. Se lee lo que muestra por su puerto de depuración. | Las dos ciudades muestran «Archivo visto desde dos ciudades.»; `borde-1`: `miss` y `hit`; `borde-2`: `miss`; el origen, dos `responde`. `indice.txt` lista los cuatro nombres. | El navegador no nombra al borde: abre el nombre, sin puerto, y el archivo llega del borde de su ciudad. |
| F2-S20, borde apagado | `docker stop borde-1` y el navegador de A pide enseguida, dentro de la concesión. | La página sale igual, servida por `borde-2` (`hit`). El directorio no anota ninguna pregunta nueva de ese navegador. | Chromium guarda la respuesta DNS más que el TTL de 1 s y, como tiene dos IP, prueba la segunda. `wget`, que solo prueba la primera, falla en ese mismo momento («Host is unreachable»). |
| F2-J17, 1,1 GB sin sitio | `timeout_segundos` 60. `PUT` de 1 153 433 600 bytes y dos `GET` a `borde-1` (capacidad 160). | `miss` las dos veces, mismo SHA-256, `no_guarda causa=no_cabe bytes=1153433600`; `apunte.txt` sigue en `hit`. | Un cuerpo mayor que la caché se entrega entero y no expulsa lo que había. |
| F2-J17, 1,1 GB con sitio | `borde-2` con `P20_CAPACIDAD=1300000000`; dos `GET`; `docker stop` y `start`; otro `GET`. | `miss` y `guarda`; `hit` con el mismo SHA-256; al volver `carga_volumen copias=1`, `reconcilia … resultado=misma` y `hit` tras revalidar. | El cuerpo de 1 GB cabe, se guarda en el volumen y vuelve tras un reinicio. |

**Lo que estas corridas mostraron y no se veía con procesos locales:**

- Un contenedor parado da `timeout`, no `nodo_caido`. Su IP deja de existir, nadie rechaza la conexión, y el intento agota el plazo. Con procesos en `127.0.0.1` el puerto cerrado contesta al instante.
- Memoria con el archivo de 1,1 GB. Picos medidos con `docker stats`: origen 6,9 GiB, borde sin sitio 6,5 GiB, borde con sitio 9,3 GiB. Con la máquina virtual de Docker en 8 GiB el kernel mató al origen en el segundo `GET` (`OOMKilled=true`), y con 16 GiB mató una vez al borde y otra al origen. La corrida de la tabla pasó con 16 GiB y un tope al recolector de Go (`-e GOMEMLIMIT=3GiB` en el origen, `4GiB` en el borde): picos de 4,0 y 6,9 GiB. La causa es que el cuerpo viaja como un solo mensaje en memoria y se copia varias veces: `transporte.Recibir` lo lee entero, `protocolo.LeerCuerpo` lo vuelve a juntar con `io.ReadAll`, el borde lo clona para guardarlo y otra vez para entregarlo, y `transporte.Enviar` lo copia al marco. Además el volumen lo escribe en base64 dentro de `mapa.json` (1,54 GB para 1,1 GB).
- La revalidación de ese archivo tardó 7 s aunque la respuesta no lleva cuerpo.

Por qué estas corridas demuestran lo que dicen: cada fila se lee en `logs/` por `pedido_id`, y el nodo que debía quedar fuera no tiene línea de ese pedido (el origen en un `hit`, el primario cuando contesta el respaldo, `borde-1` cuando está parado).

### Corrida del 30 dic: un mensaje ilegible no entra en STALE_LIMIT (F2-R06, observación 1)

Desde la raíz, después de `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	19.915s

go test ./fase2/... -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque	54.283s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	40.373s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.196s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.104s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/demo	50.765s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio	1.082s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/dns	1.340s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j02	52.394s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j03	76.909s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j04	46.620s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j05	79.462s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j10	44.041s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j13	14.846s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/linea	3.315s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/miembros	4.301s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.823s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.593s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.041s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	7.872s
```

`ok` en los paquetes de la fase 2 que tienen pruebas.

Qué hace el código que se corrió: si el intento hacia arriba devuelve un error que no es fallo de transporte, el borde anota `respuesta_invalida` con `destino`, `causa` y `detalle`, y rechaza. `STALE_LIMIT` sigue entrando solo con `timeout` o `nodo_caido`. Si hay respaldo, el primario que devolvió ese error sigue pasando al respaldo. Qué comprueban las pruebas: `TestMensajeIlegibleNoSirveObsoleta` guarda `apunte.txt`, vence el TTL a los 33 s (dentro de los 60 s) y cambia el origen por uno que acepta el cable y escribe `esto no es http`. El lector recibe 503 `rechaza` sin cuerpo. El historial de ese pedido tiene `respuesta_invalida causa=mensaje_ilegible` y `rechaza`, y no tiene `sirve_obsoleta`, `origen_no_responde` ni `nodo_caido`. `TestRespuestaInvalidaNoSirveObsoleta` sigue cubriendo el 200 sin `X-Version`. `TestStaleDentroDelLimite` y `TestLosDosCalladosDentroDelLimiteSirveObsoleta` siguen exigiendo `sirve_obsoleta` cuando el origen calla de verdad. Por qué el `ok` lo demuestra: si los bytes que no son HTTP se siguieran tratando como silencio, el lector recibiría `sirve_obsoleta` con `hola` y el historial tendría `nodo_caido` y `origen_no_responde`; si el silencio de transporte hubiera dejado de servir la copia vencida, fallarían las pruebas de dentro del límite. Sigue siendo un origen falso. F2-R06 queda en `[~]`: falta la observación del `503` de la intermedia viva y la re-revisión de Samy.

### Corrida del 30 dic: un 503 rechaza de siguiente aplica STALE_LIMIT (F2-R06, observación 2)

Desde la raíz, después de `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	29.995s

go test ./fase2/... -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque	8.329s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	29.995s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.245s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.046s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/demo	10.577s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio	1.029s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/dns	1.255s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j02	10.595s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j03	41.341s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j04	10.650s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j05	44.671s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j10	9.532s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j13	8.269s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/linea	2.372s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/miembros	4.186s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.589s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.273s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.021s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	7.781s
```

`ok` en los paquetes de la fase 2 que tienen pruebas.

Qué hace el código que se corrió: si `siguiente` contesta `503` con `X-Resultado=rechaza`, el borde anota `siguiente_rechaza` y aplica `STALE_LIMIT` con su copia local. Un `503` sin esa cabecera, un `200` sin versión y los bytes que no son HTTP siguen siendo `respuesta_invalida`. Qué comprueban las pruebas: `TestIntermediaVivaRechazaDentroDelLimiteSirveObsoleta` corre con n=2, 3 y 4 bordes. Guarda `apunte.txt`, vence el TTL a los 33 s, deja el límite de la intermedia en 1 s y calla el origen. La intermedia rechaza por `supera_limite`. Cada borde hace 4 pedidos y recibe `sirve_obsoleta` con `hola`. El historial del borde tiene `siguiente_rechaza`, `origen_no_responde` y `sirve_obsoleta`, y no tiene `respuesta_invalida` ni `estado_503`. `TestIntermediaCaidaDentroDelLimiteSirveObsoleta` sigue cubriendo la intermedia muerta. `TestJerarquiaPasaObsoletaSinGuardar` sigue cubriendo el caso en que la intermedia sí sirve su copia vencida. Por qué el `ok` lo demuestra: si el `503 rechaza` de la intermedia viva se siguiera tratando como respuesta ilegible, el lector recibiría 503 y el historial tendría `estado_503`; si el borde no mirara su copia, no habría `sirve_obsoleta` con `hola`. Sigue siendo un origen falso. F2-R06 queda en `[~]` hasta que Samy re-revise.

### Corrida del 30 dic: el hash del volumen se recalcula y un sirve_obsoleta no confirma la copia (F2-R24)

Desde la raíz, después de `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go fase2/borde/volumen.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	32.884s

go test ./fase2/... -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque	9.705s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	34.218s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.273s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.085s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/demo	11.413s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio	1.033s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/dns	1.248s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j02	13.700s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j03	43.359s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j04	13.514s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j05	47.151s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j10	12.573s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j13	10.591s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/linea	2.934s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/miembros	4.204s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.797s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.739s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.035s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	7.871s
```

`ok` en los paquetes de la fase 2 que tienen pruebas.

Qué hace el código que se corrió: al cargar `mapa.json`, el hash de cada copia con cuerpo se recalcula sobre los bytes. Si el JSON trae un hash de 32 bytes y no coincide, esa copia no entra y se anota `volumen_error causa=hash`. Si el hash falta o está mal, se queda la huella recalculada. `Reconciliar`, ante un `200` con `X-Resultado=sirve_obsoleta`, anota `reconcilia resultado=sirve_obsoleta` y deja la copia cargada. No anota `misma` y no tira. Qué comprueban las pruebas: `TestVolumenHashDistintoNoCarga` corre con n=2, 3 y 4. Guarda `apunte.txt` con `hola`, cambia los bytes de `mapa.json` a `cambiado` y deja el hash. Tras rearrancar, el log tiene `volumen_error causa=hash recurso=apunte.txt`. El primer `GET` es `miss` con `hola`, no `hit` de `cambiado`. Los n×4 posteriores son `hit` con `hola`. `TestVolumenSirveObsoletaNoTiraCopia` corre con n=2, 3 y 4 bordes, cada uno con volumen. Se guarda v1, se vence el TTL y se baja v2. La intermedia queda con v1 vencida y el origen calla. Cada borde rearranca: el log tiene `reconcilia … resultado=sirve_obsoleta` y no tiene `tira` ni `misma` de ese pase. Los n×4 son `hit` con `nuevo`. Por qué el `ok` lo demuestra: si al cargar se siguiera copiando el hash del JSON, la reconciliación vería «misma» contra el origen y el lector recibiría `hit` de `cambiado`; si `Reconciliar` siguiera tratando ese `200` como autoridad, el hash de `hola` no coincidiría con el de `nuevo`, el pase tiraría la copia local y el `hit` de `nuevo` fallaría. Sigue siendo un origen falso. F2-R24 queda en `[~]` hasta que Samy re-revise. La capacidad al cargar, las ramas `volumen_error` de lectura y formato sin prueba, y el `hit` que reescribe el mapa entero quedan como límite.

### Corrida del 31 dic: F2-R17 nombra arriba, prueba el 500 del primario y deja el límite de los 150 ms

Desde la raíz, después de `gofmt -w fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	28.586s

go test ./fase2/... -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque	5.482s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	31.136s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.174s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.034s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/demo	9.633s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio	1.020s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/dns	1.229s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j02	9.723s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j03	40.373s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j04	9.691s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j05	44.228s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j10	8.906s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j13	9.411s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/linea	2.225s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/miembros	4.197s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.645s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.212s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.024s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	7.739s
```

`ok` en los paquetes de la fase 2 que tienen pruebas.

Qué hace el código que se corrió: `arriba()` decide, en cada pedido, si este nodo lee `respaldo`. `pedirArriba` pide al primario; si el estado no es `200`, `304` ni `404`, anota `nodo_caido destino=siguiente causa=estado_<n>`, aparta al primario y pide al respaldo. El código de producción no cambió. Qué comprueban las pruebas: `TestEstadoRaroDelPrimarioPideAlRespaldo` corre con n=2, 3 y 4. El primario responde `500`. El respaldo tiene n archivos. n clientes piden a la vez: cada uno es `miss` con el cuerpo del respaldo. El respaldo vio n `GET`. El log tiene `nodo_caido destino=siguiente causa=estado_500`. Los n×4 `hit` no suman `GET`. `Test404DelPrimarioNoPruebaRespaldo` sigue exigiendo que un `404` no vaya al respaldo. `TestVentanaNoPagaPlazoDelPrimario` sigue exigiendo menos de 150 ms; el conteo del `GET` ya demuestra la ventana. Por qué el `ok` lo demuestra: si un `500` del primario se tratara como contestación, el lector no recibiría el archivo del respaldo y el historial no tendría `causa=estado_500`; si el respaldo no se pidiera, el primer pedido sería `rechaza`. Sigue siendo un origen falso. F2-R17 queda en `[~]` hasta que Samy re-revise. Los 150 ms de `TestVentanaNoPagaPlazoDelPrimario` quedan como límite.

### Nota del 31 dic: la receta de Docker usa config.docker.json (F2-R15)

Qué se cambió: comentarios y texto. `docker/entrada.sh`, el `Dockerfile` y los tres `cmd` dicen que, en la red `p20`, el `docker run` monta `config.docker.json` (o pasa `-config fase2/config.docker.json`), usa `--network p20` y la IP de la fila. Esta página nombra tres ejecutables y dice que el origen escribe `contenido/.estado.json`. El código de la caché no cambió.

Corrida del 31 dic, desde la raíz: `gofmt` de los tres `cmd`, `go build` de `origen`, `borde` y `directorio`, y `docker build -t p20:f2-r15-31dic .`. La imagen quedó `6221872d73e3` (28,2 MB en esta máquina). Dentro, `/entrada.sh` trae la receta nueva, y `/app/fase2` tiene `config.json` (`127.0.0.1`) y `config.docker.json` (`172.28.0.10`).

```text
docker run -d --name p20-r15-corto p20:f2-r15-31dic borde -nombre borde-1
15:51:24.396 borde-1 pedido=arranque listo direccion=127.0.0.1:8001 escucha=0.0.0.0:8001 canal=127.0.0.1:8101 siguiente=127.0.0.1:8100 volumen=

docker run -d --name p20-r15-dockerjson p20:f2-r15-31dic borde -nombre borde-1 -config fase2/config.docker.json
15:51:25.648 borde-1 pedido=arranque listo direccion=172.28.0.21:8001 escucha=0.0.0.0:8001 canal=172.28.0.21:8101 siguiente=172.28.0.10:8100 volumen=volumen/borde-1
```

Qué hace el código que se corrió: `entrada.sh` sigue pasando los flags al binario. Sin `-config`, el borde lee `fase2/config.json`. Con `-config fase2/config.docker.json`, lee las IP de Docker. Qué comprueba la corrida: la receta corta anota `siguiente=127.0.0.1:8100` y `volumen=` vacío; el mismo `docker run` con el JSON de Docker anota `siguiente=172.28.0.10:8100` y `volumen=volumen/borde-1`. Por qué eso cierra la observación: Samy, el 28 dic, pidió que el uso corto no se presente como arranque de la red `p20`, y que el mapa diga tres ejecutables y `.estado.json`. El log de la receta corta muestra el JSON de `127.0.0.1`. El texto del 31 dic dice cuál es la receta de esa red. Esta corrida no levantó la red `p20` ni el origen: eso ya lo hizo Samy el 28 dic, con el JSON de Docker montado. F2-R15 sigue en `[x]`; queda la re-revisión de Samy de esa receta.

### Corrida del 31 dic: Recibir reserva el largo anunciado; queda como límite (F2-R02)

Desde la raíz, después de `gofmt -w fase2/transporte/transporte_test.go`:

```text
go test ./fase2/transporte -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	9.031s

go test ./fase2/... -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque	4.472s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	32.837s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.093s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.044s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/demo	9.135s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio	1.024s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/dns	1.230s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j02	7.922s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j03	40.647s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j04	7.350s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j05	46.282s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j10	7.076s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j13	8.109s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/linea	2.521s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/miembros	4.288s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	7.741s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.140s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.034s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	9.136s
```

`ok` en los paquetes de la fase 2 que tienen pruebas.

Qué hace el código que se corrió: `Recibir` y `Enviar` no cambiaron. `Recibir` sigue apartando el búfer con el largo anunciado, hasta `MaxMensaje`. Un largo mayor da `ErrGrande` antes de leer el cuerpo. `Marcar` pone el plazo sobre el `Dial`. Qué comprueban las pruebas: `TestLargoMayorQueMaxMensajeEsErrGrande` corre con n=2, 3 y 4. El otro lado escribe cuatro bytes con largo `MaxMensaje+1` y no manda cuerpo. Cada `Recibir` devuelve `ErrGrande`. `TestMarcarSinAceptarEsTimeout` corre con n=2, 3 y 4. Un oyente en `127.0.0.1` con cola de aceptar 1 no acepta; se llena esa cola; cada `Marcar` con plazo de 200 ms vuelve con `timeout` en menos de 2 s. Por qué el `ok` lo demuestra: si `Recibir` ignorara el tope, intentaría leer o apartar un bloque mayor que `MaxMensaje` y no devolvería `ErrGrande`; si `Marcar` no pusiera el plazo en el `Dial`, la llamada a la cola llena no volvería con `timeout`. El código de producción no cambió. F2-R02 queda en `[~]` hasta que Samy re-revise. La reserva de `Recibir` y la copia de `Enviar` quedan como límite. `Enviar` por encima del tope sigue sin prueba: armar ese bloque pide más de 2 GiB.

### Corrida del 31 dic: el aviso no anota un nombre nunca pedido (F2-R20)

Desde la raíz, después de `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	28.510s

go test ./fase2/... -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque	4.832s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	30.357s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.129s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.035s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/demo	10.604s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio	1.022s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/dns	1.254s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j02	10.985s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j03	40.833s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j04	10.597s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j05	44.979s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j10	10.226s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j13	10.038s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/linea	2.180s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/miembros	4.285s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.559s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.010s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.021s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	9.028s
```

`ok` en los paquetes de la fase 2 que tienen pruebas.

Qué hace el código que se corrió: `aviso` anota la versión solo si hay copia, bajada en vuelo, anotación previa o marca de ausencia. Un nombre nunca pedido responde 200 y no deja entrada. Un `X-Version` ausente, ilegible o menor que 1 responde 400 y no aplica. Si había bajada en vuelo, esa bajada queda con `noGuardar`: `guardar` y `noExiste` anotan `no_guarda causa=aviso_en_vuelo` y no dejan `hit` ni marca. Qué comprueban las pruebas: `TestAvisoDeNombreNuncaPedidoNoAnota` corre con n=2, 3 y 4. n avisos de nombres distintos dejan `avisos` en 0; el `GET` posterior es `miss` y los n×4 `hit` no vuelven al origen. `TestAvisoSinVersionDuranteBajadaNoGuarda` corre con n=2, 3 y 4. El aviso ilegible durante la bajada responde 400; los n reciben `viejo`; el log tiene `no_guarda` y no tiene `guarda`; el pedido siguiente vuelve a bajar. `TestAvisoSinVersionDuranteBajada404NoDejaMarca` corre con n=2, 3 y 4. El 404 de esa bajada no deja `guarda_ausencia`; el pedido siguiente vuelve a preguntar. `TestAvisoSinVersionConCopiaNoMarca` corre con n=2, 3 y 4. El aviso sin `X-Version` responde 400; los n×4 pedidos siguen siendo `hit`. `TestAvisoVersionMenorNoPisaAnotacion` espera 400 en el aviso sin `X-Version` y la anotación sigue en 3. `TestAvisoDuranteBajadaNoGuardaVersionVieja` sigue pasando: con aviso de versión usable, la bajada en vuelo sigue anotando. Por qué el `ok` lo demuestra: si el aviso de un nombre nunca pedido dejara entrada, `avisos` no quedaría en 0; si el aviso ilegible se tomara como 0, respondería 200 y marcaría la copia, y el `hit` siguiente fallaría; si la bajada en vuelo guardara después de ese 400, el log tendría `guarda` o `guarda_ausencia` y el pedido siguiente sería `hit`. F2-R20 queda en `[~]` hasta que Samy re-revise.

### Corrida del 1 ene: config.docker.json nombra el respaldo (F2-S22)

Qué se cambió: `fase2/config.docker.json` nombra `respaldo` `172.28.0.11:8110`, `respaldo_http` `172.28.0.11:8010` y `respaldo_contenido` `contenido-respaldo`. La receta de Docker suma el `docker run` de `origen -rol respaldo` y monta las dos carpetas. `entrada.sh` nombra ese `docker run`. `TestConfigDockerNombraRespaldo` carga ese JSON. `config.json` sigue sin respaldo. El código de la caché no cambió.

Desde la raíz:

```text
go test ./fase2/config ./fase2/origen -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.051s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.559s

go test ./fase2/config -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.019s
```

`TestConfigDockerNombraRespaldo` pasa: el JSON de Docker carga, el canal es `172.28.0.11:8110`, el HTTP es `172.28.0.11:8010`, y `ParaRespaldo` deja `contenido-respaldo`.

`docker build -t p20:f2-docker-respaldo .` dejó la imagen `caee5758f817` (28,2 MB). Dentro, `/app/fase2/config.docker.json` nombra `172.28.0.11`. La red `p20` ya existía, con subred `172.28.0.0/16`. Se levantaron origen `172.28.0.10`, respaldo `172.28.0.11` y los tres bordes. Los logs de esa corrida están en `logs/s22-docker-1ene/`. En esta máquina el puerto publicado del host no llega al proceso: los pedidos salieron desde un contenedor en la misma red, por las IP de `p20`.

```text
15:12:11.277 origen pedido=arranque listo rol=primario http=172.28.0.10:8000 canal=[::]:8100 bordes=3 respaldo=172.28.0.11:8110
15:12:11.500 respaldo pedido=arranque listo rol=respaldo http=172.28.0.11:8010 canal=[::]:8110 bordes=3 respaldo=172.28.0.11:8110
15:12:11.505 respaldo pedido=arranque pide_bitacora desde=0 lineas=17 archivos=4 aplicado_hasta=17 resultado=al_dia
15:12:11.765 borde-1 pedido=arranque listo direccion=172.28.0.21:8001 ... siguiente=172.28.0.10:8100 respaldo=172.28.0.11:8110
```

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| `PUT` de `s22-docker.txt` a `172.28.0.10:8000` | `200`, `X-Respaldo: aplicado`; origen `replica … resultado=aplicado`; respaldo `aplica_bitacora … seq=18` | El JSON plano nombra al respaldo y el primario le entrega la línea. |
| `GET` a `172.28.0.11:8010` | `200`, `X-Version: 1`, cuerpo `docker-plano-con-respaldo` | El respaldo sirve la lectura. Las dos carpetas tienen el mismo archivo. |
| `PUT` a `172.28.0.11:8010` | `403`, `X-Resultado: rechaza`; `rechaza_publicacion … causa=respaldo_no_publica`; el archivo del respaldo no cambió | El respaldo no publica. |
| `GET` de `s22-docker.txt` por `borde-1` | primero `miss`, `pide_origen`, `guarda`; después `hit estado=fresca` | La receta plana sigue sirviendo al lector, ahora con el respaldo en marcha. |

Qué hace el código que se corrió: el primario lee `respaldo` del JSON de Docker y manda la línea a `172.28.0.11:8110`. `cmd/origen -rol respaldo` llama a `ParaRespaldo` y escribe en `contenido-respaldo`. Qué comprueba la corrida: el JSON, el contenedor del respaldo, la réplica, el `403` y el miss/hit del borde. Por qué eso cierra el límite: la observación (2) de F2-S22 pedía que `config.docker.json` nombrara al respaldo y que hubiera un `docker run` de ese rol. `config.json` local sigue vacío: las corridas F2-J01 a F2-J13 no levantan ese proceso. F2-S22 sigue en `[x]`. F2-J16 no se repitió: esa corrida en Docker ya está, con el JSON de las dos ciudades.

### Corrida del 1 ene: F2-S23, la línea llega al respaldo

Qué se leyó: `avisarYReplicar` y `replicar` en `fase2/origen/origen.go` y `fase2/origen/replica.go`; `recibirLinea`; las pruebas de réplica; `TestPrimarioYRespaldoConLectoresALaVez`. El código de producción no cambió.

Desde la raíz:

```text
go test ./fase2/origen -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.627s
```

`TestReplicaVariosPublicadoresALaVez` (n = 2, 3 y 4, m = 4), `TestHuecoDisparaPuestaAlDia`, `TestMismaLineaDosVecesNoDuplica`, `TestLineaConHashDistintoNoSeAplica`, `TestRespaldoRevalidaComoElPrimario`, `TestRespaldoVuelveYPideLaCola`, `TestPrimarioYRespaldoConLectoresALaVez` (n = 2, 3 y 4, m = 4) y `Test404DiceEnQueVersionSeBorro` pasan.

Procesos reales con `fase2/config.respaldo.json`. Las carpetas `contenido`, `contenido-respaldo` y `logs` se apuntaron a `/tmp/p20-s23`; las direcciones y los puertos son los del JSON. Evidencia: `logs/s23-1ene/`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| `PUT` de `s23.txt` a `http://127.0.0.1:8000` | `200`, `X-Version: 1`, `X-Respaldo: aplicado`; origen `replica recurso=s23.txt seq=5 version=1 destino=respaldo resultado=aplicado`; respaldo `aplica_bitacora … seq=5 version=1 … resultado=aplicado` | Tras el cambio, un intento entrega la línea y el cuerpo. El respaldo guarda esa versión. |
| `GET` de `s23.txt` a `http://127.0.0.1:8010` | `200`, `X-Version: 1`, cuerpo `linea-al-respaldo` | El respaldo sirve el archivo con el contrato del primario. |
| El mismo `GET` con `X-Version-Local: 1` | `304`, `X-Version: 1`, `X-Misma: si`, sin cuerpo | La revalidación del respaldo cumple el contrato. |
| El mismo `GET` con `X-Version-Local: 0` | `200`, `X-Version: 1`, `X-Misma: no`, el cuerpo | Versión distinta: entrega el archivo. |
| `GET` de `jamas.txt` al respaldo | `404`, `X-Resultado: file_doesnt_exist`, sin `X-Version` | Un nombre que nunca existió no lleva versión. |
| Segundo `PUT` de `s23.txt` | `X-Version: 2`, `X-Respaldo: aplicado`; `GET` al respaldo `200` versión 2 | El respaldo no abre un contador en 1. |
| `DELETE` de `s23.txt` | `X-Version: 3`, `X-Respaldo: aplicado`; `GET` al respaldo `404` con `X-Version: 3` | El borrado también viaja. El `404` del borrado lleva la versión. |
| Tras el `DELETE`, las dos carpetas | `apunte.txt`, `apunte-2.txt`, `apunte-3.txt`, `indice.txt`; sin `s23.txt` | `contenido/` no es una carpeta compartida: cada proceso escribe la suya, y las dos quedan iguales. |
| Respaldo apagado, `PUT` de `s23-sin.txt` | `200`, `X-Respaldo: sin_respuesta`; `nodo_caido destino=respaldo`; `replica … resultado=sin_respuesta`; el `GET` al primario da el archivo | Si el otro no contesta, la línea se queda y la publicación igual responde. |

Qué hace el código que se corrió: `put` y `delete` guardan el cambio, llaman a `avisarYReplicar`, y esa función manda a la vez el aviso y `replicar`. `replicar` hace un `POST /_replica/<recurso>` por `protocolo.Pedir`, con `X-Seq`, `X-Version`, `X-Hash`, `X-Borrado` y el cuerpo salvo en un borrado. `recibirLinea` aplica solo la siguiente. El `GET` del respaldo usa el mismo `get` que el primario. Qué comprueban las pruebas: varios publicadores a la vez dejan los dos almacenes iguales; un hueco dispara la puesta al día; una línea repetida es `duplicado`; un hash distinto no se aplica; el `GET` del respaldo da `200`, `304` y `404`; la prueba del canal publica con n×m y mira `X-Version` y `X-Misma`. Qué comprueba la corrida: con el JSON de la entrega, la línea llega, el `GET` del respaldo cumple el contrato, y si el respaldo calla la publicación responde. Por qué el `ok` y esa corrida cierran F2-S23: si la línea no viajara, el respaldo no tendría `s23.txt` ni anotaría `aplica_bitacora`; si el cuerpo no viajara, el `GET` no devolvería `linea-al-respaldo`; si el respaldo reabriera la versión en 1, el segundo `PUT` no dejaría versión 2; si el `304` no llevara `X-Version` y `X-Misma`, la prueba del canal y la corrida fallarían; si la publicación esperara al respaldo caído sin responder, el `PUT` de `s23-sin.txt` no habría dado `200`. `-race` no vio un acceso sin protección. Las cinco observaciones del 21 dic quedan así: (1) el texto de la casilla se queda y vale el código; (2) la prueba del canal publica por `protocolo.Pedir`; (3) esa prueba y la corrida miran el contrato entero del `GET`; (4) y (5) el JSON de la entrega con respaldo es `config.respaldo.json`, y la corrida usa sus direcciones. F2-S23 queda en `[x]`. F2-S24 y F2-J16 se revisan aparte.

### Corrida del 1 ene: F2-S24, la bitácora sobrevive al proceso

Qué se leyó: `fase2/origen/estado.go` (`cargar`, `persistir`, `apuntar`, `escanear`); `Abrir`, `leer` y `leerRespaldo`; `PonerseAlDia` y `recibirLinea`; `fase2/cmd/origen/main.go`. El código de producción no cambió.

Desde la raíz:

```text
go test ./fase2/origen -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.550s
```

`TestEstadoSobreviveAlReiniciar`, `TestEstadoIlegibleEsError`, `TestArranqueEscaneaElContenido`, `TestRespaldoVuelveYPideLaCola`, `TestRespaldoSinPrimarioAtiendeConLoCargado`, `TestMismaLineaDosVecesNoDuplica` y `TestHuecoDisparaPuestaAlDia` pasan.

Procesos reales con `fase2/config.respaldo.json`. Las carpetas `contenido`, `contenido-respaldo` y `logs` se apuntaron a `/tmp/p20-s24`; las direcciones y los puertos son los del JSON. Evidencia: `logs/s24-1ene/`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| Arranque del respaldo | `pide_bitacora desde=0 lineas=4 archivos=4 aplicado_hasta=4 resultado=al_dia` | Al arrancar, el respaldo pide la cola desde su `aplicado_hasta`. |
| `PUT` de `s24.txt` dos veces | versión 1 y versión 2; `.estado.json` del primario con `seq` 7 y `s24.txt` versión 2 | Cada `PUT` deja línea, versión y hash en disco. |
| Reinicio del primario; `GET` de `s24.txt` | `200`, `X-Version: 2`, cuerpo `estado-v2`; `304` con `X-Version-Local: 2` | Un reinicio no vuelve a numerar desde 1 ni responde `304` con otros bytes. |
| `PUT` de `s24.txt` tras ese reinicio | `X-Version: 3` | El contador sigue: no abre en 1. |
| Primario caído, `s24.txt` escrito a mano, primario de vuelta | `GET` `200`, `X-Version: 4`, cuerpo `cambiado-a-mano`; `X-Version-Local: 3` da `200` y `X-Misma: no`; `.estado.json` `seq` 9, última línea `s24.txt` versión 4 | Si el hash del disco no coincide al arrancar, la versión sube y entra en la bitácora. |
| `GET` de `s24.txt` al respaldo, sin reiniciarlo | `200`, `X-Version: 3`, cuerpo `estado-v3` | El escaneo no entregó esa línea al respaldo vivo. |
| `PUT` de `s24-despues.txt` | `X-Respaldo: hueco`; después el respaldo da `s24.txt` versión 4 | El hueco dispara la puesta al día y el cambio a mano llega entonces. |
| Respaldo apagado: alta, cambio y borrado; respaldo de vuelta | los tres `PUT`/`DELETE` `X-Respaldo: sin_respuesta`; `pide_bitacora desde=11 lineas=5 archivos=3 aplicado_hasta=16`; `s24-cola.txt` v1, `s24.txt` v5, `s24-despues.txt` `404` con `X-Version: 2` | El respaldo carga su `seq` del disco y pide solo la cola. Un archivo que nadie tocó no viaja en esa puesta al día: `apunte-3.txt` siguió en versión 1. |
| Reinicio del respaldo sin cambios nuevos | `pide_bitacora desde=16 lineas=0 archivos=0 aplicado_hasta=16`; `GET` `s24.txt` versión 5 | `aplicado_hasta` sobrevive al proceso del respaldo. |
| `.estado.json` del primario escrito `{roto`; `cmd/origen -rol primario` | salida 1, `.estado.json no es válido` | Un estado roto no arranca. |

Qué hace el código que se corrió: `Abrir` llama a `cargar`. El primario llama a `escanear`, que pasa por `leer` y, si el hash cambió, sube la versión y llama a `apuntar`. `apuntar` sube `seq`, agrega la línea y llama a `persistir`. El respaldo, después de escuchar, llama a `PonerseAlDia`: `GET /_bitacora` con `X-Desde` igual a su `seq`, baja la última versión de cada nombre que cambió, y recién entonces avanza el cursor y persiste. Qué comprueban las pruebas: reabrir el primario conserva versión y borrado; un hash distinto en disco sube la versión; un JSON roto es error; los archivos que ya estaban llegan al respaldo; el respaldo que vuelve pide la cola; si el primario calla, el respaldo atiende con lo cargado; repetir el mismo `seq` no duplica. Qué comprueba la corrida: con `cmd/origen` y las direcciones de la entrega, el reinicio del primario, el cambio en disco, la vuelta del respaldo y el estado roto. Por qué el `ok` y esa corrida demuestran la persistencia: si `.estado.json` no se leyera, el `GET` tras el reinicio daría versión 1 o el archivo no estaría; si el escaneo no subiera la versión, el cambio a mano dejaría `304` con otros bytes; si el respaldo no persistiera `seq`, al volver pediría `desde=0` o perdería `s24.txt` versión 5; si un estado roto se ignorara, `cmd/origen` habría arrancado. `-race` no vio un acceso sin protección. F2-S24 sigue en `[~]`: las observaciones (1) a (4) están en `docs/fase2/decisiones.md`. F2-J16 se revisa aparte.

### Corrida del 1 ene: la anotación del aviso se queda mientras la bajada suelta no vuelve (F2-R20)

Desde la raíz, después de `gofmt -w fase2/borde/borde.go fase2/borde/borde_test.go`:

```text
go test ./fase2/borde -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	28.874s

go test ./fase2/... -race -count=1
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/arranque	8.968s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	33.105s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/cliente	3.224s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	1.073s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/demo	11.360s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/directorio	1.030s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/dns	1.233s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j02	11.941s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j03	41.806s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j04	11.550s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j05	45.500s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j10	10.676s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/j13	9.159s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/linea	2.615s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/miembros	4.311s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	6.513s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/protocolo	3.354s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/registro	1.022s
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/transporte	9.097s
```

`ok` en los paquetes de la fase 2 que tienen pruebas. Dos corridas anteriores de `./fase2/...` fallaron en pruebas de procesos (`j02` y `j05`: un borde no llegó a escuchar). Esas dos, corridas solas, pasaron; la tercera de `./fase2/...` es la de arriba.

Qué hace el código que se corrió: al aplicar el aviso, si había bajada de ese nombre, queda `soltada` y `sueltas` sube. `guardar` y `noExiste` conservan `avisos` mientras ese conteo no llegue a cero. Si la versión que vuelve es menor que la anotada, se anota `no_guarda causa=aviso_en_vuelo`. Si trae la versión anotada o una mayor, se guarda. `cerrarBajada` baja el conteo. Qué comprueba la prueba: `TestBajadaSueltaTrasExpulsionNoGuardaVersionVieja` corre con n=2, 3 y 4. `p1` baja `a.txt` v1 con el origen frenado; n−1 clientes esperan esa bajada. Llega el aviso de la v2. `p2` baja `nuevo` mientras `p1` sigue frenado; la anotación sigue en 2. `b.txt` expulsa `a.txt`; la anotación sigue en 2. Recién entonces vuelve `p1`: los n reciben `viejo`, el log tiene `no_guarda` y no tiene `guarda` de `a1`. El pedido siguiente es `miss` con `nuevo`, no `hit` de `viejo`. Los n×4 `hit` posteriores traen `nuevo`. `TestAvisoDuranteBajadaNoGuardaVersionVieja` y `TestPedidoTrasAvisoNoSeUneALaBajadaVieja` siguen pasando. Por qué el `ok` lo demuestra: si `guardar` de `p2` hubiera borrado la anotación, al volver `p1` no habría número ni copia con que comparar, el log tendría `guarda` de la versión 1 y el pedido siguiente sería `hit` con `viejo`. `-race` no vio un acceso a `avisos` ni a `sueltas` sin cerrojo. F2-R20 queda en `[~]` hasta que Samy re-revise.

## Dos fallos a la vez, corrida del 1 ene

Qué se hizo: la red aguanta ahora la caída simultánea de dos componentes cualesquiera. Son siete decisiones del 1 ene en `docs/fase2/decisiones.md`, desde «Dos fallos a la vez: tres orígenes y sucesión del escritor» hasta «Tres de cada cosa en toda configuración, y una corrida que mata cada par». El porqué con palabras propias está en `docs/fase2/explicaciones.md`, desde «Tres orígenes: quién escribe cuando muere el que escribía».

### Archivos nuevos y archivos que cambiaron

| Archivo | Qué es | Qué cambió |
| --- | --- | --- |
| `fase2/origen/sucesion.go` | nuevo | El grupo `origenes`: `AbrirEnGrupo`, la ronda (`RondaSucesion`), asumir, ceder, igualarse con otro origen, y `GET /_estado`. |
| `fase2/origen/replica.go` | cambió | La línea va a todos los demás orígenes a la vez, con `X-Mandato`. Quien la recibe rechaza un mandato viejo y, si viene de un escritor que todavía no sigue, hace una ronda antes de contestar. `aplicar` se partió en `aplicar` e `imponer`. |
| `fase2/origen/origen.go` | cambió | El rol ya no es un texto fijo sino un valor que cambia (`primario`). `PUT` y `DELETE` contestan `403` con `X-Primario` en un respaldo, `503` sin testigos y `409 relevado` si otro origen rechazó la línea. Los cambios de disco se entregan (`EntregarPendientes`). El aviso puede ir directo a los bordes (`aviso_directo`). La revalidación compara el hash. |
| `fase2/origen/estado.go` | cambió | `.estado.json` guarda `mandato` y `sincronizado`. Cada línea lleva su mandato. |
| `fase2/borde/origenes.go` | nuevo | `pedirOrigenes` (un intento a cada origen), `pedirConSalto` (la intermedia calla y el borde va al origen), `hashDeCopia`. |
| `fase2/borde/borde.go` | cambió | `pedirArriba` elige entre el camino de antes, el de varios orígenes y el del salto. La revalidación manda `X-Hash-Local`. Un respaldo con versión menor que la copia no la reemplaza (`respaldo_no_confirma`). |
| `fase2/config/config.go` | cambió | Claves `origenes` y `salto_al_origen`; `ParaOrigen`, `VariosOrigenes`, `VentanaSucesion`; los plazos cuentan un intento por origen. |
| `fase2/directorio/tabla.go` | cambió | `Nodo` lleva `mandato`. El directorio lo guarda y lo devuelve; no lo compara. |
| `fase2/miembros/miembros.go` | cambió | La vista dice cuántos directorios contestaron, qué primario ven, la lista de orígenes, y deja cambiar el rol anunciado. |
| `fase2/protocolo/protocolo.go` | cambió | Cabeceras `X-Mandato`, `X-Rol`, `X-Primario`, `X-Primario-Http` y `X-Hash-Local`. |
| `fase2/cmd/origen/main.go` | cambió | `-nombre` para un origen del grupo; entrega al arrancar lo que cambió en la carpeta. |
| `fase2/transporte/transporte.go` | cambió | `IPsLocales`: las IPv4 de las interfaces de la máquina. |
| `fase2/demo/demo.go` | cambió | Una IP entra solo si se puede escuchar en ella y marcarla (`seAlcanza`). |
| `fase2/dosfallos/`, `fase2/cmd/dosfallos/` | nuevos | La corrida con procesos de verdad. |
| `fase2/config.dosfallos.json` | nuevo | Ejemplo local con todo lo anterior. |
| `fase2/config.docker.ciudades.json` | cambió | `borde-3` en `172.28.3.23`. |

Las configuraciones con `respaldo` (sin `origenes`) se comportan igual que antes. Ninguna prueba anterior se cambió.

### Rutas y cabeceras nuevas

| Qué | Dónde | Para qué |
| --- | --- | --- |
| `GET /_estado` | canal y puerto `http` de cada origen | Dice nombre, rol, mandato, sincronizado, `seq`, a qué primario sigue, si está suspendido y la tabla de archivos (nombre, versión, hash, si existe). Con `X-Breve: si` no manda la tabla. No deja línea en el historial, no sube versiones y no avisa. Es también la lectura del origen y del respaldo que pide la exposición. |
| `X-Mandato` | línea de réplica y respuestas del origen | El turno de escritor de quien habla. |
| `X-Rol`, `X-Primario`, `X-Primario-Http` | respuestas del origen con `origenes` | Qué rol tiene quien contesta y a qué primario sigue. El borde lo usa para saber si le contestó el escritor. Quien publica lo usa para saber adónde ir. |
| `X-Hash-Local` | `GET` de revalidación | El hash de la copia del borde. `304` solo si coinciden versión y hash. |
| `X-Replica: mandato_viejo` con `409` | respuesta a una línea | Quien la mandó ya fue relevado. |
| `X-Resultado: relevado` con `409` | respuesta a `PUT` o `DELETE` | Ese origen dejó de ser el primario mientras publicaba: hay que repetirlo en el primario. |
| `X-Solo-Local: si` | `GET` entre orígenes | Pide el archivo de ese nodo, sin buscarlo en otro. |
| `POST /_ofrecer/<recurso>` | canal del escritor | El que vuelve entrega un archivo que el escritor no tiene. |

### Líneas nuevas del historial

| Nodo | Operación | Cuándo |
| --- | --- | --- |
| origen | `asume_primario mandato= seq= causa=` | Este origen pasa a escribir. `causa` es `todos_contestaron` o `primario_en_silencio`. |
| origen | `sigue_primario primario= mandato=` | Empieza a seguir a ese primario. |
| origen | `cede_primario mandato= ante= mandato_visto=` | Deja de escribir porque vio a otro con más derecho. |
| origen | `primario_inalcanzable primario= causa=el_directorio_lo_ve` | No alcanza al primario, pero los directorios lo ven vivo: no asume. |
| origen | `no_asume causa=sin_testigos` | Le toca, pero no ve ningún directorio. |
| origen | `sin_testigos` y `testigos_de_vuelta` | El primario dejó de publicar por no ver a nadie, y volvió a publicar. |
| origen | `iguala con= mandato= seq= archivos= descartados= resultado=` | Copió la tabla de otro origen. |
| origen | `descarta_divergente recurso=<nombre>@v<n> ante= mandato=` | Tenía esa versión y el escritor de ahora no: se descarta. |
| origen | `busca_replica recurso= de= version= resultado=` | El escritor no tenía el archivo y preguntó a las réplicas. `hallado` o `nadie`. |
| origen | `recupera_de_replica recurso= version= de= seq=` | Adoptó un archivo que una réplica tenía. |
| origen | `ofrece recurso= hacia= version= resultado=` | El que vuelve ofreció ese nombre al escritor. |
| origen | `oferta recurso= version= resultado=` | El escritor recibió una oferta. `adoptado` o `borrado`. |
| origen | `replica_no_guardo recurso= respaldo=` | Alguna réplica contestó y ninguna guardó la línea: `503`. |
| origen | `publicacion_relevada recurso= respaldo=` | Contestó `409 relevado` a quien publicaba. |
| origen | `cambio_de_disco recurso= seq= version= borrado= visto_en=` | Entrega un cambio hecho a mano. |
| origen | `aviso_directo recurso= version= causa=intermedia_no_responde bordes=` | La intermedia no recibió el aviso y el origen avisa a los bordes. |
| borde | `contesta_respaldo recurso= origen= rol=` | Le contestó un origen que no es el primario. |
| borde | `origen_apartado origenes=` y `origen_de_vuelta origen=` | Orígenes que no se prueban en este pedido, y uno que volvió a contestar. |
| borde | `salta_al_origen recurso= causa=` | La intermedia calló (`intermedia_no_responde`), está apartada (`intermedia_apartada`) o nunca se anunció (`sin_intermedia`). |
| borde | `intermedia_de_vuelta` | Pasó la ventana y la intermedia contestó. |
| borde | `respaldo_no_confirma recurso= version= version_conocida=` | Un respaldo contestó una versión menor que la copia. |

### Cómo se corre a mano

Con `fase2/config.dosfallos.json`, cada proceso en su terminal, desde la raíz del repositorio:

```
go run ./fase2/cmd/directorio -config fase2/config.dosfallos.json -nombre directorio-1
go run ./fase2/cmd/directorio -config fase2/config.dosfallos.json -nombre directorio-2
go run ./fase2/cmd/directorio -config fase2/config.dosfallos.json -nombre directorio-3
go run ./fase2/cmd/origen -config fase2/config.dosfallos.json -nombre origen-1
go run ./fase2/cmd/origen -config fase2/config.dosfallos.json -nombre origen-2
go run ./fase2/cmd/origen -config fase2/config.dosfallos.json -nombre origen-3
go run ./fase2/cmd/borde -config fase2/config.dosfallos.json -nombre intermedia
go run ./fase2/cmd/borde -config fase2/config.dosfallos.json -nombre borde-1
go run ./fase2/cmd/borde -config fase2/config.dosfallos.json -nombre borde-2
go run ./fase2/cmd/borde -config fase2/config.dosfallos.json -nombre borde-3
```

Quién escribe: `curl -s http://127.0.0.1:8000/_estado` (y `8010`, `8020`). Publicar: `curl -i -X PUT --data-binary 'hola' http://127.0.0.1:8000/a.txt`. Si ese origen no es el primario contesta `403` y dice en `X-Primario-Http` adónde ir. Leer: `curl -i http://127.0.0.1:8001/a.txt`. Después se cierran dos terminales cualesquiera y se repite.

La corrida automática hace eso mismo con cada par: `go run ./fase2/cmd/dosfallos`. Con `-par primario+respaldo` corre un solo par.

### Qué comprueban las pruebas

`fase2/origen/sucesion_test.go`. Cada origen es un `*Origen` de verdad, con su carpeta y su canal. Se reemplazan el reloj, para no esperar la ventana, y los directorios, por un directorio falso compartido. La ronda se llama a mano.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestGrupoElPrimeroAsumeYLosDemasSiguen` (n = 2, 3, 4 orígenes) | Arranca n orígenes, corre dos rondas, publica cuatro veces en el primero y pide `PUT` y `GET` a los demás. | Todos arrancan como respaldo. El primero asume con `mandato=1` y `causa=todos_contestaron`. Cada `PUT` vuelve con `X-Respaldo` diciendo `aplicado` para cada uno. Los demás contestan `403` con `X-Primario: origen-1` y sirven el `GET`. Todas las tablas iguales. | Hay un solo escritor, lo elige el orden de la lista, y la línea llega a todos. |
| `TestCaeElPrimarioYAsumeElSiguiente` (n = 2, 3, 4) | Mata al primario. Primero deja que el directorio lo siga viendo; después lo retira. Publica en el nuevo. Revive al anterior. | Mientras el directorio lo ve: `primario_inalcanzable` y `403`. Al retirarlo: `asume_primario mandato=2 causa=primario_en_silencio` en el segundo, y el tercero y el cuarto lo siguen. El que vuelve queda de respaldo, se iguala y tiene lo publicado mientras tanto. | La sucesión espera a los testigos y al tiempo, y el que vuelve no recupera el papel. |
| `TestSinVentanaOSinTestigosNoAsume` | Mata al primario y corre rondas antes de la ventana, y después sin ningún directorio a la vista. | Nadie asume en ninguno de los dos casos; `no_asume causa=sin_testigos`. Cuando vuelven los directorios, asume el segundo. | Las dos condiciones son necesarias. |
| `TestCaenDosOrigenesElTerceroSirveYPublica` (los tres pares) | Mata dos de los tres a la vez. Lee y publica en el que queda. Revive los dos. | El que queda sirve el `GET` en el momento, asume pasada la ventana y publica. Los dos que vuelven quedan de respaldo con la misma tabla, incluido lo publicado sin ellos. | El caso que pide el curso, con cada par de orígenes. |
| `TestPrimarioViejoNoPisaAlNuevo` | Aísla al primario (sigue vivo). Otro asume. Los dos publican `a.txt` versión 2 con contenidos distintos, y el viejo publica `x.txt`. Vuelve la red y el viejo intenta publicar `y.txt`. | El `PUT` de `y.txt` vuelve `409` con `X-Resultado: relevado` y `X-Respaldo: origen-2=mandato_viejo`. El viejo cede, se iguala, y anota `descarta_divergente` para `a.txt@v2`, `x.txt@v1` y `y.txt@v1`. `a.txt` queda con el contenido del nuevo; `x.txt` no está ni en la tabla ni en el disco. | El mandato impide que un escritor relevado pise al nuevo, también con el mismo número de versión. |
| `TestPrimarioSinTestigosDejaDePublicar` | Deja al primario sin directorios y sin otros orígenes. | Antes de la ventana publica. Después, `PUT` da `503` con `X-Resultado: rechaza`; `GET` sigue dando `200`; `/_estado` dice `suspendido`. Al volver un directorio: `testigos_de_vuelta` y `PUT` da `200`. | El lado del primario de la objeción del 21 dic. |
| `TestSinDirectoriosLaSucesionUsaSoloElSondeo` | Lo mismo sin directorios en la configuración. | El segundo asume con la ventana sola, y un primario solo sigue publicando. | El límite declarado del modo estático. |
| `TestAntesDeAsumirSeIgualaConElMasAdelantado` | El primario entrega `b.txt` solo al tercero (el segundo estaba caído) y muere. Vuelve el segundo. | El segundo anota `iguala con=origen-3` y después `asume_primario mandato=2`, y tiene `b.txt`. | No se pierde una línea que alguno de los vivos sí recibió. |
| `TestReinicioDeTodosNoPierdeNada` | Apaga los tres y los vuelve a arrancar. | Los tres arrancan como respaldo; el primero asume con `mandato=2`; las tablas coinciden y están los archivos. | El rol no vive en el disco; el mandato y los archivos sí. |
| `TestEstadoDiceRolYTabla` | Pide `GET /_estado` a los tres y un `POST`. | JSON con nombre, rol, mandato, primario y la tabla; el historial no cambia; `POST` da `405`. | La lectura no es un pedido ni deja rastro. |
| `TestRevalidacionComparaElHash` | Revalida con la misma versión sin hash, con el hash correcto y con otro. | `304`, `304` y `200` con el archivo. | El número solo ya no basta para confirmar una copia. |
| `TestAvisoDirectoSiLaIntermediaNoContesta` (n = 2, 3, 4 bordes) | Jerarquía con la intermedia caída; publica sin `salto_al_origen` y con él. | Sin la clave, ningún borde recibe nada. Con ella, cada borde recibe el aviso; `aviso_directo ... bordes=n` y `sin_respuesta=intermedia`. | El origen no deja a los bordes sin aviso si la intermedia cae. |
| `TestCambioAManoLlegaAlRespaldoYALosBordes` (n = 2, 3, 4 bordes) | Cambia, copia y borra archivos en la carpeta del primario y hace un `GET` de cada uno. | El respaldo queda igual que el primario en los tres casos; los bordes reciben el aviso del cambio y del borrado; el archivo nuevo no se avisa pero la lista `indice.txt` sí llega al respaldo. | Un cambio a mano se propaga como un `PUT`. |
| `TestCambioConElProcesoCaidoSeEntregaAlArrancar` | Cambia un archivo con el primario caído y lo reabre. | `EntregarPendientes` entrega una línea: el respaldo tiene la versión 2 y el borde recibe el aviso. Una segunda llamada no entrega nada. | No hace falta que alguien pida el archivo. |

`fase2/borde/origenes_test.go`. Los orígenes son de verdad, en modo estático y con latido de 0,1 s: la sucesión corre sola. El borde usa su reloj de prueba.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestBordeConVariosOrigenesSobreviveALaCaidaDelPrimario` (n = 2, 3, 4 orígenes) | Mata los orígenes de uno en uno hasta dejar uno. Tras cada muerte revalida, espera al nuevo primario, publica y vuelve a pedir. | Cada revalidación es `hit` con `nodo_caido destino=origen-N` del muerto. Cada publicación nueva llega como `miss` con el contenido nuevo. Dentro de la ventana el muerto no se vuelve a probar. | Mientras quede un origen, el borde sirve y se entera de lo nuevo. |
| `TestBordeConDosOrigenesCaidosALaVez` | Mata el primario y otro a la vez; pide un archivo que el borde nunca tuvo. | `miss` con el contenido; `nodo_caido` para los dos muertos; después el tercero asume y su publicación llega. | Dos orígenes caídos no cortan la lectura. |
| `TestBordeSinNingunOrigenSirveObsoleta` | Mata los tres. | `sirve_obsoleta` para la copia vencida y `rechaza` para un archivo sin copia; el segundo pedido prueba un solo origen. | `STALE_LIMIT` sigue valiendo y no se paga un plazo por origen en cada pedido. |
| `TestRevalidaConOtroHashBajaElArchivo` | El borde tiene `a.txt` versión 1; el origen tiene la versión 1 con otro contenido. | `revalida ... renovo=no` y el lector recibe el contenido del origen. | El hash viaja y se compara. |
| `TestSaltoAlOrigenSiLaIntermediaCalla` (n = 2, 3, 4 bordes) | Mata la intermedia; cada borde pide un archivo que no tiene; después vuelve la intermedia. | `nodo_caido destino=siguiente`, `salta_al_origen ... causa=intermedia_no_responde` y `miss`. El pedido siguiente dice `causa=intermedia_apartada` sin otro intento. Al volver: `intermedia_de_vuelta` y el origen recibe una sola revalidación para los n bordes. | El borde no depende de la intermedia, y al volver ella recupera su papel. |
| `TestSinSaltoLaIntermediaCaidaEsRechaza` | Lo mismo sin la clave. | `rechaza`, y el origen no recibe ningún `GET`. | La decisión del 17 dic sigue valiendo por defecto. |
| `TestLaIntermediaQueRechazaNoDisparaElSalto` | La intermedia vive y el origen calla. | `siguiente_rechaza`, sin `salta_al_origen`. | Un `503 rechaza` es una respuesta, no un silencio. |

`fase2/config/origenes_test.go`:

| Prueba | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- |
| `TestConfiguracionDeEjemploConOrigenes` | `config.dosfallos.json` carga; cada origen con su carpeta; ventana de 6 s; el borde espera 6,5 s a la intermedia y el cliente 13 s. | Los plazos cuentan un intento por origen y el salto. |
| `TestOrigenesMalEscritosNoArrancan` | Error con un nombre repetido o vacío, un canal que no es IP literal, `origenes` junto con `respaldo`, y dos orígenes de la misma máquina con la misma carpeta. | Una lista mal escrita no arranca a medias. |
| `TestTodasLasConfiguracionesTienenTresBordes` | Las seis configuraciones de ejemplo tienen al menos tres bordes y, si usan directorios, tres. | Ninguna se queda con dos. |

### Corrida del 1 ene

Comando:

```
go test ./fase2/origen -race -count=1 -v -run 'TestGrupo|TestCae|TestSin|TestCaen|TestPrimarioViejo|TestPrimarioSin|TestAntes|TestReinicio|TestEstadoDice|TestRevalidacionCompara|TestAviso|TestCambio'
```

Salida (solo las líneas de resultado):

```
--- PASS: TestGrupoElPrimeroAsumeYLosDemasSiguen (0.07s)
    --- PASS: TestGrupoElPrimeroAsumeYLosDemasSiguen/n=2 (0.02s)
    --- PASS: TestGrupoElPrimeroAsumeYLosDemasSiguen/n=3 (0.02s)
    --- PASS: TestGrupoElPrimeroAsumeYLosDemasSiguen/n=4 (0.02s)
--- PASS: TestCaeElPrimarioYAsumeElSiguiente (0.09s)
    --- PASS: TestCaeElPrimarioYAsumeElSiguiente/n=2 (0.02s)
    --- PASS: TestCaeElPrimarioYAsumeElSiguiente/n=3 (0.03s)
    --- PASS: TestCaeElPrimarioYAsumeElSiguiente/n=4 (0.04s)
--- PASS: TestSinVentanaOSinTestigosNoAsume (0.02s)
--- PASS: TestCaenDosOrigenesElTerceroSirveYPublica (0.11s)
    --- PASS: TestCaenDosOrigenesElTerceroSirveYPublica/caen=origen-1+origen-2 (0.03s)
    --- PASS: TestCaenDosOrigenesElTerceroSirveYPublica/caen=origen-1+origen-3 (0.03s)
    --- PASS: TestCaenDosOrigenesElTerceroSirveYPublica/caen=origen-2+origen-3 (0.04s)
--- PASS: TestPrimarioViejoNoPisaAlNuevo (0.05s)
--- PASS: TestPrimarioSinTestigosDejaDePublicar (0.02s)
--- PASS: TestSinDirectoriosLaSucesionUsaSoloElSondeo (0.02s)
--- PASS: TestAntesDeAsumirSeIgualaConElMasAdelantado (0.05s)
--- PASS: TestReinicioDeTodosNoPierdeNada (0.03s)
--- PASS: TestEstadoDiceRolYTabla (0.01s)
--- PASS: TestRevalidacionComparaElHash (0.00s)
--- PASS: TestAvisoDirectoSiLaIntermediaNoContesta (0.02s)
    --- PASS: TestAvisoDirectoSiLaIntermediaNoContesta/n=2 (0.01s)
    --- PASS: TestAvisoDirectoSiLaIntermediaNoContesta/n=3 (0.01s)
    --- PASS: TestAvisoDirectoSiLaIntermediaNoContesta/n=4 (0.01s)
--- PASS: TestCambioAManoLlegaAlRespaldoYALosBordes (0.26s)
    --- PASS: TestCambioAManoLlegaAlRespaldoYALosBordes/n=2 (0.08s)
    --- PASS: TestCambioAManoLlegaAlRespaldoYALosBordes/n=3 (0.08s)
    --- PASS: TestCambioAManoLlegaAlRespaldoYALosBordes/n=4 (0.09s)
--- PASS: TestCambioConElProcesoCaidoSeEntregaAlArrancar (0.01s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/origen	3.460s
```

Comando:

```
go test ./fase2/borde -race -count=1 -v -run 'TestBordeCon|TestBordeSin|TestRevalidaConOtro|TestSalto|TestSinSalto|TestLaIntermedia'
```

Salida:

```
--- PASS: TestBordeConVariosOrigenesSobreviveALaCaidaDelPrimario (2.71s)
    --- PASS: TestBordeConVariosOrigenesSobreviveALaCaidaDelPrimario/n=2 (0.42s)
    --- PASS: TestBordeConVariosOrigenesSobreviveALaCaidaDelPrimario/n=3 (0.84s)
    --- PASS: TestBordeConVariosOrigenesSobreviveALaCaidaDelPrimario/n=4 (1.45s)
--- PASS: TestBordeConDosOrigenesCaidosALaVez (0.43s)
--- PASS: TestBordeSinNingunOrigenSirveObsoleta (0.03s)
--- PASS: TestRevalidaConOtroHashBajaElArchivo (0.05s)
--- PASS: TestSaltoAlOrigenSiLaIntermediaCalla (0.03s)
    --- PASS: TestSaltoAlOrigenSiLaIntermediaCalla/n=2 (0.01s)
    --- PASS: TestSaltoAlOrigenSiLaIntermediaCalla/n=3 (0.01s)
    --- PASS: TestSaltoAlOrigenSiLaIntermediaCalla/n=4 (0.01s)
--- PASS: TestSinSaltoLaIntermediaCaidaEsRechaza (0.00s)
--- PASS: TestLaIntermediaQueRechazaNoDisparaElSalto (1.01s)
PASS
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/borde	6.149s
```

Comando: `go test ./fase2/config -count=1 -v -run 'Origenes|TresBordes'`

```
--- PASS: TestConfiguracionDeEjemploConOrigenes (0.00s)
--- PASS: TestOrigenesMalEscritosNoArrancan (0.00s)
--- PASS: TestTodasLasConfiguracionesTienenTresBordes (0.00s)
ok  	github.com/ChickenLittle02/Distributed_SystemFP/fase2/config	0.628s
```

La suite entera, `go test ./fase2/... -race -count=1`:

```
ok  	fase2/arranque	15.087s
ok  	fase2/borde	35.163s
ok  	fase2/cliente	4.516s
ok  	fase2/config	3.580s
ok  	fase2/demo	6.909s
ok  	fase2/directorio	4.719s
ok  	fase2/dns	5.349s
ok  	fase2/dosfallos	31.894s
ok  	fase2/j02	23.186s
ok  	fase2/j03	53.161s
ok  	fase2/j04	24.235s
ok  	fase2/j05	58.359s
ok  	fase2/j10	24.412s
ok  	fase2/j13	20.698s
ok  	fase2/linea	5.957s
ok  	fase2/miembros	6.471s
ok  	fase2/origen	8.529s
ok  	fase2/protocolo	3.763s
ok  	fase2/registro	2.811s
ok  	fase2/transporte	9.532s
```

`fase2/demo` dice `ok` porque su prueba se salta en esta máquina: con la VPN encendida queda una sola IP que se puede marcar. Antes fallaba en los pasos 3 y 4. Detalle en la entrada «La demo solo usa una IP que puede marcar».

### Corrida con procesos de verdad: cada par de fallos

Comando: `go run ./fase2/cmd/dosfallos` (latido 2 s, plazo 2 s, TTL 3 s, un pedido del lector cada 500 ms).

Qué hace el código que se corrió: compila los binarios, arma una configuración con puertos libres en `127.0.0.1` y lanza diez procesos. Un lector pide en cada vuelta la lista, `uno.txt` y `prueba.txt` a los bordes que da el directorio. Por cada par: mata los dos procesos, intenta publicar `prueba.txt` hasta que algún origen lo acepte (va al que le señalen con `X-Primario-Http`), espera a que el lector vea el contenido nuevo, sigue un TTL más con los dos caídos, los relanza y espera a que la red esté como antes: los tres orígenes contestan `/_estado` con la misma tabla, uno solo escribe, y el lector ve los tres bordes.

Salida:

```
dosfallos: carpeta <carpeta temporal>
dosfallos: 3 directorios, 3 orígenes (escribe origen-1), intermedia y 3 bordes. latido 2.0 s, plazo 2.0 s, TTL 3.0 s

>> primario+respaldo: mueren origen-1 y origen-2 (escribía origen-1)
== primario+respaldo: publicar a los 8.0 s, visto a los 0.0 s, recuperada a los 0.0 s, fallidos 0 [cumple]

>> respaldo+respaldo: mueren origen-1 y origen-2 (escribía origen-3)
== respaldo+respaldo: publicar a los 0.0 s, visto a los 0.5 s, recuperada a los 0.0 s, fallidos 0 [cumple]

>> primario+directorio: mueren origen-3 y directorio-1 (escribía origen-3)
== primario+directorio: publicar a los 10.0 s, visto a los 0.5 s, recuperada a los 0.0 s, fallidos 0 [cumple]

>> primario+intermedia: mueren origen-1 y intermedia (escribía origen-1)
== primario+intermedia: publicar a los 8.0 s, visto a los 0.4 s, recuperada a los 0.0 s, fallidos 0 [cumple]

>> primario+borde: mueren origen-2 y borde-3 (escribía origen-2)
== primario+borde: publicar a los 8.0 s, visto a los 0.5 s, recuperada a los 0.0 s, fallidos 0 [cumple]

>> directorio+directorio: mueren directorio-1 y directorio-2 (escribía origen-1)
== directorio+directorio: publicar a los 0.0 s, visto a los 0.4 s, recuperada a los 0.0 s, fallidos 0 [cumple]

>> directorio+intermedia: mueren directorio-2 y intermedia (escribía origen-1)
== directorio+intermedia: publicar a los 0.0 s, visto a los 0.5 s, recuperada a los 0.0 s, fallidos 0 [cumple]

>> directorio+borde: mueren directorio-3 y borde-3 (escribía origen-1)
== directorio+borde: publicar a los 0.0 s, visto a los 0.5 s, recuperada a los 0.0 s, fallidos 0 [cumple]

>> intermedia+borde: mueren intermedia y borde-1 (escribía origen-1)
== intermedia+borde: publicar a los 0.0 s, visto a los 0.5 s, recuperada a los 0.0 s, fallidos 0 [cumple]

>> borde+borde: mueren borde-2 y borde-3 (escribía origen-1)
== borde+borde: publicar a los 0.0 s, visto a los 0.4 s, recuperada a los 0.0 s, fallidos 0 [cumple]

| par | se mató | salió | |
|---|---|---|---|
| primario+respaldo | origen-1 y origen-2 | lector: 0 fallidos con los dos caídos, 0 al volver; publicar: 8.0 s (avisados=intermedia respaldo=origen-1=sin_respuesta,origen-2=sin_respuesta); el lector lo vio a los 0.0 s; red como antes a los 0.0 s (origen-1=respaldo/m2/seq5 origen-2=respaldo/m2/seq5 origen-3=primario/m2/seq5 bordes=3) | cumple |
| respaldo+respaldo | origen-1 y origen-2 | lector: 0 fallidos con los dos caídos, 0 al volver; publicar: 0.0 s (avisados=intermedia respaldo=origen-1=sin_respuesta,origen-2=sin_respuesta); el lector lo vio a los 0.5 s; red como antes a los 0.0 s (origen-1=respaldo/m2/seq6 origen-2=respaldo/m2/seq6 origen-3=primario/m2/seq6 bordes=3) | cumple |
| primario+directorio | origen-3 y directorio-1 | lector: 0 fallidos con los dos caídos, 0 al volver; publicar: 10.0 s (avisados=intermedia respaldo=origen-2=duplicado,origen-3=sin_respuesta); el lector lo vio a los 0.5 s; red como antes a los 0.0 s (origen-1=primario/m3/seq7 origen-2=respaldo/m3/seq7 origen-3=respaldo/m3/seq7 bordes=3) | cumple |
| primario+intermedia | origen-1 y intermedia | lector: 0 fallidos con los dos caídos, 0 al volver; publicar: 8.0 s (avisados=borde-1,borde-2,borde-3 respaldo=origen-1=sin_respuesta,origen-3=duplicado); el lector lo vio a los 0.4 s; red como antes a los 0.0 s (origen-1=respaldo/m4/seq8 origen-2=primario/m4/seq8 origen-3=respaldo/m4/seq8 bordes=3) | cumple |
| primario+borde | origen-2 y borde-3 | lector: 0 fallidos con los dos caídos, 0 al volver; publicar: 8.0 s (avisados=intermedia respaldo=origen-2=sin_respuesta,origen-3=aplicado); el lector lo vio a los 0.5 s; red como antes a los 0.0 s (origen-1=primario/m5/seq9 origen-2=respaldo/m5/seq9 origen-3=respaldo/m5/seq9 bordes=3) | cumple |
| directorio+directorio | directorio-1 y directorio-2 | lector: 0 fallidos con los dos caídos, 0 al volver; publicar: 0.0 s (avisados=intermedia respaldo=origen-2=aplicado,origen-3=aplicado); el lector lo vio a los 0.4 s; red como antes a los 0.0 s (origen-1=primario/m5/seq10 origen-2=respaldo/m5/seq10 origen-3=respaldo/m5/seq10 bordes=3) | cumple |
| directorio+intermedia | directorio-2 y intermedia | lector: 0 fallidos con los dos caídos, 0 al volver; publicar: 0.0 s (avisados=borde-1,borde-2,borde-3 respaldo=origen-2=aplicado,origen-3=aplicado); el lector lo vio a los 0.5 s; red como antes a los 0.0 s (origen-1=primario/m5/seq11 origen-2=respaldo/m5/seq11 origen-3=respaldo/m5/seq11 bordes=3) | cumple |
| directorio+borde | directorio-3 y borde-3 | lector: 0 fallidos con los dos caídos, 0 al volver; publicar: 0.0 s (avisados=intermedia respaldo=origen-2=aplicado,origen-3=aplicado); el lector lo vio a los 0.5 s; red como antes a los 0.0 s (origen-1=primario/m5/seq12 origen-2=respaldo/m5/seq12 origen-3=respaldo/m5/seq12 bordes=3) | cumple |
| intermedia+borde | intermedia y borde-1 | lector: 0 fallidos con los dos caídos, 0 al volver; publicar: 0.0 s (avisados=borde-2,borde-3 respaldo=origen-2=aplicado,origen-3=aplicado); el lector lo vio a los 0.5 s; red como antes a los 0.0 s (origen-1=primario/m5/seq13 origen-2=respaldo/m5/seq13 origen-3=respaldo/m5/seq13 bordes=3) | cumple |
| borde+borde | borde-2 y borde-3 | lector: 0 fallidos con los dos caídos, 0 al volver; publicar: 0.0 s (avisados=intermedia respaldo=origen-2=aplicado,origen-3=aplicado); el lector lo vio a los 0.4 s; red como antes a los 0.0 s (origen-1=primario/m5/seq14 origen-2=respaldo/m5/seq14 origen-3=respaldo/m5/seq14 bordes=3) | cumple |

vueltas del lector: 148; fallidas: 0
historiales: <carpeta temporal>/logs
```

Cómo se lee: «publicar» es cuánto tardó en aceptarse el primer `PUT` después de matar los dos nodos. Cuando murió el primario son los segundos que tarda otro en asumir: la concesión (6 s) más la ronda. En los demás pares es inmediato. `respaldo=origen-N=sin_respuesta` es la réplica hacia un origen caído. `duplicado` sale en la primera línea de un primario nuevo: el otro origen, al recibirla, hizo su ronda, copió la tabla del nuevo primario, y esa tabla ya traía la línea. `avisados=borde-1,borde-2,borde-3` en los pares con la intermedia caída es el aviso directo; `avisados=intermedia` es el camino normal. «fallidos» cuenta las vueltas en que el lector se quedó sin la lista o sin el archivo.

Por qué ese resultado demuestra el requisito: en los diez pares el lector no perdió ningún pedido, se pudo publicar con los dos nodos caídos, y al revivirlos la red volvió a tener tres orígenes con la misma tabla, un solo escritor y tres bordes. Los diez pares son todas las combinaciones de tipos de nodo.

Qué no se probó: la corrida no corta la red entre procesos vivos; ese caso está en `TestPrimarioViejoNoPisaAlNuevo`. No usa el DNS ni Docker. La corrida de dos ciudades en Docker no se repitió con el tercer borde.

## Código de la exposición, corrida del 1 ene

Qué se hizo: las casillas EXP-J01, EXP-R01 a R05, EXP-S01 a S05 y EXP-J02 de `schedule.md`. Son cinco decisiones del 1 ene en `docs/fase2/decisiones.md`, desde «EXP-J01: qué muestra cada pantalla…». El porqué con palabras propias está en `docs/fase2/explicaciones.md`, desde «La página de la exposición». La receta de la red y el guion de las pruebas manuales están en `docs/fase2/exposicion.md`.

### fase2/borde/copias.go — la lectura de la caché (EXP-R03)

- Qué es: `GET /_copias`, por el canal del borde y de la intermedia.
- Qué hace: `Copias` toma el cerrojo, recorre el orden LRU y arma una fila por copia: recurso, versión, bytes, hash, estado, segundos para vencer (negativo si ya venció) y puesto LRU. Añade la capacidad, lo ocupado, la política, si el nodo pierde avisos, los orígenes apartados y si la intermedia lo está. `Avisos` y `servirCanal` miran la ruta antes que nada y llaman a `darCopias`.
- Por qué: la pantalla de cachés tiene que enseñar lo que hay sin cambiarlo. Decisión «EXP-R01 y EXP-R03: las lecturas son rutas aparte y no dejan rastro».
- Qué no hace: no registra, no mueve el LRU, no vence ni renueva, no llama arriba y no manda bytes de archivos. No se atiende en el puerto del lector.

### fase2/panel — la página (EXP-J02, R01, R02, S01, S02, S03)

- Qué es: un servidor `net/http` con una página (`pagina.html`, metida en el binario con `embed`) y siete rutas de datos. Ejecutable: `fase2/cmd/panel`, con `-config`, `-escucha` (por defecto `127.0.0.1:8080`), `-logs` y `-lector`.
- Qué hace cada ruta:

| Ruta | Qué hace | A quién llama |
| --- | --- | --- |
| `GET /` | La página. HTML y JavaScript sin bibliotecas. Refresca cada 2 s la pantalla que se ve. | |
| `GET /api/red` | TTL, `STALE_LIMIT`, capacidad, latido, jerarquía, salto, y las listas de la configuración. | A nadie. |
| `GET /api/origenes` | Una fila por origen: contesta o no, y su estado. | `GET /_estado` por el canal de cada origen, a la vez, un intento. |
| `PUT` y `DELETE /api/archivo?recurso=` | Publica o elimina. Devuelve lo que contestó el origen. | Lee los orígenes, elige el que dice `primario`, y le manda el `PUT` o el `DELETE` por HTTP. Si contesta `403` con `X-Primario-Http`, lo repite allí una vez. |
| `GET /api/caches` | Una fila por borde y por la intermedia: los de la configuración más los que laten. | `GET /_nodos` a los directorios y `GET /_copias` por el canal de cada nodo. |
| `GET /api/directorios` | Una fila por directorio con su foto. | `GET /_nodos` por el canal de cada directorio. |
| `GET /api/leer?recurso=` | El lector: pide el archivo y devuelve resultado, versión, fuente, `pedido_id` y los primeros 4096 bytes si es texto. | `cliente.Pedir`: con DNS, el resolutor y después el borde; sin DNS, los bordes vivos del directorio. |
| `GET /api/logs?nodo=&pedido=&n=` | Las últimas `n` líneas (300 por defecto), por hora. | Lee `logs/*.log`. |

- Por qué: decisiones «EXP-J01…» y «EXP-R02, S01, S02 y S03: la página llama a lo que el nodo ya tiene».
- Qué no hace: no es proxy ni caché, no avisa, no arranca procesos y no escribe el historial de otro nodo. El lector anota sus líneas como `lector-panel`. No usa ningún framework: `net/http`, `encoding/json` y `embed`.

### fase2/expo — la red de la exposición sin Docker (EXP-S04, S05)

- Qué es: `Levantar` compila los binarios, escribe una configuración con puertos libres en `127.0.0.1` y lanza tres directorios, tres orígenes, la intermedia, tres bordes y la página. Ejecutable: `fase2/cmd/expo`.
- Qué hace: `Lanzar` arranca un nodo y espera su línea `listo` (para la página, que conteste `/api/red`). `AgregarBorde` da de alta un borde que no está en el JSON, con `-nombre`, `-direccion` y `-canal`. `Matar` termina un proceso. `cmd/expo` lee órdenes de la terminal: `matar`, `lanzar`, `borde`, `nodos` y `salir`.
- Por qué: deja ensayar la exposición y probar la página contra procesos de verdad. Decisión «EXP-R04 y EXP-R05…».
- Qué no hace: no hay ciudades (una sola IP) y el lector de la página usa el directorio en vez del DNS.

### Docker (EXP-R04, EXP-R05)

- `Dockerfile`: construye también `panel` y `cliente`, copia `config.docker.expo.json` e instala `iptables` (EXP-J16).
- `docker/entrada.sh`: acepta `panel` y `cliente`.
- `fase2/config.docker.expo.json`: la red. Tabla de IP en `docs/fase2/exposicion.md`.
- `docker/expo.sh`: `imagen`, `levantar`, `estado`, `parar`, `arrancar`, `alta`, `ciudad`, `quitar`, `lector`, `logs`, `partir`, `reparar` y `bajar`. `correr` pasa las opciones de `docker run` un argumento por línea, para que una ruta con espacio (`4to Año`) no parta el `-v`. Cada nodo arranca con `--cap-add NET_ADMIN`.
- `partir borde-origen`, `partir ciudad N` y `partir lados` cortan el camino con `iptables` dentro del contenedor. Los procesos siguen vivos. `reparar` borra esas reglas. `parar` sigue siendo `docker stop`.
- El 1 ene, más tarde, se construyó `p20:expo` y se corrió EXP-R04, EXP-R05 y EXP-J16. Ver las corridas de ese día.

### Qué comprueban las pruebas

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `borde` `TestCopiasDiceCadaEstadoYNoEsUnPedido` | Un borde con cuatro nombres: uno vencido, uno avisado, uno fresco y uno que no existe. Lee `/_copias` tres veces. | Cuatro filas en orden LRU con `obsoleta`, `invalidada`, `fresca` y `ausente`, sus bytes, su hash y sus segundos. Después: el historial es idéntico, el origen no recibió nada, el fresco sigue siendo `hit` y el orden LRU no cambió. `POST` da `405`. El puerto del lector no da la lectura. | La lectura dice los cuatro estados y no es un pedido. |
| `borde` `TestCopiasDeLaIntermediaYDeCadaBorde` (n = 2, 3, 4 bordes) | Jerarquía: cada borde pide el archivo; se lee la intermedia y cada borde. | Una copia fresca en cada uno, cada nodo con su nombre, y el origen con un solo pedido. | La misma ruta vale en la intermedia y en cada borde. |
| `panel` `TestHistorialSigueUnPedidoDePuntaAPunta` | Cuatro `.log` escritos a mano, con líneas de dos pedidos, líneas rotas y un archivo que no es `.log`. | El pedido `abc` sale en orden: lector, borde, intermedia, origen, borde, lector. El filtro por nodo, el tope y una carpeta que no existe contestan bien. | El historial sigue un `pedido_id` por todos los nodos. |
| `panel` `TestPublicarVaAlOrigenQueEscribe` (n = 2, 3, 4 orígenes) | Orígenes de mentira; escribe el último de la lista. `PUT` y `DELETE` por la página. Después nadie dice ser primario y el primero contesta `403` señalando al segundo. | El `PUT` llega solo al que escribe, con el cuerpo y un `pedido_id`. Tras el `403`, la página lo repite una vez donde le señalaron. Nombres como `a/b.txt`, `_estado` o `.estado.json` dan `400`. | La página elige por el rol, no por el orden, y no reintenta a ciegas. |
| `panel` `TestCachesJuntaLaListaConElDirectorio` (n = 2, 3, 4 bordes) | Bordes de verdad; uno no está en el JSON y otro del JSON no arrancó. Un directorio vivo y uno caído. | El que no está en el JSON sale con `en_lista: false` y contesta. El apagado sale con `contesta: false`. Un origen no sale como caché. | La pantalla enseña los bordes dados de alta después y los caídos. |
| `panel` `TestRedCaidaNoCuelgaNiEscribe` | Toda la red apagada. | Cada fila dice `contesta: false` en menos de 5 s. `PUT` da `502`. La carpeta de logs ni se crea. La página trae las seis pantallas. | Una red caída no cuelga la página, y la página no escribe. |
| `expo` `TestLaPaginaContraLaRedEntera` | Once procesos de verdad. Por la página: leer orígenes y directorios; publicar; leer dos veces; seguir el `pedido_id`; ver la copia `fresca`, `invalidada` tras otro `PUT`, `obsoleta` pasado el TTL y `ausente` tras el `DELETE`; alta de 2, 3 y 4 bordes nuevos; matar la intermedia y relanzarla; matar al origen que escribe. | Cada paso sale como en la exposición. Los bordes nuevos laten, contestan, reciben el archivo, reciben el aviso y al matarlos salen de la lista. Con la intermedia caída el `PUT` avisa directo a los tres bordes y el borde sale «intermedia apartada». Con `origen-1` caído la página publica en `origen-2`. | La página funciona contra la red real, y el alta, la intermedia y la sucesión se pueden operar y ver. |
| `config` `TestConfiguracionDeLaExposicion` | Carga `config.docker.expo.json`. | Tres orígenes, tres bordes en tres `/24` con el lector en el 80, tres directorios con DNS en el 53, y los bordes piden a la intermedia. | El JSON de Docker arranca y es el que dice la receta. |

### Corrida del 1 ene

Comandos:

```
go test ./fase2/panel ./fase2/expo -race -count=1 -v
go test ./fase2/borde -race -count=1 -v -run TestCopias
go test ./fase2/config -count=1 -v -run Exposicion
```

Salida (solo las líneas de resultado):

```
--- PASS: TestHistorialSigueUnPedidoDePuntaAPunta (0.00s)
--- PASS: TestPublicarVaAlOrigenQueEscribe (0.03s)
    --- PASS: TestPublicarVaAlOrigenQueEscribe/n=2 (0.01s)
    --- PASS: TestPublicarVaAlOrigenQueEscribe/n=3 (0.01s)
    --- PASS: TestPublicarVaAlOrigenQueEscribe/n=4 (0.01s)
--- PASS: TestCachesJuntaLaListaConElDirectorio (0.01s)
    --- PASS: TestCachesJuntaLaListaConElDirectorio/n=2 (0.00s)
    --- PASS: TestCachesJuntaLaListaConElDirectorio/n=3 (0.00s)
    --- PASS: TestCachesJuntaLaListaConElDirectorio/n=4 (0.00s)
--- PASS: TestRedCaidaNoCuelgaNiEscribe (0.01s)
ok  	fase2/panel	2.190s
--- PASS: TestLaPaginaContraLaRedEntera (16.14s)
    --- PASS: TestLaPaginaContraLaRedEntera/alta_de_2_bordes (1.89s)
    --- PASS: TestLaPaginaContraLaRedEntera/alta_de_3_bordes (1.88s)
    --- PASS: TestLaPaginaContraLaRedEntera/alta_de_4_bordes (1.91s)
ok  	fase2/expo	17.702s
--- PASS: TestCopiasDiceCadaEstadoYNoEsUnPedido (0.01s)
--- PASS: TestCopiasDeLaIntermediaYDeCadaBorde (0.02s)
    --- PASS: TestCopiasDeLaIntermediaYDeCadaBorde/n=2 (0.01s)
    --- PASS: TestCopiasDeLaIntermediaYDeCadaBorde/n=3 (0.01s)
    --- PASS: TestCopiasDeLaIntermediaYDeCadaBorde/n=4 (0.01s)
ok  	fase2/borde	1.738s
--- PASS: TestConfiguracionDeLaExposicion (0.00s)
ok  	fase2/config	0.518s
```

La suite entera, `go test ./fase2/... -race -count=1`, después de todo lo del 1 ene:

```
ok  	fase2/arranque	13.389s
ok  	fase2/borde	37.003s
ok  	fase2/cliente	3.833s
ok  	fase2/config	1.570s
ok  	fase2/demo	6.265s
ok  	fase2/directorio	1.880s
ok  	fase2/dns	2.419s
ok  	fase2/dosfallos	25.935s
ok  	fase2/expo	20.029s
ok  	fase2/j02	17.093s
ok  	fase2/j03	49.147s
ok  	fase2/j04	16.714s
ok  	fase2/j05	50.544s
ok  	fase2/j10	13.557s
ok  	fase2/j13	13.313s
ok  	fase2/linea	4.123s
ok  	fase2/miembros	4.525s
ok  	fase2/origen	7.620s
ok  	fase2/panel	1.347s
ok  	fase2/protocolo	2.256s
ok  	fase2/registro	1.294s
ok  	fase2/transporte	9.195s
```

Además se abrió la página en un navegador contra `go run ./fase2/cmd/expo`: las seis pantallas cargan, sin errores en la consola. Se publicó `saludo.txt` dos veces y se leyó: la pantalla de cachés enseñó la copia `invalidada` en la intermedia y en `borde-1`; el lector dio `miss` y después `hit`; el historial del `miss` enseñó nueve líneas, de `lector-panel`, `borde-1`, `intermedia` y `origen-1`.

Un hallazgo de la prueba: publicar 6 ms después de dar de alta un borde dejó a ese borde sin aviso, porque la intermedia todavía no había consultado el directorio. Es el límite de un latido ya declarado. La prueba espera tres latidos antes de publicar y lo dice en un comentario.

Qué no se probó: las pruebas manuales EXP-J05 a EXP-J15 no se hicieron enteras: son de Rubén y Samy. EXP-R05 levantó la red y recorrió las órdenes de la receta. EXP-J16 dejó las órdenes de partición y las corrió una vez. En esta máquina el puerto publicado del host sigue sin devolver bytes.

## Revisión del 1 ene: EXP-J01, las pantallas de la exposición

Qué se leyó: la decisión «EXP-J01: qué muestra cada pantalla, quién habla con quién y qué no hace la página» en `docs/fase2/decisiones.md`; `docs/fase2/exposicion.md`, sección 4; `docs/fase2/explicaciones.md`, «La página de la exposición» y «El lector de la página abre el nombre de la CDN»; `fase2/panel/panel.go`, `fase2/panel/pagina.html`, `fase2/cmd/panel/main.go`; `fase2/config.docker.expo.json`; `GET /_estado` en `fase2/origen/sucesion.go`, `GET /_copias` en `fase2/borde/copias.go`, `GET /_nodos` en `fase2/directorio/servidor.go`. No se corrió código: esta casilla es la decisión escrita. Docker entra en EXP-R04 y EXP-R05.

Las seis pantallas coinciden con la página. Orígenes llama a `GET /_estado` por el canal y publica con `PUT`/`DELETE` al HTTP del origen que dice ser primario. Cachés llama a `GET /_copias`. Directorios llama a `GET /_nodos`. El lector de la página usa `fase2/cliente` y, si hay DNS, `fase2/dns`. El historial lee `logs/`. Nodos enseña el `docker run` y no arranca procesos. `cmd/panel` no late ni es un nodo de la caché. La intermedia es una sola.

El lector usa el DNS cuando cada borde tiene su IP. En Docker eso se cumple, aunque todo corra en una máquina. El directorio entra solo si todos los bordes comparten una IP. El tablero no pide varias máquinas físicas.

Notas, sin exigir cambio: la pantalla Cachés no pinta el hash que `/_copias` sí trae; el hash de Orígenes se enseña recortado a 12 caracteres; con la red partida la página marca `no contesta` en los nodos que no alcanza.

Por qué esto cierra la revisión de Rubén: la casilla pide leer la decisión y aceptarla o cambiarla. El texto coincide con el código. EXP-J01 sigue en `[~]` hasta que Samy la lea.

## Corrida del 1 ene: EXP-R04, la imagen en Docker

Qué hace el código: `Dockerfile` construye cinco binarios (`origen`, `borde`, `directorio`, `panel`, `cliente`) y copia `config.docker.expo.json`. `docker/entrada.sh` arranca uno de esos roles. Cada nodo escribe su historial en `logs/<nodo>.log` y lo repite por la consola, que es lo que muestra `docker logs`. Las lecturas de la página (`GET /_estado`, `GET /_copias`, `GET /_nodos`) van dentro de esos binarios, por el canal.

Qué se corrió, desde la raíz, en esta máquina (Docker Engine 29.10.0). Las imágenes base `golang:1.22-alpine` y `alpine:3.20` ya estaban. No se levantaron los once nodos: eso es EXP-R05.

```text
docker/expo.sh imagen
```

La imagen quedó `p20:expo`, id `fcd970fcc2df08e37c906f091743bfb15a6d9dfcbbfef009ba9dfa62e2e26f04`, 44,3 MB. Dentro: los cinco binarios, los tres JSON y `entrada.sh`. Sin rol, `entrada.sh` contesta `uso: origen|borde|directorio|panel|cliente [flags]`.

Después, un `docker run` por nodo, con el JSON de la exposición montado, en la red `p20` que ya existía (`172.28.0.0/16`). Cuatro contenedores: `origen-1` (`172.28.0.10`), `borde-1` (`172.28.1.21`), `directorio-1` (`172.28.0.31`) y `panel` (`172.28.0.40`). El historial de esta corrida está en `logs/expo-r04-1ene/`.

Qué comprueba:

| Qué se miró | Qué salió |
| --- | --- |
| `docker top` de cada contenedor | Un solo proceso: `origen`, `borde`, `directorio` o `panel`. |
| `GET /_estado`, `/_copias` y `/_nodos` | El canal no es HTTP suelto: `wget` a `:8100` conecta y no recibe respuesta. La página sí lee, con `protocolo.Pedir`. `/api/origenes` trajo `origen-1` primario, mandato 1, y `uno.txt`, `dos.txt` e `indice.txt` con versión y hash. `/api/caches` trajo `borde-1` con `uno.txt` fresca, 15 bytes. `/api/directorios` trajo `origen-1` y `borde-1` vivos. |
| Esas lecturas no son un pedido | Tras `/api/caches` y `/api/origenes`, `borde-1.log` siguió en 17 líneas y `origen-1.log` en 34. |
| Historial | `docker logs` de origen, borde y directorio coincide línea a línea con `logs/<nodo>.log`. La página, `/api/logs`, lista `borde-1`, `directorio-1`, `lector-panel` y `origen-1`. No hay `panel.log`. |
| Lector de la página | `modo: dns`. Preguntó `cdn.ejemplo.com` a `directorio-1` y pidió a `172.28.1.21`. El segundo pedido fue `hit`. |
| HTTP del origen y del borde, dentro de la red | `wget http://172.28.0.10:8000/uno.txt` y `wget http://172.28.1.21/uno.txt` devolvieron `primer archivo`. El borde anotó `miss`, `salta_al_origen` (la intermedia no estaba en esta corrida) y `guarda`. |

Por qué ese resultado demuestra EXP-R04: la imagen trae las lecturas y el historial; cada `docker run` arranca un nodo; `docker logs` y el `.log` dicen lo mismo. En esta máquina, `curl` a `127.0.0.1:8000` y a `127.0.0.1:8080` conecta y se queda sin bytes, igual que en F2-R15: el corte está en el reenvío del host. Dentro de `p20` el HTTP llega. EXP-R04 sigue en `[~]` hasta que Samy la revise. La red de once nodos es EXP-R05.

## Corrida del 1 ene: EXP-R05, la red de once nodos

Qué hace el código: `docker/expo.sh levantar` crea la red `p20` si falta y arranca once contenedores, un `docker run` cada uno, con `fase2/config.docker.expo.json`. `parar` y `arrancar` son `docker stop` y `docker start`. `alta` y `ciudad` arrancan un borde que no está en el JSON. `lector` abre `http://cdn.ejemplo.com/<archivo>` desde una IP de esa ciudad, con `--dns` a los directorios.

Qué se corrió, desde la raíz. El primer `levantar` falló: `$PWD` es `/home/nebur02/Documents/4to Año/Distribuido/Distributed_SystemFP`, y `correr` juntaba las opciones de Docker con espacios. El `-v` de `expo/origen-1` se partía. Se arregló `correr` y se volvió a levantar.

```text
docker/expo.sh levantar
docker/expo.sh estado
docker/expo.sh lector 1 uno.txt
docker/expo.sh parar borde-2
docker/expo.sh arrancar borde-2
docker/expo.sh parar origen-3
docker/expo.sh arrancar origen-3
docker/expo.sh parar origen-1
docker/expo.sh arrancar origen-1
docker/expo.sh alta borde-8 172.28.1.28
docker/expo.sh quitar borde-8
docker/expo.sh ciudad 4
docker/expo.sh lector 4 uno.txt
docker/expo.sh quitar borde-4
docker/expo.sh bajar
```

Las lecturas de la página y el `PUT` se hicieron desde un contenedor en `p20`, porque en esta máquina `curl` a `127.0.0.1:8080` se queda sin bytes. Evidencia: `logs/expo-r05-1ene/`.

Qué comprueba:

| Qué se miró | Qué salió |
| --- | --- |
| Once contenedores | Cada uno con la IP de la receta y un solo proceso. `origen-1` asumió primario, mandato 2. `origen-2` y `origen-3` copiaron `uno.txt`, `dos.txt` e `indice.txt`. |
| Página | `/api/red` dijo `lector: dns`. Los tres orígenes, la intermedia, los tres bordes y los tres directorios contestaron. |
| DNS por ciudad | Ciudad 1: `172.28.1.21` primero. Ciudad 2: `172.28.2.22`. Ciudad 3: `172.28.3.23`. Cada lector recibió `primer archivo`. |
| `parar` / `arrancar` de `borde-2` | Tras 8 s el directorio ya no lo listaba. El lector de la ciudad 2 recibió el archivo por otro borde (`hit` en `borde-3`). Al volver, `borde-2` recuperó `172.28.2.22` y el DNS lo puso primero otra vez. |
| `parar` / `arrancar` de `origen-3` | La página lo marcó `no contesta`. El `PUT` de `r05.txt` contestó `origen-2=aplicado,origen-3=sin_respuesta`. Al volver pidió la bitácora desde 3 y quedó `al_dia`; `expo/origen-3/r05.txt` apareció. |
| `parar` / `arrancar` de `origen-1` | A los 12 s `origen-2` era primario, mandato 3, con los mismos archivos. El lector siguió recibiendo `uno.txt`. Al volver, `origen-1` quedó de respaldo y se igualó con `origen-2`. |
| `alta` y `quitar` de `borde-8` | Arrancó en `172.28.1.28`, latió y contestó `/_copias`. Al quitarlo, a los 8 s ya no estaba en los directorios. |
| `ciudad 4` | `borde-4` en `172.28.4.24`. El DNS de esa ciudad lo dio primero. El lector recibió el archivo (`miss`). Al quitarlo, salió de los directorios y el lector de la ciudad 1 siguió pidiendo. |

Por qué ese resultado demuestra EXP-R05: la receta levanta la red de la exposición en Docker, con ciudades, DNS, volumen y réplica; las órdenes de parar, arrancar, agregar y quitar hacen lo que dice el guion. EXP-R05 sigue en `[~]` hasta que Samy la revise. Las pruebas manuales EXP-J05 a EXP-J15 siguen pendientes. Partir la red es EXP-J16.

## Corrida del 1 ene: EXP-J16, partir la red Docker

Qué hace el código: la imagen trae `iptables`. Cada `docker run` de la exposición lleva `--cap-add NET_ADMIN`. `docker/expo.sh partir` escribe reglas `DROP` dentro de los contenedores. `reparar` hace `iptables -F`. El proceso de cada nodo no se entera del corte: sigue escuchando. `parar` no se usa aquí.

Qué se corrió, desde la raíz, con la red de once nodos arriba:

```text
docker/expo.sh partir borde-origen borde-1
docker/expo.sh reparar
docker/expo.sh partir ciudad 1
docker/expo.sh reparar
docker/expo.sh partir lados
docker/expo.sh reparar
```

En el host, `iptables` pide root. El corte va dentro del contenedor. Evidencia: `logs/expo-j16-1ene/`.

Qué comprueba:

| Corte | Qué se miró | Qué salió |
| --- | --- | --- |
| `partir borde-origen borde-1` | `docker top` de `borde-1`; ping a origen, intermedia y directorio; `borde-2` al origen; `wget` local a `borde-1`. | El proceso `borde` seguía vivo. Ping a `172.28.0.10` y `172.28.0.20`: `Operation not permitted`. Ping al directorio y de `borde-2` al origen: pasó. El lector de la ciudad 1 recibió `hit`. Tras `reparar`, `borde-1` volvió a alcanzar el origen. |
| `partir ciudad 1` | `borde-1` running; ping de `borde-1` al origen y al directorio; ping de `borde-2` al origen; `wget` desde `172.28.1.51` a `borde-1`. | `borde-1` siguió vivo. No alcanzó el origen ni el directorio. El resto de la red sí se hablaba. El lector de la misma ciudad recibió el archivo del borde local. Tras `reparar`, el ping volvió. |
| `partir lados` | Procesos de origen, bordes y página; ping dentro de cada lado y entre lados. | Todos `running`. `origen-1` alcanzó `origen-2`. `borde-1` alcanzó `borde-2`. `borde-1` no alcanzó el origen. La página no alcanzó `borde-1`. Tras `reparar`, esos ping pasaron y el lector de la ciudad 1 dio `hit`. |

Por qué ese resultado demuestra EXP-J16: hay tres cortes de comunicación, los nodos siguen vivos, y `reparar` devuelve el camino. `docker stop` no se usó. EXP-J16 sigue en `[~]` hasta que Rubén y Samy la revisen. Esas órdenes parten cachés y ciudades. El núcleo de orígenes sigue unido.

## Nota del 1 ene: versión más alta al sincronizar, con un solo escritor

No se cambió ni se ejecutó código. Qué se dejó escrito: con un solo escritor, al sincronizar los nodos se conserva la versión más alta. EXP-R06 revisa el caso en que el origen vuelve y se pone al día. Hoy `aplicar` no pisa una versión local mayor o igual, e `igualarCon` copia al escritor de ahora. La decisión está en `docs/fase2/decisiones.md`, entrada «Al sincronizar, la versión más alta, con un solo escritor».

## Qué comprueban las pruebas de la búsqueda y de la oferta

Están en `fase2/origen/busca_test.go`. El par es un primario y un respaldo. El grupo corre con n = 2, 3 y 4 orígenes.

| Prueba | Qué hace | Qué tiene que salir | Qué queda demostrado |
| --- | --- | --- | --- |
| `TestReplicaGuardo` | Pasa cada forma de `X-Respaldo`. | `aplicado`, `hueco` y todas `sin_respuesta` dejan publicar; `mandato_viejo` sin nadie que guardara, no. | El acuse espera a una réplica viva y EXP-J08 sigue publicando si todas callan. |
| `TestOrigenBuscaEnReplicaSiNoTieneElArchivo` | `PUT a.txt`; se borra del primario; `GET`. Después `GET nadie.txt`. | `a.txt` `200` con el cuerpo de la réplica; historial `busca_replica` y `recupera_de_replica`. `nadie.txt` `404` sin `X-Version`. | Si el origen no tiene el archivo y la réplica sí, lo recupera. Si nadie lo tiene, el origen dice que no existe. |
| `TestBorradoNoSeRecuperaDeReplicaAtrasada` | Borra con la réplica apagada; la levanta sin ponerla al día; `GET` al primario. | `404` con `X-Version: 2`. | Un borrado conocido no se resucita. |
| `TestDeleteBuscaEnReplicaSiNoTieneElArchivo` | El primario perdió `a.txt`; `DELETE`. | `200`; el `GET` siguiente es `404`. | El `DELETE` también busca antes de decir que no estaba. |
| `TestGrupoBuscaEnReplicaSiElEscritorNoTieneElArchivo` (n = 2, 3, 4) | Publica; el escritor (y otro, si n > 2) pierde el archivo; `GET` al escritor. | Recupera el cuerpo; `nadie.txt` `404`. | La búsqueda sirve con varios orígenes. |
| `TestVuelveYOfreceLoQueElEscritorNoTiene` (n = 2, 3, 4) | Publica con las réplicas apagadas; cae el escritor; otro asume; `GET` da `404`; vuelve el primero. | `ofrece` y `recupera_de_replica`; el archivo está en el escritor. | Al volver no se pierde lo que solo tenía el origen caído. |
| `TestVuelveYCopiaLaVersionQueElEscritorModifico` (n = 2, 3, 4) | Publica `cambia.txt` v1; cae el escritor; el nuevo lo modifica a v2; vuelve el primero. | El que volvió anota `iguala con=origen-2`; `GET cambia.txt` da `dos` y versión 2 en los dos. | Al volver se copia la versión que el escritor actual dejó en un archivo que ya existía. |
| `TestVuelveYOfreceVersionMasAlta` (n = 2, 3, 4) | Publica `alto.txt` v1; réplicas apagadas; el escritor lo modifica a v2; cae; otro asume con v1; vuelve el primero. | Antes de la vuelta, el escritor sigue en v1. Al volver: `ofrece recurso=alto.txt version=2` y `recupera_de_replica`; los dos quedan en `nueva` v2. | La oferta entrega la versión más alta que el escritor no vio. |
| `TestVuelveNoResucitaLoQueElEscritorBorro` (n = 2, 3, 4) | Publica `a.txt`; cae el escritor; el nuevo borra `a.txt`; vuelve el primero, que todavía tiene el archivo. | `GET a.txt` sigue en `404` en el escritor y en el que volvió; no hay `recupera_de_replica` de `a.txt`. | Un borrado del escritor actual no se recupera aunque la réplica que vuelve todavía tenga el archivo. |
| `TestDeleteSinCopiaVivaNoResucitaAlVolver` (n = 2, 3, 4) | Publica `solo.txt` con las réplicas apagadas; cae el escritor; el nuevo hace `DELETE solo.txt`; vuelve el primero. | `DELETE` `404` con `X-Version: 1` y `causa=sin_copia_viva`; al volver, `GET solo.txt` sigue en `404`; no hay `recupera_de_replica` de `solo.txt`. | Un `DELETE` sin copia viva deja el borrado, y la vuelta no resucita el archivo. |
| `TestVuelveAsumeYElBorradoSigue` (n = 2, 3, 4) | El mismo recorrido; después cae el escritor nuevo y asume el que había vuelto. | `GET solo.txt` sigue en `404` cuando el que volvió ya es primario. | Si el origen que volvió asume otra vez, el borrado sigue: `escanear` no resucita el archivo. |
| `TestSoloLocalNoBuscaEnReplica` | El primario perdió el archivo; `GET` con `X-Solo-Local`. | `404`; el disco del primario sigue sin el archivo. | La búsqueda no se pregunta en círculo. |

Corrida del 1 ene, desde la raíz: `go test ./fase2/origen -race -count=1` dio `ok … fase2/origen 7.575s` después del arreglo de la oferta, y `ok … 7.882s` en la suite con `-p 2`. Qué hace el código: `put` y `delete` llaman a `exigeReplica`; `get` y `delete`, si no conocen el nombre, llaman a `recuperarSiFalta`; `rondaRespaldo` llama a `ofrecerAlJefe` solo si este proceso arrancó como respaldo. Qué comprueban las pruebas: el archivo vuelve de la réplica; un nombre que nadie tiene es `404`; un borrado no se resucita; con n = 2, 3 y 4 el que vuelve ofrece y el escritor adopta. Por qué el `ok` demuestra lo pedido: si el `GET` no buscara, el primario sin `a.txt` daría `404` aunque el respaldo lo tuviera; si el `404` saliera sin preguntar, `nadie.txt` no dejaría `busca_replica … nadie`; si al volver no se ofreciera, `solo.txt` se descartaría y el `GET` seguiría en `404`.

Corrida del 1 ene, más tarde, desde la raíz: `go test ./fase2/origen -race -count=1` dio `ok … fase2/origen 7.867s`. Qué hace el código: `delete`, si tras buscar el nombre sigue sin existir y no estaba borrado, crea la fila versión 1 `existe=false`, anota `publica … causa=sin_copia_viva` y replica. Qué comprueban las pruebas: `TestDeleteSinCopiaVivaNoResucitaAlVolver` con n = 2, 3 y 4, y `TestCanalRevalidaTrasPutIgualYTrasDelete` (borrar lo ya borrado no cambia nada; borrar lo que nunca existió deja `X-Version: 1`). Por qué el `ok` demuestra lo pedido: si el `DELETE` no anotara el borrado, al volver el origen caído el escritor adoptaría `solo.txt` y el `GET` daría `200`.

## Corrida del 1 ene: Docker, réplica, `404` y vuelta

`docker/expo.sh imagen` y `levantar`. Un `docker run` por nodo. Evidencia: `logs/expo-busca-1ene/`, sobre todo `30-limpia.txt` y `32-historial.txt`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| `PUT busca.txt` con los tres orígenes vivos | `200`, `X-Respaldo: origen-2=aplicado,origen-3=aplicado`; `GET` en `origen-2` `200` | La publicación espera a que las réplicas guarden la línea. |
| `docker stop` de `origen-2` y `origen-3`; `PUT sigue.txt` y `PUT solo.txt` | `200`, `X-Respaldo: …=sin_respuesta` | EXP-J08: con las réplicas apagadas el primario sigue publicando. |
| `docker stop origen-1`; `origen-2` asume; `GET solo.txt` y `GET nadie.txt` | los dos `404` `file_doesnt_exist`; historial `busca_replica … nadie` | Si nadie vivo tiene el archivo, el origen contesta no encontrado. |
| `GET busca.txt` en `origen-2` | `200`, cuerpo `desde-el-origen` | Lo que la réplica sí había recibido no se pierde al caer el escritor. |
| `docker start origen-1`; `GET solo.txt` y `GET sigue.txt` en `origen-2` | `200`; `origen-1` queda de respaldo; historial `ofrece … adoptado` y `recupera_de_replica` | Al volver, el origen ofrece y el escritor adopta. |

Qué hace el código que se corrió: el binario de `p20:expo` lleva `busca.go`. Qué comprueba la corrida: acuse con réplica viva, publicación con réplicas apagadas, `404` cuando nadie tiene el archivo, y recuperación al volver. Por qué demuestra lo pedido: si el `PUT` no esperara a la réplica, `X-Respaldo` no diría `aplicado` con los tres vivos; si el `404` saliera sin buscar, no habría `busca_replica`; si al volver no se ofreciera, `solo.txt` seguiría en `404` después del `docker start`.

## Corrida del 1 ene: Docker, `DELETE` sin copia viva

`docker/expo.sh imagen` y `levantar`. Evidencia: `logs/expo-delete-1ene/`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| Réplicas apagadas; `PUT solo.txt` en `origen-1` | `200`, `X-Respaldo: …=sin_respuesta` | El archivo queda solo en el escritor. |
| Cae `origen-1`; asume `origen-2`; `GET solo.txt` | `404` sin `X-Version`; `busca_replica … nadie` | El nuevo escritor no tiene el archivo. |
| `DELETE solo.txt` en `origen-2` | `404`, `X-Version: 1`; `publica … metodo=DELETE … causa=sin_copia_viva` | El borrado queda anotado aunque nadie vivo tuviera el archivo. |
| `GET solo.txt` | `404` con `X-Version: 1` | El escritor recuerda el borrado. |
| Vuelve `origen-1`; `GET solo.txt` en `origen-2` | `404`; `origen-1` anota `descarta_divergente recurso=solo.txt@v1`; los dos estados dicen `solo.txt:borrado` | La vuelta no resucita lo que el escritor nuevo mandó borrar. |

Qué hace el código: `delete`, si tras buscar en las réplicas el nombre sigue sin existir y no estaba borrado, crea la fila versión 1 `existe=false`, llama a `apuntar` y replica. Qué comprueba la corrida: el `DELETE` deja versión, y al volver el archivo no reaparece. Por qué lo demuestra: si el `DELETE` no anotara el borrado, `origen-1` ofrecería `solo.txt` y el `GET` daría `200`.

## Corrida del 1 ene: Docker, el que volvió asume y el borrado sigue

`docker/expo.sh imagen` y `levantar`. Evidencia: `logs/expo-borrado-vuelta-1ene/`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| Réplicas apagadas; `PUT solo.txt` en `origen-1` | `200`, `X-Respaldo: …=sin_respuesta` | El archivo queda solo en el escritor. |
| Cae `origen-1`; asume `origen-2`; `DELETE solo.txt` | `404`, `X-Version: 1`; `causa=sin_copia_viva` | El escritor nuevo anota el borrado. |
| Vuelve `origen-1`; `GET solo.txt` en los dos | `404` con `X-Version: 1`; los dos estados dicen `solo.txt` `existe=false` | Al volver, el nodo recibe el borrado y deja de tener el archivo. |
| Cae `origen-2`; asume `origen-1`; `GET solo.txt` | `404` con `X-Version: 1`; `origen-1` `primario` mandato 3; `solo.txt` sigue `existe=false` | Si el que volvió asume otra vez, el archivo no reaparece. |

Corrida del 1 ene, desde la raíz: `go test ./fase2/origen -race -count=1` dio `ok … fase2/origen 8.192s`. Qué hace el código: `aplicar`, si la línea es un `DELETE` y este nodo todavía tiene el archivo, llama a `imponer` aunque la versión local sea igual o mayor. Qué comprueban las pruebas: `TestPuestaAlDiaBorraAunqueLaVersionNoSuba` (versión local 1 y 2, borrado en versión 1) y `TestVuelveAsumeYElBorradoSigue` con n = 2, 3 y 4. Qué comprueba la corrida Docker: la vuelta, y después la segunda asunción. Por qué lo demuestra: si `aplicar` siguiera saltándose el `DELETE` de versión 1, la réplica con `a.txt` seguiría en `200`; si al asumir otra vez `escanear` viera el archivo, el `GET` de `solo.txt` daría `200`.

## Corrida del 2 ene: Docker, archivo modificado y versión más alta

`docker/expo.sh imagen` y `levantar`. Un `docker run` por nodo, red `p20`, `fase2/config.docker.expo.json`. Evidencia: `logs/expo-sync-modifica-2ene/`.

| Qué se hizo | Qué salió | Qué queda demostrado |
| --- | --- | --- |
| `PUT cambia.txt` v1 con los tres orígenes vivos; `GET` en `origen-2` | `200`, `X-Respaldo: origen-2=aplicado,origen-3=aplicado`; `origen-2` da `uno` v1 | El archivo existía en las réplicas antes de la caída. |
| Cae `origen-1`; asume `origen-2`; `PUT cambia.txt` v2 | `origen-2` primario mandato 2; `PUT` `200` v2; `GET` da `dos` | El escritor nuevo modifica un archivo que ya existía. |
| Vuelve `origen-1`; `GET cambia.txt` en los dos | los dos `200` `dos` v2; `origen-1` anota `iguala con=origen-2 mandato=2 seq=6 archivos=1` | Al volver, el origen copia la versión nueva del archivo modificado. |
| `PUT alto.txt` v1; réplicas apagadas; `PUT alto.txt` v2 en `origen-2`; cae `origen-2`; asumen `origen-1` | `PUT` v2 `X-Respaldo: …=sin_respuesta`; `origen-1` primario mandato 3; `GET alto.txt` da `vieja` v1 | El escritor nuevo no vio la modificación. |
| Vuelve `origen-2`; `GET alto.txt` en los dos | `origen-2` anota `ofrece recurso=alto.txt hacia=origen-1 version=2 resultado=adoptado`; `origen-1` anota `recupera_de_replica recurso=alto.txt version=2`; los dos `200` `nueva` v2 | Al volver, ofrece la versión más alta y el escritor la adopta. |

Corrida del 2 ene, desde la raíz: `go test ./fase2/origen -race -count=1 -run 'TestVuelveYCopiaLaVersionQueElEscritorModifico|TestVuelveYOfreceVersionMasAlta|TestVuelveYOfreceLoQueElEscritorNoTiene|TestVuelveNoResucitaLoQueElEscritorBorro|TestCaeElPrimarioYAsumeElSiguiente|TestRespaldoVuelveYPideLaCola'` dio `ok … fase2/origen 2.442s`. `go test ./fase2/origen -race -count=1 -skip TestInvalidacionListaEnteraConTimeout` dio `ok … fase2/origen 3.691s`. `go test ./fase2/expo ./fase2/panel ./fase2/dosfallos -race -count=1` pasó; `fase2/borde` pasó al correrlo solo. Qué hace el código: al volver, si el mandato no coincide, `rondaRespaldo` ofrece y después llama a `igualarCon`. Qué comprueban las pruebas: el que vuelve copia la modificación del escritor actual, y ofrece la versión más alta cuando el escritor se quedó en la vieja. Qué comprueba la corrida Docker: los mismos dos recorridos en los nodos de `config.docker.expo.json`. Por qué lo demuestra: si `igualarCon` no copiara `cambia.txt` v2, el `GET` de `origen-1` daría `uno`; si la oferta no entregara `alto.txt` v2, `igualarCon` dejaría `vieja` v1 en el escritor.

`TestInvalidacionListaEnteraConTimeout` falló en esta máquina: el `PUT` tardó más de 800 ms. Esa prueba mide el plazo de los avisos. No entra en estos dos casos.

## Corrida del 2 ene: el puerto publicado y Windscribe

Qué hace el código: `docker/p20-lan.sh` escribe dos reglas ACCEPT para `172.28.0.0/16` al frente de las cadenas `windscribe_input` y `windscribe_output`. El panel, `docker/expo.sh` y el JSON no cambian. Decisión: `docs/fase2/decisiones.md`, «El puerto publicado llega al proceso si Windscribe deja pasar la red Docker».

Qué se corrió, con la red de once nodos ya arriba:

```text
curl -m 3 http://127.0.0.1:8080/          # antes: conecta y 0 bytes
docker/p20-lan.sh
curl -m 3 http://127.0.0.1:8080/
curl -m 3 http://127.0.0.1:8080/api/directorios
curl -m 3 http://127.0.0.1:8000/uno.txt
```

Qué comprueba: antes del guion, `curl` a `127.0.0.1:8080` conectaba y vencía el plazo con 0 bytes; `docker-proxy` dejaba SYN-SENT hacia `172.28.0.40:8080`. Las cadenas de Windscribe terminaban en DROP, y solo aceptaban `lo`, `127.0.0.0/8` y el túnel. Después del guion, `GET /` dio `200` y el HTML de la página; `/api/directorios` trajo los tres directorios y los siete nodos, con `origen-1` primario; `GET /uno.txt` al origen publicado dio `200` y 15 bytes. El ping del anfitrión a `172.28.0.40` pasó. Evidencia: `logs/expo-s01-2ene/localhost-8080.html` y `localhost-api-directorios.json`.

Por qué ese resultado demuestra el arreglo: el mismo `curl` que antes no recibía bytes ahora recibe la página, sin cambiar el panel. El corte era el DROP de Windscribe hacia `172.28.0.0/16`.

Qué no se probó: Firefox en esta sentada. Si Windscribe reescribe las cadenas, hay que volver a correr el guion.

El 2 ene, más tarde, Rubén abrió `http://localhost:8080` él mismo, con Windscribe apagado, y la página cargó.

## Revisión del 2 ene: EXP-S01, la pantalla de directorios

Qué se leyó: la casilla EXP-S01; la decisión «EXP-R02, S01, S02 y S03»; `fase2/panel/pagina.html` (`directorios`); `fase2/panel/panel.go` (`leerDirectorios`); `GET /_nodos` en `fase2/directorio/servidor.go`; `fase2/config.docker.expo.json`. El 2 ene Rubén levantó la red con `docker/expo.sh`, abrió `http://localhost:8080` y miró la pestaña Directorios.

Qué vio: la página cargó. En Directorios estaban los nodos vivos, con rol, dirección y canal; una columna por cada directorio; y la concesión de 6 s. `origen-1` salía primario. La intermedia puede dejar vacía la dirección del lector.

Qué comprueba esa mirada: la pantalla pide `GET /api/directorios`, y esa ruta llama a `GET /_nodos` por el canal de cada directorio. Lo que se ve es la lista viva. Un nodo sale cuando pasa una concesión sin latir. El directorio guarda lo que cada nodo dice de sí mismo.

Por qué cierra la revisión: la casilla pide esa pantalla y que Rubén la revise. La vio en la red de once nodos. EXP-S01 queda en `[x]`.

Notas, sin exigir cambio: el 6 de la concesión sale de `/api/red`. `encarnacion` viaja en la foto y no se pinta. Un directorio recién arrancado puede marcar `foto incompleta`.

## Corrida del 2 ene: EXP-S02, el lector de la página

Qué se corrió: `docker/expo.sh levantar` con `fase2/config.docker.expo.json`, once contenedores, un `docker run` por nodo. El Lector de la página es `GET /api/leer?recurso=`. Esa ruta llama a `cliente.Pedir`. En Docker el modo es `dns`: pregunta a los directorios por `cdn.ejemplo.com` y pide a la primera IP. Evidencia: `logs/expo-s02-2ene/`.

Qué salió:

- `uno.txt` primero: `miss`, fuente `172.28.1.21`, `pedido_id` `cc591b`, muestra `primer archivo`. En el historial: lector, `borde-1`, intermedia, `origen-1`.
- `uno.txt` segundo: `miss`, fuente `172.28.2.22`, `pedido_id` `572456`. El DNS puso primero otro borde.
- `uno.txt` tercero: `hit`, fuente `172.28.2.22`, `pedido_id` `5dfd11`. El historial tiene lector y `borde-2`. No hay línea del origen.
- `no-esta.txt`: `file_doesnt_exist`, fuente `172.28.1.21`, `pedido_id` `f17da6`.
- `indice.txt`: `miss`, fuente `172.28.3.23`, muestra `alto.txt`, `cambia.txt`, `dos.txt`, `uno.txt`.
- Con `origen-1`, `origen-2` y `origen-3` parados, a los ~35 s: `sirve_obsoleta` de `uno.txt`, fuente `172.28.3.23`, `pedido_id` `3b1e25`. La intermedia anotó `edad_segundos=26` y `stale_limit=60`.
- Pasado `STALE_LIMIT`: `rechaza`, `pedido_id` `5a1745`. La intermedia anotó `edad_segundos=193` y `causa=supera_limite`. El lector probó más de un borde con el mismo `pedido_id`.

Qué hace el código que se corrió: `leer` arma `http://cdn.ejemplo.com/<recurso>`, pide por el lector de la página y devuelve resultado, versión, fuente, `pedido_id` y la muestra. El lector no elige borde: usa la IP que contestó el DNS.

Qué comprueba la corrida: en la red Docker el Lector pide por el nombre, se ven el archivo y los cinco resultados de la casilla, y el `pedido_id` sigue el pedido de punta a punta.

Por qué ese resultado demuestra lo que la casilla pedía: si el Lector eligiera borde o llevara la lista, la fuente no cambiaría con el DNS. Si no pidiera por el nombre, la URL no sería `http://cdn.ejemplo.com/uno.txt`. Si el `hit` llegara al origen, el historial de `5dfd11` tendría esa línea. Si `STALE_LIMIT` no aplicara, no saldrían `sirve_obsoleta` y después `rechaza`.

Qué no se probó en esta corrida: Firefox de esta máquina abriendo `http://cdn.ejemplo.com/<archivo>`. El DNS de Ubuntu no conoce ese nombre. Ese camino está en `docs/fase2/exposicion.md`, sección 6.

## Revisión del 2 ene: EXP-S02, el lector de la página

Qué se leyó: la casilla EXP-S02; la decisión «EXP-R02, S01, S02 y S03»; `fase2/panel/pagina.html` (`leer`); `fase2/panel/panel.go` (`leer`); `docs/fase2/explicaciones.md`, «El lector de la página abre el nombre de la CDN»; la evidencia de `logs/expo-s02-2ene/`.

Qué vio: el Lector pide `http://cdn.ejemplo.com/<archivo>` por DNS. Salieron `miss`, `hit`, `file_doesnt_exist`, `sirve_obsoleta` y `rechaza`, con el archivo cuando había entrega y con el `pedido_id`. El `hit` no deja línea del origen.

Qué comprueba esa mirada: la casilla pide ese cliente en la misma página. El Lector solo conoce el nombre y el DNS. No elige borde ni lleva la lista.

Por qué cierra la revisión: la casilla pide ese lector y que Rubén lo revise. Se recorrió en la red de once nodos. EXP-S02 queda en `[x]`.

Notas, sin exigir cambio: dos `miss` seguidos salen cuando el DNS da otro borde. Abrir `http://cdn.ejemplo.com/alto.txt` en Firefox de esta máquina es otro camino: hace falta el DNS de la sección 6 de `docs/fase2/exposicion.md`. Los pedidos con orígenes callados tardan unos segundos.

## Nota del 1 ene: el núcleo de orígenes no se parte

No se cambió ni se ejecutó código. Qué se dejó escrito: los tres orígenes están en `172.28.0.0/24` y las órdenes de EXP-J16 no cortan ese núcleo. EXP-R07 y EXP-R08 salieron del tablero. EXP-R06 queda como la caída del origen, la asunción de una réplica y la vuelta. `igualarCon` descarta lo que el que vuelve tenía y el escritor actual no (`descarta_divergente`): un archivo que solo estaba en el origen caído se pierde. La propuesta es ofrecerlo al escritor antes de igualarse. La decisión está en `docs/fase2/decisiones.md`, entrada «El núcleo de orígenes no se parte; caída, asunción y vuelta».

## Nota del 2 ene: fallos de internet que la exposición aún no prueba

No se cambió ni se ejecutó código. Qué se dejó escrito: la exposición tiene que poder provocar los fallos que internet puede provocar con esta red. EXP-J16 no parte el núcleo, no corta un solo sentido y no mira el servicio. El tablero suma EXP-J17–J32, en `[ ]`. EXP-J17 pide las órdenes. El resto son las corridas. La decisión está en `docs/fase2/decisiones.md`, entrada «La exposición prueba los fallos que internet puede provocar».

