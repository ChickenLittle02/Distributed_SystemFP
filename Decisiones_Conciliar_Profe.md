# Decisiones de arquitectura y de particiones

9 de diciembre de 2026. Rubén Martínez Rojas (C411) y Samy R. Sosa Justiz (C412). Tema P20.

Profesor: le escribimos este texto para que revise si las decisiones de la entrega final son válidas. No es el código terminado. Es lo que pensamos dejar armado y por qué. Si alguna no le sirve, la cambiamos antes de seguir.

La entrega final es el sistema sin Ray, en Go, con los procesos separados. La fase 1 ya mostró varias de estas reglas, pero el corte era una bandera dentro del programa: el borde decidía no llamar. Para la entrega el corte tiene que ser de comunicación, con los dos programas encendidos. El capítulo 10 dice que matar un proceso no alcanza para hablar de una partición.

Los registros del día a día siguen en otros archivos. Este no los reemplaza. La fase 1 está en `docs/decisiones.md`. Lo que ya se decidió del código nativo está en `docs/fase2/decisiones.md`.

## Qué sistema vamos a entregar

Hay un origen, varios bordes y varios clientes. La cantidad de bordes y de clientes sale de la configuración. En la prueba de la entrega usamos 3 bordes y 4 clientes. El código no deja escrito que la red sea siempre de dos bordes y un cliente.

El origen es el único que guarda la versión que manda. Quien publica habla solo con él: crear o reemplazar un archivo, o borrarlo. El borde no acepta esas dos operaciones. Si alguien se las manda al borde, el borde las rechaza y el archivo no cambia.

Cada borde guarda copias en su memoria. Una copia tiene el nombre del archivo, la versión, la hora en que se guardó y si fue marcada como no válida. Mientras está fresca, el borde la entrega y no pregunta. En la fase 1 ese tiempo fresco es 30 segundos. Pensamos dejar el mismo número en la entrega, salvo que usted nos diga otra cosa. Cuando se acaba, la copia pasa a vieja.

Si el borde no tiene una copia que pueda entregar, le pide el archivo al origen. Si tiene una copia vieja, le manda el número de versión que guarda. Si el origen dice que es la misma, no manda el archivo otra vez y el borde la vuelve a marcar como fresca. Si el origen tiene otra, manda el archivo nuevo.

El lector no elige el borde a mano. Pide el nombre `cdn.ejemplo.com`. Un DNS mira desde qué red llega la pregunta y contesta una sola dirección, la de un borde de esa red. Si ese borde no responde, la siguiente respuesta da la dirección de otro borde que sí esté vivo. El DNS no mueve el archivo. El navegador habla con la dirección que le dieron. Para la prueba automática, el cliente sí puede llevar el orden de los bordes y, si uno no sirve el archivo, probar el siguiente. Esa elección la hace nuestro código. No la hace una redirección ni el sistema solo.

Los programas no comparten memoria. Se hablan por HTTP, sin cifrado. Cada llamada se intenta una sola vez y con un tiempo de espera. Si la conexión ni siquiera se abre, lo anotamos como nodo caído. Si se abre y se acaba el tiempo, lo anotamos como tiempo agotado. Para la regla de la copia vieja las dos quieren decir lo mismo: el otro no contestó. No hay un segundo intento escondido en la biblioteca.

La lista de bordes está escrita en la configuración. No se descubre sola. Nos alcanza porque la red de la entrega es pequeña y la armamos nosotros. Lo dejamos justificado así.

Si el borde se llena, saca la copia menos usada últimamente. Una copia vieja o marcada ocupa sitio igual que una fresca. Si un borde se reinicia, la memoria queda vacía y el primer pedido de cada archivo vuelve a bajarlo del origen.

Varios clientes pueden pedirle archivos al mismo borde a la vez, y varios bordes pueden pedirle archivos al origen a la vez. Cada uno tiene que recibir el archivo que pidió. Cómo se evita que dos pedidos se mezclen todavía no está cerrado: o se atiende de a uno y el siguiente espera, o entran juntos y se protege la lista de copias. Las dos formas tienen que cumplir lo mismo. Esa elección no cambia las reglas de la partición.

Durante un corte, el que manda sigue siendo el origen. El borde solo puede seguir entregando lecturas con la copia que ya tiene, y solo dentro de las reglas de abajo. No se vuelve un segundo origen. No guardamos publicaciones en el borde para mandarlas después. Así no aparecen dos archivos "nuevos" escritos en sitios que no se están viendo.

## La regla de la copia vieja

