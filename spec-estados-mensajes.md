# Spec de implementacion: Sistema de estados de mensajes con lectura progresiva

Spec tecnico para implementar el diseno descrito en `diseno-estados-mensajes.md` sobre el backend actual del proyecto (Go, clean architecture, persistencia en disco).

---

## Principios de arquitectura

Este spec sigue las reglas de Clean Architecture del proyecto:

- **Dos capas: domain y client.** El dominio contiene entidades con comportamiento, logica de negocio e interfaces. Client contiene infraestructura: servidores, persistencia, WebSocket, inyeccion de dependencias.
- **Dependency Rule.** Nada en domain puede conocer nada de client. Las dependencias siempre apuntan hacia adentro.
- **Dependency Inversion.** Las interfaces las define el dominio segun lo que necesita. Client las implementa. El diseno gira alrededor de los componentes mas valiosos del sistema.
- **Prueba de que la arquitectura esta bien.** Se puede reemplazar cualquier persistor (memory, sqlite) sin modificar domain. Se puede reemplazar el servidor (REST, WebSocket) sin modificar domain. El dominio compila solo.

---

## Estado actual del sistema

**Todo implementado.** Las fases 1-15 estan completas. El sistema actual tiene:

- Entidad `User` (ID, Name) con `UserRepository`. Implementacion: memory.
- Entidad `Conversation` (ID, Participant1, Participant2) con `ConversationRepository`. Implementacion: memory.
- Entidad `Message` con ID (UUID v4), SenderID, ConversationID, SeqID, Text, Timestamp, Deleted, ReplyToID, Forwarded, Pinned, Reactions (map[string][]string), Edited (bool), EditedAt (time.Time). `MessageRepository` con `Save` (asigna SeqID atomico), `GetByID`, `GetByConversation`, `GetAfterSeq`, `GetLastSeq`, `Delete` (soft-delete), `Update` (para edicion/pin/reacciones). Implementacion: memory.
- Entidad `ReadCursor` (ConversationID, UserID, LastReadSeq, LastDeliveredSeq) con `CursorRepository`. Implementacion: memory.
- Interfaz `Notifier` (NotifyNewMessage, NotifyStatusUpdate, NotifyMessageDeleted, NotifyMessageSent, NotifyReactionUpdate, NotifyMessageEdited, NotifyMessagePinned). Implementacion: WebSocket.
- `ChatService` orquestador con todos los casos de uso: mensajes, grupos, respuestas, reacciones, reenvio, fijado, edicion.
- API REST completa: users, conversations, messages por conversacion, cursores, grupos, respuestas, reacciones, reenvio, fijado, edicion.
- WebSocket: `send_message`, `read_ack`, `delivery_ack`, `new_message`, `status_update`, `message_deleted`, `message_sent`, `reaction_update`, `message_edited`, `message_pinned`, `member_added`, `member_removed`.
- Frontend Svelte 5 con lectura progresiva, scroll a primer no leido, separador visual, read receipt avatar, debounce optimizado con captura anticipada, agrupacion de mensajes consecutivos, modo edicion, barra de respuesta, selector de emojis, dialogo de reenvio, panel de mensajes fijados.
- Persistencia: solo memory (disk JSON y SQLite fueron eliminados).
- Servidor gRPC fue eliminado.

---

## Estrategia de persistencia

**Estado actual:** Solo memoria. Los repos de disco (JSON) y SQLite fueron eliminados.

| Repo | Estado | Nota |
|------|--------|------|
| **memory** | Activo | Unica implementacion. Suficiente para desarrollo. No persiste entre reinicios. |
| **disk (JSON)** | Eliminado | No soportaba transacciones para SeqID atomico. |
| **SQLite** | Eliminado | Estaba previsto pero no se implemento. Seria necesario para persistencia real. |

Los cuatro repositorios (User, Conversation, Message, Cursor) estan implementados en `client/persistence/memory/`.

---

## Fase 1: Identidad de usuario — IMPLEMENTADO

### Que hay que hacer

Agregar una entidad `User` al dominio que represente un participante del chat. No se necesita autenticacion real; alcanza con un ID fijo por usuario.

### Cambios en domain

Nueva entidad `User` en `domain/user/`:

```
domain/user/
  user.go        -- entidad User: ID (string), Name (string)
  repository.go  -- interfaz UserRepository
  errors.go      -- errores de dominio: ErrEmptyName, ErrUserNotFound
```

La entidad tiene comportamiento: `NewUser(name string) (User, error)` valida que el nombre no este vacio y genera un UUID como ID.

Interfaz definida por el dominio:

```go
type UserRepository interface {
    Save(user User) error
    GetAll() ([]User, error)
    GetByID(id string) (User, error)
}
```

### Cambios en client

- `client/persistence/memory/user_repository.go` — implementacion en memoria.
- `client/persistence/sqlite/user_repository.go` — implementacion SQLite con tabla `users`.
- `client/server/rest/user_handler.go` — handlers HTTP.

### Cambios en la API

| Endpoint | Metodo | Descripcion |
|----------|--------|-------------|
| `/users` | POST | Registrar usuario. Recibe `{name}`, devuelve el User creado con su ID. |
| `/users` | GET | Listar todos los usuarios registrados. |

### Nota sobre identificacion en requests

A partir de esta fase, cada request que modifique estado debe identificar al usuario que lo hace. Se usa el header `X-User-ID` en todos los requests. No es autenticacion — es identificacion simple para saber quien ejecuta la accion.

---

## Fase 2: Conversacion — IMPLEMENTADO

### Que hay que hacer

