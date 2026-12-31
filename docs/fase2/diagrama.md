# Diagrama de la fase 2 (F2-S10)

Los procesos del sistema nativo, qué transporte usa cada flecha y quién es dueño de qué. El diagrama de la fase 1, con lo que ponía Ray, sigue en `docs/diagrama.md`; este no lo reescribe. El 31 dic se redibujó con las observaciones de Rubén: las flechas de la réplica llegan al respaldo, y están el directorio y el DNS. El dibujo final, con la exposición, es FIN-S01. Los campos de cada mensaje están en `docs/fase2/diseno-nativo.md`, sección 1. El código de cada caja está en `docs/fase2/codigo.md`.

Cada caja es un proceso: un programa de `fase2/cmd/`, y en Docker un contenedor. Ninguno comparte memoria con otro. Las flechas `net/http` son HTTP de la biblioteca estándar, porque un navegador o `curl` tienen que poder usarlas. Las flechas `canal` llevan el mismo HTTP por `fase2/transporte`: un `Dial`, un envío, un plazo y ningún reintento.

## Corrida plana (F2-J13: N=3 bordes, M=4 clientes)

```text
 quien publica (curl)                     LECTORES (M=4), cada uno un proceso
          │ net/http                      cmd/cliente o un navegador
          │ PUT / DELETE                  selector: orden de la lista,
          ▼                               evitar_borde_segundos
┌───────────────────────┐                      │ net/http
│ ORIGEN (primario)     │                      │ GET /<recurso>, X-Pedido-Id
│ cmd/origen            │                      ▼
│ contenido/            │   GET /<recurso>   ┌─────────┐ ┌─────────┐ ┌─────────┐
│ .estado.json:         │ ◄───── canal ───── │ BORDE-1 │ │ BORDE-2 │ │ BORDE-3 │
│   versión, hash,      │   X-Version-Local  │ copias  │ │ copias  │ │ copias  │
│   bitácora, seq       │   si revalida      │ LRU en  │ │ LRU en  │ │ LRU en  │
│ ÚNICO QUE PUBLICA     │                    │ bytes   │ │ bytes   │ │ bytes   │
│                       │ ────── canal ────► │ enVuelo │ │ enVuelo │ │ enVuelo │
└───────────────────────┘   POST             └─────────┘ └─────────┘ └─────────┘
    │              ▲        /_invalidar/<recurso>              │
    │ canal        │ canal  a los tres, en paralelo,           │ canal
    │ POST         │ GET /_bitacora     un intento             │ GET /<recurso>
    │ /_replica/   │ y GET /<recurso>                          │ solo si el primario
    │ <recurso>    │ de lo que cambió                          │ no contestó (F2-R17)
    ▼              │ (al arrancar o con hueco)                 │
┌───────────────────────┐                                      │
│ RESPALDO              │ ◄────────────────────────────────────┘
│ cmd/origen            │   200, 304 o 404, como el primario
│   -rol respaldo       │
│ su contenido/ y su    │   403 a PUT y DELETE
│ .estado.json          │
│ aplicado_hasta        │
└───────────────────────┘
```

Las flechas del dibujo valen para los tres bordes: cada uno pide al primario y, si calla, al respaldo; cada uno recibe el aviso; y cada lector puede pedir a cualquiera de los tres.

- **Dueños.** El primario es el único dueño de la versión de referencia. El respaldo guarda una copia de esa tabla y no la cambia. Cada borde es dueño solo de sus copias.
- **Un `hit`** termina en el borde: el origen no ve ese pedido.
- **Un `miss`** baja una vez por borde aunque varios clientes pidan lo mismo a la vez: los demás esperan esa bajada (`enVuelo`).
- **Una publicación** escribe en el primario, que en el mismo momento avisa a los bordes y entrega la línea al respaldo.
- **Si el primario calla**, el nodo pegado al origen prueba el respaldo una vez (F2-R17). Si callan los dos, el borde aplica `STALE_LIMIT` (F2-R06).

