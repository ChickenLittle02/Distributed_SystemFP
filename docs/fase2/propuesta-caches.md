# Propuesta: llamar menos al origen, como las cachés de verdad

17 de diciembre de 2026. Este archivo es el texto del que salen las entradas de ese día en `docs/fase2/decisiones.md`. Samy las tiene pendientes de revisión. El código no se toca con este archivo.

La escala de la entrega sigue siendo N=3 bordes y M=4 clientes. Mientras el primario contesta, es el dueño de la versión. Si no contesta, publica el respaldo y, al volver, el primario recupera esa versión. Cada cliente conserva su `pedido_id`. No entra `singleflight`, ni una caché de biblioteca, ni un proxy.

## La idea

Hay dos formas de aliviar al origen, y las cachés de producción usan las dos. La primera es no salir del borde cuando la copia sirve. La segunda es que, cuando hay que salir, salga una sola bajada por archivo y no una por cliente ni una por borde.

Hoy la primera ya está. La segunda no. Diez clientes del mismo borde, pidiendo un archivo que no está o que acaba de vencer, son diez `GET`. Tres bordes a los que se les vence el mismo archivo en el mismo segundo son tres `GET`. El resultado que ve cada cliente es el correcto. La carga no.

La propuesta son cuatro piezas, en este orden. Las cuatro juntas son el diseño. Ninguna es una cola delante del origen.

1. **Colapsar en cada borde.** Si ya hay una bajada en curso de ese nombre, los demás clientes de ese borde esperan esa respuesta. Vale para el archivo que no está, para el invalidado y para el vencido. Es la waiting list de Varnish y el `proxy_cache_lock` de nginx, escrito aquí, sin esa biblioteca.
2. **Una intermedia por paquete de bordes.** No es uno de los N: ese borde también atiende clientes y se satura con los fallos de los demás. Cada caché tiene una sola dirección de arriba y le habla con el mismo `GET`, sin saber si del otro lado hay otra caché o el origen. La intermedia de un paquete junta los fallos de esos bordes y es quien habla hacia arriba. El origen ve un fallo del archivo, no N. Es el shielding de Fastly, el tiered cache de Cloudflare, el Origin Shield de CloudFront y el `cache_peer parent` de Squid.
3. **Un azar corto en el TTL.** Al guardar, el vencimiento se mueve un poco. Así los tres bordes no revalidan el mismo archivo en el mismo instante. La copia sigue siendo fresca hasta su propio vencimiento.
4. **El respaldo entra solo si el primario no contesta.** Un intento al primario y, si calla, un intento al respaldo. Lo hace el nodo cuyo `siguiente` es ese par. Si el silencio es de conexión o de plazo, aparta al primario un rato y los pedidos siguientes van directos al respaldo, hasta probar el primario de nuevo. Es el failover de Cloudflare (activo-pasivo, con sonda simplificada). No reparte lecturas mientras el primario está vivo.

`STALE_LIMIT` se queda como está pensado cuando callan los dos orígenes: copia vieja solo dentro del límite. Si lo que calla es la intermedia, el borde tampoco tiene otra dirección, y vale el mismo límite (caso 5). Eso es `stale-if-error`. No se añade `stale-while-revalidate`, que entregaría la copia vieja con el origen vivo.

Si más adelante hace falta un tope visible para la campaña de sobrecarga (F16), el origen rechaza en el acto con causa `ocupado`. Quien le habla lo trata como silencio: prueba el respaldo y, si tampoco hay respuesta, aplica `STALE_LIMIT`. El tope, en la configuración normal, no existe. Con el tope apagado, F2-S21 sigue viendo tres respuestas de tres archivos distintos. No hay una cola que retenga al segundo borde hasta que el primero termine.

## Qué ya coincide con una caché real y no se toca

**El hit fresco no sale del borde.** En Varnish, nginx, Fastly y Cloudflare, si el objeto está vigente la respuesta sale de ese nodo. El origen ve cero pedidos. En una CDN eso es la mayor parte del alivio. Aquí ya es así: `Pedir` ve la copia dentro del TTL, sin marca de invalidada, anota `hit estado=fresca` y no llama a `OrigenCanal`. El segundo pedido fresco de un archivo que ya se bajó no llega al origen. `TestMissLuegoHitNoVuelveAlOrigen` lo fija. No hay nada que cambiar en este camino.

**Archivos distintos se atienden a la vez.** `net/http` abre una goroutine por conexión. El cerrojo cubre el mapa y el LRU y se suelta antes del `GET` y antes de escribirle al cliente. Un hit de `a.txt` no espera la bajada de `b.txt` (`TestHitNoEsperaLaBajadaDeOtro`). El origen hace lo mismo con la versión y el disco, y lo suelta mientras manda el cuerpo. Tres bordes pidiendo tres archivos reciben tres respuestas (`TestVariosBordesAlaVezCadaUnoElSuyo`). Eso es F2-R16 y F2-S21, y también es cómo atienden las cachés: el colapso junta la misma clave, no claves distintas.

**Un intento por destino.** El transporte no repite un `GET`. Repetir el mismo destino es la amplificación de F17: el primario caído, cada borde probando el respaldo y el cliente probando otro borde convierten un fallo en varias bajadas. El log tiene que poder contar esos intentos. Las CDN reintentan con un presupuesto; a esta escala el presupuesto es un intento por destino, que ya es la regla del proyecto.

**El que está sirviendo es el dueño de la versión.** Con el primario vivo, quien publica habla solo con él y el aviso sale de él. Si el primario no contesta, publica contra el respaldo, y al volver el primario se lleva esas versiones (caso 7). Una copia en una caché no es un acuse durable. Eso no cambia con la intermedia ni con el colapso: las dos guardan una copia, no la versión de referencia.

## Caso por caso

### 1. Varios clientes, el mismo archivo, la copia está fresca

Hoy cada cliente toma el cerrojo, clona los bytes, lo suelta y recibe `hit`. Ninguno llama al origen.

Las cachés de referencia hacen lo mismo. El hit es el mecanismo. El colapso ni siquiera entra: no hay bajada en curso.

**Decisión.** Se queda. No es una carencia frente a Varnish o nginx.

### 2. El mismo archivo no está, o está invalidado

Hoy cada cliente mira el mapa, suelta el cerrojo, anota `miss` (`no_esta` o `invalidada`) y `pide_origen`, y hace su `GET`. Diez clientes de `apunte.txt` son diez bajadas. Si las dos terminan, `guardar` reemplaza el mismo nombre y no expulsa. Cada cliente recibe su archivo con su `pedido_id`. La decisión del 10 de diciembre lo deja escrito: «Dos misses del mismo nombre pueden bajar el archivo los dos», y descarta juntarlos.

Varnish, cuando el objeto está ocupado, encola a los demás clientes de esa misma clave en una waiting list. El primero baja. Los otros reciben ese resultado. Cada transacción sigue siendo suya. nginx lo hace con `proxy_cache_lock` (apagado por defecto): un cliente llena la clave y el resto espera hasta un plazo; si ese plazo vence, pueden ir ellos. Squid lo llama collapsed forwarding y también hay que encenderlo. Fastly y Cloudflare lo hacen en el borde y otra vez en el shield. No está prendido en todos los proxys. Sí es el comportamiento de una CDN cuando muchos clientes fallan la misma clave.