Está pedida en el enunciado del tema, en el objetivo central: hay que decir si se puede servir una copia vieja durante una partición y bajo qué límite deja de ser aceptable.

https://matcom.github.io/distributed-systems-2026/es/projects/p20-edge-cache/

La decisión prevista es esta.

El borde puede entregar la copia vieja solo si pasan las tres cosas: el origen no contesta, la copia sigue guardada y no fue marcada como no válida, y el tiempo que lleva vieja es menor o igual que el límite. Ese límite se llama `STALE_LIMIT`. En la fase 1 quedó en 60 segundos. El ejemplo del enunciado habla de 10 minutos. Elegimos 60 segundos para poder mostrar, en una corrida corta, una copia servida dentro del límite y otra rechazada por pasarse. Las pruebas pueden acortar el número con una variable, sin cambiar la regla. Si usted prefiere los 10 minutos del ejemplo como valor de la entrega, lo cambiamos. El tiempo es la única medida que el borde puede tomar solo: mientras no habla con el origen no puede saber cuántas versiones va atrasado.

Con 30 segundos de frescura y 60 de límite, una copia se puede entregar hasta 90 segundos después de guardada si el origen sigue en silencio. Los primeros 30 ni siquiera se nota el corte. Los otros 60 se entrega diciendo que está vieja. Después, ese borde rechaza.

Si la copia fue marcada como no válida, no se entrega aunque el origen calle y aunque esté dentro de los 60 segundos. El límite no la habilita.

Si el borde rechaza, no borra la copia por el silencio del origen. La guarda por si el camino vuelve, o hasta que haga falta el sitio para otra. Si más tarde el origen contesta que el archivo ya no existe, ahí sí se borra.

El historial deja una línea por paso, con el mismo identificador de pedido: si se entregó vieja, si se rechazó, cuántos segundos llevaba vieja y cuál era el límite.

## De dónde sale cada caso

Estos son los sitios de la asignatura que usamos. Al lado, qué frase nos obliga.

