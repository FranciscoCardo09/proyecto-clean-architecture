# Fase 13 — Mensajes Fijados (Pinning)

## Objetivo de la fase

Permitir que los participantes de una conversación fijen mensajes relevantes para acceso rápido. Los mensajes fijados son accesibles desde un panel dedicado sin necesidad de buscar en el historial.

## Estado: Incompleto

## Tareas

- [ ] **Campo `Pinned bool` en la entidad `Message`**
  - Descripción: agregar el campo. `false` por defecto. El fijado es un toggle: fijar dos veces un mensaje lo desfija.
  - Criterios de aceptación: después de `PinMessage(msgID)`, `msg.Pinned = true`. Después de `UnpinMessage(msgID)`, `msg.Pinned = false`. No afecta `seq_id` ni estado.
  - Dependencias: Fase 2.

- [ ] **`ChatService.PinMessage(userID, messageID string) error` y `UnpinMessage`**
  - Descripción: `PinMessage` carga el mensaje, verifica que el usuario es participante de la conversación, asigna `Pinned = true` y guarda. `UnpinMessage` hace lo mismo con `Pinned = false`.
  - Criterios de aceptación: un no-participante no puede fijar mensajes (error de autorización). Fijar un mensaje ya fijado es idempotente (devuelve nil).
  - Dependencias: MessageRepository.GetByID, MessageRepository.Update, ConversationRepository.

- [ ] **Endpoints REST de pinning**
  - Descripción: `POST /messages/{id}/pin` y `DELETE /messages/{id}/pin`.
  - Criterios de aceptación: `POST /pin` devuelve 200 con el mensaje actualizado. `DELETE /pin` devuelve 200. Ambos notifican via WS. Sólo participantes pueden operar.
  - Dependencias: ChatService.PinMessage/UnpinMessage, Notifier.

- [ ] **Endpoint `GET /conversations/{id}/pinned`**
  - Descripción: devuelve todos los mensajes con `Pinned = true` de la conversación, ordenados por `seq_id` descendente.
  - Criterios de aceptación: solo accesible para participantes de la conversación. Incluye tombstones (mensajes eliminados que estaban fijados).
  - Dependencias: MessageRepository (nuevo método o filtro en GetByConversation).

- [ ] **Notificación `message_pinned` via WebSocket**
  - Descripción: al fijar o desfijar, todos los participantes reciben `{"type": "message_pinned", "message_id": "...", "pinned": true/false, "pinned_by": "pedro"}`.
  - Criterios de aceptación: Juan fija un mensaje. Pedro ve actualizado su panel de fijados en tiempo real sin recargar.
  - Dependencias: Notifier.NotifyMessagePinned.

- [ ] **Frontend: panel de mensajes fijados**
  - Descripción: panel lateral o modal accesible desde el header del chat. Lista los mensajes fijados. Cada entrada tiene botón para ir al mensaje y botón para desfijar.
  - Criterios de aceptación: tocar "ir al mensaje" hace scroll hasta el elemento en el chat. La lista se actualiza en tiempo real al recibir `message_pinned`.
  - Dependencias: `GET /conversations/{id}/pinned`, WS message_pinned.

## Posibles errores en esta fase

1. **`GetPinned` no implementado en el repositorio**: el endpoint llama `GetByConversation` y filtra en memoria en el servicio (ineficiente).
2. **Panel no actualizado al recibir `message_pinned`**: el usuario tiene el panel abierto y no ve el cambio hasta que lo cierra y lo reabre.
3. **Scroll a mensaje fijado fuera del DOM**: el mensaje está en una parte del historial que no está cargada.
4. **Fijar mensaje eliminado (tombstone)**: el endpoint de pin no verifica `Deleted = true`.

## Soluciones propuestas

1. Agregar `GetPinned(conversationID string) ([]Message, error)` al `MessageRepository` o implementar el filtro en el método existente. Preferir query dedicada sobre filtro en memoria.
2. El handler de `message_pinned` en el frontend llama a `refreshPinnedMessages()` si el panel está abierto.
3. Al tocar el botón en el panel, primero intentar scroll a `[data-seq-id="${msg.seq_id}"]`. Si no está en el DOM, cargar el contexto alrededor de ese seq_id y luego scrollear.
4. En `PinMessage`, verificar `if msg.Deleted { return ErrMessageDeleted }`. No permitir fijar tombstones.

## Errores de seguridad, límites y abuso (pendiente)

1. **Fijado sin permisos**: permitir pin/unpin a usuarios sin rol habilitado.
2. **Abuso de fijados**: no limitar cantidad de mensajes fijados por conversación.
3. **Referencia inválida**: fijar mensajes borrados o de otra conversación.
4. **Inconsistencia de estado**: condiciones de carrera en operaciones concurrentes.
5. **Sin trazabilidad administrativa**: no registrar quién fijó/desfijó y cuándo.

## Definition of Done

- [ ] `GET /conversations/{id}/pinned` devuelve solo mensajes fijados.
- [ ] Fijar y desfijar notifica a todos los participantes en tiempo real.
- [ ] El panel de fijados se actualiza en tiempo real.
- [ ] Tocar un mensaje fijado hace scroll al mensaje en el historial.
- [ ] No se pueden fijar mensajes de otra conversación.
- [ ] No se pueden fijar tombstones.
