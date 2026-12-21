# Diagrama de la fase 2 (F2-S10)

Los procesos del sistema nativo, qué transporte usa cada flecha y quién es dueño de qué. El diagrama de la fase 1, con lo que ponía Ray, sigue en `docs/diagrama.md`; este no lo reescribe. Los campos de cada mensaje están en `docs/fase2/diseno-nativo.md`, sección 1. El código de cada caja está en `docs/fase2/codigo.md`.

Cada caja es un proceso: un programa de `fase2/cmd/`, y en Docker un contenedor. Ninguno comparte memoria con otro. Las flechas `net/http` son HTTP de la biblioteca estándar, porque un navegador o `curl` tienen que poder usarlas. Las flechas `canal` llevan el mismo HTTP por `fase2/transporte`: un `Dial`, un envío, un plazo y ningún reintento.

## Corrida plana (F2-J13: N=3 bordes, M=4 clientes)

```text
   quien publica (curl)                                  LECTORES
   PUT / DELETE                                 navegador o cmd/cliente (M=4)
        │ net/http                              selector: orden de la lista,
        ▼                                       evitar_borde_segundos
┌──────────────────────┐   POST /_replica      ┌─────────┬─────────┬─────────┐
│  ORIGEN  (primario)  │ ────── canal ───────► │         │         │         │ GET /<recurso>
│  cmd/origen          │   (una línea, un      │         │ net/http│         │ X-Pedido-Id
│  contenido/          │    intento)           ▼         ▼         ▼         │
│  .estado.json:       │ ◄───── canal ─────  ┌───────┐ ┌───────┐ ┌───────┐   │
│  versión, hash,      │   GET /_bitacora    │BORDE-1│ │BORDE-2│ │BORDE-3│   │
│  bitácora, seq       │   (al volver, o     │copias │ │copias │ │copias │   │
│  ÚNICO QUE PUBLICA   │    con hueco)       │LRU en │ │LRU en │ │LRU en │   │
└──┬─────────▲─────────┘                     │bytes  │ │bytes  │ │bytes  │   │
   │         │                               │enVuelo│ │enVuelo│ │enVuelo│   │
   │         │ GET /<recurso>  (canal)       └───┬───┘ └───┬───┘ └───┬───┘   │
   │         │ X-Version-Local si revalida       │         │         │       │
   │         └───────────────────────────────────┴─────────┴─────────┘       │
   │                                                                          │
   │ POST /_invalidar/<recurso>  (canal, en paralelo, un intento)            │
   └──────────────────────────────► borde-1, borde-2, borde-3

┌──────────────────────┐
│  RESPALDO            │  mismo programa: cmd/origen -rol respaldo
│  su contenido/ y su  │  sirve GET con el mismo contrato (200, 304, 404)
│  .estado.json        │  responde 403 a PUT y DELETE
│  aplicado_hasta      │  ◄── el nodo pegado al origen le pide solo si el
└──────────────────────┘      primario no contestó (F2-R17)
```

- **Dueños.** El primario es el único dueño de la versión de referencia. El respaldo guarda una copia de esa tabla y no la cambia. Cada borde es dueño solo de sus copias.
- **Un `hit`** termina en el borde: el origen no ve ese pedido.
- **Un `miss`** baja una vez por borde aunque varios clientes pidan lo mismo a la vez: los demás esperan esa bajada (`enVuelo`).
- **Una publicación** escribe en el primario, que en el mismo momento avisa a los bordes y entrega la línea al respaldo.
- **Si el primario calla**, el nodo pegado al origen prueba el respaldo una vez (F2-R17). Si callan los dos, el borde aplica `STALE_LIMIT` (F2-R06).

## Corrida con jerarquía (`jerarquia=true`)

```text
                  ORIGEN (primario) ── canal ──► RESPALDO
                     ▲          │
   GET /<recurso>    │          │ POST /_invalidar (solo a la intermedia)
   (colapsado)       │          ▼
                  ┌──────────────────┐
                  │   INTERMEDIA     │  misma caché, no atiende lectores
                  │   un paquete     │  reenvía el aviso a su paquete
                  └──▲─────▲─────▲───┘
           GET       │     │     │      POST /_invalidar
       (siguiente)   │     │     │      (la intermedia a cada borde)
                 BORDE-1 BORDE-2 BORDE-3   ◄── lectores, igual que arriba
```

- Cada caché conoce una sola dirección de arriba (`siguiente`), y le habla con el mismo `GET` y el mismo `304`. El borde no sabe si arriba hay una intermedia o el origen.
- La intermedia junta los fallos de su paquete: el origen ve un `GET` por archivo, no uno por borde.
- **Si la intermedia calla**, el borde no salta al origen: aplica `STALE_LIMIT`. Con N=3 hay un solo paquete, así que la intermedia es un punto único de fallo. Por eso F2-J13 corre plana.

## Historial

Todos los procesos escriben con `fase2/registro` en `logs/<nodo>.log` (`origen`, `respaldo`, `intermedia`, `borde-N`, `cliente-N`) y en consola, con el mismo `pedido_id` de punta a punta: `grep "pedido=<id>" logs/*.log` enseña el recorrido completo de un pedido o de una publicación.
