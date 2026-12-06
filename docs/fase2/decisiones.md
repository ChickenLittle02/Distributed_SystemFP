# Decisiones de la fase 2

Cada decisión de código de esta fase se escribe aquí el mismo día en que se toma, con el mismo formato que la fase 1. Entra una decisión de diseño y también una de cómo está escrito el código: qué se eligió, qué alternativas había y por qué esta. Quien implementa la escribe. La otra persona la revisa. Si entra código nuevo y su decisión no está aquí, la tarea sigue abierta. El mapa que dice qué hace cada pieza, por qué y para qué se usa es `docs/fase2/codigo.md`; se actualiza en la misma sentada.

Esta carpeta no repite la fase 1. Si un hecho ya está escrito allí, aquí va la ruta: archivo y entrada o sección. El contrato visible sigue en `docs/contrato.md`. El mapa de esta fase está en `docs/fase2/codigo.md`.

### 2026-12-04 — La fase 2 se escribe en Go

- Decisión: el diseño nativo se escribe en Go. Python y Ray se quedan en `fase1/` y el código nativo no los importa. Los dos canales siguen siendo HTTP con la biblioteca del lenguaje (`net/http`), como `docs/decisiones.md`, entrada «2026-11-20 — HTTP en los dos canales; publicar solo en el origen». La función de caché no abre el socket ni lee HTTP: el `GET` del borde le pasa el nombre del recurso y ella devuelve resultado, versión y bytes. El plazo y el fallo de conexión viven en un solo sitio (`fase2/transporte`, F2-R02). `cifrado` sigue en `false`. Si más adelante entra TLS, es `crypto/tls` en ese mismo sitio.
- Alternativas consideradas: seguir en Python, sin Ray, con la biblioteca estándar; usar un lenguaje o un framework que traiga actores, reintentos o una caché HTTP ya hecha.
- Por qué esta: la fase 2 tiene que dejar escrito lo que en la fase 1 ponía Ray. Qué ponía Ray y qué no está en `docs/mapa-ray.md` («Lo que Ray hace por nosotros»: un pedido por nodo, sin candado, sin reintento). Esconder el transporte, el fallo, la invalidación o `STALE_LIMIT` iría contra el proyecto. Python con la biblioteca estándar tampoco los escondería: por eso era una alternativa válida, no un defecto. El servidor de un hilo por conexión ya está en la fase 1 (`docs/codigo.md`, `fase1/interfaz.py`, `ThreadingHTTPServer`). El hash de la versión está en `docs/codigo.md`, `fase1/origen.py`. A la escala de la entrega (N=3, M=4) un hilo y una goroutine dan el mismo resultado. `nodo_caido` frente a `timeout` ya tiene nombre en el historial de la fase 1 (`docs/codigo.md`, `fase1/borde.py` y `fase1/cliente.py`).
  Go se elige por tres razones. El calendario de esta fase está escrito para Go. En `net/http` varias conexiones a la vez son el camino normal del servidor; cumplir F2-R16 en Python depende de usar el servidor con hilos, y en los dos el candado de la lista lo escribimos nosotros (F2-J11). El código nativo no puede ser un traslado de `fase1/`: cada quien implementa el rol que el otro escribió en Ray, y la corrida nativa no arranca Ray (F2-J08). `go build` deja un ejecutable por nodo; eso no cambia la caché.
  El curso asigna los lenguajes igual. La lección del calentamiento, apartado 13 («Go and Python have different roles in this course»), dice que las implementaciones nativas van en Go por la red explícita, las goroutines, los canales, la biblioteca estándar, las pruebas, el detector de carreras y los binarios estáticos. Python queda para Ray, para ayudas cortas, para generar cargas y para scripts. La metodología de la fase 2 pide Go en el núcleo, y otro lenguaje solo con una razón fuerte y sin esconder los mecanismos. La misma lección dice que el lenguaje no cambia el concepto. El laboratorio de RPC recomienda gRPC y acepta HTTP si se conservan los experimentos de fallo: entra en la entrada del 20 nov citada arriba, que ya eligió HTTP. `go test -race` puede mostrar un acceso sin candado a la lista de copias (F2-R16). No demuestra el hit, el miss ni `STALE_LIMIT`; eso es F2-R07 y F2-S09.
  Go no decide el hit, el miss, el TTL, la expulsión, la invalidación ni `STALE_LIMIT`. La expulsión de la fase 1 está en `docs/codigo.md`, `fase1/borde.py`, y en `docs/decisiones.md` (entrada de LRU). No entra una caché de biblioteca.
  Lo que Go trae y este proyecto no puede dejar en la biblioteca está en la metodología del curso («External infrastructure and libraries»): serializar sí; elegir la réplica o redirigir tras un fallo, no. Queda así, y F2-R02 ya aplica el transporte:
  El servidor `net/http` acepta varias conexiones y no protege la lista, el LRU ni la versión (F2-J11). `http.Get` espera para siempre: el plazo está en `fase2/transporte`. El `Transport` por defecto puede repetir un `GET`; `Marcar` hace un solo `Dial`. El `Client` por defecto sigue un 302; este paquete no lee un código HTTP. `HTTP_PROXY` no se consulta, porque no hay `Transport`. No se usa `httputil.ReverseProxy` ni una caché ya hecha. El resolver no elige el borde: `Marcar` solo acepta una IP literal. `cdn.ejemplo.com` es F2-S19. No se usa `singleflight` (F2-R16: cada `pedido_id` queda aparte; el formato del identificador está en `docs/contrato.md`). `crypto/tls` no entra hasta que las fases 2 y 3 estén verdes, y solo dentro de `enviar` / `recibir`.
