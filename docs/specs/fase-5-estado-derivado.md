# Fase 5 — Estado Derivado de Mensajes

## Objetivo

Esta fase introduce la lógica para calcular el estado visible de cada mensaje (`enviado`, `entregado`, `leido`) en tiempo de consulta, comparando el `seq_id` del mensaje contra los cursores del receptor. El estado nunca se almacena como campo en la base de datos; es siempre una propiedad derivada. Esto garantiza que el estado refleje siempre la realidad actual de los cursores sin necesidad de migraciones ni actualizaciones masivas.

## Estado: Incompleto

## Dependencias: Fase 4

---

## Comportamiento del sistema

### 1. Función pura de derivación de estado

El sistema cuenta con una función pura `DeriveStatus(msg Message, requestingUserID string, otherCursor ReadCursor, receiverReceiptsEnabled bool) → "sent"|"delivered"|"read"` definida en `domain/message/status.go`. Recibe el mensaje completo (incluyendo `Message.SeqID` y `Message.SenderID`), el identificador del usuario que realiza la consulta, el cursor del otro participante (campos `ReadCursor.LastReadSeq` y `ReadCursor.LastDeliveredSeq`) y el flag de recibos. Calcula y devuelve el estado visible sin ningún efecto secundario.

Las reglas de cálculo son las siguientes:

1. Si `Message.SenderID != requestingUserID` (el que consulta no es el emisor), el estado devuelto es siempre `"leido"`. El receptor siempre ve sus mensajes recibidos como leídos.
2. Si el mensaje es propio, `receiverReceiptsEnabled=true` y `Message.SeqID <= ReadCursor.LastReadSeq`, el estado es `"leido"`.
3. Si el mensaje es propio y `Message.SeqID <= ReadCursor.LastDeliveredSeq`, el estado es `"entregado"`.
4. Si no se cumple ninguna condición anterior, el estado es `"enviado"`.

Cuando `receiverReceiptsEnabled=false`, el estado máximo que puede ver el emisor es `"entregado"`, aunque `ReadCursor.LastReadSeq` esté avanzado.

### 2. Errores de dominio transversales

El sistema define dos errores de dominio reutilizables por todas las operaciones que requieren membresía, declarados en `domain/`:

- `ErrForbidden`: se devuelve cuando el usuario no es participante de la conversación.
- `ErrNotFound`: se devuelve cuando la conversación no existe.

Los handlers HTTP en `client/server/rest/handler.go` mapean estos errores a los códigos HTTP correspondientes: `ErrForbidden` → HTTP 403 y `ErrNotFound` → HTTP 404.

### 3. Verificación de participación

Antes de ejecutar cualquier operación sobre una conversación, el servicio invoca el método interno `assertParticipant(conv Conversation, userID string) error`. Para conversaciones 1:1 comprueba si `userID` coincide con `Conversation.Participant1` o `Conversation.Participant2`. Para grupos comprueba si aparece en `Conversation.Members`. Si la conversación no existe devuelve `ErrNotFound`; si existe pero el usuario no es miembro devuelve `ErrForbidden`.

### 4. Endpoint de mensajes con estado calculado

El endpoint `GET /conversations/{id}/messages` (HTTP 200 en éxito, 403 si no participante, 404 si la conversación no existe) devuelve cada mensaje con un campo `status` calculado. El handler identifica al usuario que consulta mediante la cabecera `X-User-ID`, determina quién es el otro participante, carga el cursor de ese otro participante una sola vez llamando a `CursorRepository.GetByUserAndConversation(userID, convID)`, y aplica `DeriveStatus` a cada mensaje en la iteración. El cursor se carga una única vez por consulta, no una vez por mensaje.

Ejemplo de un elemento en la respuesta:


> *[Architectural Note: Detailed implementation code for json omitted. This section defines the protocol, state transitions, and expected interactions within the system.]*


### 5. Orquestación mediante Caso de uso (`app/`)

`Caso de uso (`app/`)` actúa como orquestador único que recibe por inyección de dependencias las interfaces `MessageRepository`, `ConversationRepository`, `CursorRepository` y `UserRepository`, todas definidas en `domain/`. Toda la lógica de negocio reside en `domain/`, que no importa nada de `client/`.

---

## Reglas de negocio

- El estado de un mensaje es siempre derivado en tiempo de consulta por `DeriveStatus`, nunca persistido como campo en la base de datos.
- Los mensajes recibidos (`Message.SenderID != requestingUserID`) siempre aparecen con estado `"leido"` para quien los consulta.
- Si `receiverReceiptsEnabled=false`, el emisor ve como máximo `"entregado"`, aunque `ReadCursor.LastReadSeq` esté avanzado.
- El cursor que se pasa a `DeriveStatus` es el del otro participante (`ReadCursor` del receptor), nunca el del solicitante.
- `CursorRepository.GetByUserAndConversation` se llama una única vez por solicitud para evitar N+1 consultas.
- `ErrForbidden` (HTTP 403) se devuelve a cualquier usuario que intente consultar una conversación donde no participa.
- `ErrNotFound` (HTTP 404) se devuelve cuando la conversación no existe.
- `domain/` compila sin importar ningún paquete de `client/`.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Al recibir del backend la lista de mensajes (ya inyectada con sus respectivos "status": sent, delivered, read), `app.js` delega la responsabilidad visual de mostrar estas tildes a los componentes de UI.
- Si por medio de SSE o WebSockets recibe una actualización de que el cursor del destinatario avanzó, `app.js` debe recalcular localmente qué mensajes previos pasan a cambiar de estado (p. ej. de entregado a leído), ubicar esos divs en el DOM (o recrear todas las burbujas mediante map y `createMessageBubble`) y actualizar la vista.

**Uso de átomos en la vista:**
- **`MessageStatus`**: Al construir una burbuja con `createMessageBubble(msg, opts)`, internamente (o desde fuera componiendo strings), se invoca a **`createMessageStatus(status)`** (situado en `atoms/MessageStatus/`). 
- Esta función `createMessageStatus` devuelve el HTML del SVG correspondiente: un tilde gris (sent), dos tildes grises (delivered) o dos tildes azules (read).
- Solo se muestra este átomo si el mensaje fue enviado por nuestro usuario (`msg.sender_id === window.currentUser.id`). Los mensajes recibidos de otros no muestran tildes.

## Definition of Done

- [ ] `DeriveStatus` existe en `domain/message/status.go` como función pura.
- [ ] `GET /conversations/{id}/messages` devuelve estados correctos según cursores.
- [ ] Hay tests unitarios de `DeriveStatus` para `leido`, `entregado`, `enviado` y mensaje recibido.
- [ ] `domain/` compila sin importar `client/`.