Agregar una entidad `Conversation` que vincule a dos usuarios en un chat 1 a 1.

### Cambios en domain

Nueva entidad `Conversation` en `domain/conversation/`:

```
domain/conversation/
  conversation.go  -- entidad: ID, Participant1, Participant2
  repository.go    -- interfaz ConversationRepository
  errors.go        -- ErrSameParticipants, ErrConversationNotFound
```

Reglas de la entidad:

- No pueden existir dos conversaciones entre los mismos usuarios.
- Los dos participantes deben ser distintos.
- `NewConversation(participant1, participant2 string) (Conversation, error)` valida y genera ID.

Interfaz definida por el dominio:

```go
type ConversationRepository interface {
    Save(conv Conversation) error
    GetByParticipants(userID1, userID2 string) (Conversation, error)
    GetByID(id string) (Conversation, error)
    GetByUser(userID string) ([]Conversation, error)
}
```

`GetByUser` devuelve todas las conversaciones donde el usuario es participante. Es necesario para que el frontend pueda mostrar la lista de chats.

### Cambios en `Message`

La entidad `Message` actual tiene `Author` como string libre. Hay que cambiarla:

| Campo | Antes | Despues |
|-------|-------|---------|
| Identidad del emisor | `Author string` (nombre libre) | `SenderID string` (referencia a User.ID) |
| Conversacion | no existe | `ConversationID string` |
| Secuencia | no existe | `SeqID int64` (ver Fase 3) |
| Borrado logico | no existe | `Deleted bool` (ver nota sobre soft-delete) |
| ID, Text, Timestamp | se mantienen | se mantienen |

`NewMessage` cambia su firma: `NewMessage(senderID, conversationID, text string) (Message, error)`.

**Sobre el campo Author y el frontend:** El frontend actual muestra `message.Author` directamente como nombre. Con el cambio a `SenderID`, el endpoint de mensajes devuelve un UUID en vez de un nombre. Para no romper el frontend ni agregar complejidad, el endpoint `GET /conversations/{id}/messages` incluye un campo calculado `sender_name` en la respuesta JSON (el handler resuelve el nombre consultando el `UserRepository`). Este campo no existe en la entidad de dominio — es un detalle de la respuesta HTTP.

### Soft-delete de mensajes

El `DELETE /messages/{id}` actual borra fisicamente el mensaje. Esto rompe la secuencia de SeqIDs y genera huecos que confunden al cursor.

**Ejemplo del problema:** Pedro manda 10 mensajes (SeqID 1-10). Borra el mensaje 6. Juan abre el chat, pide mensajes y recibe 1,2,3,4,5,7,8,9,10. El cursor de Juan dice "lei hasta 10" pero el mensaje 6 no existe. Si Pedro borra el 10 (el ultimo) y Juan hace delivery ACK "recibi hasta 10", el sistema no puede verificar que es correcto.

**Solucion:** No borrar fisicamente. Agregar `Deleted bool` a la entidad. `Delete` marca el mensaje como eliminado. El endpoint devuelve el mensaje con `text: ""` y `deleted: true`. El frontend muestra "este mensaje fue eliminado". Los SeqIDs se mantienen intactos.

### Cambios en la API

| Endpoint | Metodo | Descripcion |
|----------|--------|-------------|
| `/conversations` | POST | Crear o recuperar conversacion entre dos usuarios. Recibe `{participant1, participant2}`. Si ya existe, la devuelve. |
| `/conversations` | GET | Listar conversaciones del usuario. Requiere `?user_id=X`. |
| `/conversations/{id}/messages` | GET | Listar mensajes de una conversacion (soporta `after_seq` y `limit`). Requiere `?user_id=X` para derivar estado (ver Fase 5). |
| `/conversations/{id}/messages` | POST | Enviar mensaje a una conversacion. El `SenderID` viene del header `X-User-ID`. |
| `/conversations/{id}/messages/{msg_id}` | DELETE | Soft-delete de un mensaje. Solo el emisor puede borrar sus mensajes. |

Los endpoints REST actuales (`POST /messages`, `GET /messages`, `DELETE /messages/{id}`) se mantienen temporalmente para no romper el frontend existente, pero quedan deprecados.

### Cambios en el repositorio de mensajes

La interfaz `MessageRepository` se actualiza:

```go
type MessageRepository interface {
    Save(msg Message) error
    GetByConversation(conversationID string) ([]Message, error)
    Delete(id string) error  // ahora es soft-delete: marca Deleted = true
    GetAll() ([]Message, error)  // deprecado, se mantiene por compatibilidad temporal
}
```

### Cambios en client

- `client/persistence/memory/conversation_repository.go`
- `client/persistence/sqlite/conversation_repository.go`
- `client/server/rest/conversation_handler.go`
- Actualizar las implementaciones de `MessageRepository` en memory y SQLite para soportar los nuevos campos y el soft-delete.

---

## Fase 3: Numeros de secuencia — IMPLEMENTADO

### Que hay que hacer

Cada mensaje dentro de una conversacion debe tener un numero de secuencia incremental (1, 2, 3...) que se asigna en el servidor al momento de guardar.

### Por que

El cursor de lectura necesita un identificador ordenable. El UUID v4 actual no tiene orden natural. El SeqID permite decir "lei todo hasta el 50" y saber que los mensajes 1-50 estan leidos.

### Como asignar el SeqID

Al guardar un mensaje:

1. Obtener el SeqID mas alto actual de la conversacion.
2. Asignar SeqID = maximo + 1.
3. Guardar el mensaje con ese SeqID.