- Qué no resuelve: varias conexiones no protegen la lista. Go no guarda la versión en disco (el límite de la etiqueta en memoria de la fase 1 está en `docs/decisiones.md`, revisión de «Hash del contenido»). No hace el DNS ni el TLS. El detector de carreras no sustituye las pruebas de la caché. Hasta F2-R07 y F2-S09, el comportamiento de referencia sigue siendo el de `fase1/`, descrito en `docs/codigo.md`.
- Dónde está en el código: el transporte, en `fase2/transporte`. El `GET` del borde (F2-R03) todavía no está.
- Implementa: Rubén
- Revisa: Samy (pendiente)

### 2026-12-04 — `enviar` y `recibir` marcan una sola vez

- Decisión: `fase2/transporte` es el único paquete que abre un socket. `Marcar` hace un `Dial` TCP a una IP literal, con un plazo mayor que cero que cubre también `Enviar` y `Recibir`. El mensaje lleva su largo delante y se escribe una vez; completar un `Write` corto no es otro intento. Si la conexión se rechaza o se corta, el error es `nodo_caido`. Si vence el plazo, es `timeout`. Esas dos clases ya se usan en la fase 1 (`docs/codigo.md`, `fase1/borde.py` y `fase1/cliente.py`). No hay segundo `Dial`, no se resuelve un nombre, no se lee `HTTP_PROXY` y no se sigue una redirección, porque este paquete no usa `http.Client` ni el `Transport`. El mensaje son bytes opacos.
- Alternativas consideradas: `http.Get` o el `Client` por defecto; anteponer el largo y, si falla, volver a marcar; aceptar un nombre y dejar que el resolver elija la IP.
- Por qué esta: el plazo y el fallo tienen que verse en un solo sitio. El reintento lo deciden el selector y la regla de obsoleto, no la biblioteca. En la fase 1 Ray no reintenta la llamada (`docs/mapa-ray.md`, fila «Repetir un pedido»). Una IP literal evita que `Dial` pruebe otra dirección. El HTTP de F2-S02 se apoya en estas dos operaciones. Los canales siguen siendo los de la entrada del 20 nov en `docs/decisiones.md`.
- Qué no resuelve: no cifra, no anota el historial (el formato sigue en el README, «Registro de operaciones», y en `docs/codigo.md`, `fase1/registro.py`) y no sabe si los bytes son un `GET`. Quien llame con plazo cero o con un nombre recibe error antes de marcar. Un oyente sin clientes sigue esperando en `Aceptar`: ese espera no es el plazo del otro nodo. Qué comprobó cada prueba, y la corrida del 4 dic, está en `docs/fase2/codigo.md`, sección `fase2/transporte`.
- Dónde está en el código: `fase2/transporte/transporte.go`. Las pruebas están en `transporte_test.go`.
- Implementa: Rubén
- Revisa: Samy (pendiente)


### 2026-12-06 — HTTP sobre `enviar/recibir`; el origen tiene dos oyentes