## Con directorios y DNS (opcional, desde el 26 dic)

Si la configuración trae `directorios`, se suman estos procesos. Las flechas de arriba no cambian; cambia de dónde sale cada dirección.

```text
 ORIGEN    RESPALDO    INTERMEDIA    BORDE-1 … BORDE-N        cmd/cliente
    │          │        (si la hay)          │                     │
    └──────────┴─────────────┴───────────────┘                     │
                      │ canal, cada 2 s                            │ canal, cada 2 s
                      │ POST /_latido/<nombre>                     │ GET /_nodos
                      │ vuelve la lista viva                       │ (no se anuncia)
                      ▼                                            ▼
        ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
        │ DIRECTORIO-1 │ │ DIRECTORIO-2 │ │ DIRECTORIO-3 │   cmd/directorio
        │ nodos vivos, │ │ nodos vivos, │ │ nodos vivos, │   no se hablan entre sí
        │ concesión 6 s│ │ concesión 6 s│ │ concesión 6 s│   basta con que conteste uno
        │ DNS          │ │ DNS          │ │ DNS          │
        └──────────────┘ └──────────────┘ └──────────────┘
              ▲ UDP: A de cdn.ejemplo.com
              │ vuelven las IP de los bordes vivos, primero las de su red
              │
     LECTOR: un navegador, o cmd/cliente -dns
              │
              │ net/http: GET http://cdn.ejemplo.com/<recurso>
              ▼
     BORDE de la primera IP que abra
```

- El directorio no reenvía archivos ni avisos: solo dice quién está vivo. El DNS tampoco reenvía bytes.
- El origen avisa a los bordes de la lista viva. Un borde que calla sale de ella a los 6 s; uno nuevo entra al latir, sin tocar el JSON.
- `indice.txt`, la lista de archivos, no es un proceso ni una flecha nueva: es un recurso más, que el primario escribe y el lector pide a un borde.

## Corrida con jerarquía (`jerarquia=true`)

```text
   ┌───────────────────┐  POST /_replica/<recurso>    ┌───────────────────┐
   │ ORIGEN (primario) │ ─────────── canal ─────────► │ RESPALDO          │
   │                   │ ◄────────── canal ────────── │                   │
   └───────────────────┘  GET /_bitacora y            └───────────────────┘
      ▲          │        GET /<recurso>                        ▲
      │ canal    │ canal                                        │ canal
      │ GET      │ POST /_invalidar                             │ GET /<recurso>
      │ (uno)    │ (solo a la intermedia)                       │ solo si el primario
      │          ▼                                              │ no contestó
   ┌───────────────────┐                                        │
   │ INTERMEDIA        │ ───────────────────────────────────────┘
   │ misma caché, no   │
   │ atiende lectores  │
   └───────────────────┘
      ▲          │
      │ canal    │ canal
      │ GET      │ POST /_invalidar (lo reenvía a su paquete)
      │          ▼
   BORDE-1   BORDE-2   BORDE-3   ◄── net/http ── lectores, igual que arriba
```

- Cada caché conoce una sola dirección de arriba (`siguiente`), y le habla con el mismo `GET` y el mismo `304`. El borde no sabe si arriba hay una intermedia o el origen.
- La intermedia junta los fallos de su paquete: el origen ve un `GET` por archivo, no uno por borde.
- El nodo pegado al origen es la intermedia: ella prueba el respaldo cuando el primario calla. Los bordes no conocen esa dirección.
- **Si la intermedia calla**, el borde no salta al origen: aplica `STALE_LIMIT`. Con N=3 hay un solo paquete, así que la intermedia es un punto único de fallo. Por eso F2-J13 corre plana.

## Historial

Todos los procesos escriben con `fase2/registro` en `logs/<nodo>.log` (`origen`, `respaldo`, `intermedia`, `borde-N`, `cliente-N`, `directorio-N`) y en consola, con el mismo `pedido_id` de punta a punta: `grep "pedido=<id>" logs/*.log` enseña el recorrido completo de un pedido o de una publicación.
