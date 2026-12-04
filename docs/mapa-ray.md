# Mapa de Ray en la fase 1 (F1-S11)

Para cada cosa que pide el README, este texto responde tres preguntas: qué hace nuestro código, qué hace Ray sin que lo hayamos programado, y qué tendremos que escribir nosotros en la fase 2, cuando ya no usemos Ray. Cubre cuatro temas: que los nodos corran separados, dónde se guarda lo que cada uno recuerda, qué pasa si alguno falla, y cómo queda anotado lo que ocurrió.

La idea de la tabla es esta: **Ray no decide la caché**. Si la respuesta es `hit` o `miss`, si venció el tiempo de vida, a quién se echa cuando el borde se llena, si una copia quedó invalidada, si se revalida, y si se puede servir una copia vieja (`STALE_LIMIT`), lo decide el código de `fase1/`. Ray arranca los procesos y lleva el mensaje de uno a otro.

## Qué usa el código de Ray

| Llamada | Dónde | Para qué |
| --- | --- | --- |
| `ray.init()` / `ray.shutdown()` | `arrancar_*.py`, `escenarios.py`, `checklist.py`, `interfaz.py` | Encender Ray en esta máquina y apagarlo al terminar |
| `@ray.remote` sobre una clase | `origen.py`, `borde.py`, `cliente.py` | Cada nodo corre en su propio proceso y conserva lo que guardó entre un pedido y el siguiente |
| `Clase.remote(...)` | los arranques | Crear ese proceso |
| `actor.metodo.remote(...)` | el cliente llama al borde, el borde al origen, el origen a los bordes | Mandar un mensaje a otro proceso, con los datos y, si hace falta, con el archivo |
| `ray.get(...)` | los tres nodos y los arranques | Quedarse esperando la respuesta |
| `ray.wait(..., timeout=…)` | `cliente.py` al llamar al borde, `borde.py` al llamar al origen | Esperar solo unos segundos. Si no vuelve, se anota `timeout` |
| `RayActorError` | `cliente.py`, `borde.py`, `origen.py` | Ray avisa que el proceso al que se llamó ya murió. Eso es la línea `nodo_caido`. El cliente y el borde también la anotan si la llamada falla por otro error de Ray |
| `ray.kill(...)` | `escenarios.py` | En las pruebas, matar a propósito un borde o el origen |
| la referencia al otro nodo | al crear el borde se le pasa el origen; al cliente, los bordes; al origen, la lista de bordes | Saber a quién hablarle. Ray guarda esa referencia y llega solo |

No usamos nada más de Ray. No hay funciones sueltas marcadas como remotas, no guardamos objetos en el almacén de Ray a mano, no elegimos en qué máquina corre cada nodo, y no pedimos que Ray repita una llamada si falla.

## Por requisito

