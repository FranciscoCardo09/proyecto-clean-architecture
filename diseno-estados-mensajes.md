# Diseno conceptual: Sistema de estados de mensajes con lectura progresiva

Documento de diseno general. Describe como deberia funcionar un sistema de estados de mensajes en un chat 1 a 1, independiente de tecnologia o proyecto especifico.

---

## 1. Los cuatro estados de un mensaje

Un mensaje en un chat 1 a 1 pasa por cuatro estados. Siempre avanzan en orden y nunca retroceden.

### ENVIANDO (pending)

- El mensaje fue creado en el dispositivo del emisor pero todavia no llego al servidor.
- Es un estado puramente local. El servidor no sabe que existe.
- Se muestra visualmente con el emoji de reloj (u otro indicador equivalente de envio en curso).
- Se muestra de inmediato (sin esperar segundos). No hay demora artificial para mostrarlo.
- Si la confirmacion llega muy rapido, se sostiene un minimo breve de estabilidad para evitar parpadeo visual.
- Duracion minima recomendada de visibilidad del reloj: 120-250 ms.
- El backend no participa en este estado.

### ENVIADO (sent)

- El servidor recibio y almaceno el mensaje.
- El servidor le confirma al emisor que lo tiene.
- Se muestra como un tick gris.
- Se produce cuando el mensaje se persiste exitosamente y se envia una confirmacion al emisor.

### RECIBIDO (delivered)

- El mensaje llego al dispositivo del receptor.
- No significa que lo leyo; solo que su dispositivo lo descargo.
- Se muestra como doble tick gris.
- El servidor se entera cuando el cliente del receptor envia un acuse de recibo (delivery ACK).

### LEIDO (read)

- El receptor vio el mensaje en pantalla.
- Se muestra como doble tick azul.
- El servidor se entera cuando el cliente del receptor envia un acuse de lectura (read ACK).

### Regla fundamental: los estados solo avanzan

Si un mensaje ya esta en "leido", nunca puede volver a "recibido" o "enviado". En condiciones de red inestable, los acuses pueden llegar desordenados. El sistema debe ignorar cualquier actualizacion que intente retroceder el estado.

---

## 2. Flujo general de confirmaciones

1. El emisor crea el mensaje localmente (estado: enviando).
2. El mensaje llega al servidor. El servidor lo guarda y confirma al emisor (estado: enviado).
3. El servidor entrega el mensaje al receptor. El receptor confirma recepcion (delivery ACK). El servidor notifica al emisor (estado: recibido).
4. El receptor ve el mensaje en pantalla. El receptor avisa al servidor (read ACK). El servidor notifica al emisor (estado: leido).

Cada transicion requiere una confirmacion explicita. Ningun estado se asume automaticamente.

### Orden de chats

El orden de la lista de conversaciones se define por actividad reciente confirmada por servidor, no por reloj del cliente.

- La conversacion con evento mas reciente confirmado aparece arriba.
- Si dos conversaciones tienen actividad simultanea, el desempate usa orden estable del sistema.
- Cambios locales no confirmados no deben reordenar de forma definitiva la lista.

---

## 3. Cursor de lectura

### Concepto

En lugar de marcar cada mensaje individualmente como "leido", se usa un cursor de lectura: un unico valor por usuario por conversacion que indica "lei todo hasta este mensaje".

Si el cursor de un usuario dice "mensaje 50", todos los mensajes del 1 al 50 se consideran leidos. Solo hay que guardar y actualizar un unico dato.

### Por que un cursor y no marcas individuales

- Con marcas individuales, si llegan 60 mensajes nuevos, habria que crear 60 registros de lectura. Con el cursor, se actualiza un solo valor.
- El cursor escala de forma constante: siempre es una sola escritura, sin importar cuantos mensajes se lean.
- Los mensajes de chat se leen secuencialmente (nadie lee el mensaje 5 y salta al 47), asi que un cursor lineal refleja el comportamiento real.

### Requisito

Los mensajes necesitan un identificador ordenable. Si se usan IDs aleatorios (como UUID v4), no se puede decir "todo lo anterior a este ID". Se necesita un numero de secuencia por conversacion o identificadores con orden temporal (ULID, UUID v7).