Esto debe ser atomico. En SQLite se resuelve con una transaccion. En memory se resuelve con mutex (que ya existe).

### Cambios en Message

- El campo `SeqID int64` se agrego en Fase 2 a la entidad pero se deja en 0.
- A partir de esta fase, el repositorio lo asigna al guardar. El servicio ni el cliente lo asignan — es responsabilidad exclusiva del repositorio.

### Cambios en la interfaz MessageRepository

Se agregan metodos:

```go
type MessageRepository interface {
    Save(msg Message) (Message, error)          // asigna SeqID atomicamente, devuelve msg con SeqID
    GetByConversation(conversationID string) ([]Message, error)
    GetAfterSeq(conversationID string, afterSeq int64, limit int) ([]Message, error)
    GetLastSeq(conversationID string) (int64, error)
    Delete(id string) error
    GetAll() ([]Message, error)  // deprecado
}
```

- `GetAfterSeq`: devuelve mensajes con SeqID > afterSeq, limitados a `limit`. Usado para sincronizacion y reapertura del chat.
- `GetLastSeq`: devuelve la secuencia mas alta de una conversacion.

### Implementacion en SQLite

La asignacion atomica del SeqID se hace dentro de una transaccion:

```sql
BEGIN;
SELECT COALESCE(MAX(seq_id), 0) FROM messages WHERE conversation_id = ?;
-- en Go: seqID = resultado + 1
INSERT INTO messages (id, sender_id, conversation_id, seq_id, text, timestamp, deleted)
VALUES (?, ?, ?, ?, ?, ?, false);
COMMIT;
```

### Implementacion en memory

El mutex existente (`sync.Mutex`) protege la lectura del max y la escritura. Es suficiente para un solo proceso.

---

## Fase 4: Cursor de lectura y delivery — IMPLEMENTADO

### Que hay que hacer

Almacenar por cada usuario y conversacion dos valores: hasta que numero de secuencia leyo (read) y hasta que numero recibio su dispositivo (delivery).

### Modelo

Un cursor tiene: `ConversationID`, `UserID`, `LastReadSeq`, `LastDeliveredSeq`.

Ejemplo: `{convo-123, user-juan, LastReadSeq: 50, LastDeliveredSeq: 55}` significa "Juan leyo todo hasta el mensaje 50 y su dispositivo descargo hasta el 55".

### Reglas

- Ambos cursores solo avanzan. Si llega una actualizacion con SeqID menor o igual al cursor actual, se ignora.
- Actualizar el cursor es idempotente: enviarlo dos veces con el mismo valor no tiene efecto.
- `LastDeliveredSeq >= LastReadSeq` siempre. No se puede leer algo que no se recibio.

### Cambios en domain

Nueva entidad `ReadCursor` en `domain/cursor/`:

```
domain/cursor/
  cursor.go      -- entidad ReadCursor: ConversationID, UserID, LastReadSeq, LastDeliveredSeq
  repository.go  -- interfaz CursorRepository
```

La entidad tiene comportamiento: metodos `AdvanceRead(seq int64) bool` y `AdvanceDelivery(seq int64) bool` que solo avanzan el cursor si el nuevo valor es mayor al actual. Devuelven `true` si el cursor avanzo.

Interfaz definida por el dominio:

```go
type CursorRepository interface {
    Upsert(cursor ReadCursor) error
    Get(conversationID, userID string) (ReadCursor, error)
}
```

### Cambios en la API

| Endpoint | Metodo | Descripcion |
|----------|--------|-------------|
| `/conversations/{id}/read` | PUT | Actualizar cursor de lectura. Recibe `{last_read_seq}`. El user_id viene del header `X-User-ID`. Devuelve el cursor actualizado. |
| `/conversations/{id}/read` | GET | Consultar cursor. Requiere header `X-User-ID`. |

### Cambios en client

- `client/persistence/memory/cursor_repository.go`
- `client/persistence/sqlite/cursor_repository.go` — tabla `cursors` con columnas `conversation_id`, `user_id`, `last_read_seq`, `last_delivered_seq`, primary key en `(conversation_id, user_id)`.

---

## Fase 5: Estado derivado de mensajes — IMPLEMENTADO

### Que hay que hacer

Cuando se consultan los mensajes de una conversacion, calcular el estado de cada mensaje en tiempo de consulta (no guardarlo en el mensaje).

### Por que el endpoint necesita user_id

Para derivar el estado, el servidor necesita saber quien pregunta. Si Pedro consulta, el servidor busca los cursores de Juan (el otro participante) para saber el estado de los mensajes de Pedro. Si Juan consulta, busca los de Pedro.

Sin saber quien pregunta, el servidor no puede determinar quien es "el otro" ni consultar sus cursores.

### Logica de derivacion

Para cada mensaje enviado por el usuario A en una conversacion con el usuario B:

1. Obtener el cursor de B: `cursor_B` (tiene `LastReadSeq` y `LastDeliveredSeq`).
2. Para cada mensaje del usuario A:
   - Si `mensaje.SeqID <= cursor_B.LastReadSeq`: estado = **read**.
   - Si `mensaje.SeqID <= cursor_B.LastDeliveredSeq`: estado = **delivered**.
   - Si el mensaje esta guardado en el servidor: estado = **sent**.
   - (El estado **pending** es local del cliente, no se calcula en el backend).
3. Los mensajes del usuario B que el propio B consulta siempre se muestran como **read** (uno siempre "leyo" sus propios mensajes).

### Cambios en domain

Nueva logica de derivacion. Puede vivir como metodo del servicio o como funcion pura en el paquete de message:

```go
func DeriveStatus(msg Message, requestingUserID string, otherCursor ReadCursor) string
```

Esta funcion es logica de negocio pura — no depende de infraestructura. Vive en domain.

### Cambios en la API

- `GET /conversations/{id}/messages?user_id=X` ahora devuelve cada mensaje con campos adicionales calculados: `status` (sent/delivered/read) y `sender_name` (nombre del emisor).
- Estos campos no existen en la entidad de dominio. Son parte de la respuesta HTTP que el handler construye combinando datos de multiples fuentes.

### Cambios en el servicio

El `MessageService` actual solo depende de `MessageRepository`. Para derivar estado necesita tambien el `CursorRepository` y el `UserRepository` (para resolver nombres) y el `ConversationRepository` (para saber quien es el otro participante).

Opciones:

1. **Ampliar MessageService** para recibir todos los repos necesarios. Simple, directo, suficiente para el alcance de este proyecto.
2. **Crear servicios separados** por entidad y coordinar en el handler. Mas desacoplado pero mas codigo.

Se recomienda la opcion 1: un `ChatService` en domain que reciba las interfaces que necesita. Es orquestacion genuina entre multiples entidades de dominio, justificada por la complejidad del flujo.

```go
type ChatService struct {
    messages      message.MessageRepository
    conversations conversation.ConversationRepository
    cursors       cursor.CursorRepository
    users         user.UserRepository
}
```

El dominio define las interfaces. Client las implementa. `ChatService` solo depende de interfaces definidas en domain. La Dependency Rule se respeta.

---

## Fase 6: WebSocket — IMPLEMENTADO

### Que hay que hacer

Agregar un endpoint WebSocket para comunicacion bidireccional en tiempo real.

### Por que

- Que el servidor notifique al emisor cuando cambia el estado de sus mensajes.
- Que el receptor envie read/delivery ACKs eficientemente sin un HTTP request por cada uno.
- Que los mensajes nuevos lleguen al receptor sin polling.

### Interfaz en domain

El dominio necesita poder notificar a usuarios. Define la interfaz en sus propios terminos:

```go
// domain/notifier/notifier.go
type Notifier interface {
    NotifyNewMessage(userID string, msg message.Message) error
    NotifyStatusUpdate(userID string, conversationID string, lastReadSeq int64, lastDeliveredSeq int64) error
    NotifyMessageDeleted(userID, conversationID, messageID string) error
}
```

El dominio dice "necesito notificar". No sabe si es WebSocket, SSE, push notification o palomas mensajeras. Client lo implementa con WebSocket.

### Cambios en client

```
client/server/ws/
  handler.go    -- handler WebSocket, upgrade de conexion
  registry.go   -- registry de conexiones activas
  notifier.go   -- implementa domain/notifier.Notifier
```

**Registry de conexiones:**

El registry mapea `userID -> []conexion` (slice, no una sola conexion). Un usuario puede tener multiples dispositivos o pestanas abiertas. Cuando llega una notificacion, se envia a todas las conexiones activas del usuario. Cuando una conexion se cierra, se remueve solo esa del slice.

```go
type Registry struct {
    mu    sync.RWMutex
    conns map[string][]*websocket.Conn
}
```

### Tipos de mensaje por WebSocket

Mensajes que envia el cliente:

| Tipo | Descripcion |
|------|-------------|
| `send_message` | Enviar un nuevo mensaje a una conversacion. |
| `delivery_ack` | "Recibi todo hasta la secuencia N en la conversacion X". |
| `read_ack` | "Lei hasta la secuencia N en la conversacion X". |

Mensajes que envia el servidor:

| Tipo | Descripcion |
|------|-------------|
| `new_message` | Un mensaje nuevo llego a una conversacion del usuario. |
| `status_update` | El estado de mensajes cambio (el otro usuario leyo o recibio hasta N). |
| `message_deleted` | Un mensaje fue eliminado en una conversacion del usuario. |

### Convivencia con REST

El WebSocket no reemplaza REST. Los endpoints REST siguen existiendo para operaciones que no necesitan tiempo real (crear usuario, crear conversacion, consultar historial). El WebSocket se usa para el flujo en vivo: mensajes nuevos, ACKs y notificaciones de estado.

### Flujo tipico

1. El usuario se conecta por WebSocket al iniciar la app: `ws://host/ws` con header `X-User-ID`.
2. El servidor registra la conexion en el registry.
3. Cuando llega un mensaje para ese usuario, el servidor lo envia por el WebSocket.
4. Cuando el usuario scrollea y ve mensajes, el cliente envia `read_ack` por el WebSocket.
5. El servidor actualiza el cursor y notifica al emisor por su WebSocket con `status_update`.
6. Si el usuario se desconecta, se elimina esa conexion del registry. Las demas conexiones del mismo usuario siguen activas. Los mensajes quedan almacenados para cuando reconecte.

---

## Fase 7: Delivery ACK — IMPLEMENTADO

### Que hay que hacer

Rastrear cuando el dispositivo del receptor descargo los mensajes, independientemente de si los leyo.

### Cuando se envia

- Cuando el cliente se conecta (o reconecta) y sincroniza mensajes pendientes.
- El cliente envia un `delivery_ack` con la secuencia mas alta que descargo.

### Diferencia con el read ACK

| | Delivery ACK | Read ACK |
|---|---|---|
| Se envia cuando | El dispositivo recibe los mensajes | El usuario ve los mensajes en pantalla |
| Requiere que el usuario abra el chat | No | Si |
| Resultado visible | Doble tick gris | Doble tick azul |

