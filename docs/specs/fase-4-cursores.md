# Fase 4 — Cursores de Entrega y Lectura

## Objetivo

Esta fase introduce los cursores: estructuras que registran, por cada par usuario-conversación, hasta qué número de secuencia fue entregado el mensaje al dispositivo (`last_delivered_seq`) y hasta qué número lo leyó el usuario (`last_read_seq`). Sin cursores, no hay forma de derivar si un mensaje está en estado "enviado", "entregado" o "leído", ni de calcular cuántos mensajes no leídos tiene una conversación. Es la base del sistema de estados de mensaje que se completa en fases posteriores.

## Estado: Completo (backend)

## Dependencias: Fase 3

---

## Comportamiento del sistema

### 1. Estructura del cursor

Cada cursor pertenece a un par (usuario, conversación) y contiene dos contadores:

- `last_delivered_seq`: el `seq_id` más alto que el dispositivo del usuario ha acusado como recibido.
- `last_read_seq`: el `seq_id` más alto que el usuario ha marcado como leído.

```json
{ "user_id": "uid-a", "conversation_id": "conv-1", "last_delivered_seq": 5, "last_read_seq": 3 }
```

### 2. Consulta del cursor

1. El cliente puede consultar el cursor de un usuario en una conversación.
2. Si el cursor no existe aún (ningún mensaje entregado ni leído), el servidor devuelve un cursor con ambos valores en 0; no devuelve 404.

### 3. Avance del cursor de entrega (delivery)

1. Cuando el dispositivo de un usuario recibe un mensaje por WebSocket, el frontend envía automáticamente un acuse de recibo al servidor.
2. El servidor actualiza `last_delivered_seq` al valor indicado, siempre que sea mayor al valor actual.
3. Si el valor enviado es menor o igual al actual, el servidor responde 200 pero no modifica el cursor.

### 4. Avance del cursor de lectura (read)

1. El cliente envía un acuse de lectura indicando hasta qué `seq_id` el usuario ha leído.
2. El servidor actualiza `last_read_seq` al valor indicado, siempre que sea mayor al actual.
3. Si al avanzar `last_read_seq` su nuevo valor supera `last_delivered_seq`, el servidor también avanza `last_delivered_seq` para mantener la invariante.
4. La implementación del `read_ack` desde el frontend se completa en la fase 8; en esta fase se define la lógica de servidor.

### 5. Persistencia del cursor

1. Si el cursor no existe al hacer un upsert, se crea con los valores indicados.
2. Si ya existe, solo se actualizan los campos cuyo nuevo valor es mayor al actual (semántica GREATEST).
3. Un ACK tardío o duplicado no puede retroceder ningún cursor.

---

## Reglas de negocio

- Los cursores solo avanzan; nunca retroceden (monotónicos).
- `last_delivered_seq >= last_read_seq` siempre. Si se avanza `last_read_seq` por encima de `last_delivered_seq`, el servidor corrige automáticamente `last_delivered_seq` al mismo valor.
- Un cursor que no existe se trata como si existiera con ambos valores en 0.
- El cursor pertenece al par (usuario, conversación); el mismo usuario puede tener cursores distintos en conversaciones distintas.
- Solo el propio usuario puede avanzar su cursor; no se puede avanzar el cursor de otro usuario.
- El `read_ack` desde el frontend no se implementa en esta fase (se difiere a fase 8); el servidor ya debe soportarlo.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- El frontend debe mantener un registro en memoria (state de `app.js`) del `last_read_seq` de cada conversación para saber cuántos mensajes no ha leído (calculado visualmente si hiciera falta contra el total recibidos).
- **Lectura/Scroll**: Al scrollear y ver nuevos mensajes en la ventana de chat, `app.js` (probablemente apoyado en la API `IntersectionObserver`) debe detectar si el mensaje con el `seq_id` más alto se hace visible. Si es así, debe disparar `PUT /cursor` con ese `seq_id` al servidor.
- **Acuse de recibo**: Inmediatamente al obtener un mensaje (vía `GET` masivo o WebSockets), sin necesidad de que el usuario lo lea en la UI, el cliente envía un avance del *Delivery ACK*.