**Decisión.** Cambiar la del 10 de diciembre. Un mapa `enVuelo`, de nombre a la bajada que ya salió, protegido por el cerrojo que ya existe:

- El primero crea la entrada, suelta el cerrojo y hace el único `protocolo.Pedir`.
- El que llega después se anota con su `pedido_id`, suelta el cerrojo y espera un canal de esa bajada. No espera tomando `b.mu`. Si el cerrojo cubriera el `GET`, el hit de otro archivo se frenaría y fallaría `TestHitNoEsperaLaBajadaDeOtro`.
- Al volver, el primero guarda o rechaza como ahora, despierta a los demás con la misma entrega y borra la entrada.
- El historial distingue. Una sola línea `pide_origen`, la de quien bajó. Los demás anotan `miss` y `espera_bajada junto=<pedido de quien baja>`, y después el mismo resultado. El `grep` por `pedido_id` sigue completo, y el log no cuenta diez bajadas donde hubo una.
- Si la bajada falla, todos reciben ese `rechaza`. Lanzarlos de nuevo al origen rearma la estampida.

El veto del 4 de diciembre a `singleflight` se queda. Ese veto existe para que cada `pedido_id` siga siendo distinguible, y para no traer la biblioteca. Juntar la bajada y conservar el identificador de cada cliente cumple las dos cosas. F2-S21 no se toca: esa pauta son tres archivos distintos, y el colapso no junta archivos distintos.

### 3. El mismo archivo está vencido y hay que revalidarlo

Hoy es el mismo hueco con otro nombre. La copia existe, el TTL venció y no está invalidada. Cada cliente anota `miss causa=expirada`, manda su `GET` con `X-Version-Local` y espera su `304` o su `200`. Diez clientes sobre la misma copia vencida son diez revalidaciones.

Preguntarse si el segundo cliente debe esperar la comprobación que el primero ya disparó es la misma pregunta del caso 2. La respuesta de las cachés es sí, y es la opción que vale la pena. No es una segunda política. Es la misma entrada de `enVuelo`, con la misma clave (el nombre del archivo). El primero manda el `GET` condicional. Los demás esperan. Si el origen dice `304` con `X-Misma=si`, todos reciben el `hit` renovado. Si dice `200` con otra versión, todos reciben el `miss` de esa bajada. Un cliente nuevo que llega cuando la renovación ya terminó encuentra la copia fresca y ni siquiera entra a `enVuelo`: es el hit del caso 1.

Hacerlo solo para el archivo ausente y dejar suelta la revalidación no alcanza. El golpe al origen, en una caché que ya está caliente, ocurre cuando vence el TTL, no cuando el archivo nunca estuvo.

**Decisión.** El colapso cubre los tres motivos de salida: no está, invalidada y expirada. Una sola pieza de código.

### Pregunta: varios clientes mientras la revalidación ya salió

**Pregunta.** En un borde, la copia de un archivo está vencida y no está invalidada. El primer cliente dispara la revalidación: un `GET` al origen con `X-Version-Local`. Antes de que esa respuesta vuelva, otros clientes del mismo borde piden el mismo archivo. Hoy cada uno mira el mapa, suelta el cerrojo, anota `miss causa=expirada` y manda su propio `GET`. Diez clientes son diez comprobaciones.

¿Conviene que el borde recuerde que ese archivo ya se está comprobando, de modo que solo salga la primera solicitud y los demás esperen ese resultado, cada uno con su `pedido_id`? ¿Esa espera ahorra lo suficiente a la escala de la entrega, o hay otra medida que baje más llamadas sin cambiar la regla de frescura?

**Respuesta.** Conviene, y es la medida que más ahorra dentro del borde. No hace falta otra política para este caso. La comprobación en curso es la misma entrada de `enVuelo` que el archivo ausente o invalidado: la clave es el nombre. El primero manda el `GET` condicional. Quien llega mientras esa bajada no ha vuelto se anota, suelta el cerrojo y espera el canal de esa bajada. No toma `b.mu` durante la espera, así un hit de otro archivo sigue saliendo.

El resultado se reparte tal cual volvió. `304` con `X-Misma=si`: todos reciben el `hit` renovado, sin guardar el archivo otra vez. `200` con otra versión: todos reciben el `miss` de esa única bajada. `404`: todos reciben `file_doesnt_exist`. Silencio del origen: todos reciben la misma `sirve_obsoleta` o el mismo `rechaza`, cuando `STALE_LIMIT` esté. Un cliente que llega cuando la renovación ya terminó encuentra la copia fresca y no entra a `enVuelo`.

En el log hay una sola línea `pide_origen`. Los demás anotan `miss causa=expirada` y `espera_bajada junto=<pedido de quien bajó>`, y después su resultado. El historial de cada `pedido_id` queda completo y no parece que hubiera diez bajadas.

A N=3 y M=4 el número de clientes por borde es chico, y aun así es el caso que golpea al origen en una caché ya caliente: el archivo estuvo, el TTL venció, y varios piden a la vez. Juntarlos baja esas llamadas de M a una por borde, sin entregar la copia vieja mientras el origen está vivo. Las alternativas que ahorran ese `GET` de otra manera aflojan esa promesa o rompen una pauta:

- Servir la copia vencida mientras la revalidación corre (`stale-while-revalidate`) evita la espera, y le da al cliente la versión anterior con el origen sano. La promesa escrita del proyecto es la contraria: copia vieja solo si el origen no contesta, dentro de `STALE_LIMIT`.
- Una cola de todos los archivos delante del origen junta también pedidos distintos. F2-S21 pide que tres archivos distintos se contesten. El plazo del segundo borde vencería dentro de esa cola.
- Mandar a unos clientes al respaldo mientras el primario está vivo reparte la revalidación, y el respaldo puede no tener todavía la copia de F2-S23.

Por eso la espera de la primera comprobación es la opción que se implementa. Cubre de paso el archivo que no está y el invalidado, con el mismo mapa. El azar del TTL y la intermedia, más adelante, bajan las revalidaciones que salen de bordes distintos. No sustituyen esta espera.

### 4. Varios clientes piden archivos distintos a la vez

Hoy cada `pedido_id` sigue su recurso. Las bajadas van en paralelo. El origen contesta cada una.

Las cachés también. `proxy_cache_lock` y la waiting list traban una clave, no el nodo. Un `GET` de `b.txt` no retiene a `a.txt`.

Una cola global delante del origen, que deje al segundo borde sin contestación hasta que haya un hueco, falla F2-S21: el plazo del borde vence dentro de la espera, y la pauta pide que tres archivos distintos se contesten. Las CDN no resuelven la saturación reteniendo pedidos de claves distintas. Bajan cuántas veces se llama por la misma clave (casos 2 y 3) y, si hace falta un techo, rechazan.

**Decisión.** Se queda el paralelismo de archivos distintos. No hay cola.

Para F16, el tope es opcional y por configuración. Apagado, el origen acepta los tres `GET` de F2-S21. Encendido, el que no cabe recibe en el acto la causa `ocupado`. El borde la trata como silencio del destino: un intento al respaldo y, si tampoco contesta, `STALE_LIMIT`. Un `503` inmediato es lo que devuelve un origen saturado. Retener el pedido hasta que haya hueco es la cola que esta propuesta deja fuera.