### Flujo

1. Juan se conecta por WebSocket.
2. El servidor le envia los mensajes pendientes de sus conversaciones.
3. El cliente de Juan, al recibirlos, envia automaticamente `delivery_ack` con la secuencia mas alta de cada conversacion.
4. El servidor actualiza `LastDeliveredSeq` en el cursor de Juan.
5. El servidor notifica a Pedro (si esta conectado) con `status_update`.
6. Pedro ve que sus mensajes pasaron de un tick a doble tick gris.

### Cambios

No se necesitan nuevas entidades ni interfaces. El cursor de la Fase 4 ya tiene `LastDeliveredSeq`. Solo se necesita:

- Que el handler de WebSocket procese el mensaje `delivery_ack`.
- Que actualice el cursor via `CursorRepository.Upsert`.
- Que notifique al emisor via `Notifier.NotifyStatusUpdate`.

---

## Fase 8: Integracion (lectura progresiva de punta a punta)

**Estado: IMPLEMENTADO.**

Todas las fases anteriores estan integradas. El flujo de lectura progresiva funciona de punta a punta entre el backend Go y el frontend Svelte 5.

### Flujo del receptor al abrir un chat (implementado)

1. `selectConversation(convID)` hace `flushReadAck()` para enviar cualquier ack pendiente del chat anterior.
2. `GET /conversations/{id}/read` obtiene el cursor actual (`lastReadSeq`).
3. `GET /conversations/{id}/messages` carga todos los mensajes.
4. `ChatArea` calcula `firstUnreadSeq` (primer mensaje recibido con `seq_id > lastReadSeq`) y hace scroll a ese punto.
5. Se muestra un separador visual "Mensajes no leidos" entre mensajes leidos y no leidos.
6. Un `IntersectionObserver` detecta mensajes visibles en el viewport y llama `markAsRead(seqId)`.
7. `markAsRead` actualiza `highWaterMark`, captura `pendingConvID`/`pendingSeq` y reinicia el debounce.
8. A los 800ms sin nuevo scroll, `flushReadAck()` envia UN SOLO `read_ack` con el seq maximo.

### Flujo del emisor al recibir notificaciones de lectura (implementado)

1. El servidor recibe el `read_ack` del receptor.
2. Actualiza el cursor de lectura via `CursorRepository.Upsert`.
3. Envia un `status_update` al emisor por WebSocket.
4. El frontend del emisor recarga mensajes, los ticks se actualizan por derivacion de estado (`DeriveStatus`).
5. Un mini avatar del receptor aparece debajo del ultimo mensaje leido (estilo Instagram).

### Reapertura del chat (implementado)

1. `selectConversation` consulta el cursor del usuario.
2. Se cargan todos los mensajes de la conversacion.
3. `ChatArea` hace scroll al primer mensaje no leido usando `scrollIntoView({ behavior: 'instant', block: 'start' })`.
4. Si no hay mensajes no leidos, hace scroll al final.
5. Mensajes nuevos que llegan mientras el usuario esta near-bottom auto-scroll con `behavior: 'smooth'`.

### Debounce y flush (implementado)

El mecanismo usa captura anticipada para evitar bugs al cambiar de chat:

```js
// Al hacer scroll, se captura convID y seq del momento:
function markAsRead(seqId) {
  if (seqId > highWaterMark) {
    highWaterMark = seqId;
    pendingConvID = activeConversation;  // captura al momento del scroll
    pendingSeq = highWaterMark;          // captura al momento del scroll
    clearTimeout(debounceTimer);
    debounceTimer = setTimeout(flushReadAck, 800);
  }
}

// Al disparar el flush, usa los valores capturados (no activeConversation actual):
function flushReadAck() {
  clearTimeout(debounceTimer);
  if (!pendingConvID || pendingSeq <= 0) return;
  const convID = pendingConvID;
  const seq = pendingSeq;
  pendingConvID = null;
  pendingSeq = 0;
  // envia read_ack por WS o REST con convID y seq capturados
  // luego refresca sidebar con loadConversations()
}
```

Puntos de flush:
- **Debounce timeout (800ms):** scroll normal, el usuario dejo de scrollear.
- **Cambio de conversacion:** `selectConversation` llama `flushReadAck()` antes de cambiar.
- **Logout:** `logout()` llama `flushReadAck()` antes de limpiar estado.
- **Destroy/cierre de pestana:** `onDestroy` en ChatArea y `window.beforeunload`.

Total de llamadas reales al backend: 2-5 por sesion de chat, sin importar cuantos mensajes haya.

### Read receipt avatar (implementado)

`ChatArea` calcula `lastReadByOtherSeq`: el ultimo mensaje enviado por el usuario actual que tiene `status === 'read'`. Se pasa como prop `showReadAvatar` a `MessageBubble`, que muestra un mini avatar (16px) del otro usuario debajo de esa burbuja. Preparado para grupos (el avatar identifica quien leyo hasta donde).

### Sidebar unread count (implementado)

El sidebar muestra `unread_count` calculado por el servidor en `ListConversationsWithDetails` (compara `lastSeq` de la conversacion contra `LastReadSeq` del cursor). No se pone en 0 de forma optimista al abrir un chat; se actualiza desde el server despues de cada `flushReadAck` via `loadConversations()`.

---

## Fase 9: Conversaciones grupales — IMPLEMENTADO

### Que hay que hacer

Soportar conversaciones con mas de dos participantes. Un grupo tiene nombre, creador y lista de miembros.

### Modelo