---

## 4. Lectura progresiva

### Que es

El usuario abre el chat y solo se marcan como leidos los mensajes que realmente aparecen en pantalla. A medida que hace scroll, se van marcando mas. Si cierra el chat habiendo visto solo 50 de 60 mensajes, al volver se le muestran los 10 restantes como no leidos.

### Como funciona

1. El usuario abre un chat con mensajes no leidos.
2. El sistema posiciona la vista en el primer mensaje no leido (usando el cursor actual).
3. Los mensajes que caben en pantalla se consideran vistos.
4. A medida que el usuario scrollea hacia abajo, mas mensajes se vuelven visibles.
5. El cliente rastrea cual es el mensaje visible mas reciente (el de mayor secuencia que paso por el viewport).
6. Periodicamente (con debounce), el cliente envia una actualizacion al servidor: "lei hasta el mensaje N".
7. El servidor actualiza el cursor. Solo lo acepta si N es mayor al cursor actual (los estados no retroceden).

### Debounce

Si el usuario scrollea por 60 mensajes, no se envian 60 actualizaciones. El cliente espera 800ms despues del ultimo mensaje visible antes de enviar una sola actualizacion con el numero de secuencia mas alto que fue visible. Si durante ese intervalo aparecen mas mensajes, se reinicia la espera.

### El cursor siempre avanza al punto mas bajo

Si el usuario scrollea hasta el mensaje 50, vuelve al mensaje 30, y cierra el chat, el cursor queda en 50 (el punto mas lejano que alcanzo). El cliente debe rastrear el "high water mark" (la marca mas alta de lectura), no la posicion actual del scroll.

### Reapertura del chat

Cuando el usuario vuelve a abrir el chat:

1. El sistema consulta el cursor actual del usuario para esa conversacion.
2. Posiciona la vista a partir del primer mensaje despues del cursor.
3. Los mensajes posteriores al cursor estan pendientes de lectura.
4. El ciclo de lectura progresiva continua desde ese punto.

---

## 5. Derivacion del estado a partir del cursor

En un chat 1 a 1, el estado visible de cada mensaje se puede derivar sin guardar estado explicito en cada mensaje:

- Si el numero de secuencia del mensaje es menor o igual al cursor de lectura del receptor: **leido**.
- Si el mensaje fue entregado al dispositivo del receptor (delivery ACK recibido) pero su secuencia es mayor al cursor: **recibido**.
- Si el mensaje fue guardado por el servidor pero no se ha confirmado entrega: **enviado**.
- Si el mensaje no llego al servidor aun: **enviando** (estado local del cliente).

Esto elimina la necesidad de guardar un campo "status" en cada mensaje. El estado se calcula en tiempo de consulta.

---

## 6. Acuses de recibo (ACKs)

### Delivery ACK (acuse de recepcion)

- Lo envia el cliente del receptor cuando descarga mensajes nuevos del servidor.
- No requiere que el usuario abra el chat. Solo significa que su dispositivo recibio los datos.
- Se puede enviar en lote: "recibi todo hasta la secuencia N".

### Read ACK (acuse de lectura)

- Lo envia el cliente del receptor cuando mensajes aparecen en el viewport.
- Es el mecanismo que actualiza el cursor de lectura.
- Se envia con debounce para agrupar multiples mensajes vistos en una sola actualizacion.
- Solo se envia cuando la app esta en primer plano y el chat esta activo.

### Reglas de los ACKs

- Son idempotentes: enviar el mismo ACK dos veces no tiene efecto.
- Solo avanzan: un ACK con secuencia 45 se ignora si el cursor ya esta en 50.
- No se envian desde background: recibir una notificacion push no cuenta como "leido" ni como "recibido" si la app no procesa el mensaje.

---

## 7. Casos de uso

### Caso 1: Emisor envia, receptor esta online

1. El emisor envia. El servidor guarda y confirma (enviado).
2. El servidor entrega al receptor. El receptor confirma recepcion (recibido).
3. El receptor tiene el chat abierto y ve el mensaje (leido).

### Caso 2: Emisor envia, receptor esta offline