### 5. Varios bordes fallan el mismo archivo

El colapso del caso 2 vive dentro de un borde. Tres bordes que no tienen `apunte.txt` siguen siendo tres `GET` hacia arriba. A N=3 el número es chico. El mecanismo, en una CDN, no es otro: los bordes no se ponen de acuerdo entre ellos. Cada uno le pide a la caché que tiene escrita, y esa caché hace lo mismo con la suya.

- Fastly nombra un POP como shield. El fallo de los demás pide al shield. Si el shield tiene la copia, el origen no ve el pedido. Si no, el shield baja una vez.
- Cloudflare sube el fallo de un centro bajo a un centro superior, que puede tener el objeto porque otro borde de la región ya lo pidió. El centro bajo no elige el origen.
- CloudFront pone Origin Shield en una región, delante del origen.
- Squid escribe `cache_peer parent`. El hijo habla con el padre. No abre un trato distinto según lo que el padre sea.

El hit de cada borde sigue saliendo de ese borde. La intermedia solo ve fallos de su paquete. No es dueña de la versión. Tiene TTL, expulsión e invalidación como cualquier caché.

**Decisión.** Sí cabe una capa intermedia, y hace falta que no sea uno de los N. Nombrar padre a un borde que también atiende clientes lo satura: sirve su ciudad y además baja lo que fallan los otros. La intermedia no atiende clientes. Atiende a un paquete de bordes, y es la única de ese paquete que habla hacia arriba.

El programa es el mismo en cada salto. Cada caché tiene en la configuración una sola dirección, `siguiente`. Cuando no tiene copia usable le hace a esa dirección el mismo `GET` que usaría con cualquier otro nodo. No manda un encabezado que clasifique al de arriba, ni lee uno para saber si es origen, intermedia u otro borde. Si `siguiente` está vacío, ese nodo no tiene a quién preguntar: lee su almacén y, en este montaje, es el origen. El borde no distingue esos casos porque el suyo siempre tiene `siguiente`.

Un paquete de bordes comparte la misma `siguiente`. Esa dirección es su intermedia. La intermedia tiene la suya propia. En la entrega, la de la intermedia es el origen. Diez clientes en cada borde del paquete, el mismo archivo ausente, son un `GET` hacia arriba: cada borde colapsa a sus clientes, la intermedia colapsa a los bordes del paquete, y el origen ve un fallo. Otro paquete tiene otra intermedia, así que los fallos de un grupo no se acumulan sobre el grupo de al lado ni sobre un borde que también está sirviendo lectores.

La misma regla se apila. Una segunda capa es otro nodo cuyo `siguiente` es el de más arriba y cuyos bordes, o cuyas intermedias de abajo, lo tienen a él. El nodo no gana código por estar en medio. Esta entrega usa una sola capa: los N=3 bordes forman un paquete y hay una intermedia delante. Con tres bordes no hace falta partirlos en varios paquetes. Partirlos paga cuando hay más bordes de los que una intermedia deba recibir. El camino borde → origen sigue siendo el mismo código, con `siguiente` apuntando al origen. F2-J13, que pide tres bordes hablando con el origen a la vez, usa esa configuración. La jerarquía se corre cuando `siguiente` apunta a la intermedia. F2-J09 no cambia: sigue siendo un origen, dos bordes, el DNS y dos clientes.

El protocolo no cambia de un salto a otro, porque el de abajo no sabe qué hay arriba. Copia ausente: `GET` sin versión. Copia vencida: `GET` con `X-Version-Local`. Si arriba la versión coincide, responde `304` y no viajan los bytes. Si no coincide, bajan los bytes y el de abajo guarda. El colapso del caso 2 corre en cada salto. El `304` deja de ser un privilegio del último salto: si lo fuera, el borde tendría que saber que está hablando con una caché y no con el origen.

La invalidación sigue la lista estática, partida por paquete. El origen avisa a las intermedias de esa lista. Cada intermedia avisa a los bordes de su paquete. Quien recibe el aviso marca la copia. No mira si quien avisó es el origen. Si la intermedia no recibiera el aviso, serviría la copia vieja hasta su TTL aunque los bordes de su paquete ya la hubieran marcado.

Si `siguiente` calla, no hay una segunda dirección escondida para saltársela. El borde no sigue al origen por su cuenta: para eso tendría que saber que detrás de la intermedia hay un origen, y conocer su dirección. Anota el fallo con `destino=siguiente`. Si tiene copia dentro de `STALE_LIMIT`, la sirve. Si no, `rechaza`. El origen puede estar vivo y aun así no alcanzarse, porque la intermedia cayó. Ese es el coste de que cada caché solo conozca a su vecino. La intermedia sí tiene el par del caso 7, porque quien está pegado al origen es ella: su `siguiente` es el primario y, si ese calla por silencio de conexión o de plazo, prueba el respaldo una vez. Para ella son dos direcciones de arriba, no dos clases de programa. Un borde que en la configuración plana tiene al origen como `siguiente` usa ese mismo par. El failover no baja a un borde que esté detrás de una intermedia.

La capacidad de la intermedia es el mismo tope en bytes del caso 13, con el mismo LRU. Protege al origen cuando el mismo nombre falla en el paquete. No es un almacén más grande. Un tope distinto sería una segunda política.

Esta pieza sigue detrás del colapso. El colapso baja de «clientes» a «un `GET` por borde». La intermedia baja de «un `GET` por borde del paquete» a «un `GET`». P20 pide decir dónde se colocó la caché. La respuesta es: una copia en cada borde, y otra en la intermedia de su paquete, delante del origen.

### 6. El mismo vencimiento en todos los bordes

Aunque cada borde colapse a sus clientes, si los tres guardaron el archivo en el mismo instante los tres TTL vencen juntos y salen tres revalidaciones. Con la intermedia, las tres llegan a ella y las colapsa en una. Sin esperar a esa capa, el azar del TTL ya las separa.

Las CDN mueven el vencimiento un poco, o sirven la copia vieja mientras una sola revalidación corre (`stale-while-revalidate`, RFC 5861). Las dos evitan la estampida. La segunda afloja la frescura: el cliente recibe la copia vieja estando el origen vivo. La promesa que ya está escrita para este proyecto es la otra: copia vieja solo si el origen no contesta, con `STALE_LIMIT`. Eso se parece a `stale-if-error`, no a `stale-while-revalidate`.

**Decisión.** Al guardar, y también cuando un `304` reescribe el vencimiento, se suma un entero uniforme entre 0 y la décima parte del TTL, solo hacia adelante. Con el TTL de 30 s son 0, 1, 2 o 3 segundos. Con el TTL de 3 s de las pruebas, la décima parte es 0 y no se suma nada. La copia se sirve como fresca hasta ese instante, y a partir de ahí se revalida. No se resta del TTL y no se entrega vieja para esquivar el `GET`. `stale-while-revalidate` no entra. La justificación está en «Cifras cerradas».

### 7. El respaldo del origen, acercado a Cloudflare

Hoy el borde llama a un solo origen, `OrigenCanal`. F2-J15 ya eligió el failover y todavía no está en el código: un intento al primario y, si no contesta, un intento al respaldo. Esta sección deja ese failover y le añade lo que Cloudflare hace alrededor, en la versión que cabe en N=3 sin un proceso nuevo.