El grupo reutiliza la entidad `Conversation` existente pero con multiples miembros. Se agregan campos: `Name` (nombre del grupo), `CreatorID`, `Members` (lista de IDs de usuarios). El modelo de mensajes y cursores es el mismo que en conversaciones 1 a 1.

### Cambios

- Endpoint `POST /groups` crea un grupo con nombre y lista de miembros.
- Endpoints `GET/POST /groups/{id}/members` y `DELETE /groups/{id}/members/{uid}` para gestionar miembros.
- Endpoint `GET /conversations/{id}/cursors` lista todos los cursores de una conversacion (necesario para grupos con N participantes).
- El unread count excluye los mensajes propios del usuario.
- Read receipt avatars se muestran por cada miembro del grupo.
- Notificaciones WebSocket `member_added` y `member_removed` para actualizacion en tiempo real.

---

## Fase 10: Respuestas — IMPLEMENTADO

### Que hay que hacer

Permitir responder a un mensaje especifico dentro de una conversacion.

### Modelo

El campo `ReplyToID` en `Message` referencia el ID del mensaje al que se responde. Es opcional (string vacio si no es respuesta).

### Cambios

- Endpoint `POST /conversations/{id}/messages/reply` recibe `text` y `reply_to_id`.
- La respuesta del servidor incluye informacion del mensaje referenciado: `sender_name` y `text` del mensaje original.
- El frontend muestra una barra de respuesta con preview del mensaje original al componer la respuesta.
- En la burbuja del mensaje se muestra la cita del mensaje original con nombre del emisor.

---

## Fase 11: Reacciones — IMPLEMENTADO

### Que hay que hacer

Permitir agregar y quitar reacciones con emojis a mensajes.

### Modelo

El campo `Reactions` en `Message` es un `map[string][]string` donde la clave es el emoji y el valor es la lista de IDs de usuarios que reaccionaron con ese emoji. La operacion es toggle: si el usuario ya reacciono con ese emoji, se elimina; si no, se agrega.

### Cambios

- Endpoint `POST /messages/{id}/reactions` recibe `emoji` y agrega/quita la reaccion del usuario.
- Endpoint `DELETE /messages/{id}/reactions/{emoji}` elimina la reaccion del usuario para ese emoji.
- Se usa `MessageRepository.Update` para persistir los cambios en las reacciones.
- Notificacion en tiempo real via `reaction_update` a todos los participantes de la conversacion.
- El frontend muestra las reacciones debajo de cada burbuja con un selector de emojis.

---

## Fase 12: Reenvio de mensajes — IMPLEMENTADO

### Que hay que hacer

Permitir reenviar un mensaje existente a otra conversacion.

### Modelo

El campo `Forwarded` en `Message` es un `bool` que indica si el mensaje fue reenviado. Al reenviar, se crea un nuevo mensaje con el texto del original y `Forwarded = true`.

### Cambios

- Endpoint `POST /messages/{id}/forward` recibe `conversation_id` (destino) y crea un nuevo mensaje con el texto del original.
- El nuevo mensaje tiene `Forwarded = true` y el `SenderID` del usuario que reenvio.
- El frontend muestra la etiqueta "Reenviado" en la burbuja del mensaje.
- Un dialogo permite seleccionar la conversacion destino.

---

## Fase 13: Mensajes fijados — IMPLEMENTADO

### Que hay que hacer

Permitir fijar y desfijar mensajes dentro de una conversacion.

### Modelo

El campo `Pinned` en `Message` es un `bool`. Los mensajes fijados se pueden listar por separado.

### Cambios

- Endpoint `POST /messages/{id}/pin` fija el mensaje.
- Endpoint `DELETE /messages/{id}/pin` desfija el mensaje.
- Endpoint `GET /conversations/{id}/pinned` lista los mensajes fijados de una conversacion.
- Se usa `MessageRepository.Update` para persistir el cambio en el flag `Pinned`.
- Notificacion en tiempo real via `message_pinned` a todos los participantes.
- El frontend tiene un panel lateral que muestra los mensajes fijados.

---

## Fase 14: Edicion de mensajes — IMPLEMENTADO

### Que hay que hacer

Permitir editar mensajes propios dentro de una ventana de tiempo.

### Modelo

Los campos `Edited` (bool) y `EditedAt` (time.Time) en `Message` registran si un mensaje fue editado y cuando. La ventana de edicion es de 10 minutos desde la creacion del mensaje.

### Cambios

- Endpoint `PUT /messages/{id}` recibe `text` con el nuevo contenido.
- El servidor valida: que el usuario sea el emisor, que el mensaje no este eliminado, y que no hayan pasado mas de 10 minutos desde la creacion.
- Errores de dominio: `ErrEditWindowExpired` si se supera la ventana, `ErrMessageDeleted` si el mensaje esta eliminado.
- Se usa `MessageRepository.Update` para persistir el texto editado, `Edited = true` y `EditedAt`.
- Notificacion en tiempo real via `message_edited` a todos los participantes.
- El frontend muestra la etiqueta "Editado" en la burbuja y ofrece un modo de edicion inline.

---

## Fase 15: Mejoras de UX — IMPLEMENTADO

### Que hay que hacer

Mejoras visuales y de experiencia de usuario en el frontend.

### Cambios

- **Agrupacion de mensajes:** Los mensajes consecutivos del mismo emisor se agrupan visualmente. El nombre y avatar solo se muestran en el primer mensaje del grupo.
- **Correccion de unread count:** El conteo de no leidos solo cuenta mensajes de otros usuarios, no los propios.
- **Contraste en citas de respuesta:** El color del texto de la cita se ajusta en las burbujas de mensajes enviados para mejor legibilidad.
- **Correccion de z-index en sidebar:** El menu de la sidebar no se superpone con otros elementos.

