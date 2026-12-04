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
