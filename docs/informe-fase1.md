# Informe de la fase 1

El PDF para el profesor se compila desde [informe-fase1.tex](informe-fase1.tex). Esa versión tiene portada, el dibujo del origen en el centro y el texto en lenguaje más directo. Este markdown guarda las respuestas con el detalle técnico.

## Respuestas a las cinco preguntas de la compuerta

Redactadas por Rubén el 1 de diciembre de 2026, a partir de `docs/salida-fase1.md` (F1-J10). La corrida que sostiene la quinta respuesta es la de F1-R09:

```text
P20_TTL=3 P20_STALE_LIMIT=4 python3 -m fase1.escenarios obsoleto
```

La ficha, con la predicción y la evidencia, está en `docs/experimento-fase1.md`. Qué pone Ray en cada pieza, en `docs/mapa-ray.md`. Samy las lee.

### Qué problema resuelve

Una caché de borde acerca el archivo al cliente y descarga al origen. El problema aparece cuando esa copia y el origen dejan de verse: el borde puede seguir atendiendo al cliente con una versión vieja, y un aviso de invalidación puede no llegar.

El prototipo lo resuelve con una política explícita. El origen es dueño de la versión de referencia (hash del archivo en `contenido/`). Cada borde guarda su copia, con TTL, y decide hit, miss, revalidación o contenido obsoleto. Si un borde no contesta, el cliente prueba el otro. Si el origen no contesta, el borde sirve la copia solo mientras lleve obsoleta como mucho `STALE_LIMIT` (60 s en esta fase), y la rechaza si lo supera. Una copia que el origen invalidó no se sirve nunca, aunque esté dentro de ese límite.

### Qué comportamiento tiene que sobrevivir al rediseño

La fase 2 quita Ray. Estas reglas se quedan, con el mismo contrato y el mismo historial. El canal de esa fase es HTTP, con la biblioteca del lenguaje (decisión del 20 nov): el lector hace `GET` al borde, el borde hace `GET` al origen para bajar o revalidar, y quien publica habla solo con el origen (`PUT` y `DELETE`).

- Hit de una copia fresca, sin hablar con el origen.
- Miss si no está, bajada desde el origen y `guarda`.
- Versión por hash en el origen y expiración por TTL en el borde.
- Expulsión LRU cuando el borde se llena, visible en el log.
- Invalidación que marca la copia y no la borra. No se devuelve aunque la pidan.
- Un borde que no aplica el aviso lo anota (`invalidacion_perdida`) y el origen no lo cuenta entre los avisados.
- Revalidación: si la copia expiró y el origen confirma la misma versión, no viajan bytes y el resultado es hit. Si la versión cambió, se guarda la nueva.
- Si un borde no responde, el selector usa el otro. El `rechaza` de un borde no es el final: el final lo anota el cliente cuando ninguno entregó.
- Origen inalcanzable: `sirve_obsoleta` si la edad obsoleta es menor o igual que `STALE_LIMIT`, `rechaza` si la supera. La copia rechazada sigue guardada.
- `registrar` desde la primera operación. `cifrado = false`.

El mecanismo de esta fase se queda aquí: el actor, el handle y `particion(True)`. En la fase 2 el corte es de red y el mensaje viaja por HTTP.

### Qué hace el código

El código de `fase1/` es la caché. Hit, miss, TTL, LRU, invalidación, revalidación y `STALE_LIMIT` están escritos en este repositorio.

- `origen.py` lee `contenido/`, sube la versión si cambia el hash, responde el archivo o `file_doesnt_exist`, y con `version_local` contesta `misma=si` sin bytes. `invalidar` avisa a los bordes de `anotar_bordes` y anota quiénes aplicaron el aviso.
- `borde.py` guarda las copias en memoria (`Copia`: versión, bytes, expiración, marca `invalidada`). `pedir` elige la rama. `particion` simula el corte con el origen. La expulsión es LRU con capacidad 2.
- `selector.py` ordena los bordes de `Config`. Vive en el proceso del cliente. El que no respondió va al final durante `evitar_borde_segundos`.
- `cliente.py` crea el `pedido_id`, anota `solicitud` y `respuesta`, y pasa al siguiente borde si hay `timeout`, `nodo_caido` o `rechaza`. Habla solo con los bordes.
- `registro.py` escribe la línea en consola y en `logs/<nodo>.log`.
- `config.py` junta TTL (30 s), `STALE_LIMIT` (60 s), capacidad, timeout y `cifrado = false`. Una corrida corta los cambia con `P20_*`.
- `escenarios.py` provoca cada comportamiento. El del experimento es `obsoleto`.
- `interfaz.py` arranca el mismo origen y los dos bordes, y abre la página en `127.0.0.1:8765`. Publicar habla solo con el origen. La vista de caché lee `estado()`. El cliente simulado pide a través del cliente que ya existe. La página no escribe el historial.

### Qué hace Ray