- Decisión: el mensaje entre nodos es un mensaje HTTP/1.1 completo (`Request.Write` / `http.ReadResponse`) llevado como bytes por `fase2/transporte`. El origen tiene dos oyentes con el mismo `http.Handler`: `protocolo.Servir` sobre `transporte` (los bordes) y `net/http` (quien publica con `PUT` y `DELETE`, y `curl`). Cada borde tendrá lo mismo: `direccion` para el lector y `canal` para los avisos del origen (lista en `fase2/config.json`).
- Alternativas consideradas: solo `transporte` y un programa propio para publicar; que los bordes usen `http.Client` contra el origen (lo prohíbe F2-R02: reintentos, redirecciones, proxy).
- Por qué esta: el tablero pide que el `GET` borde→origen salga por `enviar/recibir` y que quien publica hable HTTP. Un manejador compartido evita dos lógicas. `net/http` como servidor del lector y del que publica sí está permitido (F2-R03 y F2-S02).
- Qué no resuelve: `net/http` abre sus propios sockets para esos dos oyentes, así que «`transporte` es el único que abre un socket» vale entre nodos y no para el servidor de lectores. Rubén debe confirmar que el borde expone `canal` y responde `200` (aplicó) o `202` (recibió y no aplicó) al aviso.
- Dónde está en el código: `fase2/protocolo`, `fase2/origen`, `fase2/cmd/origen`.
- Implementa: Samy
- Revisa: Rubén (pendiente)

### 2026-12-06 — Origen: versión, `PUT` y aviso

- Decisión: la versión de un recurso es un entero que empieza en 1 y sube cuando el hash del disco cambia (igual que `docs/decisiones.md`, «Hash del contenido»), y siempre que llega un `PUT` o un `DELETE`. El aviso va a todos los bordes de la lista, en paralelo, con el plazo de la configuración y sin reintento. Códigos: `200` aplicó, `202` recibió y no aplicó, sin respuesta es `timeout` o `nodo_caido`. La línea `invalidar` separa `bordes=` (aplicaron), `perdido=` y `sin_respuesta=`. La respuesta de `PUT`/`DELETE` espera a los avisos y lleva `X-Bordes-Avisados`.
- Alternativas consideradas: avisar uno a uno (un borde colgado retrasa a los demás); contestar al `PUT` antes de avisar; reintentar el aviso.
- Por qué esta: el aviso sin timeout era la observación de mi revisión del 20 nov (fase 1). En paralelo, un borde mudo cuesta un plazo y no N. Esperar a los avisos deja el resultado visible en el `PUT`. No hay reintento: lo decide el que llama y la revalidación corrige al borde que no se enteró.
- Qué no resuelve: las versiones viven en memoria y se pierden al reiniciar el origen (un borde con versión 5 y un origen que vuelve a 1 puede creer que coincide; mismo límite que la fase 1). Sin cierre de F2-J11 con Rubén.
- Dónde está en el código: `fase2/origen/origen.go`, `invalidar`, `put`, `delete`.
- Implementa: Samy
- Revisa: Rubén (pendiente)

### 2026-12-06 — Pedidos simultáneos en el origen (propuesta para F2-J11)

- Decisión: varios pedidos entran a la vez. Un cerrojo protege la tabla de versiones y cada lectura o escritura de disco junto con su versión, para que archivo y versión no se separen. No se sostiene mientras se manda el archivo ni mientras se avisa a los bordes. Es la opción «a la vez con la versión protegida» de F2-J11.
- Alternativas consideradas: llamar de a uno y el siguiente espera (un borde lento bloquea a todos); un cerrojo por recurso (más complejo sin ganancia a N=3).
- Por qué esta: cumple F2-S21 y F2-J13 sin rechazar conexiones. `TestVariosBordesAlaVezCadaUnoElSuyo` corre con `-race`.
- Qué no resuelve: F2-J11 es de los dos. Falta que Rubén decida lo mismo para la lista de copias y el LRU del borde.
- Dónde está en el código: `Origen.mu` en `fase2/origen/origen.go`.
- Implementa: Samy
- Revisa: Rubén (pendiente)

### 2026-12-06 — El cliente solo habla con bordes

- Decisión: el selector da un orden entre bordes. El origen no está en la lista de fuentes del cliente, aunque F2-S08 diga «borde caído, otro borde, origen». El `rechaza` de un borde no es final; el final lo anota el cliente. El `GET` usa un `http.Client` propio: `Timeout`, `Proxy` nulo, sin keep-alive (así la biblioteca no repite un `GET` sobre una conexión cortada) y `CheckRedirect` que no sigue.
- Alternativas consideradas: dejar que el cliente pida al origen cuando todos los bordes fallan.
- Por qué esta: `docs/contrato.md`: «No habla con el origen» y `rechaza` llega al agotar los bordes. Un cliente que rodee al borde también rodea el `STALE_LIMIT`.
- Qué no resuelve: si Rubén y yo queremos el origen como última fuente hay que cambiar el contrato y esta entrada.
- Dónde está en el código: `fase2/cliente`.
- Implementa: Samy
- Revisa: Rubén (pendiente)