1. El emisor envia. El servidor guarda y confirma (enviado).
2. El mensaje queda almacenado esperando.
3. El receptor se conecta. Sincroniza y recibe mensajes pendientes. Confirma recepcion (recibido).
4. El receptor abre el chat. Ve los mensajes. Actualiza cursor (leido).

### Caso 3: Emisor esta offline al enviar

1. El emisor escribe sin conexion. El mensaje se guarda localmente (enviando).
2. El mensaje conserva hora de creacion del usuario para presentacion visual.
3. Al reconectar, el mensaje se envia con un ID unico generado en el cliente.
4. El servidor verifica si ya existe ese ID (idempotencia). Si no existe, lo guarda y le asigna orden de entrega del sistema.
5. El emisor recibe confirmacion (enviado). El flujo continua normalmente.

Reglas adicionales para este caso:

- Se manejan dos tiempos: hora de creacion (display) y orden de entrega confirmada (logica del sistema).
- Si el usuario tiene mas de un dispositivo, el orden final lo determina el servidor al confirmar entrega.
- Se guardan metadatos de origen del envio para auditoria (por ejemplo, IP y huella de cliente/sesion).

### Caso 4: Lectura progresiva con 60 mensajes pendientes

1. El receptor abre el chat. El cursor estaba en el mensaje 0.
2. En pantalla caben 20 mensajes. Se muestran los mensajes 1 al 20.
3. El cliente envia read ACK: "lei hasta 20". El cursor se actualiza a 20.
4. El receptor scrollea hasta el mensaje 50 y cierra el chat.
5. El cliente envia read ACK: "lei hasta 50". El cursor se actualiza a 50.
6. El receptor vuelve a abrir el chat. El sistema posiciona la vista en el mensaje 51.
7. Los mensajes 51 al 60 aparecen como no leidos. El emisor ve ticks azules solo hasta el 50.

### Caso 5: Scroll rapido

1. El receptor abre el chat con 100 mensajes pendientes.
2. Scrollea rapido de arriba a abajo en 2 segundos.
3. Gracias al debounce, el cliente envia un solo read ACK con el mensaje mas alto visible (por ejemplo, 100).
4. El cursor se actualiza a 100. Todos los mensajes quedan como leidos.

---

## 8. Edge cases y consideraciones

### Mensaje parcialmente visible

Si un mensaje largo aparece cortado en pantalla (solo se ve la primera linea), no se considera visto. Para contar como leido debe cumplir visibilidad suficiente segun el criterio funcional definido por producto.

### App en segundo plano

Si el usuario tiene el chat abierto pero cambia a otra app, se dejan de enviar read ACKs. Solo se actualizan cuando la app esta en primer plano y el chat esta activo.

### Usuario con scroll arriba (no viendo lo ultimo)

Si el usuario esta leyendo historial y no esta en el final del chat:

- No se marcan como leidos los mensajes nuevos que llegan fuera del area visible.
- No se fuerza auto-scroll al final (se preserva contexto de lectura).
- El sistema puede mostrar indicador de nuevos mensajes pendientes hasta que el usuario baje.

### Mensajes borrados antes de ser leidos

No se permite borrar mensajes como operacion de usuario final. El historial se mantiene inmutable.

Si se necesita desestimar contenido, se usa una marca visible de desestimado/tachado sin eliminar el registro ni romper el orden de la conversacion.

### Relojes desincronizados

La hora del usuario se usa solo para experiencia visual y contexto humano de "cuando lo escribi".

La hora/orden del servidor se usa para:

- ordenar conversacion,
- derivar estados,
- consolidar eventos entre multiples dispositivos,
- auditar de forma confiable.

Ante desincronizacion de relojes cliente, prevalece siempre la referencia temporal del sistema.

### Idempotencia en reintentos

Cada mensaje lleva un ID unico generado por el cliente antes del envio. Si el cliente reintenta porque no recibio confirmacion, el servidor detecta el duplicado por ese ID y devuelve confirmacion sin guardarlo de nuevo.

### Privacidad del visto

Los usuarios pueden desactivar los avisos de lectura. La regla estandar es de reciprocidad: si desactivas tus vistos, no envias read ACKs y tampoco ves los vistos de los demas. El delivery ACK se sigue enviando (los ticks grises no se desactivan). La configuracion de privacidad se guarda en el servidor.