Ray pone procesos y transporte. Arranca un worker por actor (`ray.init`, `@ray.remote`, `Clase.remote`), lleva la llamada de un proceso a otro (`metodo.remote`, `ray.get`) y deja esperar con límite (`ray.wait`). Si el actor murió, la llamada lanza `RayActorError` y el código anota `nodo_caido`. El handle es la dirección: el borde sabe dónde está el origen porque recibió esa referencia al crearse.

Ray entrega cada llamada una vez y atiende un mensaje por actor a la vez. Por eso la caché no usa cerrojos. No reintenta. No decide qué copia servir.

En la fase 2 eso pasa a un programa por nodo, direcciones en la configuración y HTTP en claro. La lista de llamadas está en `docs/mapa-ray.md`.

### Qué semántica de fallo se observó

La corrida de F1-R09 (19 nov, `TTL = 3 s`, `STALE_LIMIT = 4 s`) cortó `borde-1` → origen con `particion(True)` después de guardar `apunte.txt`. El cliente siguió llegando a `borde-1`. `borde-2` siguió viendo al origen. En `logs/` quedó esto:

| Pedido | Observado |
| --- | --- |
| `e7d7c3` | `miss causa=no_esta`, bajada, `guarda` versión 1. Después, `particion … estado=cortada` |
| `1e94ca` | `hit estado=fresca`. El origen no tiene línea de este pedido: el corte no se nota mientras la copia está fresca |
| `2fee3f` | Edad obsoleta 1 s, dentro de 4. `timeout destino=origen causa=particion`, `origen_no_responde`, `sirve_obsoleta`. El cliente recibe la versión 1 |
| `010bd0` | Edad 6 s. `borde-1` anota `rechaza causa=supera_limite` y no borra la copia (`estado=obsoleta`). El cliente pide a `borde-2`, que hace `miss` contra el origen. Resultado: `miss fuente=borde-2` |
| `a74b66` | Tras `particion … estado=reparada`, el origen contesta `misma=si` sin bytes. `revalida renovo=si` y `hit estado=fresca` |

«El origen no responde» en esta corrida es el interruptor: la línea `timeout causa=particion` sale al momento, sin esperar los 2 s. La copia que se rechaza sigue en el borde. Al volver el origen, se confirma la misma versión y no se vuelve a bajar.

Una segunda semántica, ya corrida en la ficha: una copia invalidada durante la partición da `rechaza causa=invalidada` aunque la edad obsoleta sea 0. `STALE_LIMIT` no la habilita.

Queda fuera de lo observado el `timeout` de un origen lento pero vivo (ficha F3-R03) y un corte de red de verdad. El valor de `STALE_LIMIT` en esta fase es 60 s; los 4 s son el atajo de la corrida. El interruptor es la simulación reproducible de esta fase.

## Esquema de la arquitectura

Origen, bordes, cliente e interfaz, y quién habla con quién. Hay tres reglas: publicar solo se hace con el origen, el cliente habla solo con un borde, y la vista de caché solo lee `estado()`.

```text
        navegador (el usuario)
              │  HTTP local, 127.0.0.1:8765
              ▼
   ┌─────────────────────────────┐   fase1/interfaz.py (script, no es un nodo)
   │  PÁGINA                     │
   │  1. publicar  2. cachés  3. cliente simulado
   └───┬──────────────┬──────────┬──┘
       │ agregar /    │ estado() │ pedir(recurso)
       │ modificar /  │ (lectura)│
       │ eliminar     │          ▼
       │              │   ┌──────────────┐  un Cliente por borde,
       │              │   │   CLIENTE    │  cada uno con «su» borde primero
       │              │   │ + selector   │  (pedido_id, solicitud, respuesta)
       │              │   └──┬────────┬──┘
       │              │      │        │ si el primero no responde
       ▼              ▼      ▼        ▼
  ┌─────────┐     ┌──────────┐    ┌──────────┐
  │ ORIGEN  │◄────┤ BORDE-1  │    │ BORDE-2  │   copias en memoria,
  │contenido│     └──────────┘    └──────────┘   TTL + LRU + STALE_LIMIT
  │ versión │  responder: borde → origen (miss, revalidar)
  │ por hash│──── invalidar: origen → cada borde (sin pasar por el cliente)
  └─────────┘
```

| Quién | Habla con | Para qué | Nunca |
| --- | --- | --- | --- |
| Página, publicar | origen | `refrescar` (agregar), `invalidar` (modificar, eliminar) | con un borde o el cliente |
| Página, caché | cada borde | `estado()`: recurso, versión y estado de cada copia | pedir ni bajar nada del origen |
| Página, cliente simulado | un `Cliente` | `pedir(recurso)` | escribir en el origen |
| Cliente | bordes, por el orden del selector | `pedir`; pasa al otro si uno no responde o rechaza | con el origen |
| Borde | origen | `responder` en un miss o al revalidar | con el cliente por su cuenta |
| Origen | bordes | `invalidar` tras un cambio | con el cliente |

Un `hit` se corta en el borde y no llega al origen. Agregar un archivo nuevo no avisa a nadie, porque ningún borde lo tiene; entra en un borde cuando un cliente lo pide. El detalle de qué pone Ray en cada pieza está en `docs/diagrama.md` y en `docs/mapa-ray.md`.