| Dónde | Qué pide |
| --- | --- |
| [P20, objetivo central y preguntas del diseño](https://matcom.github.io/distributed-systems-2026/es/projects/p20-edge-cache/) | Decir si la copia vieja se sirve durante una partición, hasta cuándo, y qué cambia cuando el camino vuelve. |
| [Metodología, decisiones de arquitectura, fila Partición](https://matcom.github.io/distributed-systems-2026/es/projects/methodology/) | Decir qué lado, si alguno, puede seguir tomando decisiones que mandan. |
| [Metodología, campaña mínima](https://matcom.github.io/distributed-systems-2026/es/projects/methodology/) | Incluir una partición y, después, la reparación. |
| [Metodología, línea base](https://matcom.github.io/distributed-systems-2026/es/projects/methodology/) | Una partición no obliga a que los dos lados acepten escrituras. Hay que dejar escrito el trato entre "estar al día" y "seguir contestando". |
| [Escenarios F5, F6 y F7, y el uso en el proyecto final](https://matcom.github.io/distributed-systems-2026/es/labs/scenarios/) | Los nombres estables. La fase 3 no pide los veintiún escenarios. Sí pide un equivalente de partición y de reparación. No hay que inventar piezas solo para poder usar un nombre. |
| [Capítulo 10, apartados 12, 13 y 14](https://matcom.github.io/distributed-systems-2026/es/generated/m07-failures/lesson/) | El corte separa programas que siguen vivos. Puede ser en un solo sentido. Matar el proceso es otro experimento. |
| [Capítulo 9, apartados 27 a 30](https://matcom.github.io/distributed-systems-2026/es/generated/m08-replication-consistency/lesson/) | El comportamiento durante el corte forma parte de lo que el sistema promete. La lectura y la escritura no tienen por qué prometer lo mismo. El apartado 30 dice que esto pesa en la evaluación. |

El trato que proponemos, en una frase: durante el corte se puede seguir leyendo una copia que el borde ya tenía, con tope de tiempo y con la excepción de la copia marcada. No se puede publicar si no se llega al origen. Cuando el camino vuelve, la copia se pone al día en el siguiente pedido. No prometemos que el lector vea siempre la última versión.

## Caso 1. La copia sigue fresca y el camino al origen está cortado

En el sitio: el enunciado de P20 dice que un borde puede seguir siendo alcanzable mientras queda desconectado del origen. El capítulo 9, apartado 30, dice que una operación puede seguir disponible y otra no.

Cómo se vería aquí: el cliente llega al borde. El borde tiene el archivo y todavía está en los 30 segundos. No llama al origen. El cliente recibe el archivo. En el historial queda un acierto. En el origen no queda línea de ese pedido.

Decisión: se entrega. El corte no se consulta porque, dentro de la frescura, el borde no necesita al origen. Publicar en ese mismo momento es otra operación: si quien publica no llega al origen, la publicación falla.

## Caso 2. La copia ya está vieja, dentro del límite, y el corte es en los dos sentidos

En el sitio: este es el caso del enunciado y el escenario F6. F6 está en la biblioteca de escenarios. Pide impedir la comunicación en los dos sentidos entre dos grupos, mientras los clientes llegan a uno o a los dos. La campaña mínima pide una partición.

https://matcom.github.io/distributed-systems-2026/es/labs/scenarios/

Cómo se vería aquí: el grupo uno es el borde. El grupo dos es el origen. Los clientes siguen llegando a ese borde. Los otros bordes siguen llegando al origen. El borde no puede bajar ni preguntar. El origen no puede avisarle a ese borde. El archivo en el origen puede haber cambiado (en el dibujo del enunciado el borde tiene la versión 4 y el origen ya va por la 5). El borde no se entera.

Decisión: si la copia no está marcada y lleva vieja como mucho 60 segundos, el borde la entrega y lo anota como copia vieja servida, con los segundos y el límite. El cliente recibe esa versión, no la del origen. Aceptamos ese atraso a cambio de seguir contestando. Es el trato del que habla la línea base de la metodología.

Este caso, con el origen cambiado durante el corte, es el que falta en la corrida de la fase 1. Allí el archivo no cambiaba: solo medimos la edad. En la entrega vamos a cambiar el archivo con el camino ya cortado, para que se vea la versión vieja servida y, al reparar, la versión nueva.

## Caso 3. La copia pasó el límite

En el sitio: el mismo objetivo de P20. Hay que decir bajo qué condición la copia vieja deja de ser aceptable.

Cómo se vería aquí: mismo corte que el caso 2, pero la copia lleva vieja más de 60 segundos. El borde intenta preguntar, no hay respuesta, y no entrega el archivo.

Decisión: ese borde rechaza. La causa queda escrita como límite superado. La copia sigue guardada. El cliente de prueba pasa al siguiente borde. Si ese otro ve al origen, baja la versión de ahora y el cliente la recibe por ahí. Si ningún borde puede entregar, el cliente recibe un rechazo y no un archivo a medias. El navegador que solo conoce la dirección que le dio el DNS no recorre la lista: si ese borde rechaza el archivo, el lector ve el rechazo. En la consulta siguiente, si el borde ni siquiera acepta la conexión, el DNS puede darle otra dirección. Rechazar por copia demasiado vieja no es lo mismo que borde apagado. El DNS cambia de borde cuando el borde no contesta, no cuando contesta que la copia ya no se puede usar.

## Caso 4. El aviso de que el archivo cambió sí llegó, y después se corta el origen

En el sitio: P20 dice que una invalidación puede retrasarse o perderse. Este caso es el otro lado: el aviso sí llegó.

Cómo se vería aquí: el origen cambió o borró el archivo, le avisó al borde y el borde marcó su copia. Después se corta el camino. Un cliente pide ese archivo. El borde no puede bajar la versión nueva.

Decisión: no se entrega. Aunque esté dentro de los 60 segundos. El borde ya sabe que esa copia no vale. Si el origen había borrado el archivo, tampoco se inventa un contenido. Al volver el camino, el siguiente pedido baja lo que haya ahora. Si ya no existe, la respuesta es que el archivo no está y el borde tira la copia.

## Caso 5. El aviso no llega porque el camino está cortado

En el sitio: la misma frase de P20 sobre la invalidación perdida, más el apartado 13 del capítulo 10: el fallo tiene que ser de comunicación, con los programas vivos.

Cómo se vería aquí: el borde tiene una copia buena. Se corta el camino en los dos sentidos. Después alguien publica una versión nueva en el origen. El origen recorre la lista de bordes para avisar. A ese borde no lo alcanza. En el historial del origen ese borde no aparece entre los avisados. El borde no escribe "aviso perdido" porque el mensaje no le llegó: simplemente no se entera. Sigue con la copia anterior.

Decisión: se usa la regla de la edad, los casos 1, 2 y 3. Dentro del límite el lector puede recibir el archivo viejo. Lo vamos a decir en el informe como un límite del sistema, no como un error que después tapamos. Cuando el camino vuelve, el caso 7 pone la copia al día. No vamos a hacer que los bordes se avisen entre ellos.

En la fase 1 también había una prueba en la que el mensaje sí llegaba y el borde lo ignoraba a propósito. Sirvió para ver el historial. En la entrega, el caso que cuenta es el de arriba: el mensaje no pasa. La línea de "aviso perdido" queda para cuando el origen intentó avisar y no pudo, anotada en el origen, no como un interruptor que tira el mensaje después de recibido.

## Caso 6. El corte es en un solo sentido

En el sitio: capítulo 10, apartado 14. Un lado puede enviar y la vuelta no llega, o al revés. El apartado dice que un latido que sale bien demuestra poco si el camino que de verdad usa el programa está cortado.

https://matcom.github.io/distributed-systems-2026/es/generated/m07-failures/lesson/

Cómo se vería aquí hay dos situaciones.

La primera: el borde no puede salir hacia el origen, pero el origen sí puede entrar al borde para avisar. El borde, cuando le toca revalidar, no obtiene respuesta y aplicaría la regla de la edad. Si en ese momento el aviso entra y marca la copia, pasa a mandar el caso 4: ya no se entrega.

La segunda: el borde sí manda la pregunta y la respuesta no vuelve. Se acaba el tiempo de espera. Para el borde es "el origen no contestó". No repite esa llamada.

Decisión: no armamos un canal extra para adivinar si la pregunta llegó. En este sistema el borde no modifica al origen: solo lee. La duda fuerte de "llegó pero no vi la respuesta" queda en quien publica. El `PUT` también es un solo intento. Si quien publica no recibe respuesta, no sabe si el archivo quedó guardado. Si lo manda otra vez, el origen lo guarda de nuevo y sube otra versión. No prometemos que repetir la publicación sea inocuo. Si a usted le parece que repetir el mismo `PUT` no debería subir otra versión, lo decimos y lo cambiamos. Hoy no está previsto un recuerdo de publicaciones ya hechas.

## Caso 7. El camino vuelve

En el sitio: el escenario F7, sanar y reconciliar, y la pregunta de P20 sobre qué cambia después de reparar la comunicación. F7 pide medir si el estado queda bien, no solo si el cable volvió. La lista de ejemplos de F7 (lista de miembros, reparación de un registro, transacciones) es de otros diseños. La metodología dice que no inventemos esas piezas si el problema no las usa.

https://matcom.github.io/distributed-systems-2026/es/labs/scenarios/

Cómo se vería aquí: se quita el corte. Los procesos no se reinician por eso. El borde no empuja solo el archivo nuevo. Espera al siguiente pedido.

Decisión: ese pedido, si la copia está vieja o marcada, pregunta al origen con la versión local. Si es la misma, no viaja el archivo, la copia vuelve a estar fresca y el cliente recibe un acierto. Si es otra, el borde guarda la nueva y el cliente la recibe como fallo de caché, porque no se pudo usar la que había. Si el borde se había reiniciado, no tiene copia y simplemente la baja. No hay una lista de operaciones que rehacer, porque durante el corte el borde no aceptó escrituras.

## Caso 8. Un borde queda del lado chico y los demás siguen viendo al origen

En el sitio: el escenario F5, partición minoritaria. Con tres nodos el corte es 1 frente a 2. Con cinco, 2 frente a 3. Pregunta qué lado puede seguir decidiendo, si el lado chico sigue respondiendo y qué pasa al sanar.

https://matcom.github.io/distributed-systems-2026/es/labs/scenarios/

Cómo se vería aquí: no tenemos tres copias del origen votando. El origen es uno solo. Leer F5 como "hay que partir los bordes en dos grupos que los dos escriban" nos obligaría a armar una arquitectura que este tema no usa. El capítulo 9, apartado 12 del capítulo 10, avisa el peligro: si los dos lados creen que ellos mandan, aparecen dos estados distintos. Nosotros evitamos eso no dejando que el borde mande.

Decisión: el equivalente que vamos a probar es este. Un borde queda sin camino al origen. Ese es el lado chico. El origen y los bordes que sí lo ven son el lado grande. El lado chico puede seguir contestando lecturas con lo que ya tiene, con los casos 1, 2 y 3. No publica y no cambia la versión que manda. El lado grande sigue entregando la versión del origen. Al sanar, el caso 7. Le pedimos que nos diga si este equivalente de F5 le sirve. Si lo que espera es un corte de otra forma, lo rehacemos. 

## Caso 9. El origen está apagado, no incomunicado

En el sitio: capítulo 10, apartado 13, y el escenario de caída de un proceso en la biblioteca. Matar el proceso y cortar el camino son experimentos distintos.

Cómo se vería aquí: se mata el programa del origen. Los bordes siguen vivos. Un borde con copia fresca la entrega igual. Uno con copia vieja, dentro del límite y sin marcar, también. Uno que ya recibió el aviso de invalidación no la entrega.

Decisión: la regla que ve el borde es la misma, porque desde allí "no contestó" no dice si el origen está muerto o incomunicado. Igual los corremos por separado. Cuando el origen vuelve a arrancar, el siguiente pedido del borde lo pone al día, como en el caso 7. Si el que se reinicia es el borde, no conserva las copias.

## Caso 10. Dos bordes no se ven entre sí

En el sitio: F6 permite cortar entre dos grupos. Aquí el grupo no tiene por qué ser "borde contra origen".

Cómo se vería aquí: el borde A no puede hablar con el borde B. Los dos sí pueden hablar con el origen y con sus clientes.

Decisión: no cambia el servicio. Los bordes no se piden archivos uno al otro. Cada uno baja del origen lo que le falta. No vamos a agregar ese camino. Si un cliente no llega a un borde, eso ya es el caso siguiente.

## Caso 11. El cliente no llega a un borde

En el sitio: la campaña mínima también pide la caída de un nodo de servicio, y P20 pide fallo de bordes y selección de fuente. No es el mismo corte que el del origen, pero se mezcla con él cuando el borde aislado además rechaza por el límite.

Cómo se vería aquí: el programa del borde puede estar vivo y hasta puede ver al origen, pero este cliente no le llega. O el borde está apagado.

Decisión: ese cliente no espera a ese borde más que el tiempo de espera. El cliente de prueba anota el fallo y prueba otro borde de la lista. El navegador no tiene la lista: el DNS, en la próxima consulta desde esa red, contesta otra dirección que sí responda. El archivo no viaja por el DNS. El cliente no llama al origen por su cuenta. Si el primer borde sí contesta, pero con un rechazo porque la copia está demasiado vieja o marcada, el cliente de prueba también prueba el siguiente. El navegador, en cambio, se queda con esa respuesta.

## Caso 12. Ningún borde llega al origen

En el sitio: es el mismo F6, con el grupo de los bordes de un lado y el origen del otro. Todos los clientes llegan a los bordes.

Cómo se vería aquí: cada borde solo puede usar lo que ya guardó. Uno puede tener la versión 4 y otro la 5, si el aviso le llegó solo a uno antes del corte, o si uno ya pasó el límite y el otro no.

Decisión: no intentamos que los bordes se pongan de acuerdo entre ellos. Cada uno aplica la regla con su copia. Dos clientes pueden recibir versiones distintas mientras dura el corte. Al volver el camino, cada borde se alinea con el origen en su siguiente pedido. El origen no recorre solo a los bordes al reparar: el aviso que no pudo salir durante el corte no se reintenta solo. La puesta al día entra cuando alguien pide el archivo. Si usted prefiere que, al volver el camino, el origen vuelva a mandar los avisos que fallaron, lo podemos agregar. Ahora no está previsto.

## Qué no vamos a hacer

No vamos a dejar que el borde acepte publicaciones durante el corte. No vamos a hacer que dos bordes escriban el mismo archivo y después mezclen las dos versiones. No vamos a tratar el silencio del origen como si el archivo se hubiera borrado. No vamos a decir que matar el origen demuestra el corte de red. No vamos a usar una caché ya hecha ni un proxy que elija el borde por nosotros.

## Qué ya está visto y qué falta

En la fase 1, con la bandera, ya se vio: acierto con la copia fresca durante el corte, copia vieja servida dentro del límite, rechazo al pasarse, copia marcada que no se sirve, y pregunta al origen cuando la bandera se quita. El archivo no cambiaba durante ese corte. El origen todavía podía avisar, porque la bandera solo tapaba la salida del borde.

En la entrega falta cortar la red de verdad, en los dos sentidos, cambiar el archivo mientras el borde no se entera, y repetir la reparación midiendo que la versión nueva queda guardada. También falta escribir estas decisiones en el diseño nativo y correrlas sobre ese código, no sobre Ray.

Si estas decisiones le parecen válidas, seguimos con ellas.  Y si considera que debemos agregar alguna otra o tener en cuenta algún otro caso por favor háganoslo saber!!