#### Cómo lo hace Cloudflare

La caché sigue delante. Si el borde tiene el objeto vigente, ningún origen recibe el pedido. El reparto entre orígenes ocurre en el fallo de caché, y lo hace Load Balancing, que es otra capa. El tiered cache es la intermedia del caso 5. No elige entre dos orígenes.

Para el origen, Cloudflare arma grupos. El primario va primero y el de reserva va segundo. Con la política de dirección en Off, el orden es la prioridad de failover. Mientras el primario está sano, todo el tráfico de origen va a él. El de reserva no ve `GET`. Cuando las sondas dejan al primario por debajo del umbral de salud, los pedidos siguientes pasan al segundo grupo. Cuando el primario vuelve a salir sano, los pedidos regresan solos. Eso es el failback.

La sonda no es el `GET` del cliente. Desde tres centros de datos de cada región configurada, Cloudflare pregunta a intervalo (como mínimo 60 segundos en Pro, 15 en Business y 10 en Enterprise) si el origen contesta a tiempo y si el código HTTP es el esperado. Hace falta una mayoría de centros, y se puede exigir varios fallos seguidos (`consecutive_down`) antes de marcarlo caído, para que un timeout suelto no vacíe al primario. Varios aciertos seguidos (`consecutive_up`) lo devuelven. Sin sondas, el tráfico se queda en el primario siempre. Si todos los grupos salen caídos, manda igual al grupo de último recurso y de ese ya no mira la salud.

Entre una sonda y la siguiente hay un hueco. Ahí entra el zero-downtime failover: si el borde no logra conectar y Cloudflare genera un 521, 522, 523, 525 o 526, reintenta ese mismo pedido una vez contra otro origen sano. Esos códigos salen cuando la conexión TCP o TLS no se completa. Un 503 que el origen sí contestó no dispara ese reintento, ni aparta al primario por sí solo. Un `POST` no se reintenta a la ligera, porque el cuerpo ya pudo haber salido.

El otro modo, activo-activo, es otro interruptor: Random, o un solo grupo con orígenes del mismo peso. Los dos reciben `GET` mientras están sanos. Cloudflare lo documenta como el arreglo de más caudal y el que peor lleva una caída. El activo-pasivo es el que usan para tener un respaldo sin partir las lecturas.

El balanceador no copia el `PUT`. El respaldo se supone que ya tiene el archivo, porque quien publica lo desplegó en los dos o porque comparten almacén. Si el segundo está frío, el cliente recibe un 404 o la versión vieja. Esa réplica queda fuera de Load Balancing.

#### Qué se cambia en este proyecto

El failover de F2-J15 se mantiene, y se acerca a Cloudflare en lo que sigue. No se añade un balanceador, ni sondas desde tres sitios, ni orígenes activos a la vez.

**Quien está pegado al origen elige, porque no hay balanceador.** En Cloudflare esa elección la hace Load Balancing, delante de los orígenes. Aquí la hace el nodo cuyo `siguiente` es el par primario/respaldo: la intermedia, si la jerarquía está armada, o el borde, si `siguiente` apunta al origen (caso 5). La memoria de «el primario está apartado» vive en ese nodo, una marca por proceso, con la hora hasta la que vale.

**Este pedido, un reintento.** Si el primario contesta `200`, `304` o `404`, esa es la respuesta. No se llama al respaldo. Si el intento termina en `timeout` o `nodo_caido`, el mismo pedido prueba el respaldo una vez. Es el zero-downtime failover, limitado a «no contestó». Un `404` es una contestación: el archivo no está. No se interpreta como caída.

**Los pedidos siguientes no vuelven a pagar el plazo.** Cuando el primario calla por `timeout` o `nodo_caido`, ese nodo lo aparta hasta `ahora + ventana_primario_segundos`. Esa clave vale lo mismo que el plazo de la configuración: 2 segundos. Mientras esa hora no pasa, le pide al respaldo directo y anota `primario_apartado`. Al vencer, el siguiente `GET` prueba el primario otra vez. Si contesta, anota `primario_de_vuelta` y los que siguen vuelven a él. Si vuelve a callar, se aparta de nuevo. Esa prueba es la sonda. A N=3 no hace falta un bucle que pregunte solo por preguntar: el próximo pedido real descubre si el primario sanó, que es el failback de Cloudflare sin los tres centros de datos.

**`ocupado` no aparta al primario.** Si más adelante el origen rechaza en el acto con `ocupado`, ese pedido puede probar el respaldo una vez, porque este origen no entregó el archivo. La marca de apartado no se pone. Cloudflare tampoco saca a un origen de la rotación por un solo `503`. Apartarlo por estar lleno un instante mandaría todo el tráfico al respaldo.

**Publicar usa el mismo failover que el `GET`.** Quien publica no pasa por la caché. Prueba el primario una vez. Si contesta, el cambio queda ahí. Si el primario calla por `timeout` o `nodo_caido`, ese mismo cambio lo acepta el respaldo. `contenido/` no se comparte. Mientras el primario contesta, el respaldo rechaza `PUT` y `DELETE`. No se queda dueño: en cuanto el primario vuelve a contestar, publicar y los `GET` regresan a él aunque el respaldo siga vivo.

El respaldo, mientras sirve, acepta los tres cambios del almacén: crear un archivo, reemplazar uno y borrarlo. Cada uno sube la versión de ese nombre. El borrado guarda la versión y una marca, sin bytes, para que el archivo no resucite al volver el otro. El `GET` de un nombre borrado sigue siendo `404`. El contrato de lectura del respaldo no cambia (`200` con `X-Version`, `304` sin cuerpo si `X-Version-Local` coincide, `404` si no está).

**La copia entre los dos es una bitácora.** Cada `PUT`, cada `DELETE` y cada subida de versión porque el hash del disco cambió (caso 11) agrega una línea: `seq`, nombre, versión, hash y si se borró. El `seq` es un entero. Lo continúa quien esté sirviendo, a partir del último que los dos ya conocen. La bitácora vive en el mismo volumen que el almacén (caso 12). Cada nodo guarda `aplicado_hasta`, el último `seq` que ya aplicó. Al volver se piden las líneas posteriores a ese número. Un archivo que no tuvo línea no se mira y su cuerpo no viaja. Es el binlog de MySQL y el datalog de Ceph: el cursor corta el diario, y el listado del almacén no es el camino. No es un tercer proceso. El que se atrasó le pide la cola al que siguió escribiendo.

Con los dos vivos, F2-S23 es un intento de entregar la línea nueva. Viaja el cuerpo si el otro no tiene ese hash, o la marca si es un borrado. Si el intento calla, la línea se queda en la bitácora. `aplicado_hasta` del otro no avanza, y el regreso la vuelve a pedir. Un intento en el momento del cambio no basta si el otro está caído. La línea espera.

Al arrancar, el nodo carga la memoria y, antes de publicar, hace un intento: pide desde `aplicado_hasta + 1`. Si el otro calla, atiende con lo cargado. Un par apagado no lo deja congelado. La prueba levanta al que volvió con el otro ya sirviendo. Si contesta, aplica solo esa cola, en orden:

- Misma versión y mismo hash: el archivo no se toca. El cursor avanza.
- Versión de la línea mayor que la local: se copian los bytes, o se aplica el borrado. El cursor avanza después de haberlo guardado. Un alta, un reemplazo y un borrado hechos contra el respaldo quedan en el primario cuando este vuelve. Lo hecho contra el primario queda en el respaldo cuando este vuelve.
- El mismo `seq` otra vez da el mismo resultado. Si el proceso muere a mitad, al volver pide desde el cursor viejo y la línea repetida no duplica el archivo.
- Misma versión y hash distinto: se sube la versión, se anota otra línea y esa se entrega. No se responde `304` con bytes distintos.

Si `desde` es anterior a la primera línea que la bitácora todavía guarda, esa cola no alcanza. Ahí se pide la tabla de nombres, versión, hash y marca, se iguala, y `aplicado_hasta` queda en el `seq` actual del otro. En esta entrega la bitácora no se recorta: cabe en el volumen. La tabla es el camino de cuando el cursor se cayó del diario, el mismo caso en que MySQL ya no tiene el binlog y hay que clonar.

Con el primario apagado de verdad solo escribe el respaldo, y el `seq` lo continúa él. Los dos no parten del mismo entero. Si el primario siguiera vivo y solo un borde no lo alcanzara, los dos podrían anotar el mismo nombre. Esta prueba apaga el proceso. El que despierta no publica hasta cerrar ese intento.

La corrida con el primario caído y el respaldo sirviendo crea un archivo, modifica otro y borra un tercero. La bitácora del respaldo tiene tres líneas, y un cuarto archivo que nadie tocó no está entre ellas. Al levantar el primario, el pedido lleva su `aplicado_hasta` y vuelven esas tres. Un `GET` suyo devuelve el archivo nuevo, la versión modificada y `404` en el borrado. La corrida simétrica apaga el respaldo, hace los tres cambios en el primario y, al levantarlo, el respaldo pide esa misma cola.

**No se reparten lecturas con el primario vivo.** Ese es el activo-activo de Cloudflare, y pide dos orígenes que ya tengan el archivo. Consistent hashing, que la metodología nombra, reparte claves entre orígenes en esa condición. Con la copia de F2-S23 todavía en camino, el hash manda bordes a un origen vacío. El capítulo 9 deja abierta la lectura atrasada en el respaldo. Aquí esa lectura se declara como F11 solo en la ventana en que el primario no contesta y la última copia no llegó: el `GET` al respaldo puede devolver la versión anterior o decir que el archivo no está. No es el camino de todos los días.

El log separa `destino=primario`, `destino=respaldo`, `primario_apartado` y `primario_de_vuelta`. F17 se cuenta sobre esos intentos: un primario caído, cada borde probando el respaldo y el cliente probando otro borde. El transporte sigue sin reintentar el mismo destino.

**Decisión.** F2-J15 se escribe con esta memoria. Un intento por destino. El primario apartado solo por silencio de conexión o de plazo, y de vuelta en el siguiente pedido cuando vence la ventana. El respaldo no atiende `GET` ni publica mientras el primario contesta. Durante la ausencia sí publica, y anota cada cambio en la bitácora. Si el otro contesta, el que vuelve pide desde `aplicado_hasta` y aplica solo esa cola antes de publicar. Sigue habiendo un dueño a la vez. No hay lecturas repartidas.

### 8. El origen no contesta

Hoy `sinOrigen` anota `timeout` o `nodo_caido` y devuelve `rechaza`. La copia se queda y no se sirve. `STALE_LIMIT` está en la configuración y en el plan (F2-R06) y todavía no en `Pedir`.

`stale-if-error` hace lo que F2-R06 ya dice: si el origen falla y la copia no supera el límite, se sirve y se anota `sirve_obsoleta`; si lo supera, `rechaza`. Una copia invalidada no se sirve por este camino.

**Decisión.** Implementar F2-R06 como está escrito, después del respaldo: primero primario, luego respaldo, y solo si los dos callan entra el límite. El colapso se aplica también aquí. Diez clientes no disparan diez esperas al plazo: esperan la única bajada, y si esa bajada calla, los diez reciben la misma `sirve_obsoleta` o el mismo `rechaza`.

## Huecos que una caché cierra y este proyecto no

Los casos de arriba bajan las llamadas. Estos otros son los que una caché de producción cierra para no servir una versión ya invalidada, no martillar al origen con un archivo que no existe, y no mentir en la revalidación después de un reinicio.

### 9. El aviso llega mientras la bajada sigue en curso

El origen lee el archivo, suelta el cerrojo y después manda los bytes. En ese hueco cabe un `PUT`: la versión sube y el aviso sale. `Pedir` también soltó el cerrojo antes del `GET`. Cuando los bytes llegan, `guardar` crea una copia nueva, fresca, y no mira si el aviso pasó en medio.

Si el nombre ya estaba, el aviso lo marcó `invalidada` y `guardar` sustituye esa copia por otra sin marca. Si el nombre no estaba, `aviso` no anota nada: solo marca cuando el nombre está en el mapa. En los dos casos el borde puede guardar los bytes anteriores al `PUT`, con el TTL recién contado. El aviso sí llegó. El `hit` siguiente entrega esa versión vieja hasta que venza.

Varnish, al terminar una bajada, no deja vigente un objeto que fue purgado mientras se traía. Fastly y Cloudflare aplican el purge al momento de admitir la copia: si la generación del purge es posterior a lo que acaba de llegar, eso no entra como hit. El cliente de esa bajada recibe lo que ya venía en camino. La caché no lo conserva.

**Qué haríamos.** El aviso anota la versión aunque no haya copia. `guardar`, con el cerrojo, deja la copia fresca solo si la versión bajada es esa o una mayor. Si es anterior, ese cliente recibe los bytes que ya llegaron, se anota `no_guarda causa=aviso_en_vuelo`, y el nombre no queda como `hit`. El pedido siguiente baja otra vez. Es la misma memoria que necesita el 404 del caso siguiente. La bajada en curso no se cancela: los que esperan en `enVuelo` reciben ese resultado, y la copia no queda fresca.

### 10. Un archivo que no existe se pide una y otra vez

`noExiste` borra la copia, si la había, y no guarda nada. El colapso junta a los clientes que coinciden mientras esa bajada no ha vuelto. En cuanto se reparte el `404`, el nombre se olvida. El cliente que llega un segundo después sale otra vez al origen.

El built-in de Varnish trata el 404 como respuesta cacheable, con su TTL. nginx lo hace si se escribe `proxy_cache_valid` para el 404, en la práctica un plazo corto. CloudFront guarda el error un mínimo (por defecto del orden de diez segundos) para que una ráfaga de nombres ausentes no llegue entera al origen. El plazo es más corto que el de un archivo que sí está: un 404 recordado demasiado tiempo escondería un `PUT` que acaba de crear el archivo. Por eso el purge del nombre borra también esa marca. Fastly hace lo mismo en VCL: TTL breve para el 404, y el purge lo quita al momento.