---

## 9. Canal de comunicacion

Los cambios de estado necesitan llegar en tiempo real. Las opciones, de mejor a peor:

- **WebSockets:** Conexion bidireccional persistente. Los updates llegan instantaneamente. Es el estandar para chat porque la conexion ya existe para los mensajes.
- **Server-Sent Events (SSE):** Solo servidor a cliente. El cliente recibe notificaciones, pero para enviar usa HTTP aparte. Mas simple pero no ideal para chat bidireccional.
- **Long polling:** El cliente pregunta "hay algo nuevo?" y el servidor mantiene la conexion abierta hasta que haya algo. Funciona como fallback.
- **Short polling:** El cliente pregunta cada N segundos. Ineficiente, solo para sistemas de prueba.

La lectura progresiva se beneficia especialmente de WebSockets porque genera actualizaciones frecuentes del cursor que serian costosas por HTTP.

### Por que bidireccional

El canal bidireccional permite que el servidor empuje eventos en tiempo real y que el cliente envie confirmaciones asincronas sin bloquear la experiencia.

### Que envia el cliente de forma async al servidor

- envio de mensajes,
- delivery ACK,
- read ACK,
- sincronizacion de estado al reconectar,
- eventos operativos de presencia/actividad cuando correspondan.

Este esquema evita polling frecuente y reduce latencia de confirmaciones.

---

## 10. Resumen del modelo

| Concepto | Descripcion |
|---|---|
| Estados | pending, sent, delivered, read (solo avanzan) |
| Cursor de lectura | Un valor por usuario por conversacion: "lei hasta N" |
| Lectura progresiva | El cursor se actualiza segun lo que el usuario ve en pantalla |
| Debounce | Las actualizaciones del cursor se agrupan para reducir trafico |
| Derivacion de estado | Se calcula comparando secuencia del mensaje contra el cursor |
| Delivery ACK | "Mi dispositivo recibio hasta la secuencia N" |
| Read ACK | "Vi en pantalla hasta la secuencia N" |
| Idempotencia | Los ACKs duplicados se ignoran, el cursor solo avanza |
| Reapertura | Al reabrir, se posiciona en el primer mensaje despues del cursor |
| Conversaciones grupales | Mismos cursores y secuencias, pero el estado se deriva del minimo entre todos los miembros |
| Respuestas (replies) | Un mensaje puede referenciar a otro mediante reply_to_id |
| Reacciones | Mapa de emoji a lista de usuarios por mensaje, con toggle |
| Reenvio | Mensaje nuevo con texto original y etiqueta "reenviado" |
| Mensajes fijados | Cualquier mensaje se puede fijar/desfijar con notificacion en tiempo real |
| Edicion de mensajes | El emisor puede editar dentro de una ventana de tiempo, con control server-side |
| Agrupacion visual | Mensajes consecutivos del mismo emisor comparten nombre y avatar solo en el primero |

---

## 11. Conversaciones grupales

### Concepto

El sistema no se limita a chats 1 a 1. Una conversacion grupal tiene un nombre, un creador, y multiples miembros. Se pueden agregar y quitar miembros en cualquier momento.

### Mensajes y secuencias

Los mensajes en un grupo usan el mismo sistema de numeracion por secuencia que los chats individuales. Cada mensaje recibe un numero de secuencia incremental dentro de la conversacion, independientemente de quien lo envie.

### Cursores en grupo

Cada miembro mantiene su propio cursor de lectura para la conversacion grupal. Si el grupo tiene 5 miembros, existen 5 cursores independientes.

### Derivacion de estado en grupos

La diferencia principal con el chat 1 a 1 es que el estado de un mensaje depende de todos los demas miembros:

- **Leido:** el mensaje se considera leido cuando TODOS los otros miembros tienen su cursor de lectura en una posicion igual o mayor a la secuencia del mensaje. Si un solo miembro no lo leyo, el mensaje no esta completamente "leido".
- **Recibido:** el mensaje se considera recibido cuando TODOS los otros miembros confirmaron delivery (delivery ACK). Si falta un miembro, el estado no avanza.
- **Enviado:** el servidor lo tiene, pero al menos un miembro no confirmo recepcion.

