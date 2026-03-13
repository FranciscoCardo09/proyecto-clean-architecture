# Fase 10 — Respuestas (Replies)

## Objetivo de la fase

Permitir que un usuario responda a un mensaje específico dentro de la conversación. La respuesta es un mensaje normal con un campo extra (`reply_to_id`) que referencia al mensaje original.

## Estado: Incompleto

## Tareas

- [ ] **Campo `ReplyToID string` en la entidad `Message`**
  - Descripción: agregar el campo a la entidad. Vacío si no es respuesta. El constructor sigue siendo el mismo; `ReplyToID` se asigna después de construir o en `SendReply`.
  - Criterios de aceptación: un mensaje con `ReplyToID = ""` es un mensaje normal. La entidad no tiene lógica especial por este campo.
  - Dependencias: Fase 2.

- [ ] **`ChatService.SendReply(senderID, convID, text, replyToID string) (Message, error)`**
  - Descripción: valida que `replyToID` existe en la misma conversación, crea el mensaje con el campo poblado, lo guarda y notifica.
  - Criterios de aceptación: `SendReply` con `replyToID` inexistente devuelve `ErrMessageNotFound`. La respuesta creada tiene su propio `seq_id` y participa normalmente en cursores y estado.
  - Dependencias: MessageRepository.GetByID, ChatService.

- [ ] **Endpoint `POST /conversations/{id}/messages/reply`**
  - Descripción: recibe `{"text": "...", "reply_to_id": "msg-uuid"}`. Devuelve el nuevo mensaje con el campo `replied_message` (sender_name + texto del mensaje original) en la respuesta JSON.
  - Criterios de aceptación: la respuesta incluye el mensaje creado más `replied_message: {sender_name, text}` del mensaje original. Si el mensaje original tiene `Deleted = true`, `replied_message.text` es `""` y se muestra "Este mensaje fue eliminado".
  - Dependencias: ChatService.SendReply, UserRepository.

- [ ] **Frontend: barra de respuesta (reply bar)**
  - Descripción: al tocar "Responder" en un mensaje, aparece una barra debajo del input con la cita del mensaje. Al enviar, el frontend llama al endpoint de reply.
  - Criterios de aceptación: la barra muestra el nombre del autor original y los primeros N caracteres del texto. Cerrar la barra cancela la respuesta. La respuesta se envía correctamente.
  - Dependencias: endpoint reply.

- [ ] **Frontend: visualización de cita en burbuja**
  - Descripción: `MessageBubble` muestra la cita del mensaje original dentro de la burbuja de respuesta. Al tocar la cita, el chat scrollea al mensaje original.
  - Criterios de aceptación: la cita muestra nombre + fragmento del texto original. Si el mensaje original fue eliminado, muestra "Este mensaje fue eliminado" en la cita.
  - Dependencias: campo `replied_message` en la respuesta del servidor.

## Posibles errores en esta fase

1. **Reply a mensaje de otra conversación**: el `reply_to_id` referencia un mensaje de una conversación diferente.
2. **Scroll a mensaje original fallido**: el mensaje original no está en el DOM porque está fuera de la ventana cargada (paginación futura).
3. **La respuesta rompe la agrupación visual**: si hay varias respuestas consecutivas del mismo usuario, ¿se agrupan? Una respuesta siempre tiene la barra de cita que actúa como encabezado visual, haciéndola confusa si no muestra el nombre.

## Soluciones propuestas

1. El servicio busca el mensaje original con `MessageRepository.GetByID(replyToID)` y verifica que `msg.ConversationID == convID`. Si no coincide, `ErrMessageNotFound`.
2. Al tocar la cita, buscar el elemento DOM por `data-seq-id`. Si no está en el DOM, hacer `GET /conversations/{id}/messages` filtrado para incluir ese seq_id y scrollear después de renderizar.
3. Las respuestas siempre muestran el encabezado (nombre + avatar) aunque sean consecutivas del mismo emisor. La cita actúa como separador visual natural.

## Errores de seguridad, límites y abuso (pendiente)

1. **Referencia inválida de mensaje padre**: aceptar reply a mensajes inexistentes o no visibles.
2. **Cruce de conversación**: permitir responder a mensaje de otra conversación.
3. **Payload malicioso**: no sanear contenido ni metadatos de respuesta.
4. **Abuso de anidamiento**: no limitar profundidad o volumen de respuestas.
5. **Falta de trazabilidad**: no auditar edición/borrado en hilos de respuesta.

## Definition of Done

- [ ] Responder a un mensaje muestra la cita en la burbuja del receptor.
- [ ] Tocar la cita hace scroll al mensaje original.
- [ ] Respuesta a mensaje eliminado muestra "Este mensaje fue eliminado" en la cita.
- [ ] Reply a mensaje de otra conversación devuelve error 404/400.
- [ ] La respuesta tiene su propio `seq_id` y actualiza los cursores normalmente.