**Qué haríamos.** Un 404 se guarda como marca, sin bytes, con `ttl_ausencia_segundos` en 10. Mientras no vence, el pedido es `hit` con resultado `file_doesnt_exist` y no llama al origen. El aviso de un `PUT` o un `DELETE` borra la marca, haya o no copia: es la anotación del caso 9. El pedido siguiente al aviso baja el archivo de verdad. Cambia la decisión del 10 de diciembre, que hoy dice que un 404 no se guarda. Lo que no se guarda siguen siendo los bytes. Se guarda la ausencia.

### 11. La versión del origen vuelve a 1 si el proceso arranca de nuevo

La tabla de versiones está en memoria. Al volver a levantar el origen, el primer contacto numera desde 1, aunque el archivo en disco sea otro. Un borde que todavía tiene versión 1 manda `X-Version-Local: 1`. El origen, también en 1, responde `304`. El borde renueva el TTL y se queda con los bytes viejos. El corte de red del experimento no hace esto: el proceso sigue vivo y el entero se mantiene. Lo hace un reinicio del origen.

Un origen de los que sirven estas cachés no usa un contador que nace de nuevo. El ETag va con los bytes: el hash, o la fecha y el tamaño del archivo. nginx, al servir un fichero, calcula el validador desde el archivo, y un reinicio del proceso no lo cambia. S3 guarda el ETag con el objeto. Si el archivo cambió mientras el proceso estaba caído, el validador cambió y la revalidación no devuelve `304`.

**Qué haríamos.** No se cambia el contrato: el borde sigue mandando el entero. El origen escribe en disco la versión y el hash en cada `PUT`, cada `DELETE` y cada vez que el hash del archivo cambia, y los vuelve a leer al arrancar. Si al arrancar el hash del disco no coincide con el guardado, la versión sube, que es la regla que `leer` ya tiene en memoria. Un borde con la versión anterior no recibe `304`. El hash ya se calcula. Falta que sobreviva al proceso.

### 12. El nodo se apaga y al volver tiene que reconciliar

Las copias del borde mueren con el proceso. Está escrito desde la fase 1. Un reinicio de los N bordes deja el origen solo ante el primer pedido de cada archivo. Lo mismo le pasa a la tabla de versiones del origen si solo vive en la RAM del proceso: el caso 11 ya pide que el entero y el hash sobrevivan.

Varnish puede guardar en memoria, y entonces un reinicio también vacía, o en disco (`file`, MSE), y el objeto sigue ahí después de levantar el proceso. La caché de nginx está en disco por defecto. El reinicio no produce una estampida. Hace falta un directorio, un límite de tamaño y la misma regla de frescura sobre lo que se lee al arrancar: una copia vieja en disco no es un hit si el TTL ya venció o si hubo un aviso que el disco no vio.

**Qué haríamos.** Lo que cada pedido consulta sigue en memoria: el mapa y el LRU de la caché, y el almacén que el origen tiene caliente. Un `docker stop` tira esa memoria. Si al volver no queda nada, no hay conflicto que resolver: el nodo arranca vacío y el primer pedido baja. Para que el apagado y el encendido se encuentren, el mapa se vuelca a un volumen del `docker run` (`-v`, sin compose, como F2-R15) en cada `guarda`, cada expulsión y cada aviso, y al arrancar se lee otra vez a memoria. Sin ese volumen, «guardar en memoria y al volver resolver» no se cumple. El volumen no es una segunda caché. Es de donde se llena la memoria.

Al cargar, la caché recorre los nombres contra `siguiente`. No se fía del TTL guardado si la versión de arriba no coincide:

- Misma versión: la copia sigue en memoria. Está fresca solo si su vencimiento no pasó. Si pasó, el primer pedido revalida.
- Versión de arriba mayor, u otro hash, o una marca de borrado: la copia local no queda como `hit`. Se sustituye o se tira. El aviso que no llegó mientras el nodo estaba muerto queda cubierto, porque la versión de arriba ya subió.
- `siguiente` calla en ese pase: se deja cargado lo que hay y mandan el TTL y `STALE_LIMIT`. El pase no se repite en un bucle que frene el arranque. El próximo `miss` lo vuelve a intentar.

El primario y el respaldo hacen lo mismo con su almacén. El archivo, la tabla de versiones del caso 11 y la bitácora se leen del volumen a memoria al arrancar, y cada `PUT` y cada `DELETE` los escriben otra vez. Después un intento pide la bitácora del caso 7 desde `aplicado_hasta`: si el otro contesta, se aplica esa cola. Si no contesta, atiende con lo cargado. Publicar a mitad de esa cola partiría el entero. Esperar más de un intento también, porque un par apagado frenaría al que sí está.

El colapso y la intermedia siguen juntando lo que no cupo en el tope de bytes o lo que el volumen no tenía. No sustituyen esta carga. La estampida del que arranca vacío era la respuesta anterior. Esta la cambia: hay copia, y hay que decidir si sigue sirviendo.

### 13. La capacidad cuenta copias, y el cuerpo puede ser grande

La capacidad es 2 copias, por cuenta, no por bytes. El primer fallo hace `guarda`. Con varios nombres distintos, el que se pidió una vez expulsa al que se estaba usando. Los archivos de la entrega son chicos y de texto, así que contar copias no se distingue de contar bytes. El sistema, en cambio, tiene que poder transferir un archivo de cualquier tipo, también uno grande. Eso no se prueba con `apunte.txt`.

nginx puede no guardar hasta el segundo pedido (`proxy_cache_min_uses`) y no guardar lo que pasa de un tamaño. Así un barrido de nombres distintos, o un solo archivo enorme, no vacía la caché. Varnish admite lo mismo en VCL. El coste de esperar al segundo pedido es que el primer cliente nunca deja un hit para el segundo: los dos primeros salen al origen.

**Qué haríamos.** La capacidad pasa a ser un tope de bytes. En la configuración normal `P20_CAPACIDAD` es 160. El LRU no cambia de política. Cambia la unidad. Al guardar se suman los bytes del cuerpo. Si no caben, se expulsan las copias menos usadas hasta que quepan, y el log dice `expulsion` con los bytes que salen y los que entran. Reemplazar un nombre resta lo que ocupaba y suma lo nuevo. El mismo nombre no se trata como un desconocido.

Antes de expulsar se mira el tamaño contra el tope. Si el cuerpo es más grande que `P20_CAPACIDAD`, no se guarda y no se expulsa nada: vaciar la caché no lo haría caber. El cliente igual recibe los bytes. Se anota `no_guarda causa=no_cabe`. El pedido siguiente vuelve a bajar. Si era un reemplazo de un nombre que ya estaba, la copia vieja tampoco se queda: serían otros bytes. Se tira y queda el mismo `no_guarda`.

El cuerpo son bytes, de cualquier tipo. `guardar` y el `GET` no miran si es texto. Un `.txt` y un binario pasan por el mismo camino. Una marca de ausencia ocupa 0 bytes: no expulsa a una copia que sí tiene cuerpo, vive en el mismo LRU y a los 10 segundos desaparece por su plazo. `go test` se queda con un tope chico y cuerpos chicos, para ver el LRU sin mover megabytes: tres cuerpos que no caben juntos expulsan, uno más grande que el tope se entrega y no se guarda, y el segundo pedido de uno que sí cupo es `hit`.

