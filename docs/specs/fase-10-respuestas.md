# Fase 10 — Respuestas (Replies)

## Objetivo

Esta fase permite que un usuario responda a un mensaje específico dentro de una conversación. La respuesta es un mensaje ordinario enriquecido con una referencia al mensaje original. El sistema muestra una cita del mensaje original dentro de la burbuja de la respuesta, y permite navegar al mensaje citado con un clic.

## Estado: Incompleto

## Dependencias: Fase 2 (entidad Message), Fase 3 (envío de mensajes)

---

## Comportamiento del sistema

### 1. Crear una respuesta

1. Al responder a un mensaje, el cliente envía el texto de la respuesta junto con el `reply_to_id` del mensaje original.
2. El servidor valida que el mensaje referenciado existe y pertenece a la misma conversación. Si el `reply_to_id` hace referencia a un mensaje de una conversación distinta, la operación es rechazada.
3. La respuesta es un mensaje ordinario con su propio `seq_id` y participa normalmente en el sistema de cursores y estados.
4. El servidor devuelve el nuevo mensaje junto con los datos del mensaje original (`replied_message`) para que el cliente pueda mostrar la cita sin necesidad de una segunda petición.

Ejemplo de datos del mensaje original incluidos en la respuesta:
```json
{ "sender_name": "Ana", "text": "¿Quedamos a las 5?" }
```

### 2. Respuesta a un mensaje eliminado (tombstone)

1. Si el mensaje original fue eliminado, el campo `text` del mensaje original en el historial se conserva tal como estaba en el momento de enviar la respuesta (historial inmutable).
2. Al mostrar la cita dentro de la burbuja de respuesta, si el mensaje original está marcado como eliminado, la cita muestra un indicador de "Este mensaje fue eliminado" en lugar del texto original.
3. La referencia por `reply_to_id` sigue siendo válida aunque el mensaje original haya sido eliminado.

### 3. Navegación a la cita

1. Al pulsar sobre la cita dentro de una burbuja de respuesta, el sistema desplaza la vista hasta el mensaje original.
2. La navegación se realiza buscando el elemento del DOM con el atributo `data-seq-id` correspondiente al mensaje original.
3. Si el mensaje original no está visible en el viewport (por estar fuera de la ventana cargada), el sistema lo carga y luego desplaza la vista.

---

## Reglas de negocio

- Solo se puede responder a mensajes de la misma conversación. Referenciar un mensaje de otra conversación es un error.
- Se puede responder a cualquier mensaje de la conversación: propio, ajeno o de grupos.
- Si el mensaje original es un tombstone (eliminado), la referencia sigue siendo válida pero la cita muestra el indicador de mensaje eliminado.
- La respuesta obtiene su propio `seq_id` mayor al del mensaje referenciado.
- Una respuesta no es diferente de un mensaje ordinario en cuanto a cursores, estado y unread count.
- No existe anidamiento de respuestas: una respuesta a otra respuesta referencia el mensaje inmediato anterior, no crea una jerarquía.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Delegar un EventListener sobre el DOM de los mensajes para detectar el "Click derecho" o "Doble click", que despliegue el menú de acciones con la opción "Responder".
- Al interactuar con "Responder", retener en memoria de `app.js` (`window.activeReply` por ejemplo) el JSON del mensaje original apuntado. 
- Transicionar el payload en POST o WS adjuntando esa metadata (`reply_to`) al mandar el mensaje definitivo y de forma síncrona limpiar la variable local.

**Uso de moléculas en la vista:**
- **`InputBar` (`molecules/InputBar/`)**: Cuando un usuario da click en "Responder", `app.js` instruye a regenerar o inyectar HTML (`insertAdjacentHTML`) por *encima* del input de texto de la barra. Este banner muestra el nombre de a quién respondés y un extracto de su texto, sumado a un "botón X" que limpia el DOM y purga el respectivo State global de reply.
- **`MessageBubble` (`molecules/MessageBubble/`)**: La función constructora es actualizada en su firma (`createMessageBubble(msg, opts)`). Si el nodo `msg.reply_to` tiene data adjunta proveniente del backend, internamente devuelve un `<div class="reply-wrapper">` encimado al span del texto, pintando un cuadro recuadrado y opaco referenciando al mensaje. Idealmente, envuelve su texto en un `<a href="#msg-id">` para permitir click y auto-scroll hacia la historia.

## Definition of Done

- [ ] Responder a un mensaje crea un nuevo mensaje con `reply_to_id` y `seq_id` propio.
- [ ] El servidor valida que el mensaje referenciado pertenece a la misma conversación.
- [ ] La respuesta JSON incluye `replied_message` con los datos del mensaje original.
- [ ] La cita en la burbuja de respuesta permite navegar al mensaje original con un clic.
- [ ] Respuesta a un mensaje eliminado muestra "Este mensaje fue eliminado" en la cita.
- [ ] Cancelar la `reply bar` limpia la referencia sin enviar el mensaje.
- [ ] El `seq_id` de la respuesta es siempre mayor al del mensaje referenciado.
