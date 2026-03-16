# Fase 3 — Números de Secuencia

## Objetivo

Cada mensaje en una conversación recibe un número de secuencia entero incremental (`seq_id`) asignado por el servidor en el momento de guardarlo. Este número es la fuente de verdad para el orden de los mensajes y la base del sistema de cursores de lectura y entrega. Sin `seq_id`, no es posible decir "leí hasta aquí" ni ordenar conversaciones por actividad real de servidor. Esta fase también define el criterio de ordenación de la lista de conversaciones: la más activa (mayor `seq_id` conocido) aparece primero.

## Estado: Completo (backend)

## Dependencias: Fase 2

---

## Comportamiento del sistema

### 1. Asignación de seq_id al guardar un mensaje

1. Cuando el repositorio guarda un mensaje, obtiene el mayor `seq_id` existente en esa conversación y asigna el siguiente entero.
2. El primer mensaje de una conversación recibe `seq_id = 1`.
3. La asignación ocurre dentro del mismo bloque de exclusión mutua (mutex o transacción) que el guardado, garantizando que dos mensajes concurrentes reciban valores distintos.
4. El constructor del mensaje no asigna `seq_id`; ese campo queda en 0 hasta que el repositorio lo persiste.
5. El repositorio devuelve el mensaje ya con su `seq_id` asignado.

### 2. Consulta de mensajes por secuencia

1. El cliente puede solicitar mensajes a partir de un `seq_id` dado: "dame todos los mensajes con `seq_id` mayor que N".
2. Con `after_seq = 0` se obtienen todos los mensajes de la conversación.
3. Los mensajes se devuelven ordenados por `seq_id` ascendente.
4. Si no hay mensajes con `seq_id > N`, se devuelve una lista vacía.

### 3. Consulta del último seq_id de una conversación

1. El servidor expone la posibilidad de consultar cuál es el `seq_id` más alto en una conversación.
2. Si la conversación no tiene mensajes, el resultado es 0 (no un error).

### 4. Orden de la lista de conversaciones

1. La lista de conversaciones se ordena por el `seq_id` más alto conocido de cada conversación, en orden descendente (la más reciente primero).
2. El criterio de orden es el último evento confirmado por el servidor, no el reloj local del cliente.
3. Dos clientes distintos con los mismos datos del servidor deben ver el mismo orden.

### 5. Comportamiento con mensajes soft-deleted

1. Cuando un mensaje se marca como eliminado (soft-delete), su `seq_id` original se conserva.
2. El contador de secuencias no se altera: el siguiente mensaje sigue desde donde estaba.
3. El hueco en la secuencia es intencional y esperado.

---

## Reglas de negocio

- Los `seq_id` son por conversación: dos conversaciones distintas tienen sus propios contadores independientes comenzando en 1.
- Los `seq_id` son monotónicamente crecientes y nunca se reutilizan, incluso si un mensaje es eliminado.
- El `seq_id` nunca retrocede; una vez asignado, es permanente.
- La asignación de `seq_id` es responsabilidad exclusiva del repositorio; el servicio y el handler no deben asignarlo.
- `GetLastSeq` en una conversación sin mensajes devuelve 0, no un error.
- Los mensajes eliminados (tombstones) conservan su `seq_id` original sin modificación.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Al abrir una conversación (click desde el sidebar), vaciar el contenedor del chat y llamar a `GET /conversations/{id}/messages?since_seq=0`.
- Controlar el envío de nuevos mensajes interceptando la tecla Enter o el click en el botón "*Send*" de la InputBar, disparando el evento a través de un `POST` al servidor y, al recibir éxito, sumar el mensaje al DOM. 
- En el estado (`app.js`), almacenar el número `seq_id` más alto recibido para usarlo más adelante.

**Uso de moléculas de UI:**
1. Al cargar los mensajes de la historia, o al postear uno nuevo, iterar los datos y ensamblar el string llamando a `createMessageBubble(msg, opts)` de `molecules/MessageBubble/MessageBubble.js`. 
   - Dependiendo si el sender es igual a `window.currentUser.id`, la burbuja se marca como "enviada" (verde) o "recibida" (blanca/gris).
2. Para dibujar fechas entre mensajes muy distantes en el tiempo, `app.js` analiza el `created_at`. Si el día cambia respecto al mensaje anterior, inyecta el átomo **`createDateSeparator(label)`**.
3. El Input del texto en sí es manejado utilizando la inicialización `initInputBar()` (de `molecules/InputBar/InputBar.js`) que configura listeners dentro del DOM recién insertado.

## Definition of Done

- [x] El primer mensaje de cualquier conversación recibe `seq_id = 1`.
- [x] Dos goroutines guardando mensajes concurrentemente en la misma conversación nunca producen `seq_id` duplicados.
- [x] `GetAfterSeq(convId, 0, 100)` devuelve todos los mensajes ordenados por `seq_id` ascendente.
- [x] `GetLastSeq` en una conversación vacía devuelve 0, no error.
- [ ] El `seq_id` de un mensaje soft-deleted no cambia después de la eliminación. _(pendiente: soft-delete se introduce en Fase 14)_
- [x] Los contadores de secuencia son independientes por conversación.
- [x] Tests de concurrencia para la asignación atómica de `seq_id` pasan sin fallos.

## Archivos modificados (backend)

```
domain/entities/message.go                     Campo SeqID uint64 (asignado por el repo, 0 desde constructor)
domain/entities/message_test.go                +TestNewMessage_SeqIDZero
domain/repository/message_repository.go        Save → (Message, error); +FindByConversationIDAfterSeq; +GetLastSeq
app/usecases/send_message.go                   Propaga el mensaje con SeqID asignado devuelto por Save
app/usecases/send_message_test.go              Verifica SeqID=1 en happy path
app/usecases/list_messages.go                  Firma: Execute(..., afterSeq uint64, limit int); usa FindByConversationIDAfterSeq
app/usecases/list_messages_test.go             +TestListMessages_AfterSeq, +TestListMessages_WithLimit
app/usecases/list_conversations.go             Nueva dep msgRepo; ordena por GetLastSeq desc
app/usecases/list_conversations_test.go        +TestListConversations_OrderedByActivity
client/repository/memory/message_repository.go lastSeq map[string]uint64; asignación atómica en Save; 2 métodos nuevos
client/repository/memory/message_repository_test.go +8 tests: SeqID, independencia, concurrencia, afterSeq, limit, GetLastSeq
client/handler/conversation_handler.go         seq_id en messageResponse y lastMessageResponse; parse after_seq/limit
client/handler/conversation_handler_test.go    +4 tests: seq_id en send, after_seq, after_seq inválido, orden por actividad
main.go                                        NewListConversationsUseCase(convRepo, msgRepo)
```

## Cobertura de tests (backend)

59 tests en total (17 Fase 1 + 30 Fase 2 + 12 Fase 3). Todos pasan con `go test ./...`.