Cuando los nodos ya están en Docker (F2-R15), la corrida de transferencia usa un archivo que no es de texto y pesa 1 GB o más. El cliente recibe el cuerpo entero. Si no cabe en el tope de esa corrida, se anota `no_guarda causa=no_cabe` y la caché conserva lo que ya tenía. Si la corrida sube el tope y el archivo cabe, el pedido siguiente es `hit` y no vuelve a bajar ese gigabyte. `go test` no mueve ese cuerpo.

F2-R03 no se toca en lo que pide: el fallo de un archivo que cabe se guarda, y el pedido siguiente dentro del TTL no llama al origen. La admisión al segundo pedido sigue fuera. Lo que cambia es la unidad de F2-R04. La expulsión sigue siendo LRU. Con los archivos chicos de la entrega el resultado visible coincide con contar copias, si el tope da para dos de ellos. Deja de coincidir en cuanto un archivo pesa más que otro, que es el caso del binario grande.

### 14. El lector siempre recibe el archivo entero

El `304` existe en cada salto de `siguiente`, porque el de abajo no sabe si arriba hay una caché o el origen (caso 5). Entre el lector y el borde, toda respuesta `hit` o `miss` lleva el cuerpo. El lector no manda la versión que ya tiene, porque el navegador de esta entrega no guarda una copia propia.

Las CDN cierran ese tramo con `ETag` o `Last-Modified`: el navegador revalida y, si coincide, recibe `304` sin cuerpo. También reutilizan la conexión TCP hacia el origen, y algunas atienden `Range` y `Vary`. Eso ahorra bytes en el último salto y conexiones nuevas. No baja el número de fallos de caché.

**Qué haríamos.** No se abre ese tramo. El salto que esta entrega ahorra es el del origen, y el `304` de ese salto ya está. Una conexión reutilizada, con el transporte de un solo intento, es fácil de dejar en un segundo `Dial` cuando la primera se corta. Se queda el `Dial` por intento.

### La bajada sigue aunque se vaya quien la pidió

En el colapso, el primero crea la entrada de `enVuelo` y los demás esperan su resultado. Si ese primero cierra el socket a la mitad, Varnish y nginx terminan igual la bajada y llenan la caché: los que esperan esa clave, y el que llegue después, usan ese resultado. Cancelar el `GET` porque el primer cliente se fue deja a los otros sin respuesta y vuelve a abrir la estampida.

**Qué haríamos.** La bajada no está atada a la conexión del lector. `Pedir` termina, `guardar` aplica la regla del caso 9, y cada `pedido_id` que seguía esperando recibe esa entrega. Quien ya se fue no tiene a quién escribirle. El origen no ve un segundo `GET` por eso.

## Cifras cerradas

Estas cinco quedaron fijadas el 17 de diciembre. Cada una tiene una sola cifra, y la justificación es la que Samy revisa en `docs/fase2/decisiones.md`.

**El azar del TTL suma, y como mucho es la décima parte.** Al guardar, y al renovar por `304`, se suma un entero uniforme entre 0 y `ttl/10`. Con 30 segundos el vencimiento cae entre 30 y 33. Con 3 segundos, la décima parte es 0 y las pruebas que esperan 4 segundos siguen viendo la copia obsoleta. Sumar y no restar deja intacto el significado de fresca: nadie vence antes del TTL escrito. Tres segundos separan a los tres bordes que guardaron juntos, que es el caso 6, y vuelven a separarlos cuando un `304` les reescribe la hora a la vez. Restar habría hecho vencer copias antes de tiempo. Un azar del tamaño del TTL entero habría dejado una copia viva el doble, y la corrida no podría decir cuándo vence.

**La ventana del primario dura un plazo.** `ventana_primario_segundos` vale 2, igual que `timeout_segundos`. El costo que se evita es pagar esos 2 segundos en cada pedido de la ráfaga. Una ventana de un plazo cubre a los cuatro clientes cuando llegan juntos, y el pedido siguiente ya puede comprobar si el primario volvió. `evitar_borde_segundos` vale 10 y no se reutiliza: esa clave es del cliente, que deja quieto a un borde muerto. Juntarla con el origen mezclaría dos políticas, y una ventana de 10 segundos seguiría mandando al respaldo después de que el primario ya contesta.

**La ausencia dura 10 segundos.** `ttl_ausencia_segundos` es 10. El aviso de un `PUT` o un `DELETE` borra la marca en el acto, así que en el camino normal nadie espera ese plazo. Los 10 segundos mandan solo cuando el aviso no llegó. La ráfaga de nombres que no existen cabe en unos segundos, y 10 es mayor que el plazo de 2, así que un pedido que llega justo después todavía encuentra la marca. Es menor que los 30 de una copia, así que un aviso perdido esconde el archivo nuevo diez segundos y no toda la frescura. Dejarlo en 30 alargaría justo el caso que se quiere acortar. Dejarlo en 0 es el comportamiento de hoy, en el que cada pedido vuelve a salir.

**El tope normal es 160 bytes.** Los apuntes pesan 50, 73 y 76 bytes. Cualquier par cabe en 160 y los tres juntos, 199, no caben, así que la expulsión que ya se ve con esos tres archivos sigue viéndose, ahora en bytes. 150 también separaría el par del trío, pero 160 deja margen si un apunte gana un salto de línea. 199 guardaría los tres y la corrida dejaría de expulsar. La marca de ausencia ocupa 0 bytes: no echa a una copia que sí tiene cuerpo, entra en el mismo LRU, y a los 10 segundos se va por su plazo. Sin ese plazo el mapa crecería con cada nombre ausente. A esta escala no hace falta un segundo contador.

**`siguiente` es una dirección, y `respaldo` la lee solo quien está pegado al origen.** `siguiente` vacía quiere decir que ese nodo lee su almacén: es el origen. En la corrida plana de F2-J13 cada borde pone al primario en `siguiente` y al respaldo en `respaldo`. En la corrida con jerarquía los tres bordes ponen a la intermedia en `siguiente` y dejan `respaldo` vacío. La intermedia escribe el par. La lista de avisos sigue estática: el origen avisa a quien tiene debajo, y la intermedia avisa a los bordes de su paquete. No hay descubrimiento. Ponerle el respaldo también al borde que está detrás de la intermedia le daría la segunda dirección que el caso 5 dejó fuera.

La transferencia de 1 GB o más no es una sexta cifra de la configuración. Es la corrida que demuestra que el cuerpo son bytes. Se hace cuando los nodos están en Docker, con un archivo que no es de texto. El cliente lo recibe entero. Si no cabe en el tope de esa corrida, no se guarda y no se expulsa lo que ya había. Si el tope se sube y cabe, el pedido siguiente es `hit`.

## Qué decisiones cambian y cuáles se quedan

Cambia la entrada del 10 de diciembre «Borde: hit, miss, TTL y cerrojo de la lista». Sale la frase que acepta dos `GET` del mismo nombre. Entra el colapso escrito a mano. La alternativa descartada deja de ser «juntar dos misses» y pasa a ser «usar la biblioteca `singleflight`», que sigue fuera. El cerrojo que no cubre la bajada se queda: es lo que permite el hit de otro archivo y, a la vez, la espera de los clientes de la misma clave en su propio canal.

Se queda el veto del 4 de diciembre a `singleflight`, al proxy y a una caché ya hecha.