En la practica, esto significa que el estado visible para el emisor refleja el miembro mas atrasado.

### Conteo de no leidos

En un grupo, el conteo de mensajes no leidos para un usuario solo cuenta los mensajes enviados por OTROS usuarios. Los mensajes propios no incrementan el contador, porque el emisor ya sabe que los envio.

### Avatares de lectura en grupo

En un chat 1 a 1, se muestra un solo mini-avatar del receptor debajo del ultimo mensaje que leyo. En un grupo, se muestran multiples mini-avatares: uno por cada miembro que leyo hasta ese punto. Esto permite ver de un vistazo quien esta al dia y quien no.

---

## 12. Respuestas (replies)

### Concepto

Un mensaje puede ser una respuesta a otro mensaje anterior en la misma conversacion. La respuesta es un mensaje normal (con su propia secuencia, timestamp, autor) que ademas almacena una referencia al mensaje original.

### Referencia

El campo `reply_to_id` contiene el identificador del mensaje al que se responde. Si el campo esta vacio, el mensaje no es una respuesta.

### Visualizacion

Al mostrar una respuesta, se incluye una cita del mensaje original: el nombre del autor original y un fragmento del texto. Esto permite entender el contexto sin tener que buscar el mensaje original en la conversacion.

### Interaccion con el resto del sistema

Las respuestas no cambian nada del sistema de estados, cursores o secuencias. Son mensajes regulares con un campo extra. El cursor los trata igual que cualquier otro mensaje.

---

## 13. Reacciones (reactions)

### Concepto

Los usuarios pueden reaccionar a cualquier mensaje con emojis. Las reacciones son una forma ligera de responder sin generar un mensaje nuevo.

### Estructura

Cada mensaje almacena sus reacciones como un mapa: la clave es el emoji y el valor es la lista de IDs de usuarios que reaccionaron con ese emoji. Por ejemplo: `{ "👍": ["user1", "user2"], "❤️": ["user3"] }`.

### Toggle

La reaccion funciona como un toggle. Si un usuario ya reacciono con un emoji y vuelve a hacer click en ese mismo emoji, se elimina su reaccion. Si no habia reaccionado, se agrega.

### Visualizacion

Las reacciones se muestran como pastillas (pills) debajo del mensaje. Cada pastilla muestra el emoji y el conteo de usuarios que lo usaron. Si el usuario actual esta entre los que reaccionaron, la pastilla se resalta visualmente.

### Interaccion con el resto del sistema

Las reacciones no afectan la secuencia de mensajes, los cursores ni los estados. Son un dato adicional del mensaje que no participa en la logica de lectura progresiva.

---

## 14. Reenvio de mensajes (forwarding)

### Concepto

Un usuario puede reenviar un mensaje de una conversacion a otra. El reenvio no mueve el mensaje original; crea un mensaje nuevo en la conversacion destino.

### Como funciona

1. El usuario selecciona un mensaje y elige la conversacion destino.
2. Se crea un mensaje nuevo en la conversacion destino con el mismo contenido textual.
3. El mensaje nuevo se marca con un indicador de "reenviado".
4. El mensaje recibe su propio numero de secuencia en la conversacion destino.

### Simplicidad

El mensaje reenviado no conserva informacion del emisor original. Solo contiene el texto y la etiqueta "Reenviado". Esto simplifica el modelo y evita problemas de privacidad (no se revela quien escribio el mensaje original).

### Interaccion con el resto del sistema

Un mensaje reenviado es un mensaje regular con una marca extra. Participa normalmente en el sistema de secuencias, cursores y estados.

---

## 15. Mensajes fijados (pinning)

### Concepto

Cualquier mensaje de una conversacion puede ser fijado para que sea facil de encontrar despues. Los mensajes fijados forman una lista separada, accesible en cualquier momento, sin tener que buscar en el historial del chat.

### Fijar y desfijar

Cualquier participante de la conversacion puede fijar o desfijar un mensaje. Hay un limite de 20 mensajes fijados por conversacion. Al fijar se puede elegir la duracion: 12 horas, 24 horas, 7 dias, 30 dias o permanente (por defecto).

### Notificacion en tiempo real

