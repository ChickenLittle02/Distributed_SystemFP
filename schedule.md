# Estado del proyecto

Proyecto **P20 — Caché de contenido en el borde y red de distribución**, tal como está descrito en el [README](README.md). La información del curso está en [Sistemas Distribuidos 2026](https://matcom.github.io/distributed-systems-2026/). El enunciado de este tema es [P20](https://matcom.github.io/distributed-systems-2026/es/projects/p20-edge-cache/); la metodología común y los escenarios de fallo están en [metodología](https://matcom.github.io/distributed-systems-2026/es/projects/methodology/) y en la [biblioteca de escenarios](https://matcom.github.io/distributed-systems-2026/es/labs/scenarios/).

Este archivo es el tablero del proyecto. Cada casilla es una tarea concreta. Se marca cuando el trabajo está hecho, aunque sea antes o después del día del plan. La fecha que aparece al lado es solo la referencia del calendario.

Equipo: **Rubén** y **Samy**. Las dos personas implementan, documentan y revisan.

## Cómo se marca

- `[ ]` pendiente
- `[~]` en curso
- `[x]` hecho

Una tarea se marca hecha cuando se cumplen estas cosas:

1. El comportamiento o el documento ya está en el repositorio.
2. La otra persona lo revisó y puede explicarlo con sus palabras.
3. Si hubo una decisión de diseño, ya hay entrada en el archivo de decisiones de esa fase.
4. Si la tarea tocó código (archivo nuevo, función nueva, o comportamiento nuevo en un archivo que ya existía), el mapa de esa fase está actualizado ese mismo día: qué es, dónde está y qué hace. En la fase 1 el mapa es `docs/codigo.md`. En la fase 2 es `docs/fase2/codigo.md`. Si el código cambió y esa página no, la tarea sigue abierta.

Los puntos 3 y 4, en la fase 1, usan `docs/decisiones.md` y `docs/codigo.md`. En la fase 2 usan `docs/fase2/decisiones.md` y `docs/fase2/codigo.md`. La regla de no mezclar las dos documentaciones está al principio de la fase 2.

La entrada de decisión la escribe quien implementa, con este formato:

```text
### YYYY-MM-DD — título corto
- Decisión:
- Alternativas consideradas:
- Por qué esta:
- Qué no resuelve:
- Dónde está en el código:
- Implementa:
- Revisa:
```

Para ver el estado: recorre una fase y cuenta casillas abiertas. Para ver a quién le falta: mira solo el bloque de esa persona. Lo hecho son las casillas `[x]`, en el mismo sitio.

## Reglas que cierran el trabajo

- Cada archivo de código empieza con un comentario de qué responsabilidad tiene y qué no hace.
- Cada función o tipo público lleva una línea: qué entra, qué sale, y qué hace si el otro nodo no contesta.
- El comentario explica el funcionamiento. La justificación vive en el archivo de decisiones de esa fase: `docs/decisiones.md` en la fase 1 y `docs/fase2/decisiones.md` en la fase 2.
- Cada decisión de código se escribe el mismo día en el archivo de decisiones de esa fase: qué se eligió, qué alternativas había y por qué esta. Vale para una decisión de diseño y para una decisión de cómo está escrito el código (un solo intento, un plazo, qué error se devuelve, qué no usa la biblioteca). Si el código nuevo tomó una decisión y no hay entrada, la tarea sigue abierta.
- El mapa del código dice, de cada pieza, qué es, dónde está, qué hace, por qué lo hace y para qué se usa. En la fase 1 es `docs/codigo.md`. En la fase 2 es `docs/fase2/codigo.md`. Quien implementa actualiza la página de su fase en la misma sentada en que crea o cambia código. Código nuevo sin esa entrada deja la tarea abierta. El mapa no sustituye los comentarios del archivo ni al archivo de decisiones: el porqué largo está en la decisión, y el mapa lo resume y cita esa entrada.
- Al cerrar una tarea de código se revisan juntas tres cosas: el archivo (comentario de cabecera y de funciones públicas), la entrada en el mapa de esa fase (qué hace, por qué y para qué se usa), y la decisión en el archivo de decisiones de esa fase.
- A partir de la fase 2, cada vez que se ejecuta código o una prueba, el mapa de esa fase (`docs/fase2/codigo.md`) deja escrito el mismo día tres cosas: qué hace el código que se corrió, qué comprueba la prueba, y, si el resultado fue favorable, por qué ese resultado demuestra lo que la prueba pedía. Pegar solo `ok` o el código de salida no cierra la nota. Si se corrió y esa nota no está, la tarea sigue abierta. El modelo es la sección `fase2/transporte` de `docs/fase2/codigo.md`.
- Se puede usar la biblioteca estándar del lenguaje para sockets, tiempo, serialización, pruebas y, cuando toque, TLS. Ray solo se usa en la fase 1.
- La contribución del proyecto es la caché, la selección de fuente, la frescura, la invalidación y la regla de contenido obsoleto. Eso se escribe en este repositorio.
- Hay que dejar escritas las decisiones que el README dejó abiertas: política concreta de selección, política de expulsión, valor de `STALE_LIMIT`, qué se considera “el origen no responde”, y cómo se simula una invalidación perdida.
- Una lista estática de direcciones en la configuración es válida si está justificada en `docs/decisiones.md`.
- En la fase 2 cada quien implementa el rol que el otro escribió en Ray. Los dos tienen que poder defender origen y borde.
- TLS empieza solo cuando la lista de la fase 2 y la lista de la fase 3 están verdes. Hasta entonces `cifrado = false`.

## Fechas de referencia

| Entrega | Lista en el repo | Fecha oficial |
| --- | --- | --- |
| Fase 1, Ray (15 %) | domingo 30 de noviembre de 2026 | martes 1 de diciembre de 2026 |
| Fase 2, diseño nativo (50 %) | viernes 25 de diciembre de 2026 | viernes 1 de enero de 2027 |
| Fase 3, campaña e informe (35 %) | miércoles 30 de diciembre de 2026 | viernes 1 de enero de 2027 |
| TLS, plus del README | viernes 1 de enero de 2027, solo si el 30 quedó verde | viernes 1 de enero de 2027 |
| Defensa individual | el material ya está cerrado el 1 de enero | domingo 3 o lunes 4 de enero de 2027 |

El issue de la conferencia lo redactan Rubén y Samy. El texto está en la tarea F1-J07.

---

## Fase 1 — Prototipo Ray

Lista interna: **30 de noviembre**. Los diez comportamientos siguen cerrados desde el 20. El 26 y el 27 se construye la interfaz y se redacta el informe. El 28 se prueba la interfaz a mano. El 29 y el 30 corrigen defectos de toda la lista, interfaz e informe incluidos. El 1 de diciembre se publica el issue.

Corrida objetivo: un origen, dos bordes y un cliente, en varios procesos. La interfaz es otra corrida, manual, con ese mismo origen y esos dos bordes: publicar archivos, ver la caché y pedir como cliente.

### Rubén

- [x] **F1-R01** Arranque de Ray en local: un origen vacío corre. (plan 16–17 nov) `python3 -m fase1.arrancar_origen` crea el actor y deja `listo` en `logs/origen.log`. Documentado en `docs/codigo.md`. Revisado por Samy el 19 nov.
- [x] **F1-R02** `docs/contrato.md`: operaciones visibles (pedir un recurso, recibir versión y resultado), sin nombres internos de Ray. Samy revisa. (plan 16–17 nov) El texto ya cubre `rechaza` y `file_doesnt_exist`. Revisado por Samy el 19 nov; pidió precisar en el texto los dos niveles de `rechaza` (el del borde no es final; el final lo anota el cliente), ver la revisión de esa entrada en `docs/decisiones.md`.
- [x] **F1-R03** Esqueleto de `registrar` con el formato del README. Samy revisa. (plan 16–17 nov) Código en `fase1/registro.py`. Documentado en `docs/codigo.md`. Revisado por Samy el 19 nov: es la única función que escribe el historial, y borde, selector y cliente la usan tal cual.
- [x] **F1-R04** Esqueleto del actor origen. Samy revisa. (plan 16–17 nov) Actor en `fase1/origen.py`. Documentado en `docs/codigo.md`. Revisado por Samy el 19 nov; dejó dos preguntas abiertas para R06 y R08 en `docs/decisiones.md`.
- [x] **F1-R05** El origen guarda versiones, responde un recurso y anota `responde`. Samy revisa. (plan 18–20 nov) `responder` en `fase1/origen.py` lee `contenido/`, versiona por hash y anota. Documentado en `docs/codigo.md`. Revisado por Samy el 19 nov. Propuesta de Samy para R08: `responder(pedido_id, recurso, version_local=None)`.
- [x] **F1-R06** Invalidación desde el origen, con la lista de bordes avisados. Samy la aplica en el borde. (plan 21–22 nov) `invalidar` en `fase1/origen.py` avisa a los bordes de `anotar_bordes` y anota `bordes=borde-1,borde-2`. El borde no borra la copia: la marca `invalidada` y no la devuelve. El pedido siguiente es `miss causa=invalidada` y, si el origen contesta, baja la versión nueva. Escenario `python3 -m fase1.escenarios invalidar`. Documentado en `docs/codigo.md` y `docs/decisiones.md`. Revisado por Samy el 20 nov (observaciones en `docs/decisiones.md`).
- [x] **F1-R07** Caso en que un borde no recibe el aviso, anotado en el historial. Samy revisa. (plan 21–22 nov) `perder_avisos` en `fase1/borde.py`: el aviso llega, no se aplica, la copia vieja sigue y se anota `invalidacion_perdida`. El origen no lo incluye en `bordes=`. Escenario `python3 -m fase1.escenarios perdida`. Documentado en `docs/codigo.md` y `docs/decisiones.md`. Revisado por Samy el 20 nov (observaciones en `docs/decisiones.md`).
- [x] **F1-R08** Revalidación del lado origen: misma versión o versión nueva. Samy revisa. (plan 23–24 nov) `responder(pedido_id, recurso, version_local=None)`. Si coincide, `misma=si` y sin bytes. Si no, el archivo y `misma=no`. Escenario `python3 -m fase1.escenarios revalidar`. Documentado en `docs/codigo.md` y `docs/decisiones.md`. Revisado por Samy el 20 nov (observaciones en `docs/decisiones.md`). El borde la usa desde F1-S08 (19 nov).
- [x] **F1-R09** Provoca la partición del experimento y deja la evidencia en `logs/`. Samy redacta la ficha. (plan 25–26 nov) Corrida de Rubén el 19 nov: `P20_TTL=3 P20_STALE_LIMIT=4 python3 -m fase1.escenarios obsoleto`. En `logs/borde-1.log` quedan `particion estado=cortada`, `hit` fresca, `sirve_obsoleta` con `edad_segundos=1`, `rechaza causa=supera_limite` con `edad_segundos=6` y, al reparar, `revalida renovo=si` y `hit`. El pedido que rechaza `borde-1` lo resuelve `borde-2` (`pedido=010bd0`). La ficha es `docs/experimento-fase1.md`.
- [x] **F1-R10** `docs/salida-fase1.md`: las cinco respuestas de la compuerta (qué problema resuelve, qué comportamiento tiene que sobrevivir al rediseño, qué hace el código, qué hace Ray, qué semántica de fallo se observó). Samy revisa. (plan 27 nov) Escrito el 19 nov a partir de la corrida de F1-R09. Revisado por Samy el 20 nov: fiel al código. Dos notas para Rubén: «Qué hace Ray» y «Qué sobrevive» dicen que la fase 2 va por `enviar`/`recibir` sobre TCP, y la decisión del 20 nov dice HTTP (alinear README, tablero y este documento); en la tabla de la corrida, en `010bd0`, decir que `borde-1` no borra la copia, que es lo que permite el `revalida renovo=si` del pedido siguiente.
- [x] **F1-R11** Revisa el diagrama y el mapa de Samy, y se los explica en voz alta. (plan 27 nov; revisión escrita el 4 dic) El dibujo de `docs/diagrama.md` coincide con el código: cuatro procesos, el selector dentro del cliente, la invalidación origen → bordes, la interfaz como script y no como nodo. En «Cómo viaja el mensaje» la fase 2 seguía dicha como texto sobre TCP; queda en HTTP, como la decisión del 20 nov y como `docs/mapa-ray.md`. El mapa coincide con las llamadas (`ray.init`, `@ray.remote`, `ray.get`, `ray.wait`, `RayActorError`, `ray.kill`) y con las filas de fallo. Faltaba `interfaz.py` en la fila de `ray.init` / `ray.shutdown`: la página los usa y se añadió. La explicación en voz alta queda para la sesión con Samy.
- [~] **F1-R12** Pantalla del origen en `fase1/interfaz.py`. Lista los archivos de `contenido/`. Permite agregar, modificar y eliminar. Después de cada operación el origen vuelve a leer el disco y deja la versión al día (hash). Modificar o eliminar llaman a `invalidar`: el borde que tenía copia la marca y deja de servirla; el pedido siguiente baja la versión nueva o recibe `file_doesnt_exist`. Agregar no avisa, porque ningún borde tiene esa copia: entra en un borde cuando un cliente la pide. La página no escribe el historial por su cuenta. Sin framework ni dependencia nueva. Samy revisa. (plan 26–27 nov) Hecho el 26 nov: `python3 -m fase1.interfaz` abre `http://127.0.0.1:8765/`. Agregar llama a `refrescar` y no avisa. Modificar y eliminar llaman a `invalidar`. La página no usa `registrar`. Falta la revisión de Samy.

### Samy

- [x] **F1-S01** Arranque de Ray en local: un borde vacío corre. (plan 16–17 nov) `python3 -m fase1.arrancar_borde` crea origen y `borde-1`, deja `listo` en `logs/borde-1.log` y muestra el estado vacío. Documentado en `docs/codigo.md`. Revisado por Rubén el 19 nov. La explicación del arranque (Ray, worker y handle) está en `docs/explicaciones.md`.
- [x] **F1-S02** Borrador de `docs/diagrama.md`: componentes de la aplicación y qué parte de Ray usa cada uno. Rubén revisa. (plan 16–17 nov) Borrador escrito: procesos, tabla componente/Ray y lo que Ray decide por nosotros. Revisado por Rubén el 19 nov. El dibujo y la tabla coinciden con el código. Se quitó la frase de apertura que decía que el borrador se completaba cuando el borde tuviera caché.
- [x] **F1-S03** Esqueleto del actor borde y del cliente. Rubén revisa. (plan 16–17 nov) `fase1/borde.py` (reenvía al origen, sin copias), `fase1/cliente.py` (pedido_id, solicitud, respuesta), `fase1/config.py` y `fase1/arrancar_sistema.py` (origen + 2 bordes + cliente, un pedido de prueba). Documentado en `docs/codigo.md` y `docs/decisiones.md`. Revisado por Rubén el 19 nov. Cuatro actores; el selector vive en el proceso del cliente (explicado en `docs/explicaciones.md`). «Sin copias» describe el esqueleto del 17 nov; desde F1-S04 el borde guarda copias. Se quitó de la decisión del 17 nov la frase que decía que el cliente espera sin límite.
- [x] **F1-S04** Borde: miss, bajada desde el origen, `guarda` y hit. Anota `miss`, `hit`, `pide_origen` y `guarda`. Rubén revisa. (plan 18–20 nov) `fase1/borde.py` guarda copias en memoria (`Copia`: versión, bytes, hora); `pedir` anota `miss causa=no_esta`, `pide_origen`, `guarda` y, en el segundo pedido, `hit` sin tocar el origen. `python3 -m fase1.arrancar_sistema` hace miss → hit → `file_doesnt_exist`. Documentado en `docs/codigo.md` y `docs/decisiones.md`. Revisado por Rubén el 19 nov. Corrida de esa noche: `725bee` miss y `guarda`, `3855ec` hit sin línea en el origen, `3e8e8c` `file_doesnt_exist`. Hit, miss, timeout y `STALE_LIMIT` están definidos en `docs/explicaciones.md`. Se reescribió «Qué no resuelve» de la decisión del 18 nov: lo que queda es que la copia no sobrevive al reinicio.
- [x] **F1-S05** TTL y estado fresca / obsoleta en el borde. Rubén revisa. (plan 21–22 nov; hecho el 19 nov) `Copia.expira_en`; `hit estado=fresca`, `miss causa=expirada`, `pide_origen version=N`, `revalida renovo=si|no`; `estado()` dice fresca/obsoleta. Escenario `python3 -m fase1.escenarios ttl` (con `P20_TTL=3`). Documentado en `docs/codigo.md` y `docs/decisiones.md`. Revisado por Rubén el 19 nov. Corrida `P20_TTL=3`: `026f92` miss y `guarda`, `d5ebb2` hit fresca, a los 4 s estado `obsoleta`, `43aea3` revalida `misma=si` sin bytes y hit. Se quitó la frase que decía que la revalidación baja el archivo entero y que no hay timeout.
- [x] **F1-S06** Expulsión LRU con capacidad pequeña, visible en el log. Rubén revisa. (plan 21–22 nov; hecho el 19 nov) `OrderedDict` en orden de uso, capacidad 2, línea `expulsion recurso=… politica=LRU entra=…`. `contenido/apunte-2.txt` y `apunte-3.txt` para llenar el borde. Escenario `fase1.escenarios lru`. Documentado. Revisado por Rubén el 20 nov. El hit de `apunte.txt` la deja al final y sale `apunte-2.txt`, no la más antigua. Se quitó «cuando exista» de la decisión: una copia invalidada también puede ser expulsada.
- [x] **F1-S07** Selección de fuente: si un borde no responde, el cliente usa el otro. Rubén revisa. (plan 21–22 nov; hecho el 19 nov) `fase1/selector.py` (orden fijo de `Config.bordes`, el que no respondió va al final `evitar_borde_segundos`) y `fase1/cliente.py` con `ray.wait(timeout)`: líneas `timeout` / `nodo_caido` y `solicitud` al siguiente borde; `rechaza` de un borde también pasa al siguiente. Escenario `fase1.escenarios selector` (mata `borde-1`). Documentado. Revisado por Rubén el 20 nov. Corrida `selector`: `6701c3` miss por `borde-1`, `7520f1` anota `nodo_caido` y lo resuelve `borde-2`, `d39273` va directo a `borde-2` y es hit. El `rechaza` que pasa al siguiente se vio en F1-R09 (`010bd0`). Un borde lento sigue en la ficha F3-R03.
- [x] **F1-S08** Revalidación del lado borde. Rubén revisa. (plan 23–24 nov; hecho el 19 nov) Con una copia expirada el borde manda `version_local=copia.version` a `responder` (F1-R08): si contesta `misma=True` no viajan bytes, `revalida renovo=si` y `hit`; si trae otra versión, `guarda` y `miss`. Una copia invalidada no se revalida: pide el archivo entero. Escenario `ttl`. Documentado en `docs/codigo.md` y `docs/decisiones.md`. Revisado por Rubén el 26 nov. Corrida `P20_TTL=3`: `9af996` (escenario `ttl`) `responde misma=si` sin bytes, `revalida renovo=si` y `hit`; `4d1384` copia expirada y el archivo cambió, `responde misma=no`, `revalida renovo=no bajo_otra=si`, `guarda` y `miss`; `e131d8` (escenario `invalidar`) copia invalidada, el origen responde `version=2` sin `misma=` y el borde baja el archivo entero; `e02781` `invalidar` sin cambiar el archivo, `revalida renovo=no` sin `bajo_otra` y `miss`.
- [x] **F1-S09** Regla de obsoleto cuando el origen no responde: `sirve_obsoleta` dentro de `STALE_LIMIT` y `rechaza` fuera. Rubén define el número con ella y revisa. (plan 23–24 nov; hecho el 19 nov) `ray.wait(timeout)` al origen; líneas `timeout`, `nodo_caido`, `timeout causa=particion`, `origen_no_responde`, `sirve_obsoleta`, `rechaza causa=no_esta|invalidada|supera_limite`; `particion(True|False)` en el borde. Una copia invalidada da `rechaza causa=invalidada`. Escenarios `obsoleto`, `invalidada`, `origen_caido`. Documentado en `docs/codigo.md` y `docs/decisiones.md`. Revisado por Rubén el 26 nov. `STALE_LIMIT` de la fase 1 queda en 60 s. Corrida `P20_TTL=3 P20_STALE_LIMIT=4` del escenario `obsoleto`: `e074f2` hit fresca con la partición cortada, `7900d4` `sirve_obsoleta` con `edad_segundos=1`, `f460f2` `rechaza causa=supera_limite` con `edad_segundos=6` (la copia sigue guardada; el cliente lo resuelve `borde-2`) y, al reparar, `11b774` `revalida renovo=si` y `hit`. Corrida `P20_TTL=3` (límite 60): `baf5d8` (`invalidada`) `rechaza causa=invalidada` en los dos bordes y el cliente anota `rechaza fuente=ninguna`; al reparar, `68abe1` baja la versión 2. `e65925` (`origen_caido`) anota `nodo_caido destino=origen` y `sirve_obsoleta` con `edad_segundos=1 stale_limit=60`. Un origen lento sigue en la ficha F3-R03.
- [x] **F1-S10** `docs/experimento-fase1.md`: escenario, predicción y qué se observó en la partición (una copia dentro del límite y otra fuera). Rubén revisa. (plan 25–26 nov; hecho el 19 nov) Ficha escrita con la predicción, los logs de la corrida del 19 nov (`P20_TTL=3 P20_STALE_LIMIT=4`, escenario `obsoleto`) y la corrida con copia invalidada. Revisado por Rubén el 26 nov. La predicción coincide con la corrida del 19 (`fdec90`, `94dbc7`, `11b12d` `sirve_obsoleta`, `90bd3e` `rechaza causa=supera_limite`, `c46cff` `revalida renovo=si`) y con la del 26 (`e074f2`, `7900d4`, `f460f2`, `11b774` con `responde misma=si`, como dice la nota de la ficha). La copia invalidada del 26 es `baf5d8`: `rechaza causa=invalidada` y el cliente anota `fuente=ninguna`. Se quitó de «Qué queda sin saber» que `STALE_LIMIT` siguiera provisional: el 26 nov quedó en 60 s.
- [x] **F1-S11** `docs/mapa-ray.md`: para cada requisito, qué lo resuelve hoy Ray y qué habría que hacer explícito después. Cubre ejecución remota, estado, fallo y observabilidad. Rubén revisa. (plan 25–26 nov; hecho el 19 nov) Tabla de llamadas a Ray, tabla por requisito y lista de lo que Ray decide por nosotros. Revisado por Rubén el 26 nov. La tabla de llamadas coincide con el código; se añadió `checklist.py` en `ray.init` / `ray.shutdown`, y el aviso de que el cliente y el borde también anotan `nodo_caido` si la llamada falla por otro error de Ray. La fila de comunicación decía `enviar`/`recibir` sobre TCP: queda en HTTP, como la decisión del 20 nov. Las filas de fallo citan `7520f1`, `e65925`, `7900d4`, `f460f2` y `baf5d8`. El texto se reescribió en lenguaje llano.
- [x] **F1-S12** Revisa el contrato, el registro y las decisiones de Rubén, y se los explica en voz alta. (plan 27 nov; hecho el 19–20 nov) Las 17 decisiones de Rubén llevan «Revisa: Samy» con observaciones en `docs/decisiones.md`; el contrato y `registrar` se revisaron con ellas (R02, R03 en `[x]`). Las explicaciones en voz alta quedan para la sesión del 27 con el checklist.
- [x] **F1-S13** La misma interfaz muestra la caché de cada borde. Por cada copia: recurso, versión y estado (fresca, obsoleta o invalidada), leídos de `estado()`. Es una lectura: no es un pedido y no baja nada del origen. Hecho el 1 dic en `fase1/interfaz.py` (`caches`). Revisado por Rubén el 4 dic (observaciones en la entrada del 1 dic de `docs/decisiones.md`): `caches` espera 2 s por borde, no llama a `pedir` ni a `registrar`, y pinta recurso, versión y estado. (plan 26–27 nov)
- [x] **F1-S14** Cliente simulado en la misma interfaz. Se elige un borde y un recurso y se pide. El pedido pasa por el cliente que ya existe (`pedido_id`, `solicitud`, `respuesta`). Si ese borde no responde, el selector usa el otro. El resultado (`hit`, `miss`, `sirve_obsoleta`, `rechaza` o `file_doesnt_exist`) se ve en la página y queda en `logs/`. El cliente simulado no escribe en el origen. Hecho el 1 dic: un `Cliente` por borde, cada uno con ese borde primero (`pedir` en `fase1/interfaz.py`). Revisado por Rubén el 4 dic: la página llama a `Cliente.pedir` y no al origen; el plazo y el paso al otro borde son los del cliente. (plan 27–28 nov)

### Los dos

- [x] **F1-J01** Primera entrada de `docs/decisiones.md`: lenguaje Python + Ray, y el valor inicial de `STALE_LIMIT`. (plan 16–17 nov) Las dos entradas están escritas y revisadas por Samy el 19 nov (observaciones en cada entrada).
- [x] **F1-J02** Un cliente pide un recurso desconocido y el segundo pedido es hit. El historial se filtra por `pedido_id`. (plan 18–20 nov) `python3 -m fase1.checklist` lo hace y al final imprime `grep "pedido=<id>" logs/*.log` con las seis líneas del primer miss en los cuatro nodos (20 nov). Rubén lo confirma al correr el checklist.
- [x] **F1-J03** `registrar` está activo desde la primera operación, con el formato del README. `cifrado = false`. La comprobación 10 del checklist exige que la primera línea de cada nodo sea `listo` y que exista `config cifrado=false` (20 nov, pasa). `cifrado` es `False` en `fase1/config.py`.
- [x] **F1-J04** Cada archivo de código de esta fase tiene comentario de cabecera, cada función pública tiene su línea de funcionamiento, y `docs/codigo.md` describe todas las piezas de esta fase. Comprobado el 20 nov: los 12 archivos de `fase1/` empiezan con su docstring de responsabilidad y `docs/codigo.md` tiene entrada para cada uno.
- [x] **F1-J05** Los resultados del cliente existen: `hit`, `miss`, `sirve_obsoleta`, `rechaza`, `file_doesnt_exist`. (plan 23–24 nov) El checklist comprueba los cinco en `logs/cliente.log` (20 nov, pasa).
- [x] **F1-J06** Checklist juntos. Los diez comportamientos de abajo corren en una corrida repetible. Si algo falla, se anota aquí y se corrige el 29 o el 30. (plan 28 nov; cerrado el 20 nov) `python3 -m fase1.checklist` (unos 40 s) corre arranque + siete escenarios y comprueba los diez en `logs/`; el 20 nov pasaron los diez y los cinco resultados, y las casillas de abajo se marcaron con esa corrida. Rubén lo corre por su lado y, si algo le falla, lo anota aquí.
- [x] **F1-J07** Texto del issue escrito en local, sin publicarlo. (plan 29–30 nov; escrito el 20 nov) El texto completo, con nombres y grupos, está en `docs/issue-fase1.md`.
- [ ] **F1-J08** El repositorio se abre sin cuenta. Publican el issue en [matcom/distributed-systems-2026](https://github.com/matcom/distributed-systems-2026). Antes, `main` incluye la interfaz (F1-R12, F1-S13, F1-S14, F1-J09) y `docs/informe-fase1.md`. (plan 1 dic)
- [x] **F1-J09** La interfaz arranca con el prototipo: un origen, dos bordes y la página (`python3 -m fase1.interfaz`). Corrida manual: agregar un archivo y pedirlo a un borde (`miss` y `guarda`); modificarlo y ver que el borde deja de servir la copia vieja y el pedido siguiente trae la versión nueva; eliminarlo y ver que el borde ya no la sirve. Rubén escribe la parte del origen; Samy, la de los bordes y la del cliente simulado. Corrida del 1 dic hecha por HTTP contra el servidor real, los siete pasos bien. Rubén la repitió a mano el 1 dic en `http://127.0.0.1:8765/` con `entrega-f1.txt` (borrado al terminar): `e8722f` `miss` y `guarda` versión 1; `ba5f63` modificar, versión 2, copia de `borde-1` `invalidada`; `fd9ad5` `miss` versión 2; `0aa45c` eliminar; `52481a` `file_doesnt_exist` y el borde borra la copia. El hit fresco, en una segunda pasada seguida, es `c52aa4` (`fa7cb1` fue el `miss` y `guarda` de esa pasada; el origen ya iba por la versión 3). `docs/codigo.md` y `docs/decisiones.md` ya cubren la página. (plan 28 nov)
- [~] **F1-J10** `docs/informe-fase1.md`. Responde, en el propio texto, las cinco preguntas de la compuerta: qué problema resuelve, qué comportamiento tiene que sobrevivir al rediseño, qué hace el código, qué hace Ray, qué semántica de fallo se observó. Incluye un esquema de la arquitectura de esta fase: origen, bordes, cliente e interfaz, y quién habla con quién (publicar solo con el origen; el cliente solo con un borde; la vista de caché lee `estado()`). Rubén redacta las cinco respuestas, a partir de `docs/salida-fase1.md`. Samy redacta el esquema, a partir de `docs/diagrama.md`, y añade la interfaz. Los dos lo leen. Esquema escrito el 1 dic. Las cinco respuestas, el 1 dic por Rubén: el canal de la fase 2 queda en HTTP, como la decisión del 20 nov, y `STALE_LIMIT` en 60 s. El PDF de entrega es `docs/informe-fase1.pdf`, compilado desde `docs/informe-fase1.tex` (el mismo texto, con el dibujo, el glosario y los pasos de la página). Falta que Samy las lea. (plan 28–30 nov)

Texto del issue, y nada más alrededor que haga falta para que se entienda:

```text
Tema
P20 — Caché de contenido en el borde y red de distribución

Integrantes
Rubén Martínez Rojas, grupo C411
Samy R. Sosa Justiz, grupo C412

Link público
https://github.com/ChickenLittle02/Distributed_SystemFP
```

### Los diez comportamientos (se marcan dentro de F1-J06)

Marcados el 20 nov con `python3 -m fase1.checklist` (`P20_TTL=3 P20_STALE_LIMIT=4`): cada uno tiene su línea de evidencia en la salida del checklist y en `logs/`.

- [x] Hit de una copia fresca.
- [x] Miss si no está, y bajada desde el origen.
- [x] Versión y expiración por TTL.
- [x] Expulsión LRU cuando el borde se llena.
- [x] Invalidación que llega a los dos bordes. La copia no se borra: queda marcada no válida y no se devuelve aunque la pidan.
- [x] Un borde no aplica la invalidación, y eso queda anotado.
- [x] Revalidación cuando la copia expiró y el origen responde.
- [x] Un borde no responde y el selector usa el otro.
- [x] Origen inalcanzable: se sirve la copia si su edad es menor o igual que `STALE_LIMIT`, y se rechaza si la supera.
- [x] `registrar` desde la primera operación. `cifrado = false`.

### Cierre de la fase 1

La fase queda lista cuando F1-R01–R12, F1-S01–S14, F1-J01–J10 y los diez comportamientos están en `[x]`. Al 4 dic lo que revisa Rubén está cerrado (F1-R11, F1-S13, F1-S14). Siguen abiertas tres casillas que no puede cerrar él solo: F1-R12 (la pantalla del origen espera la revisión de Samy), F1-J10 (Samy lee el informe) y F1-J08 (publicar el issue; el texto ya está en `docs/issue-fase1.md`).

- Samy puede explicar el origen y el registro.
- Rubén puede explicar el borde, el selector y la regla de obsoleto.
- Los dos pueden mostrar, en la interfaz, un cambio en el origen y el pedido de un cliente a un borde.

---

## Fase 2 — Diseño nativo

### Documentación, aparte de la fase 1

La fase 1 queda en los archivos que ya tiene: `docs/codigo.md`, `docs/decisiones.md`, `docs/contrato.md`, `docs/diagrama.md`, `docs/mapa-ray.md`, `docs/experimento-fase1.md`, `docs/salida-fase1.md`, `docs/explicaciones.md` y el informe. Esos archivos no describen el código nativo.

La fase 2 se escribe en `docs/fase2/`. Ahí están `codigo.md` y `decisiones.md`. Cuando toque, también `diseno-nativo.md` y `diagrama.md`. No se abren páginas de esta fase en la raíz de `docs/`.

Una página de la fase 2 no copia el texto de la fase 1. Si necesita un hecho de allí, cita el archivo y la entrada o la sección. Por ejemplo: `docs/decisiones.md`, entrada «2026-11-20 — HTTP en los dos canales; publicar solo en el origen»; `docs/codigo.md`, sección `fase1/borde.py`; `docs/mapa-ray.md`, «Lo que Ray hace por nosotros».

Donde una tarea de esta fase diga `docs/decisiones.md` o `docs/codigo.md`, se lee la página de `docs/fase2/` con ese nombre. `docs/diseno-nativo.md` es `docs/fase2/diseno-nativo.md`. El diagrama nativo de F2-S10 es `docs/fase2/diagrama.md` y puede citar `docs/diagrama.md`; no reescribe ese archivo.

Cada pieza nueva o cambiada de esta fase se anota el mismo día en `docs/fase2/codigo.md`: qué hace, por qué lo hace y para qué se usa. La decisión que la produjo va el mismo día en `docs/fase2/decisiones.md`. Las dos páginas se mantienen al día a medida que entra código. Si falta una de las dos, la tarea sigue abierta.

Cada ejecución de código o de pruebas de esta fase se anota en `docs/fase2/codigo.md` el mismo día, con tres datos: qué hace el código que se corrió, qué comprueba la prueba, y por qué el resultado favorable demuestra eso. Una línea `ok` sola no basta. Si falta esa nota, la tarea sigue abierta.

Lista interna: **25 de diciembre**. Congelado de funcionalidad: **23 de diciembre**. El 24 y el 25 cierran la lista. Ray deja de ser dependencia de ejecución en este cierre.

El calendario asume **Go**. La elección está escrita el 4 dic en F2-R01: Go. La entrada dice que Python sin Ray también dejaría visibles el transporte, el fallo, la invalidación y el obsoleto, y por qué se elige Go aun así.

El mismo contrato de `docs/contrato.md`, en procesos separados, sin memoria compartida. Los dos canales siguen en claro.

Los dos canales son HTTP, con la biblioteca del lenguaje, no gRPC. Es la decisión del 20 nov: las cachés de contenido en producción bajan y revalidan el objeto por HTTP, y el lector abre una URL. La biblioteca arma el mensaje. No se usa el cliente por defecto de Go. Las restricciones de la entrada del 4 dic («La fase 2 se escribe en Go») se cumplen en estas tareas, y en ninguna otra se relajan: un solo intento, con plazo, sin proxy y sin redirecciones, en F2-R02 y en el `GET` de F2-S02 y F2-S07; la lista de copias, el LRU y la versión protegidos por F2-J11, no por el servidor, en F2-R03, F2-R04, F2-R16 y F2-S21; el selector elige el borde en F2-S08, no un 302 ni el resolver; las direcciones salen de la configuración y el nombre `cdn.ejemplo.com` lo contesta F2-S19; no hay `singleflight`, proxy ni caché de biblioteca (F2-J08). `crypto/tls` no entra hasta la sección TLS.

Ray atiende un pedido por nodo, y por eso la lista de copias no tiene candado. El servidor HTTP puede recibir varias conexiones a la vez. Al escribir ese servidor hay que decidir si la función de caché se llama de a una, y el segundo pedido espera, o si dos pedidos entran juntos y se protege la lista de copias, el orden LRU y la versión del origen. La decisión se escribe en `docs/fase2/decisiones.md` entre el 5 y el 9 de diciembre, con el borde de Rubén (F2-R03) y el origen de Samy (F2-S04), y los dos la cierran en F2-J11 antes del congelado del 23. Esa decisión es el cómo. El qué está en las pautas de esta fase: varios clientes en un mismo borde, cada uno con su archivo (F2-R16), y varios bordes contra el origen, cada uno con el suyo (F2-S21). El 30 de diciembre F3-J05 vuelve a comprobar esas pautas sobre el sistema congelado.

La página local de la fase 1 (F1-R12, F1-S13, F1-S14) no pasa a esta fase. El navegador del lector abre `http://<direccion-del-borde>/<recurso>` y recibe el archivo. El borde anota el pedido: ese navegador no escribe `logs/`. Cabeceras llevan `resultado`, versión y `pedido_id`. Si el borde no tiene copia usable, le hace `GET /<recurso>` al origen. Para revalidar, el `GET` lleva la versión local; si coincide, el origen responde sin cuerpo.

Quien publica no pasa por la caché. Habla con el origen primario: `PUT /<recurso>` crea o reemplaza, `DELETE /<recurso>` borra. Si el primario no contesta, ese mismo cambio lo acepta el respaldo y queda en la bitácora (entrada del 17 dic «Respaldo: ventana de un plazo y bitácora», F2-S24). El borde no acepta `PUT` ni `DELETE`. Tras un cambio, quien está sirviendo sube la versión, anota una línea y hace un intento de entregarla al otro. El aviso a los bordes sale de quien publicó. El cifrado previsto, si entra, es el canal borde↔origen. El navegador del lector y el de quien publica permanecen en claro. No se usa un proxy ni una caché externa.

Si quien está pegado al origen necesita el archivo y el primario no contesta, lo intenta una vez con el origen de respaldo (F2-R17). Si tampoco el respaldo contesta, o si calla la intermedia y el borde no tiene otra dirección, vale la regla de `STALE_LIMIT` (F2-R06).

Cuando cada nodo ya escucha en su dirección (después de F2-J02), el cliente deja de conocer la lista de bordes. Pide el nombre `cdn.ejemplo.com`. Un DNS mira desde qué red llega la pregunta y contesta una sola IP, la de un borde vivo de esa red. El navegador abre `http://cdn.ejemplo.com/<recurso>` y conecta a esa IP. Para él, esa IP es el servidor. El DNS no reenvía el archivo: el borde responde si tiene copia usable y, si no, la baja del origen. Esa bajada no sale hacia el cliente. La lista de miembros sigue siendo estática y vive en la configuración del DNS, no en el cliente. Anycast y un balanceador que reenvíe los bytes quedan fuera.

### Pautas de la entrega del 1 de enero

Estas tres pautas tienen que estar verdes el 1 de enero. Se construyen en esta fase, antes del congelado del 23. La fase 3 no las diseña de nuevo: F3-J05 las vuelve a correr sobre el sistema congelado.

- Un origen, N nodos borde y M clientes conectados a la red. N y M salen de la configuración. El código no deja escrito que la red es de dos bordes y un cliente. La corrida de la fase 1 (un origen, dos bordes, un cliente) no alcanza para esta entrega. La prueba de esta fase usa N=3 y M=4; el arranque acepta otros valores. Tareas: F2-J12 y F2-J13.
- Varios clientes coinciden conectados a un mismo borde y piden archivos a la vez. Pueden pedir archivos distintos. El borde le devuelve a cada cliente el archivo que ese cliente pidió. El historial de cada uno se sigue por su `pedido_id` y no se cruza con el archivo de otro. Tarea: F2-R16, comprobada en F2-J13.
- Varios bordes le piden archivos al origen a la vez. El origen garantiza devolverle a cada borde el archivo que ese borde pidió. Atender a uno no deja a otro sin respuesta ni le entrega el archivo de otro. Tarea: F2-S21, comprobada en F2-J13.

El origen de esas tres pautas es el primario mientras contesta. El respaldo es otro proceso del mismo programa (F2-J15, F2-S22, F2-S23, F2-S24, F2-R17, F2-R18 y F2-J16): quien está pegado al origen le hace un `GET` solo cuando el primario no contestó. Durante esa ausencia el respaldo publica, y al volver el primario aplica la bitácora desde `aplicado_hasta`. No se queda dueño, y no cuenta como otro origen en F2-J13. Los bordes no se reparten entre los dos para que atiendan a la vez.

Cómo se consigue que dos pedidos no se pisen sigue siendo la decisión de F2-J11 (de a uno, y el siguiente espera, o a la vez con la lista de copias, el orden LRU y la versión protegidos). Las dos opciones tienen que cumplir las tres pautas. No cumple la pauta rechazar la segunda conexión, ni contestar dos pedidos de archivos distintos con los mismos bytes.

Otras pautas de este archivo que no tenían una casilla que las fuera cumpliendo quedan así: el comentario de cada función pública (qué entra, qué sale, y qué hace si el otro nodo no contesta) y el mapa `docs/fase2/codigo.md` del código nativo, en F2-J06; que la corrida nativa no arranque Ray, que no haya proxy ni caché externa, y que la página de la fase 1 no sea la interfaz, en F2-J08; procesos separados y sin memoria compartida, en F2-J02; las decisiones que el README dejó abiertas, en F2-J14.

### Rubén

- [~] **F2-R01** Decisión de lenguaje en `docs/fase2/decisiones.md`. (plan 2 dic) Elegido el 4 dic: Go. Entrada «La fase 2 se escribe en Go». El curso (lección del calentamiento, apartado 13, y la metodología de la fase 2) asigna Go al nativo y Python a Ray. Python sin Ray puede el mismo comportamiento. El `Transport` de Go puede reintentar un `GET` y seguir un 302: el cliente nativo hará un solo intento, con plazo, sin proxy y sin redirecciones. Falta la revisión de Samy.
- [~] **F2-R02** Interfaz `enviar` / `recibir` y TCP en claro, con timeout. Un solo intento: si la conexión se corta, no se reenvía. Plazo distinto de cero, `Proxy` vacío y sin seguir redirecciones. No es `http.Get` ni el `Transport` por defecto. Comentario de cabecera del paquete: la lógica de caché no abre sockets. Samy lo usa desde origen y cliente, y revisa. (plan 2–4 dic) Hecho el 4 dic en `fase2/transporte`: `Marcar`, `Enviar`, `Recibir`. IP literal, un `Dial`, plazo sobre ese intento, `nodo_caido` o `timeout`. `go test ./fase2/transporte`. Documentado en `docs/fase2/codigo.md` (incluye qué comprueba cada prueba y la corrida del 4 dic) y en `docs/fase2/decisiones.md`. Falta la revisión de Samy.
- [x] **F2-R03** Borde nativo: guardar, hit, miss, TTL y `guarda`. Sin expulsión todavía. Expone `GET /<recurso>` con la biblioteca HTTP del lenguaje. La función de caché no ve el HTTP: recibe el nombre y devuelve resultado, versión y bytes. Al abrir ese `GET` aplica la decisión de F2-J11 para un pedido. Varios clientes a la vez, cada uno con su archivo, es F2-R16. Samy revisa. (plan 5–9 dic) Hecho el 10 dic en `fase2/borde`: `Pedir` no ve el HTTP; el `GET` escucha en `direccion`; sin copia es `miss`, `pide_origen` y `guarda`; dentro del TTL el siguiente es `hit` y no llama al origen; al cumplirse el TTL se vuelve a bajar el archivo entero, sin `X-Version-Local`. `PUT` y `DELETE` responden 405. Si el origen no contesta, `rechaza`, y la copia vencida no se sirve. El cerrojo del mapa no se sostiene durante la bajada. Sin expulsión (F2-R04), sin revalidación ni aviso (F2-R05) y sin `STALE_LIMIT` (F2-R06). `go test ./fase2/borde -race`. Documentado en `docs/fase2/codigo.md` y `docs/fase2/decisiones.md`. Falta la revisión de Samy. Revisado por Samy el 18 dic, también con procesos reales contra su origen (observaciones en `docs/fase2/decisiones.md`, entrada «Borde: hit, miss, TTL y cerrojo de la lista»).
- [x] **F2-R04** Expulsión LRU y estados fresca / obsoleta / invalidada en el borde. La política se escribe en este repositorio, con estructuras de la biblioteca estándar. No entra una caché ya hecha. La expulsión se ve en el log. FIFO solo si el núcleo ya está verde; si no entra, se deja dicho en `docs/fase2/decisiones.md`. Samy revisa. (plan 10–12 dic) Hecho el 10 dic: `container/list`, capacidad 2 (`fase2/config.json`, `P20_CAPACIDAD`), `expulsion … politica=LRU` antes de `guarda`. Un `hit` deja esa copia al final. Reemplazar un nombre que ya está no expulsa. Fresca es el `hit`; obsoleta es el `miss causa=expirada`; invalidada es una marca que no se sirve y que LRU no prefiere. FIFO no entra. `go test ./fase2/borde ./fase2/config -race`. Documentado en `docs/fase2/codigo.md` y `docs/fase2/decisiones.md`. Falta la revisión de Samy. La unidad deja de ser 2 copias y pasa a 160 bytes en F2-R23. Revisado por Samy el 18 dic (entrada «Expulsión LRU, capacidad 2, y los tres estados de la copia»).
- [~] **F2-R05** El borde aplica la invalidación, incluido el caso en que el aviso no se aplica, y hace la revalidación. Samy revisa. (plan 13–16 dic) Hecho el 10 dic: el `canal` se escucha en `fase2/cmd/borde` (`transporte.Escuchar`, `protocolo.Servir`). `POST /_invalidar/<recurso>`: 200 marca sin borrar y anota `invalidacion_recibida`; 202 (`PerderAvisos`) no marca y anota `invalidacion_perdida`. El pedido de una copia invalidada es `miss causa=invalidada` sin `X-Version-Local`. Una copia obsoleta revalida con `X-Version-Local`: `304` y `X-Misma=si` renueva el TTL, anota `revalida renovo=si` y el lector ve `hit`; `200` con otra versión anota `renovo=no bajo_otra=si`, guarda y es `miss`. Si el origen no contesta, `rechaza` y la copia se queda. Sin `sirve_obsoleta` ni `STALE_LIMIT` (F2-R06). `go test ./fase2/... -race -count=1`. Documentado en `docs/fase2/codigo.md` y `docs/fase2/decisiones.md`. Falta la revisión de Samy. Revisado por Samy el 18 dic: el aviso y la revalidación cumplen, pero sigue en `[~]` hasta corregir que `renovar` devuelva `rechaza` con el origen vivo si la copia se expulsa o se marca durante la revalidación (detalle y propuesta en la entrada «El borde aplica el aviso y revalida la copia obsoleta»).
- [ ] **F2-R06** Regla `STALE_LIMIT` en el borde: `origen_no_responde`, `sirve_obsoleta`, `rechaza`. Samy revisa. (plan 17–19 dic) Entra después del respaldo: primero primario, luego respaldo, y solo si los dos callan. Si lo que calla es `siguiente` y el borde no tiene otra dirección, vale el mismo límite (entrada del 17 dic «Caché intermedia»). La edad se cuenta desde `expira_en`, y el límite sigue en 60 s. El colapso de F2-R19 hace que los clientes que esperan esa bajada reciban el mismo `sirve_obsoleta` o el mismo `rechaza`. Una copia invalidada no se sirve por este camino.
- [ ] **F2-R07** Pruebas del borde: hit, miss, expulsión, dentro y fuera de `STALE_LIMIT`. Corren solas. Samy revisa. (plan 20–22 dic)
- [ ] **F2-R08** Sus filas de `docs/fase2/decisiones.md`: por cada mecanismo suyo, qué hacía Ray, qué opciones nativas había, cuál se eligió y qué se pierde. Samy revisa. (plan 20–22 dic)
- [ ] **F2-R09** En `docs/fase2/diseno-nativo.md`, redacta y Samy revisa el 22: qué estado hay y quién es dueño (el origen es dueño de la versión de referencia; el borde es dueño solo de su copia).
- [ ] **F2-R10** En `docs/fase2/diseno-nativo.md`, redacta y Samy revisa: cuándo una lectura está completa, y por qué guardar en caché no es un acuse durable del origen.
- [ ] **F2-R11** En `docs/fase2/diseno-nativo.md`, redacta y Samy revisa: partición, `STALE_LIMIT`, y qué cambia cuando el origen vuelve.
- [ ] **F2-R12** En `docs/fase2/diseno-nativo.md`, redacta y Samy revisa: cómo se detecta un nodo que no responde (`timeout` o `nodo_caido`).
- [ ] **F2-R13** Recorre el código de Samy y señala comentarios o decisiones que faltan. (plan 23 dic)
- [ ] **F2-R14** Puede modificar una función del origen o del selector y explicar qué garantía toca. (cierre 25 dic)
- [ ] **F2-R15** Imagen de Docker del borde y del origen: cada uno escucha en su puerto, un `docker run` por nodo, sin compose. La lógica de caché no resuelve nombres. El volumen (`-v`) es el de F2-R24 y F2-S24. La imagen tiene que poder entregar un cuerpo de 1 GB o más sin tratarlo como texto: esa corrida es F2-J17. Samy revisa. (plan 20–22 dic)
- [ ] **F2-R16** Varios clientes a la vez en el mismo borde. El borde acepta esas conexiones juntas. Cada cliente pide un archivo, y pueden no ser el mismo. El borde le devuelve a cada uno el archivo que ese cliente pidió: un hit no se contesta con el archivo del miss de al lado, y dos pedidos de archivos distintos no se cruzan. Si los dos piden el mismo archivo, los dos lo reciben. Cada pedido queda en el historial con su `pedido_id`. La prueba corre sola. Depende de F2-R03 y de F2-J11. Samy revisa. (plan 13–16 dic)
- [ ] **F2-R17** Quien está pegado al origen pide al respaldo cuando el primario no contesta. Samy revisa. (plan 17–19 dic) Depende de F2-J15 y de F2-S24. Lo hace la intermedia, si la jerarquía está armada, o el borde, si `siguiente` es el primario. Un `GET` al primario, un intento. Si es `timeout` o `nodo_caido`, un `GET` al respaldo, un intento y otro destino: el transporte no reintenta. El primario queda apartado `ventana_primario_segundos` (2 s, igual que el plazo). Los pedidos de esa ventana van al respaldo y anotan `primario_apartado`, sin volver a pagar el plazo. Pasada la ventana, el siguiente `GET` prueba el primario; si contesta, el log dice `primario_de_vuelta`. Un `404` del primario no se prueba en el respaldo. Si el respaldo contesta, se sigue como con el primario: guarda, revalida o `file_doesnt_exist`. Si tampoco contesta, entra F2-R06. Una copia invalidada no se revalida contra ninguno de los dos. `go test ./fase2/borde -race`. Documentado el mismo día en `docs/fase2/codigo.md` y `docs/fase2/decisiones.md`.
- [ ] **F2-R18** Pruebas del respaldo en el borde. Corren solas. Samy revisa. (plan 20–22 dic) Primario callado y respaldo con el archivo: el lector lo recibe y el log muestra el paso. Los dos callados: `rechaza` mientras F2-R06 no esté, y la rama de `STALE_LIMIT` cuando esté. El respaldo confirma la misma versión: `304`, `revalida renovo=si` y hit, sin volver a guardar. Un segundo pedido dentro de los 2 s de `ventana_primario_segundos` no vuelve a esperar el plazo del primario. `go test ./fase2/borde -race -count=1`. En `docs/fase2/codigo.md` queda qué hace el código, qué comprueba cada prueba y por qué el resultado favorable lo demuestra.
- [ ] **F2-R19** Colapsar en `Pedir` la bajada del mismo nombre. Samy revisa. (plan 17–19 dic) Depende de la entrada del 17 dic «Colapsar la bajada del mismo nombre». Un mapa `enVuelo` junta no está, invalidada y expirada. El primero baja. Los demás esperan sin tomar el cerrojo del mapa, cada uno con su `pedido_id`, y el historial anota `espera_bajada`. Una sola línea `pide_origen`. Si la bajada falla, todos reciben ese `rechaza`. Si quien la disparó cierra el socket, la bajada termina igual. `TestHitNoEsperaLaBajadaDeOtro` y `TestVariosBordesAlaVezCadaUnoElSuyo` siguen pasando. `go test ./fase2/borde -race`. Documentado el mismo día en `docs/fase2/codigo.md`.
- [ ] **F2-R20** Aviso durante la bajada, y marca de ausencia de 10 s. Samy revisa. (plan 18–19 dic) Depende de F2-R19 y de la entrada del 17 dic «Aviso en vuelo y marca de ausencia». El aviso anota la versión aunque no haya copia. Una bajada que vuelve con una versión anterior no queda como `hit`: el cliente recibe esos bytes y se anota `no_guarda causa=aviso_en_vuelo`. Un `404` deja marca sin bytes, `ttl_ausencia_segundos` en 10, y mientras vive el pedido es `hit` con `file_doesnt_exist`. Un `PUT` o un `DELETE` borra la marca. `go test ./fase2/borde -race`. Documentado el mismo día.
- [ ] **F2-R21** Azar del TTL. Samy revisa. (plan 19 dic) Depende de la entrada del 17 dic «El vencimiento suma como mucho la décima parte del TTL». Al guardar y al renovar por `304` se suma un entero uniforme entre 0 y `ttl/10`, solo hacia adelante. Con TTL de 30 s el vencimiento cae entre 30 y 33. Con TTL de 3 s no se suma nada. `go test ./fase2/borde -race`. Documentado el mismo día.
- [ ] **F2-R22** Caché intermedia. Samy revisa. (plan 19–21 dic) Depende de F2-R19 y de la entrada del 17 dic «Caché intermedia». `fase2/config.json` gana `siguiente` y `respaldo`. Cada caché le pide a `siguiente` con el mismo `GET`, `304` incluido. Un paquete de bordes comparte la intermedia, que no atiende clientes. Si `siguiente` calla, no hay salto al origen. La corrida plana de F2-J13 deja `siguiente` en el primario. El aviso lo reenvía la intermedia a los bordes de su paquete. `go test ./fase2/borde -race`. Documentado el mismo día.
- [ ] **F2-R23** Capacidad en bytes. Samy revisa. (plan 21–22 dic) Depende de la entrada del 17 dic «La capacidad es 160 bytes». `P20_CAPACIDAD` pasa a 160 en `fase2/config.json`. El LRU expulsa por bytes. Un cuerpo mayor que el tope se entrega con `no_guarda causa=no_cabe` y no expulsa. La marca de ausencia ocupa 0. Los tres apuntes siguen mostrando la expulsión: cualquier par cabe y los tres no. `go test` usa un tope chico. La transferencia de 1 GB o más no entra aquí: es F2-J17. Documentado el mismo día.
- [ ] **F2-R24** Volumen de la caché. Samy revisa. (plan 21–22 dic) Depende de la entrada del 17 dic «Versión, hash y bitácora sobreviven al proceso». El mapa se vuelca al volumen en cada guarda, expulsión y aviso, y al arrancar se carga a memoria. Se reconcilia con `siguiente`: misma versión y TTL vigente puede ser `hit`; versión mayor, otro hash o un borrado no lo es. Si `siguiente` calla en ese pase, mandan el TTL y `STALE_LIMIT`. Sin el volumen montado, el nodo arranca vacío. `go test ./fase2/borde -race`. Documentado el mismo día.

### Samy

- [~] **F2-S01** `registrar` en el lenguaje nativo, mismo formato del README (`logs/*.log` y la misma línea en consola). Rubén revisa. (plan 2–4 dic) Hecho el 6 dic en `fase2/registro`, con pruebas. Falta la revisión de Rubén.
- [~] **F2-S02** HTTP en los dos canales, biblioteca del lenguaje, no gRPC. Lector→borde: `GET /<recurso>`, cuerpo con el archivo y cabeceras `resultado`, versión y `pedido_id`. Borde→origen: `GET /<recurso>` para bajar, y el mismo `GET` con la versión local para revalidar (sin cuerpo si coincide). Ese `GET` sale por `enviar` / `recibir` (F2-R02): un solo intento, con plazo, sin proxy y sin redirección. Publicación, solo en el origen: `PUT /<recurso>` crea o reemplaza, `DELETE /<recurso>` borra. El borde rechaza `PUT` y `DELETE`. Rubén revisa. (plan 2–4 dic) Hecho el 6 dic en `fase2/protocolo` (`Pedir`, `Servir` sobre `transporte`). Falta la revisión de Rubén, que debe confirmar `canal` en el borde.
- [ ] **F2-S03** Borrador de la tabla nativa en `docs/fase2/decisiones.md`, a partir de `docs/mapa-ray.md`. La tabla cita ese mapa; no lo copia. Rubén completa sus filas. (plan 2–4 dic)
- [~] **F2-S04** Origen nativo en HTTP. `GET /<recurso>` entrega el archivo o dice que no existe; con la versión local, confirma la misma versión sin cuerpo. `PUT /<recurso>` crea o reemplaza y sube la versión. `DELETE /<recurso>` borra. Esas dos no las atiende el borde. Al abrir ese HTTP aplica la decisión de F2-J11 para un borde. Varios bordes a la vez, cada uno con su archivo, es F2-S21. Rubén revisa. (plan 5–9 dic) Hecho el 6 dic en `fase2/origen`; el cerrojo es mi propuesta para F2-J11. Falta la revisión de Rubén.
- [ ] **F2-S05** Prueba manual con el navegador contra un borde fijo: abrir `http://<direccion>/<recurso>` muestra el archivo, y el historial del borde anota el pedido. Un cliente automático repite el mismo `GET` para las pruebas. Rubén revisa. (plan 5–9 dic)
- [~] **F2-S06** Tras un `PUT` o un `DELETE`, la invalidación sale del origen hacia los bordes de la lista de configuración (la de F2-J12, de largo N). No pasa por el navegador del lector. Recorre la lista entera: un borde que está en ella recibe el aviso. Rubén la aplica en el borde. (plan 10–12 dic) Hecho el 6 dic en `invalidar`: lista entera, en paralelo, con plazo; 200 aplicó, 202 perdido. El borde lo aplica desde el 10 dic (F2-R05, [~], falta la revisión de Samy). Esta casilla sigue en [~]: falta la revisión de Rubén sobre el origen.
- [~] **F2-S07** Revalidación por HTTP: el borde hace `GET` al origen con la versión local. Misma versión, sin cuerpo. Versión nueva, el archivo. Rubén revisa. (plan 10–12 dic) Lado origen hecho el 6 dic (`304` si coincide). El `GET` del borde quedó el 10 dic (F2-R05, [~], falta la revisión de Samy). Esta casilla sigue en [~]: falta la revisión de Rubén sobre el origen.
- [~] **F2-S08** Selector de fuente y cliente: borde caído, otro borde, origen. El cambio de borde lo decide este código. No lo decide un 302, ni el resolver, ni un balanceador. Anota `solicitud` y `respuesta`. Rubén revisa. (plan 13–16 dic) Hecho el 6 dic en `fase2/cliente`; el cliente no habla con el origen (ver decisiones). Falta la revisión de Rubén.
- [~] **F2-S09** Pruebas del origen: respuesta, invalidación perdida, borde que no está. Corren solas. Rubén revisa. (plan 17–19 dic) Hecho el 6 dic: respuesta, invalidación perdida y borde que no está; `go test ./fase2/... -race`. Falta la revisión de Rubén.
- [ ] **F2-S10** `docs/fase2/diagrama.md` con el diseño nativo. Puede citar `docs/diagrama.md` para lo que hacía Ray. No reescribe ese archivo. Rubén revisa. (plan 20–22 dic)
- [ ] **F2-S11** Sus filas de `docs/fase2/decisiones.md`. Rubén revisa. (plan 20–22 dic)
- [ ] **F2-S12** En `docs/fase2/diseno-nativo.md`, redacta y Rubén revisa el 22: protocolo, quién habla con quién y qué campos viajan.
- [ ] **F2-S13** En `docs/fase2/diseno-nativo.md`, redacta y Rubén revisa: identidad de recurso y `pedido_id`, arranque estático y lista de miembros.
- [ ] **F2-S14** En `docs/fase2/diseno-nativo.md`, redacta y Rubén revisa: qué se puede reintentar y cómo se reconoce un duplicado. El `Transport` de Go no es esa política: F2-R02 ya hizo un solo intento.
- [ ] **F2-S15** En `docs/fase2/diseno-nativo.md`, redacta y Rubén revisa: invalidación perdida, borde que vuelve, y modelo de confianza con el canal en claro.
- [ ] **F2-S16** Disclosure de uso de IA, en el formato de la metodología, si se usó un asistente. Rubén revisa que lo que él usó también esté declarado. (plan 20–22 dic)
- [ ] **F2-S17** Recorre el código de Rubén y señala comentarios o decisiones que faltan. (plan 23 dic)
- [ ] **F2-S18** Puede modificar una función del borde o de `STALE_LIMIT` y explicar qué garantía toca. (cierre 25 dic)
- [ ] **F2-S19** DNS mínimo. Responde el nombre `cdn.ejemplo.com` con una sola IP, según la red desde la que llega la pregunta: cada red es una ciudad y recibe el borde de esa red. La lista es la de F2-J12, de N bordes. Si el borde de esa red no responde, la siguiente respuesta da la IP de otro borde vivo de esa lista. No reenvía bytes. Rubén revisa. (plan 20–22 dic)
- [ ] **F2-S20** El navegador abre `http://cdn.ejemplo.com/<recurso>`. El DNS ya contestó la IP y el navegador no nombra al borde. Un hit no deja línea en el origen. Rubén revisa. (plan 20–22 dic)
- [~] **F2-S21** Varios bordes le piden archivos al origen a la vez. El origen garantiza una respuesta por pedido: le devuelve a cada borde el archivo que ese borde pidió, y atender a uno no deja a otro sin respuesta ni le manda el archivo de otro. Si dos piden el mismo, los dos lo reciben. Cada pedido queda en el historial con su `pedido_id`. La prueba corre sola. Depende de F2-S04 y de F2-J11. Rubén revisa. (plan 13–16 dic) Prueba del origen con 3 bordes × 20 pedidos a la vez el 6 dic. Falta la prueba con bordes reales (F2-J13).
- [ ] **F2-S22** Configuración y rol del origen de respaldo. Rubén revisa. (plan 13–16 dic) Depende de F2-J15. `fase2/config.json` nombra las direcciones del respaldo, IP literal, aparte de las del primario. `fase2/cmd/origen` arranca con `-rol primario` o `-rol respaldo`. Es el mismo programa. Mientras el primario contesta, el respaldo rechaza `PUT` y `DELETE`. Durante la ausencia los acepta, según la entrada del 17 dic «Respaldo: ventana de un plazo y bitácora». Documentado el mismo día en `docs/fase2/codigo.md`.
- [ ] **F2-S23** El que publica entrega la línea nueva al otro. Rubén revisa. (plan 13–16 dic) Depende de F2-S24 para la bitácora. Tras un cambio guardado, un intento, con el plazo, por `protocolo.Pedir`: la línea (`seq`, nombre, versión, hash, borrado) y el cuerpo si el otro no tiene ese hash, o la marca si se borró. Si el otro no contesta, la línea se queda y la publicación igual responde a quien la pidió. El respaldo guarda esa versión: no abre un contador en 1. Su `GET` cumple el contrato del primario: 200 con `X-Version`, 304 sin cuerpo si `X-Version-Local` coincide, 404 si no existe. `contenido/` no es una carpeta compartida entre los dos procesos. Pruebas en `fase2/origen` con `go test ./fase2/origen -race -count=1`. Documentado el mismo día en `docs/fase2/codigo.md` y `docs/fase2/decisiones.md`.
- [ ] **F2-S24** Bitácora, versión y hash que sobreviven al proceso. Rubén revisa el código. (plan 18–21 dic) Depende de las entradas del 17 dic «Respaldo: ventana de un plazo y bitácora» y «Versión, hash y bitácora sobreviven al proceso», que Samy revisa en F2-S25 antes de cerrar esta casilla. Cada `PUT`, `DELETE` y subida de versión por hash distinto agrega una línea. Cada nodo guarda `aplicado_hasta`. Al arrancar se cargan del volumen el archivo, la versión, el hash y la bitácora. Antes de publicar, un intento pide desde `aplicado_hasta + 1` y aplica solo esa cola. El cursor avanza después de guardar. Repetir el mismo `seq` no duplica. Si el cursor quedó atrás de lo que la bitácora guarda, se iguala con la tabla de nombres. En esta entrega la bitácora no se recorta. Si al arrancar el hash del disco no coincide, la versión sube y entra en la bitácora. Con el primario apagado, el respaldo acepta crear, reemplazar y borrar, y continúa el `seq`. `go test ./fase2/origen -race -count=1`. Documentado el mismo día.
- [ ] **F2-S25** Revisar las decisiones del 17 dic en `docs/fase2/decisiones.md`. (plan 17–18 dic) Samy lee y puede explicar, con sus palabras, estas entradas: «Colapsar la bajada del mismo nombre», «Aviso en vuelo y marca de ausencia de 10 segundos», «El vencimiento suma como mucho la décima parte del TTL», «Caché intermedia: una `siguiente` por nodo», «Respaldo: ventana de un plazo y bitácora», «Versión, hash y bitácora sobreviven al proceso; la caché se recarga de un volumen» y «La capacidad es 160 bytes, y en Docker se transfiere 1 GB o más». El texto del que salen es `docs/fase2/propuesta-caches.md`. Mientras esta casilla no esté en `[x]`, F2-R19 a F2-R24 y F2-S24 pueden escribirse y no se dan por revisadas. Las pruebas que comprueban que se cumplen son F2-J17.

### Los dos

- [ ] **F2-J01** Un proceso le manda una línea a otro y los dos la anotan. `cifrado = false` está en la configuración. Direcciones en configuración, justificadas como arranque estático. (plan 2–4 dic)
- [ ] **F2-J02** Miss, bajada y hit, igual que en Ray, con origen, borde y cliente en procesos separados, sin memoria compartida. El contrato que se observa es el de `docs/contrato.md`. (plan 5–9 dic)
- [ ] **F2-J03** Sesión del 12: se congela el texto de invalidar y de revalidar. La expulsión se ve en el log. (plan 12 dic)
- [ ] **F2-J04** Un borde apagado no impide resolver el pedido. Una invalidación perdida queda en el historial. (plan 13–16 dic)
- [ ] **F2-J05** Partición reproducida: servir dentro de `STALE_LIMIT` y rechazar fuera. (plan 17–19 dic)
- [ ] **F2-J06** Cada archivo nativo tiene comentario de cabecera: qué responsabilidad tiene y qué no hace. Cada función o tipo público tiene su línea: qué entra, qué sale, y qué hace si el otro nodo no contesta. `docs/fase2/codigo.md` describe cada pieza nativa: qué es, dónde está y qué hace. Si esa página no está al día, esta casilla sigue abierta. (plan 24–25 dic)
- [ ] **F2-J07** Congelado. Después del 23 de diciembre no entra ninguna pieza nueva. Un defecto que impida un escenario de la campaña sí se puede corregir después; una funcionalidad nueva, no. (plan 23 dic)
- [ ] **F2-J08** Checklist juntos. `docs/fase2/diseno-nativo.md` tiene las ocho respuestas revisadas por los dos. TLS sigue en `false`. La corrida nativa arranca sin Ray: no lo importa ni lo deja como dependencia de ejecución. El lector habla con un borde y el borde, si hace falta, con el origen: no hay proxy ni una caché externa. La página de la fase 1 no es la interfaz de esta fase. La corrida de F2-J13 pasa en este checklist. (plan 24–25 dic)
- [ ] **F2-J09** Prueba Docker de dos ciudades, antes del congelado. Dos redes, dos bordes, un origen, el DNS y dos navegadores (o dos clientes HTTP), un `docker run` por nodo y sin compose. Cada uno abre `http://cdn.ejemplo.com/<recurso>` y el DNS le da una IP distinta. Un hit no llega al origen. Al apagar el borde de una ciudad, el DNS de esa red pasa a contestar la IP de otro borde vivo y el pedido se resuelve. La evidencia queda en `logs/`. Es el caso N=2 con DNS. El caso general, con N y M de la configuración, es F2-J13. (plan 22 dic)
- [ ] **F2-J10** Publicar sin pasar por la caché. `PUT` de un archivo nuevo contra la dirección del origen, luego `GET` por un borde: el cliente lo recibe (`miss` y `guarda`). `PUT` de otro contenido: el origen invalida y el siguiente `GET` por el borde trae la versión nueva. `DELETE` en el origen: el borde deja de servir la copia vieja. Un `PUT` o `DELETE` dirigido al borde no modifica el archivo. (plan 12 dic)
- [ ] **F2-J11** Decisión de pedidos simultáneos, escrita en `docs/fase2/decisiones.md` al abrir el HTTP y cerrada por los dos. O la función de caché se llama de a una y el siguiente pedido espera, en el borde y en el origen, o dos pedidos entran juntos y quedan protegidas la lista de copias, el orden LRU y la versión. Rubén la aplica en F2-R03 y Samy en F2-S04. La opción que se elija tiene que dejar pasar F2-R16, F2-S21 y F2-J13. Escribir la decisión no cierra estas casillas. (plan 5–9 dic, antes del congelado del 23) Los dos eligieron la segunda: varios pedidos a la vez, con el estado protegido y el cerrojo suelto durante la bajada o el aviso. Samy, en el origen, el 6 dic. Rubén, en la lista de copias del borde, el 10 dic. El orden LRU quedó en F2-R04 el 10 dic, con ese mismo cerrojo. Sigue abierta hasta que los dos la cierren.
- [ ] **F2-J12** Arranque de un origen, N bordes y M clientes. N y M se leen de la configuración. El código no trae escrito que la red es de dos bordes y un cliente. Un guion levanta esa topología en procesos separados. La lista de bordes que usan la invalidación (F2-S06) y el DNS (F2-S19) es esta. (plan 10–12 dic)
- [ ] **F2-J13** Corrida de las tres pautas, antes del congelado. Con el arranque de F2-J12 se usa N=3 y M=4, y el mismo arranque acepta otros valores. Al menos dos clientes van al mismo borde, piden archivos distintos a la vez y cada uno recibe el suyo (F2-R16). Los tres bordes le piden al origen a la vez y cada uno recibe el suyo (F2-S21). Los clientes abren `GET` contra la dirección de su borde. La evidencia queda en `logs/`, un `pedido_id` por pedido, sin cruce de archivos. (plan 20–22 dic)
- [ ] **F2-J14** En `docs/fase2/decisiones.md`, para el sistema nativo: la política concreta de selección, la política de expulsión, el valor de `STALE_LIMIT`, qué se considera «el origen no responde» (ninguno de los dos contestó: F2-J15), cómo se simula una invalidación perdida, y por qué la lista de los N bordes puede ser estática. Las filas de F2-R08 y F2-S11 no sustituyen estas líneas si no las nombran. Los dos las leen. (plan 22 dic)
- [ ] **F2-J15** Decisión del origen de respaldo, en `docs/fase2/decisiones.md`, leída por los dos. (plan 11–12 dic; el texto quedó el 17 dic en «Respaldo: ventana de un plazo y bitácora», pendiente de F2-S25) Un primario y un respaldo, el mismo programa, otra dirección en la configuración. Mientras el primario contesta, es el dueño de la versión y el respaldo rechaza `PUT` y `DELETE`. Si no contesta, el respaldo publica y anota la bitácora. Al volver, un intento aplica desde `aplicado_hasta`. Quien está pegado al origen prueba al primario y, si no contesta, al respaldo: un intento por destino, y lo aparta 2 s. El transporte no reintenta. Si los dos callan, entra F2-R06. El respaldo no se queda dueño. No se fija cada borde a un origen distinto para que los dos atiendan a la vez: eso queda fuera de esta entrega. `contenido/` no se comparte. F2-J09 sigue con un origen, como la pide el curso. El primario sigue siendo el origen de F2-J12 y F2-J13.
- [ ] **F2-J16** Corrida del respaldo, antes del congelado. (plan 20–22 dic) Primario apagado y respaldo vivo: un borde sin copia recibe el archivo, y `logs/` muestra el fallo del primario y la respuesta del respaldo. Con el primario caído se crea un archivo, se modifica otro, se borra un tercero y un cuarto no se toca. Al levantar el primario, la bitácora devuelve tres líneas, el cuarto no viaja, y un `GET` al primario devuelve el alta, la versión modificada y `404` en el borrado. La corrida simétrica apaga el respaldo. `PUT` con el otro apagado: la línea queda y el log dice que no se entregó; al volver, ese nodo la pide desde `aplicado_hasta`. La imagen es la de F2-R15, dos `docker run` con rol distinto, sin compose. La prueba de dos ciudades (F2-J09) no cambia: sigue siendo un origen, dos bordes, el DNS y dos clientes.
- [ ] **F2-J17** Pruebas de cierre de las decisiones del 17 dic. Samy las revisa. (plan 22–23 dic) Depende de F2-S25, de F2-R19 a F2-R24, de F2-R06, de F2-R17 y de F2-S24. Corren al final, cuando esas casillas ya tienen código, y cada una deja en `docs/fase2/codigo.md` qué hace el código, qué comprueba la prueba y por qué el resultado favorable lo demuestra. El conjunto es este:
  Varios clientes del mismo borde piden el mismo nombre ausente: el origen ve un `GET`, cada historial tiene su `pedido_id` y hay una sola línea `pide_origen`. El `grep` de quien esperó muestra `miss`, `espera_bajada` y el resultado, sin una segunda bajada. Lo mismo con la copia ya vencida: un solo `GET` con `X-Version-Local`. Quien disparó la bajada cierra el socket y la bajada termina igual. `TestHitNoEsperaLaBajadaDeOtro` y `TestVariosBordesAlaVezCadaUnoElSuyo` siguen pasando: un hit de otro archivo no espera, y tres archivos distintos son tres respuestas.
  El aviso llega durante la bajada con una versión mayor que la que vuelve: el cliente recibe esos bytes y el pedido siguiente no es `hit` de esa versión. Un `404` repetido no llama hacia arriba mientras la marca vive, y a los 10 s de `ttl_ausencia_segundos` la marca ya no está. Un `PUT` seguido de un `GET` sí llama, porque el aviso borró la marca.
  Con TTL de 30 s, el vencimiento guardado cae entre 30 y 33, y un `304` vuelve a sumar ese azar. Con TTL de 3 s no se suma nada y a los 4 s la copia está obsoleta.
  Dos bordes del mismo paquete fallan el mismo nombre, la intermedia colapsa y el origen ve un `GET`. Esos bordes no tienen escrita la dirección del origen. Con la intermedia caída, el borde anota el fallo de `siguiente` y el origen no ve el `GET`; si hay copia dentro de `STALE_LIMIT`, se sirve.
  El primario calla, el pedido llega al respaldo, y un segundo pedido dentro de los 2 s no vuelve a esperar el plazo del primario. Pasada la ventana, un primario que ya contesta recibe el `GET` y el log dice `primario_de_vuelta`. Un `404` del primario no se prueba en el respaldo. Los dos callados: dentro de `STALE_LIMIT` es `sirve_obsoleta` y fuera es `rechaza`, sobre la única bajada.
  El primario apagado y el respaldo sirviendo: se crea un archivo, se modifica otro, se borra un tercero y un cuarto no se toca. Al volver el primario, la bitácora trae tres líneas, el cuarto no viaja, los almacenes coinciden y un `GET` no devuelve el borrado ni la versión vieja. Repetir el mismo `seq` no duplica el archivo. La simétrica apaga el respaldo y, al volver, pide esa cola.
  El origen se reinicia con el mismo archivo y un borde con esa versión recibe `304`. Con el archivo cambiado en disco no lo recibe, y la subida de versión entra en la bitácora. El borde carga el volumen a memoria: si `siguiente` tiene una versión mayor o un borrado, esa copia no sale como `hit`. Sin volumen, el primer pedido es `miss`.
  Con un tope chico, el cuerpo que no cabe se entrega con `no_guarda causa=no_cabe` y no expulsa; el que sí cabe expulsa por bytes. En la configuración normal, 160 bytes caben cualquier par de apuntes y no caben los tres. En Docker, con la imagen de F2-R15, un archivo que no es de texto y pesa 1 GB o más llega entero al cliente. Si no cabe en el tope de esa corrida, la caché no se vacía. Si el tope se sube y cabe, el segundo pedido es `hit` y no vuelve a bajar ese gigabyte.

### Cierre de la fase 2

La fase queda lista cuando F2-R01–R24, F2-S01–S25 y F2-J01–J17 están en `[x]`. Con eso quedan verdes las tres pautas de topología y de pedidos a la vez, el respaldo del origen y las decisiones del 17 dic. F2-J17 es la corrida que las comprueba juntas.

Queda fuera de este cierre: TLS, una segunda política de expulsión, cifrado propio, anycast, un balanceador que reenvíe los bytes, repartir los bordes entre dos orígenes que atiendan a la vez, y las fichas de la campaña.

---

## Fase 3 — Campaña, comparación e informe

Lista interna: **30 de diciembre**. Se mide el sistema en claro que quedó el 25. Si un escenario no corre por un defecto, se corrige y se anota en la ficha.

Los fallos se provocan con lo que el sistema ya sabe hacer: matar un proceso, no entregar una invalidación, bajar el timeout, llenar la caché, repetir un `pedido_id`. La predicción se escribe antes de correr el escenario. La evidencia son los logs.

Cada ficha vive en `docs/campana/` y lleva estos campos:

```text
escenario
carga
afirmación que se pone a prueba
predicción
configuración
cómo se dispara el fallo
evidencia recogida
qué se observó
conclusión
qué queda sin saber
```

La recuperación se describe como es. Si el borde vuelve con el volumen de F2-R24, la ficha dice qué copia se cargó y si `siguiente` la dejó como `hit`. Si el volumen no está montado, el primer pedido después del reinicio es un miss.

Para la entrega final tienen que estar verdes las tres pautas de la fase 2: un origen, N bordes y M clientes; varios clientes a la vez en un mismo borde, y cada uno recibe el archivo que pidió; varios bordes a la vez contra el origen, y el origen le devuelve a cada uno el suyo. El historial no mezcla un `pedido_id` con el archivo de otro. Eso ya se construyó en F2-J12, F2-R16, F2-S21 y F2-J13. Aquí no se diseña de nuevo: F3-J01 deja la predicción el 26 y F3-J05 corre esa corrida otra vez el 30. Si falla por un defecto, se corrige y se anota en la ficha. No se cambia la decisión de F2-J11.

### Rubén — cuatro fichas

- [ ] **F3-R01** Predicción escrita, antes de correr, del borde lento y de la caché llena. (plan 26 dic)
- [ ] **F3-R02** Ficha de línea base: miss, bajada y hit, con origen y dos bordes. Guion repetible. Samy revisa. (plan 26 dic)
- [ ] **F3-R03** Ficha de borde lento: el timeout lo trata como caído y el selector usa otra fuente. Evidencia en `logs/`. Samy revisa. (plan 27 dic)
- [ ] **F3-R04** Ficha de caché llena: la expulsión LRU acota la memoria y el log dice qué sale. Samy revisa. (plan 27 dic)
- [ ] **F3-R05** Ficha de partición y reconexión: dentro de `STALE_LIMIT` se sirve, fuera se rechaza, y al volver el origen la revalidación actualiza. Samy revisa. (plan 28 dic) La ficha separa dos silencios. Si el primario no contesta y el respaldo sí, el borde baja de este (F2-R17) y el lector recibe el archivo. Si no contesta ninguno, vale `sirve_obsoleta` o `rechaza` según `STALE_LIMIT`.

### Rubén — documentos

- [ ] **F3-R06** Filas de `docs/comparacion-ray-nativo.md`: fallo, timeout, recuperación y contenido obsoleto. Cada fila dice qué se midió o qué se contó, y qué no. Samy revisa. (plan 29 dic)
- [ ] **F3-R07** En `docs/garantias.md`: qué está garantizado sobre frescura, `STALE_LIMIT` y expulsión, y qué es solo un objetivo de disponibilidad. Cada afirmación dice qué evidencia la sostiene. Samy revisa. (plan 29 dic)
- [ ] **F3-R08** En `docs/informe.md`: cómo repetir en local sus cuatro fichas, con los comandos. Samy revisa. (plan 29 dic)
- [ ] **F3-R09** Ejecuta los cuatro escenarios de Samy sin leer antes la conclusión, dice qué espera ver y después compara con la ficha. (plan 30 dic)
- [ ] **F3-R10** Explica, sin abrir la ficha de Samy, qué pasa si se cae un borde, si se pierde una invalidación y si llega un `pedido_id` repetido. (cierre 30 dic)

### Samy — cuatro fichas

- [ ] **F3-S01** Predicción escrita, antes de correr, del borde caído. Anota cómo se mata el proceso. (plan 26 dic)
- [ ] **F3-S02** Ficha de borde caído: un borde no responde y el pedido se resuelve por otro. Evidencia en `logs/`. Rubén revisa. (plan 26 dic)
- [ ] **F3-S03** Ficha de borde que reinicia: qué conserva y qué pierde al volver, según el diseño real del 25. Rubén revisa. (plan 27 dic)
- [ ] **F3-S04** Ficha de invalidación perdida: el borde que no recibió el aviso sigue con la copia vieja hasta revalidar o expirar. Rubén revisa. (plan 27 dic)
- [ ] **F3-S05** Ficha de pedido repetido y varios clientes en un borde: el mismo `pedido_id` no corrompe la versión. Varios clientes, conectados a la vez a ese borde, piden archivos y cada uno recibe el archivo que pidió. El historial no cruza un `pedido_id` con el archivo de otro. Rubén revisa. (plan 28 dic)

### Samy — documentos

- [ ] **F3-S06** Apertura de `docs/comparacion-ray-nativo.md` y filas de complejidad, mecanismos explícitos, dependencias, arranque y dificultad de depurar. Rubén revisa. (plan 29 dic)
- [ ] **F3-S07** En `docs/garantias.md`: qué está garantizado sobre selección, invalidación y duplicados, y qué no. También qué está garantizado cuando varios clientes piden a la vez en un borde y cuando varios bordes piden a la vez al origen: cada uno recibe el archivo que pidió. Rubén revisa. (plan 29 dic)
- [ ] **F3-S08** En `docs/informe.md`: cómo repetir sus cuatro fichas, y el párrafo que enlaza contrato, diseño y campaña. Rubén revisa. (plan 29 dic)
- [ ] **F3-S09** Disclosure de IA dejado por escrito en el formato de la metodología. Rubén revisa el suyo. (plan 29 dic)
- [ ] **F3-S10** Lee las fichas de Rubén. (plan 28–29 dic)
- [ ] **F3-S11** Ejecuta los cuatro escenarios de Rubén sin leer antes la conclusión, dice qué espera ver y después compara con la ficha. (plan 30 dic)
- [ ] **F3-S12** Explica, sin abrir la ficha de Rubén, qué pasa con un borde lento, con la caché llena y con el origen partido dentro y fuera de `STALE_LIMIT`. (cierre 30 dic)

### Los dos

- [ ] **F3-J01** Las predicciones de las ocho fichas y la de la corrida de F3-J05 están escritas antes de observar el escenario. (plan 26 dic)
- [ ] **F3-J02** Las ocho fichas están en `docs/campana/`, con evidencia en `logs/`. Si una corrida falló por un defecto, el arreglo queda anotado en esa ficha. (plan 28 dic)
- [ ] **F3-J03** `docs/comparacion-ray-nativo.md`, `docs/garantias.md` y `docs/informe.md` leídos por los dos. El informe dice cómo correr la campaña en una máquina local, incluido el comando de la corrida de F3-J05. (plan 29–30 dic)
- [ ] **F3-J04** `cifrado` sigue en `false`. El código nuevo respecto al 25 de diciembre son solo correcciones anotadas en la ficha correspondiente.
- [ ] **F3-J05** Entrega final de las tres pautas, sobre el sistema congelado. Se vuelve a correr F2-J13. Un origen, N bordes y M clientes. En un mismo borde, varios clientes piden a la vez y cada uno recibe el archivo que pidió. Los bordes piden al origen a la vez y el origen le devuelve a cada uno el archivo que pidió. Cada `pedido_id` queda separado en el historial. La ficha está en `docs/campana/` con los campos de esta fase, y la evidencia en `logs/`. La predicción de esa ficha salió el 26 (F3-J01). (plan 30 dic)

### Cierre de la fase 3

La fase queda lista cuando F3-R01–R10, F3-S01–S12 y F3-J01–J05 están en `[x]`. F3-J05 es la que deja verdes, sobre el sistema ya congelado, las tres pautas de topología y de pedidos a la vez.

Si el 30 no cierra, el 31 se usa para cerrar esta fase y TLS no empieza.

---

## TLS — plus, solo si las fases 2 y 3 están verdes

Estas casillas se abren el día en que F2 y F3 ya están en `[x]`. Si el 30 de diciembre falta campaña, comparación o informe, el 31 y el 1 de enero se usan para terminar eso y estas tareas se quedan pendientes. `cifrado` se entrega en `false`.

La lógica de caché no se entera. Solo cambian `enviar` y `recibir`. El cliente sigue hablando con el borde en claro. El canal cifrado es el de la bajada, la revalidación y la invalidación. El historial y las copias guardadas siguen en claro. El cifrado es el de la biblioteca del lenguaje.

### Rubén

- [ ] **TLS-R01** Con `cifrado = true`, `enviar` y `recibir` envuelven el mismo TCP con la biblioteca TLS del lenguaje. El comentario de cabecera dice que son el único sitio que conoce el cifrado. Samy revisa. (plan 31 dic, si la fase 3 cerró)
- [ ] **TLS-R02** Un fallo de handshake se trata como `origen_no_responde`: queda en el historial y el borde aplica la regla de obsoleto. Samy revisa. (plan 31 dic)
- [ ] **TLS-R03** Entrada en `docs/decisiones.md`: biblioteca usada, qué verifica el borde y por qué un handshake fallido equivale a origen inalcanzable. Samy revisa.
- [ ] **TLS-R04** Revisa las cuatro pruebas que repite Samy. Puede provocar un handshake fallido y decir qué línea queda en el historial. (plan 1 ene)
- [ ] **TLS-R05** Solo si TLS-R01–R04 y TLS-S01–S04 ya pasan y sobra el día: el origen rechaza un borde desconocido. Samy revisa. (plan 1 ene)

### Samy

- [ ] **TLS-S01** Autoridad local del proyecto y certificado del origen. Rubén revisa. (plan 31 dic, si la fase 3 cerró)
- [ ] **TLS-S02** Cada borde comprueba que habla con ese origen y rechaza a otro. Rubén revisa. (plan 31 dic)
- [ ] **TLS-S03** Con `cifrado = true` repite hit, invalidación perdida, revalidación y las dos ramas de `STALE_LIMIT`. El resultado y el formato del historial son los mismos que en claro. Rubén revisa. (plan 1 ene)
- [ ] **TLS-S04** Actualiza el párrafo de confianza en `docs/garantias.md`. Puede decir qué certificado se comprueba y qué no cubre el canal: el cliente, el historial y las copias. Rubén revisa. (plan 1 ene)
- [ ] **TLS-S05** Solo si los cuatro puntos de arriba ya pasan y sobra el día: emite el certificado de cada borde. Rubén revisa. (plan 1 ene)

### Los dos

- [ ] **TLS-J01** Decisión del día 31: o TLS ya habla entre origen y borde, o queda escrito que esta entrega va en claro y en qué paso se detuvo el intento.
- [ ] **TLS-J02** La entrega no deja `cifrado = true` a medias. O las cuatro pruebas pasan igual que en claro, o la configuración vuelve a `false` y el informe dice en qué paso se detuvo.

### Cierre de TLS

Entra en la entrega solo si TLS-R01–R04, TLS-S01–S04 y TLS-J01–J02 están en `[x]`. TLS-R05 y TLS-S05 son el quinto punto: certificados de borde. Si no da el tiempo, se quedan abiertas y no bloquean la entrega.

---

## Defensa

Material cerrado el 1 de enero. Estos días no se implementa.

- [ ] **DEF-R01** Rubén: ensayo hablado, sin commits. Si TLS entró, explica el handshake fallido. Si no entró, la defensa habla del sistema en claro. (plan 2 ene)
- [ ] **DEF-S01** Samy: ensayo hablado, sin commits. Misma regla sobre TLS. (plan 2 ene)
- [ ] **DEF-J01** Defensa individual, domingo 3 o lunes 4 de enero. Se razona sobre lo entregado el 1 de enero.