---

## Resumen de cambios por capa

### Domain

| Paquete | Cambio |
|---------|--------|
| `domain/user/` | Nueva entidad `User` (ID, Name), interfaz `UserRepository`, factory con validacion |
| `domain/conversation/` | Nueva entidad `Conversation` (ID, Participant1, Participant2), interfaz `ConversationRepository` con `GetByUser` |
| `domain/message/` | Modificar entidad: SenderID reemplaza Author, agregar ConversationID, SeqID, Deleted, ReplyToID, Forwarded, Pinned, Reactions, Edited, EditedAt. Ampliar interfaz `MessageRepository` con `GetByID`, `GetByConversation`, `GetAfterSeq`, `GetLastSeq`, `Update`. Delete pasa a ser soft-delete. Errores: ErrEditWindowExpired, ErrMessageDeleted |
| `domain/cursor/` | Nueva entidad `ReadCursor` (ConversationID, UserID, LastReadSeq, LastDeliveredSeq), interfaz `CursorRepository`, metodos `AdvanceRead`/`AdvanceDelivery` |
| `domain/notifier/` | Interfaz `Notifier` (NotifyNewMessage, NotifyStatusUpdate, NotifyMessageDeleted, NotifyMessageSent, NotifyReactionUpdate, NotifyMessageEdited, NotifyMessagePinned). El dominio define que necesita notificar, no como |
| `domain/` | `ChatService` que orquesta todos los casos de uso: mensajes, grupos, respuestas, reacciones, reenvio, fijado, edicion |

### Client — Persistencia (estado actual)

| Implementacion | Estado |
|----------------|--------|
| `client/persistence/memory/` | Activo. Implementa UserRepository, ConversationRepository, MessageRepository (con SeqID atomico via mutex, soft-delete, Update para edicion/pin/reacciones), CursorRepository |
| `client/persistence/sqlite/` | Eliminado |
| `client/persistence/disk/` | Eliminado |

### Client — Servidores (estado actual)

| Paquete | Estado |
|---------|--------|
| `client/server/rest/handler.go` | Activo. Todos los handlers en un archivo: users, conversations, messages, cursores, grupos, respuestas, reacciones, reenvio, fijado, edicion, CORS middleware |
| `client/server/ws/` | Activo. Handler WebSocket, registry `userID -> []conn`, implementacion de `Notifier` (incluye NotifyMessageSent, NotifyReactionUpdate, NotifyMessageEdited, NotifyMessagePinned) |
| `client/server/grpc/` | Eliminado |
| `client/server/dual/` | Eliminado |

### Estructura de carpetas actual

```
back/
  domain/
    user/
      user.go            -- entidad User (ID, Name), factory NewUser
      repository.go      -- interfaz UserRepository
      errors.go          -- ErrEmptyName, ErrUserNotFound
    conversation/
      conversation.go    -- entidad Conversation (ID, Participant1, Participant2)
      repository.go      -- interfaz ConversationRepository
      errors.go          -- ErrSameParticipants, ErrConversationNotFound
    message/
      message.go         -- entidad Message (ID, SenderID, ConversationID, SeqID, Text, Timestamp, Deleted, ReplyToID, Forwarded, Pinned, Reactions, Edited, EditedAt)
      repository.go      -- interfaz MessageRepository (Save, GetByID, GetByConversation, GetAfterSeq, GetLastSeq, Delete, Update)
      errors.go          -- ErrEmptyText, ErrEmptySender, ErrMessageNotFound, ErrEditWindowExpired, ErrMessageDeleted
      status.go          -- DeriveStatus(msg, requestingUserID, otherCursor) -> sent/delivered/read
    cursor/
      cursor.go          -- entidad ReadCursor, AdvanceRead, AdvanceDelivery
      repository.go      -- interfaz CursorRepository (Upsert, Get)
    notifier/
      notifier.go        -- interfaz Notifier (NotifyNewMessage, NotifyStatusUpdate, NotifyMessageDeleted, NotifyMessageSent, NotifyReactionUpdate, NotifyMessageEdited, NotifyMessagePinned)
    service.go           -- ChatService: orquesta todos los casos de uso (mensajes, grupos, respuestas, reacciones, reenvio, fijado, edicion)
  client/
    persistence/
      memory/
        user_repository.go
        conversation_repository.go
        message_repository.go
        cursor_repository.go
    server/
      rest/
        handler.go       -- todos los handlers REST en un archivo: users, conversations, messages, grupos, respuestas, reacciones, reenvio, fijado, edicion, CORS middleware
      ws/
        handler.go       -- WebSocket handler (send_message, read_ack, delivery_ack, message_sent, reaction_update, message_edited, message_pinned, member_added, member_removed)
        registry.go      -- registry userID -> []conn
        notifier.go      -- implementa Notifier via WebSocket
  main.go                -- wiring: repos memory, ws registry/notifier, ChatService, mux
front/
  src/
    App.svelte           -- layout principal, login/dashboard switch
    lib/
      api.js             -- REST client, X-User-ID header
      stores.svelte.js   -- estado reactivo, read tracking (highWaterMark, pendingConvID/pendingSeq, flushReadAck), estado de edicion/respuesta/reenvio
      components/
        UserSetup.svelte   -- registro de usuario
        Sidebar.svelte     -- lista de conversaciones con unread badges
        ChatArea.svelte    -- mensajes, IntersectionObserver, scroll a primer no leido, unread divider, barra de respuesta, modo edicion, panel de fijados
        MessageBubble.svelte -- burbuja, ticks de estado, read receipt avatar, delete, reacciones, etiqueta editado/reenviado, cita de respuesta, agrupacion visual
```

