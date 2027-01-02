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
    - del 1 ene, más tarde: el tablero suma EXP-R06–R08 (un solo origen también con la red partida; revisar los casos al implementar). El código de la sucesión no cambió. Queda declarado en docs/fase2/decisiones.md
    - del 1 ene, más tarde aún: el tablero deja escrito que todo lo que implementen Rubén y Samy corre en los nodos Docker y que esa red admite particiones (EXP-J16). Queda declarado en docs/fase2/decisiones.md
    - del 1 ene, más tarde: revisión de EXP-J01 del lado de Rubén (pantallas, quién habla con quién, lector por DNS cuando cada borde tiene su IP). No se corrió Docker. Queda declarado en docs/fase2/decisiones.md
    - del 1 ene, más tarde: corrida de EXP-R04. Se construyó p20:expo y se levantaron origen, borde, directorio y página, un docker run cada uno. Evidencia en logs/expo-r04-1ene/. Queda declarado en docs/fase2/codigo.md
    - del 1 ene, más tarde: corrida de EXP-R05. Se levantaron los once nodos y se recorrieron parar, arrancar, alta, ciudad y quitar. Se arregló docker/expo.sh para rutas con espacio. Evidencia en logs/expo-r05-1ene/. Queda declarado en docs/fase2/codigo.md
    - del 1 ene, más tarde: EXP-J16. El corte de Docker es iptables dentro del contenedor, con NET_ADMIN. Órdenes partir y reparar en docker/expo.sh. Se corrieron los tres cortes. Evidencia en logs/expo-j16-1ene/. Queda declarado en docs/fase2/decisiones.md
    - del 1 ene, después de EXP-J16: se dejó escrita la idea de conservar la versión más alta al sincronizar, con un solo escritor. EXP-R06 anota que hay que revisarla cuando se cierre el hueco de la partición y cuando vuelve a haber origen. El código no cambió. Queda declarado en docs/fase2/decisiones.md
    - del 1 ene, después: el núcleo de orígenes no se parte con las órdenes de EXP-J16. Salieron EXP-R07 y EXP-R08. EXP-R06 queda como caída del origen, asunción y vuelta, con la brecha de descarta_divergente. El código no cambió. Queda declarado en docs/fase2/decisiones.md
    - del 1 ene, más tarde: el PUT espera a que una réplica haya guardado la línea; si el origen no tiene un archivo, lo busca en las réplicas y solo entonces contesta no encontrado; al volver, el origen ofrece al escritor lo que el escritor no tiene. Pruebas n = 2, 3 y 4 y corrida Docker. Evidencia en logs/expo-busca-1ene/. Queda declarado en docs/fase2/decisiones.md
    - del 1 ene, más tarde aún: el DELETE de un nombre que nadie vivo tiene deja el borrado anotado, para que la vuelta no lo resucite. Pruebas n = 2, 3 y 4 y corrida Docker. Evidencia en logs/expo-delete-1ene/. Queda declarado en docs/fase2/decisiones.md
    - del 1 ene, después: al ponerse al día, un DELETE borra el archivo aunque la versión no suba. Si el que volvió asume otra vez, el archivo sigue borrado. Pruebas n = 2, 3 y 4 y corrida Docker. Evidencia en logs/expo-borrado-vuelta-1ene/. Queda declarado en docs/fase2/decisiones.md
    - del 2 ene: pruebas de la vuelta con un archivo modificado y de la oferta de una versión más alta. El código de producción no cambió. Pruebas n = 2, 3 y 4 y corrida Docker. Evidencia en logs/expo-sync-modifica-2ene/. Queda declarado en docs/fase2/decisiones.md
    - del 2 ene, más tarde: el puerto publicado de Docker no llegaba al proceso porque Windscribe tiraba el tráfico a 172.28.0.0/16. Guion docker/p20-lan.sh. Queda declarado en docs/fase2/decisiones.md
    - del 2 ene, después: revisión de EXP-S01 por Rubén. Abrió la página en la red Docker y dio por buena la pantalla de directorios. El texto de la revisión lo dejó el asistente con sus palabras. Queda declarado en docs/fase2/decisiones.md
    - del 2 ene, más tarde aún: en docs/fase2/exposicion.md quedó el guion para que Firefox de esta máquina abra http://cdn.ejemplo.com/<archivo> delante del profesor. No entra en el informe de entrega.
    - del 2 ene, después: corrida de EXP-S02. El Lector de la página pidió por DNS en la red Docker y se vieron miss, hit, file_doesnt_exist, sirve_obsoleta y rechaza. Evidencia en logs/expo-s02-2ene/. Queda declarado en docs/fase2/codigo.md
    - del 2 ene, más tarde: revisión de EXP-S02 por Rubén. Dio por bueno el lector de la página. El texto de la revisión lo dejó el asistente con sus palabras. Queda declarado en docs/fase2/decisiones.md
    - del 2 ene, después: el tablero suma EXP-J17–J32, los fallos que internet puede provocar con esta red y que la exposición aún no prueba. El código no cambió. Queda declarado en docs/fase2/decisiones.md
  verification:
    - go test ./fase2/... -race, con n = 2, 3 y 4 solicitantes y m = 4 pedidos donde el mecanismo atiende a varios
    - corridas con procesos reales (origen, respaldo, bordes) leyendo logs/ por pedido_id, anotadas en docs/fase2/codigo.md
    - corridas en Docker de dos ciudades y de la receta plana, con Chromium y --dns, evidencia en logs/
    - revisión cruzada: cada entrada de docs/fase2/decisiones.md dice quién implementa y quién revisa
    - del 1 ene: la página abierta en un navegador contra once procesos reales, y go test ./fase2/expo, que hace por la página lo que se hará en la exposición
    - del 1 ene: go run ./fase2/cmd/dosfallos, diez procesos reales y los diez pares de tipos de nodo caídos a la vez, con la tabla en docs/fase2/codigo.md; 24 pruebas nuevas con n = 2, 3 y 4; la suite entera con -race
    - del 1 ene, más tarde: docker/expo.sh imagen y cuatro docker run de EXP-R04; lecturas de la página y historial en logs/expo-r04-1ene/
    - del 1 ene, más tarde: docker/expo.sh levantar, once nodos, y las órdenes de la receta de EXP-R05; evidencia en logs/expo-r05-1ene/
    - del 1 ene, más tarde: docker/expo.sh partir borde-origen, partir ciudad 1, partir lados y reparar; evidencia en logs/expo-j16-1ene/
    - del 1 ene, más tarde: go test ./fase2/origen -race, y docker/expo.sh con PUT, réplicas apagadas, 404 y vuelta del origen; evidencia en logs/expo-busca-1ene/
    - del 1 ene, más tarde aún: docker/expo.sh con DELETE sin copia viva y vuelta del origen; evidencia en logs/expo-delete-1ene/
    - del 1 ene, después: go test ./fase2/origen -race, y docker/expo.sh con DELETE, vuelta y segunda asunción del origen; evidencia en logs/expo-borrado-vuelta-1ene/
    - del 2 ene: go test ./fase2/origen -race de la vuelta con archivo modificado y de la oferta de versión más alta, y docker/expo.sh con esos dos recorridos; evidencia en logs/expo-sync-modifica-2ene/
    - del 2 ene, más tarde: docker/p20-lan.sh y curl a localhost:8080; la página y /api/directorios contestan desde el anfitrión
    - del 2 ene, después: Rubén abrió http://localhost:8080 en la red de once nodos y revisó la pestaña Directorios; EXP-S01 queda en [x]
    - del 2 ene, más tarde: el Lector de la página recorrió EXP-S02 en la red Docker; evidencia en logs/expo-s02-2ene/; Rubén dio la casilla por revisada y EXP-S02 queda en [x]
```

Las reglas de la caché y del respaldo las decidieron los integrantes. Cada decisión de la fase 2 lleva en `docs/fase2/decisiones.md` sus alternativas y su porqué. El asistente escribió código y texto a partir de esas decisiones y no decide nada en tiempo de ejecución. Claude Code cubre la parte de Samy. Cursor cubre la parte de Rubén: transporte, borde, Docker, arranque, corridas conjuntas y las revisiones de las casillas de Samy.
