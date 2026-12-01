# Informe de la fase 1

## Respuestas a las cinco preguntas de la compuerta

Las redacta Rubén a partir de `docs/salida-fase1.md` (F1-J10). Samy las lee.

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