F2-J15 se precisa, no se abre a lecturas repartidas. El respaldo sigue entrando solo cuando el primario no contesta. Se le añade la marca `primario_apartado` por un rato, para no pagar el plazo en cada pedido, y el regreso automático cuando el primario vuelve a contestar. Durante esa ausencia el respaldo acepta crear, reemplazar y borrar, y cada cambio queda en la bitácora. Al volver, un intento pide desde `aplicado_hasta` y aplica solo esas líneas antes de publicar. Si el cursor quedó atrás de lo que la bitácora guarda, se iguala con la tabla de nombres. Si el otro no contesta, atiende con lo que cargó. No hay sondas aparte ni un balanceador.

Entra la intermedia. Cada caché tiene una `siguiente`. Un paquete de bordes comparte la suya, y esa intermedia es quien habla hacia arriba. El nodo no sabe si `siguiente` es otra caché o el origen, y por eso el `GET` es el mismo, `304` incluido. Si `siguiente` calla, no hay un salto escondido al origen. A N=3 el paquete es uno. F2-J13 puede seguir con `siguiente` apuntando al origen.

Entra el azar del TTL al guardar y al renovar: un entero entre 0 y la décima parte del TTL, solo hacia adelante. No cambia el significado de «fresca».

`ocupado` no entra en el camino normal. Si se escribe, es un tope apagado por defecto, para poder correr F16 con un límite declarado.

Cambia `guardar` y `aviso`. El aviso deja la versión anotada aunque no haya copia. Una bajada que vuelve con una versión anterior a ese aviso no queda como `hit`. Un `404` deja una marca sin bytes, con plazo corto, y el aviso la borra. La decisión del 10 de diciembre deja de decir que el 404 no se recuerda.

El origen persiste la versión y el hash. El entero que ya viaja en `X-Version-Local` no se sustituye por el hash. Un reinicio no vuelve a numerar desde 1 si el archivo no cambió, y sube la versión si el hash del disco cambió mientras el proceso estaba caído. El primario y el respaldo cargan ese almacén y la bitácora a memoria al arrancar y, antes de publicar, piden las líneas desde `aplicado_hasta`.

La caché que atiende sigue en memoria. El volumen del `docker run` solo sirve para volver a llenarla después de un `docker stop`, y al cargar se reconcilia con `siguiente`. El `guarda` del primer fallo se queda para lo que cabe en los 160 bytes de `P20_CAPACIDAD`. Un cuerpo más grande se entrega y no se guarda. En Docker eso se prueba con un archivo de 1 GB o más. El cuerpo hacia el lector sigue entero. No hay admisión al segundo pedido y no hay `304` en ese tramo.

## Qué hay que cuidar al escribirlo

El colapso vive en `Pedir`, no en el manejador HTTP. Quien espera y quien baja pasan por la misma función, así que el `304`, el `404`, el `rechaza` y el `guarda` salen una vez. Si el lector que disparó la bajada cierra antes de tiempo, el `GET` al origen sigue hasta el final.

`TestHitNoEsperaLaBajadaDeOtro` tiene que seguir pasando: la espera de `apunte.txt` no puede tomar el cerrojo del mapa. `TestVariosBordesAlaVezCadaUnoElSuyo` tiene que seguir pasando: tres archivos distintos son tres respuestas. Hace falta una prueba nueva en la que varios clientes del mismo borde pidan el mismo nombre ausente y el origen vea un solo `GET`, con un `pedido_id` distinto en cada historial y una sola línea `pide_origen`. Otra, igual, con la copia ya vencida: un solo `GET` con `X-Version-Local`. Otra, con la intermedia viva: dos bordes del mismo paquete fallan el mismo nombre, la intermedia colapsa, y el origen ve un `GET`. El borde no tiene escrita la dirección del origen. Otra, con la intermedia caída: el borde anota el fallo de `siguiente` y el origen no ve el `GET`. Otra, de failover: el primario calla, el pedido llega al respaldo, y un segundo pedido dentro de la ventana no vuelve a esperar el plazo del primario. Pasada la ventana, un primario que ya contesta recibe el `GET` y el log dice `primario_de_vuelta`. Un `404` del primario no se prueba en el respaldo.

El `grep` por `pedido_id` de quien esperó tiene que mostrar su `miss`, su `espera_bajada` y su resultado, sin una segunda bajada.

Hace falta una prueba en la que el aviso llegue durante la bajada con una versión mayor que la que vuelve: el cliente recibe esos bytes y el pedido siguiente no es `hit` de esa versión. Otra, en la que un `404` repetido no llama al origen mientras la marca vive, y un `PUT` seguido de un `GET` sí llama. Otra, en la que el origen se reinicia con el mismo archivo y un borde con esa versión recibe `304`, y con el archivo cambiado en disco no lo recibe.

Otra, con el primario apagado y el respaldo sirviendo: se crea un archivo, se modifica otro y se borra un tercero, y un cuarto no se toca. Al levantar el primario, la bitácora devuelve tres líneas, el cuarto no viaja, los dos almacenes coinciden y un `GET` al primario no devuelve el borrado ni la versión vieja. Repetir el mismo `seq` no duplica el archivo. La simétrica apaga el respaldo, cambia los tres en el primario y, al volver el respaldo, pide esa cola. Otra, de arranque: el proceso carga el volumen a memoria, `siguiente` tiene una versión mayor o un borrado, y esa copia no sale como `hit`. Otra, de capacidad: con un tope chico, el cuerpo que no cabe se entrega con `no_guarda causa=no_cabe` y no expulsa; el que sí cabe expulsa por bytes. En Docker, un archivo de 1 GB o más llega entero al cliente. Si no cabe, la caché no se vacía para intentarlo. Si el tope de esa corrida lo admite, el segundo pedido es `hit`.

## Orden

Antes del congelado del 23 el orden es este. Cada paso se puede correr solo.

1. Colapsar en el borde los tres motivos de salida (no está, invalidada, expirada), con el log `espera_bajada`. La bajada sigue aunque se vaya quien la pidió.
2. Al guardar, no dejar fresca una versión anterior a un aviso llegado durante la bajada. Recordar el aviso aunque no haya copia. Un `404` deja marca sin bytes, con plazo corto, y el aviso la borra.
3. El azar del TTL.
4. F2-R06, `STALE_LIMIT`, sobre esa única bajada.
5. La intermedia: `siguiente` en la configuración, un paquete de bordes, el mismo `GET` en cada salto. Si `siguiente` calla, no hay salto al origen.
6. El respaldo de F2-J15: un intento por destino, la marca que aparta al primario un rato, publicar en el respaldo solo durante la ausencia, la bitácora con `aplicado_hasta` (alta, reemplazo y borrado), la tabla de nombres solo si el cursor se cayó del diario, y F11 escrito para la ventana en que la copia no llegó.
7. Persistir la versión y el hash, y el volumen que vuelve a llenar la memoria al arrancar, en la caché y en los dos orígenes, con la reconciliación del caso 12.
8. El tope de `P20_CAPACIDAD` en bytes, y `no_guarda causa=no_cabe` cuando el cuerpo no entra.

`ocupado` queda detrás de estos ocho, y solo si la campaña de F16 necesita un tope que el sistema declare. Quedan fuera de esta entrega `stale-while-revalidate`, las lecturas repartidas entre dos orígenes vivos, la admisión al segundo pedido y el `304` hacia el lector.