| Qué pide el README | Qué hace nuestro código | Qué hace Ray hoy | Qué habrá que escribir en la fase 2 |
| --- | --- | --- | --- |
| **Varios procesos: un origen, varios bordes y clientes** | Las clases `Origen`, `Borde` y `Cliente`, y los programas que los arrancan | Crea un proceso por nodo, elige dónde corre y lo vigila | Un programa por nodo, arrancado a mano, con su dirección y su puerto. Cada uno se levanta solo, sin un programa que los encienda todos juntos |
| **Cómo se hablan los nodos** | Las funciones `pedir`, `responder` e `invalidar`, y los diccionarios que devuelven | Empaca el mensaje (los datos y el archivo) y lo lleva al otro proceso. Lo entrega una vez y, para un mismo nodo, en orden | HTTP, con la biblioteca del lenguaje. Quien lee hace `GET /<recurso>` al borde. El borde, si no tiene una copia usable, hace `GET /<recurso>` al origen. Para revalidar, ese `GET` lleva la versión local y, si coincide, la respuesta no trae el archivo. Quien publica habla solo con el origen: `PUT` crea o reemplaza, `DELETE` borra. El borde rechaza esas dos. El aviso de invalidación sale del origen hacia los bordes y no pasa por el lector |
| **Quién sabe dónde está el otro** | La lista fija `Config.bordes` y `anotar_bordes` | La referencia al proceso: Ray sabe llegar con ella | Las direcciones escritas en la configuración. El origen necesita la lista de bordes para avisarles cuando algo cambia |
| **Elegir de qué borde pedir** | `selector.py` y `cliente.py` | Nada | Nada nuevo: la regla es nuestra |
| **Hit, miss, tiempo de vida, versiones y expulsión** | `borde.py` y `origen.py` | Nada | Nada nuevo |
| **Lo que recuerda el origen (versiones)** | Una tabla en memoria y el resumen del archivo en `contenido/` | Esa memoria dura lo que dura el proceso | Guardar la versión y el resumen en disco. Hoy, si el origen se reinicia, vuelve a la versión 1 |
| **Lo que recuerda el borde (copias)** | La lista de copias en memoria | Igual: si el proceso muere, arranca vacío | Decidir si la caché sobrevive al reinicio. Hoy no. La ficha F3-S03 lo cuenta así |
| **Invalidar y revalidar** | El origen avisa y el borde marca la copia. Si la copia solo venció, el borde manda su número de versión y el origen contesta si es la misma, sin mandar el archivo (F1-S08 y F1-R08) | La llamada del origen al borde, y la respuesta | El aviso escrito en el mensaje HTTP, con un tiempo de espera. La revalidación es un `GET` con la versión local: si es la misma, la respuesta no trae el archivo |
| **Si un borde falla** | El cliente espera un tiempo. Si no hay respuesta, o el proceso murió, anota `timeout` o `nodo_caido` y el selector prueba el otro borde | `ray.wait` con tiempo límite, y el aviso de que el proceso murió | La conexión no se abre, o la respuesta no llega a tiempo. El cliente prueba el otro borde, igual que ahora |
| **Si el origen falla, o queda partido del borde** | El borde espera, y si no hay respuesta aplica `STALE_LIMIT`. `particion(True)` simula el corte sin llamar al origen | `ray.wait` con tiempo límite, y el aviso de que el proceso murió | Lo mismo, con la conexión HTTP. El corte se provoca de verdad: apagar el proceso o cerrar el puerto, en vez del interruptor de la fase 1 |
| **Repetir un pedido** | No se repite. Cada pedido es una llamada. El `pedido_id` lo crea el cliente | Ray no vuelve a mandar la llamada solo (y no queremos que lo haga) | Decir qué se puede volver a pedir y cómo se reconoce un `pedido_id` que ya se vio (F2-S14) |
| **Dejar escrito lo que pasó** | `registrar`: una línea por operación, en `logs/<nodo>.log`, con el mismo `pedido_id` de punta a punta | Muestra en la consola de quien arrancó lo que imprime cada proceso (por eso se ve `(Borde pid=…)`) | El formato no cambia. Cada programa escribe su archivo y su propia consola |

## Lo que Ray hace por nosotros y no hay que olvidar

- **El mensaje llega una vez y en orden.** Las llamadas a un mismo nodo se atienden una detrás de otra. Con HTTP eso ya no viene dado: una petición puede perderse o repetirse, y hay que decidir qué hacer.
- **Un nodo atiende un pedido cada vez.** Por eso la lista de copias no necesita un candado. Cuando haya varios clientes a la vez, habrá que decidir si el borde sigue atendiendo de a uno o si protege esa lista.
- **El mensaje viaja armado.** Hoy el diccionario y el archivo llegan juntos, sin que nosotros digamos cómo se empaquetan. En la fase 2 el mensaje es HTTP: la cabecera dice el resultado y la versión, y el cuerpo, si lo hay, es el archivo.
- **Ray se entera enseguida si un proceso murió.** No hace falta esperar los 2 segundos. Con HTTP, un proceso muerto puede parecer uno que tardó demasiado. `nodo_caido` y `timeout` se van a distinguir por el error de la conexión, no por un aviso de Ray.
- **Ray sabe llegar al otro nodo** con la referencia que le guardamos. En la fase 2 esa referencia es una dirección escrita en la configuración. El origen no puede avisar a un borde que no esté en su lista.
- **Lo que ya es nuestro y Ray no toca:** el tiempo de vida, la expulsión, `STALE_LIMIT`, la regla de la copia invalidada, el selector y el formato del historial. Eso sigue igual en la fase 2.

## Cómo se comprobó

Las filas de fallo tienen un escenario y líneas en `logs/`:

- Borde muerto: `python3 -m fase1.escenarios selector`. En la revisión de F1-S07, el pedido `7520f1` anota `nodo_caido` y lo resuelve `borde-2`.
- Origen muerto: `python3 -m fase1.escenarios origen_caido`. El 26 nov, el pedido `e65925` anota `nodo_caido destino=origen` y `sirve_obsoleta`.
- Partición y las dos ramas de `STALE_LIMIT`: `python3 -m fase1.escenarios obsoleto`. El 26 nov, `7900d4` sirve la copia a 1 s y `f460f2` la rechaza a los 6 s. El detalle está en `docs/experimento-fase1.md`.
- Copia invalidada con el origen inalcanzable: `python3 -m fase1.escenarios invalidada`. El 26 nov, `baf5d8` anota `rechaza causa=invalidada` y el cliente, `fuente=ninguna`.
- Aviso que un borde no aplica: `python3 -m fase1.escenarios perdida` (F1-R07).
