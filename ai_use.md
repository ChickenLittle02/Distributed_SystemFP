# Declaración de uso de asistentes de IA

Formato de la metodología del curso («Trabajo asistido por IA y disclosure»,
<https://matcom.github.io/distributed-systems-2026/es/projects/methodology/>): una declaración
ligera por repositorio, sin transcripciones. La responsabilidad por la corrección es de los
integrantes, no del asistente.

```yaml
ai_use:
  used: true
  tools:
    - Claude Code
    - Cursor
  activities:
    - discusión de arquitectura y de las decisiones de diseño (TTL, LRU, selección, STALE_LIMIT)
    - implementación del borde, el selector, el cliente, los escenarios y el checklist de la fase 1
    - redacción y revisión de la documentación (contrato, decisiones, código, diagrama, experimento, mapa de Ray)
    - depuración con los historiales de logs/
  verification:
    - corrida repetible del checklist (python3 -m fase1.checklist): los diez comportamientos comprobados en logs/
    - escenarios de fallo (borde muerto, origen muerto, partición, aviso perdido) con la evidencia en logs/
    - revisión cruzada entre los dos integrantes de cada tarea y cada decisión (schedule.md, docs/decisiones.md)
    - lectura manual de los historiales filtrados por pedido_id
```

Qué se delegó y qué no. El asistente escribió código y texto a partir de las reglas del README,
del contrato y de las decisiones que los integrantes discutieron y aprobaron una por una; cada
decisión lleva en `docs/decisiones.md` quién la implementa y quién la revisó. Las reglas de la
caché (hit, miss, TTL, LRU, invalidación, revalidación, `STALE_LIMIT`, selección) son del
proyecto y están explicadas por los integrantes en `docs/explicaciones.md` y `docs/salida-fase1.md`.
Ninguna biblioteca ni asistente decide esas reglas en tiempo de ejecución.

Esta declaración se actualiza en cada fase (F2-S16, F3-S09 del tablero).

## Fase 2 (sistema nativo en Go)

```yaml
ai_use_fase2:
  used: true
  tools:
    - Claude Code
    - Cursor
  activities:
    - discusión y revisión de las decisiones de la fase 2 (colapso de bajadas, aviso en vuelo, azar del TTL, intermedia, respaldo, persistencia, capacidad en bytes)
    - implementación del origen nativo, su estado en disco y el respaldo con un solo escritor (fase2/origen), del protocolo y del cliente con su selector
    - implementación del transporte TCP, del borde (hit, miss, TTL, LRU, invalidación, revalidación, STALE_LIMIT, colapso, intermedia, volumen y failover al respaldo), de Docker, del arranque y de las corridas conjuntas F2-J01 a F2-J13
    - revisión de código del borde, con pruebas que reproducen cada observación antes de escribirla
    - redacción de docs/fase2/diseno-nativo.md (secciones 1 a 4 y 5 a 8), la tabla nativa, el diagrama y las entradas de docs/fase2/decisiones.md
    - del 26 al 28 dic: implementación del directorio de nodos vivos, el DNS, la lista indice.txt y la demo con fallos (fase2/directorio, fase2/miembros, fase2/dns, fase2/demo); tres arreglos del fallo parcial en el borde; respuesta a las observaciones de revisión con pruebas por el canal
    - del 28 dic: revisión del código del borde, del transporte y de las corridas conjuntas (F2-S17 y casillas F2-R y F2-J), repitiendo cada corrida y comprobando en el archivo cada observación antes de escribirla
    - del 31 dic: corrección de docs/fase2/diseno-nativo.md (secciones 1 a 4) y del diagrama con las observaciones de Rubén; re-revisión de sus arreglos del 30 y 31 dic; una línea de prueba portable a macOS
    - del 20 dic al 1 ene: revisión de las casillas de Samy (origen, protocolo, cliente, respaldo, directorio, DNS, diagrama, diseño nativo y tabla), con corridas en Docker, Chromium y --dns cuando la casilla lo pedía
    - del 30 dic al 1 ene: respuesta a las observaciones de Samy sobre el borde y el transporte, y llenado de config.docker.json con el respaldo
    - del 1 ene, rama ending: diseño e implementación del soporte de dos fallos a la vez (lista origenes, sucesión del escritor con mandato y directorios como testigos, borde que prueba todos los orígenes, salto_al_origen y aviso directo, hash en la revalidación), de la entrega de los cambios hechos a mano en el disco del primario y del arreglo de la elección de IP de la demo; el asistente propuso el diseño, lo programó, escribió sus pruebas y su documentación; las entradas de docs/fase2/decisiones.md de ese día dicen «Implementa: asistente de IA» y quedan pendientes de revisión de los dos integrantes
    - del 1 ene, rama ending: código de la exposición (lecturas /_estado y /_copias, la página fase2/panel con sus seis pantallas, la red local fase2/expo, la imagen y el guion de Docker, la receta docs/fase2/exposicion.md); el asistente propuso la decisión EXP-J01 y la implementó; no se corrió en Docker
  verification:
    - go test ./fase2/... -race, con n = 2, 3 y 4 solicitantes y m = 4 pedidos donde el mecanismo atiende a varios
    - corridas con procesos reales (origen, respaldo, bordes) leyendo logs/ por pedido_id, anotadas en docs/fase2/codigo.md
    - corridas en Docker de dos ciudades y de la receta plana, con Chromium y --dns, evidencia en logs/
    - revisión cruzada: cada entrada de docs/fase2/decisiones.md dice quién implementa y quién revisa
    - del 1 ene: la página abierta en un navegador contra once procesos reales, y go test ./fase2/expo, que hace por la página lo que se hará en la exposición
    - del 1 ene: go run ./fase2/cmd/dosfallos, diez procesos reales y los diez pares de tipos de nodo caídos a la vez, con la tabla en docs/fase2/codigo.md; 24 pruebas nuevas con n = 2, 3 y 4; la suite entera con -race
```

Las reglas de la caché y del respaldo las decidieron los integrantes. Cada decisión de la fase 2 lleva en `docs/fase2/decisiones.md` sus alternativas y su porqué. El asistente escribió código y texto a partir de esas decisiones y no decide nada en tiempo de ejecución. Claude Code cubre la parte de Samy. Cursor cubre la parte de Rubén: transporte, borde, Docker, arranque, corridas conjuntas y las revisiones de las casillas de Samy.