**Uso de átomos en la vista:**
- **`UnreadBadge`**: En el sidebar, cuando `app.js` detecta una diferencia entre el evento emitido de *last_seq* y el cursor del propio usuario (o bien cuando el backend ya informa la diferencia de `unread_count`), se invoca **`createUnreadBadge(count)`** de `atoms/UnreadBadge/` para renderizar el círculo de "No leídos" en cada conversación (`createParticipantItem(...)`).
- **Separador de no leídos**: Si al abrir una conversación el `last_read_seq` indica que hay mensajes viejos no leídos, la renderización de la lista de `MessageBubbles` debe interceptarse para insertar un separador visual llamando a **`createUnreadDivider(count)`**.

## Definition of Done

- [x] `AdvanceRead` y `AdvanceDelivery` nunca retroceden el cursor.
- [x] `Get` de un cursor inexistente devuelve un cursor con ambos valores en 0, no error.
- [x] `PUT` del cursor de entrega es idempotente: enviarlo dos veces con el mismo valor no cambia el estado.
- [x] La invariante `last_delivered_seq >= last_read_seq` se mantiene en todos los casos, incluyendo cuando se avanza `last_read_seq` por encima de `last_delivered_seq`.
- [x] Tests unitarios de avance y retroceso de cursores pasan, incluyendo casos de intento de retroceso.
- [x] El badge de no leídos en el sidebar (`unread_count` en `GET /conversations`) se calcula correctamente a partir de `lastSeq - lastReadSeq`.
- [ ] El delivery ACK se envía automáticamente al recibir mensajes ajenos por WebSocket. _(requiere WebSocket — Fase 6)_
- [x] `seq > lastSeq` de la conversación devuelve 400 (`ErrSeqExceedsLast`).
- [x] Tests de concurrencia pasan: N goroutines sobre el mismo cursor, sin data races, valor final correcto.

---

## Endpoints implementados

```
GET  /conversations/{id}/cursor          → 200 { user_id, conversation_id, last_delivered_seq, last_read_seq }
PUT  /conversations/{id}/cursor/delivery → 200 { cursor actualizado }   body: { "seq": N }
PUT  /conversations/{id}/cursor/read     → 200 { cursor actualizado }   body: { "seq": N }
```

`GET /conversations` ahora incluye `unread_count` en cada ítem:
```json
{ "id": "...", "other_participant": {...}, "last_message": {...}, "unread_count": 2 }
```

---

## Archivos nuevos (backend)

```
domain/entities/cursor.go                        Entidad con AdvanceDelivery/AdvanceRead y sus invariantes
domain/entities/cursor_test.go                   9 tests: zero value, advance, same, lower, auto-corrección
domain/repository/cursor_repository.go           Interfaz: Get, AdvanceDelivery, AdvanceRead
app/usecases/get_cursor.go                       Valida participante, delega a cursorRepo.Get
app/usecases/get_cursor_test.go                  4 tests
app/usecases/advance_delivery.go                 Valida participante + seq range, delega a AdvanceDelivery
app/usecases/advance_delivery_test.go            6 tests
app/usecases/advance_read.go                     Ídem para lectura, auto-corrige delivered si read lo supera
app/usecases/advance_read_test.go                7 tests
client/repository/memory/cursor_repository.go   In-memory con sync.RWMutex, clave "userID:conversationID"
client/repository/memory/cursor_repository_test.go  8 tests (incluye test de concurrencia)
client/handler/cursor_handler.go                 3 handlers HTTP
client/handler/cursor_handler_test.go            12 tests de integración HTTP
```

## Archivos modificados (backend)

```
domain/errors/errors.go                     +ErrSeqExceedsLast
client/handler/conversation_handler.go      +cursorRepo; +unread_count en listado; +ErrSeqExceedsLast en mapConversationError
client/handler/conversation_handler_test.go  newTestConvRouter con cursorRepo; +TestHandleListConversations_UnreadCount
client/server.go                            NewRouter recibe cursorHandler; +3 rutas
main.go                                     +cursorRepo, 3 use cases de cursor, cursorHandler
```

## Cobertura de tests (backend)

121 tests en total (74 acumulados hasta Fase 3 + 47 nuevos en Fase 4). Todos pasan con `go test ./...`.