### API REST

| Endpoint | Metodo | Descripcion |
|----------|--------|-------------|
| `/users` | POST | Registrar usuario |
| `/users` | GET | Listar usuarios |
| `/conversations` | POST | Crear/obtener conversacion entre dos usuarios |
| `/conversations` | GET | Listar conversaciones del usuario (`?user_id=X`) |
| `/conversations/{id}/messages` | GET | Listar mensajes con estado derivado (`?user_id=X&after_seq=N&limit=N`) |
| `/conversations/{id}/messages` | POST | Enviar mensaje (SenderID del header `X-User-ID`) |
| `/conversations/{id}/messages/{msg_id}` | DELETE | Soft-delete de un mensaje |
| `/conversations/{id}/read` | PUT | Actualizar cursor de lectura |
| `/conversations/{id}/read` | GET | Consultar cursor de lectura |
| `/groups` | POST | Crear grupo (name, member_ids) |
| `/groups/{id}/members` | GET | Listar miembros del grupo |
| `/groups/{id}/members` | POST | Agregar miembro al grupo |
| `/groups/{id}/members/{uid}` | DELETE | Eliminar miembro del grupo |
| `/conversations/{id}/messages/reply` | POST | Enviar respuesta a un mensaje (text, reply_to_id) |
| `/conversations/{id}/pinned` | GET | Listar mensajes fijados |
| `/conversations/{id}/cursors` | GET | Listar todos los cursores (para grupos) |
| `/messages/{id}/reactions` | POST | Agregar reaccion (emoji) |
| `/messages/{id}/reactions/{emoji}` | DELETE | Eliminar reaccion |
| `/messages/{id}/forward` | POST | Reenviar mensaje a otra conversacion |
| `/messages/{id}/pin` | POST | Fijar mensaje |
| `/messages/{id}/pin` | DELETE | Desfijar mensaje |
| `/messages/{id}` | PUT | Editar mensaje (text) — ventana de 10 minutos |

### WebSocket

| Tipo | Direccion | Descripcion |
|------|-----------|-------------|
| `send_message` | cliente -> servidor | Enviar mensaje nuevo |
| `delivery_ack` | cliente -> servidor | Confirmar recepcion hasta SeqID N |
| `read_ack` | cliente -> servidor | Confirmar lectura hasta SeqID N |
| `new_message` | servidor -> cliente | Mensaje nuevo en una conversacion |
| `status_update` | servidor -> cliente | El otro usuario leyo/recibio hasta N |
| `message_sent` | servidor -> cliente | Confirmacion de mensaje enviado por WS |
| `reaction_update` | servidor -> cliente | Reaccion agregada/eliminada en un mensaje |
| `message_edited` | servidor -> cliente | Mensaje editado en una conversacion |
| `message_pinned` | servidor -> cliente | Mensaje fijado/desfijado |
| `member_added` | servidor -> cliente | Miembro agregado a un grupo |
| `member_removed` | servidor -> cliente | Miembro eliminado de un grupo |

---

## Orden de implementacion

```
Fase 1: Usuarios            ✅ IMPLEMENTADO
Fase 2: Conversaciones      ✅ IMPLEMENTADO
Fase 3: Secuencias          ✅ IMPLEMENTADO
Fase 4: Cursores            ✅ IMPLEMENTADO
Fase 5: Estado derivado     ✅ IMPLEMENTADO
Fase 6: WebSocket           ✅ IMPLEMENTADO
Fase 7: Delivery ACK        ✅ IMPLEMENTADO
Fase 8: Integracion         ✅ IMPLEMENTADO (con frontend Svelte 5)
Fase 9: Grupos              ✅ IMPLEMENTADO
Fase 10: Respuestas         ✅ IMPLEMENTADO
Fase 11: Reacciones         ✅ IMPLEMENTADO
Fase 12: Reenvio            ✅ IMPLEMENTADO
Fase 13: Mensajes fijados   ✅ IMPLEMENTADO
Fase 14: Edicion            ✅ IMPLEMENTADO
Fase 15: Mejoras de UX      ✅ IMPLEMENTADO
```

Todas las fases estan completas. El sistema funciona de punta a punta con lectura progresiva, debounce optimizado, read receipt avatars, scroll al primer mensaje no leido, grupos, respuestas, reacciones, reenvio, fijado, edicion y agrupacion visual de mensajes.

---

## Compatibilidad y migracion

- Los endpoints REST viejos (`POST /messages`, `GET /messages`, `DELETE /messages/{id}`) fueron eliminados. Solo existen los endpoints por conversacion.
- El frontend usa exclusivamente los endpoints nuevos + WebSocket.
- Los repos disk (JSON) y SQLite fueron eliminados. Solo queda memory.
- El servidor gRPC y dual fueron eliminados.

---

## Verificacion de la arquitectura

Despues de implementar cada fase, verificar:

1. `domain/` compila sin importar nada de `client/`.
2. Se puede correr el sistema con repo memory (para tests) o sqlite (para uso real) sin cambiar domain.
3. Se puede correr con REST solo, o con REST + WebSocket, sin cambiar domain.
4. Las interfaces en domain describen lo que el dominio necesita, no lo que la infraestructura ofrece.
5. Las entidades tienen comportamiento (validacion, reglas de avance de cursores), no son solo structs de datos.