Cuando un usuario fija o desfija un mensaje, todos los demas participantes de la conversacion reciben una notificacion en tiempo real. Esto permite que la lista de mensajes fijados se mantenga sincronizada entre todos los clientes sin necesidad de polling.

### Interaccion con el resto del sistema

Fijar un mensaje no cambia su posicion en la secuencia, su estado ni su contenido. Es un metadato a nivel de conversacion, no del mensaje en si.

---

## 16. Edicion de mensajes

### Concepto

El emisor de un mensaje puede editar su contenido textual despues de haberlo enviado, pero solo dentro de una ventana de tiempo limitada.

### Ventana de edicion

El mensaje se puede editar durante los primeros 10 minutos despues de su envio. Pasado ese tiempo, el mensaje queda permanente. Esta restriccion se valida en el servidor; el cliente puede verificarla tambien para mejorar la experiencia, pero la autoridad es el servidor.

### Restricciones

- Solo el emisor puede editar su propio mensaje.
- Un mensaje eliminado (borrado logico / tombstone) no se puede editar.
- La edicion reemplaza el texto visible, pero el texto original queda guardado en el historial.

### Historial visible de edicion

Cuando un mensaje es editado, la burbuja muestra ambos textos completos de forma permanente:

- Bloque superior: **Anterior** (texto original completo).
- Bloque inferior: **Edicion** (texto nuevo completo).

Esto garantiza que ningun participante pueda alegar que el contenido fue cambiado sin evidencia. En el contexto de una plataforma financiera, la trazabilidad del contenido es un requisito, no una opcion.

Ejemplo:
- Anterior: `confirmo el pago de $500`
- Edicion: `confirmo el pago de $5000`

### Indicador visual

El bloque de anterior/edicion es el indicador en si. No se agrega una etiqueta adicional de "Editado" ya que el historial visible hace explicita la modificacion.

### Interaccion con el resto del sistema

La edicion no cambia la secuencia del mensaje, su posicion en la conversacion ni el estado de lectura. Los cursores no se ven afectados. Si un receptor ya leyo el mensaje antes de la edicion, su cursor no retrocede; simplemente vera el contenido actualizado la proxima vez que lo consulte.

---

## 17. Agrupacion visual de mensajes consecutivos

### Concepto

Cuando varios mensajes consecutivos provienen del mismo emisor, se agrupan visualmente. El nombre y el avatar del emisor solo se muestran en el primer mensaje del grupo. Los mensajes siguientes aparecen sin nombre ni avatar, reduciendo el ruido visual.

### Regla de agrupacion

Dos mensajes consecutivos pertenecen al mismo grupo visual si:

1. Tienen el mismo emisor.
2. No hay un mensaje de otro usuario entre ellos.

Si un mensaje de otro usuario interrumpe la secuencia, el siguiente mensaje del emisor original inicia un grupo nuevo.

### Resultado visual

El efecto es similar al de WhatsApp o Telegram: una serie de mensajes del mismo usuario se ve como un bloque continuo con un solo encabezado. Esto hace que las conversaciones con intercambios rapidos sean mas faciles de leer.

### Interaccion con el resto del sistema

La agrupacion es puramente visual. No afecta secuencias, cursores, estados ni ningun dato almacenado. Se calcula al momento de renderizar en el cliente.


### CONSIDERACIONES (notas originales de diseño — ya integradas en documentación)

- Relojito, no mostrar un tick de una, sino mostrar el relojito un rato chiquito
- Punto 5, menos front, mas back
- Caso 7.3, que hora le pongo, si esta offline hora dispositivo, si tiene desfasada la hora mostrar cartel de que tiene la hora desfasada
- Guardar la IP de donde vino el mensaje por temas legales, de seguridad porque se va a mover plata
- No editar, ni borrar mensaje. En todo caso que el editar mensaje muestre de alguna manera el mensaje anterior completo y el nuevo, cosa de que en un futuro no me puedan cagar
- Si hay un mensaje parcialmente mostrado, es no leido
- Si estoy en otra pestaña y cuando me llega un mensaje no me lo marque como leido
- Todos listados, entras a la plataforma y podes elegir si mostrarte o no
- Test de un coverage del 100%
- No acumular deudas tecnologicas
- MQTT mosquito en C