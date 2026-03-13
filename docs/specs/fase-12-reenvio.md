# Fase 12 — Reenvío de Mensajes

## Objetivo

Esta fase permite que un usuario reenvíe un mensaje existente hacia otra conversación en la que también sea participante. El mensaje reenviado es un mensaje nuevo en la conversación destino con el texto original y una marca que indica que fue reenviado. El mensaje original no se modifica. El usuario debe ser participante en ambas conversaciones para poder realizar la operación.

## Estado: Incompleto

## Dependencias: Fase 2 (entidad Message), Fase 3 (envío de mensajes), Fase 5 (WebSocket)

---

## Comportamiento del sistema

### 1. Reenviar un mensaje

1. El usuario selecciona un mensaje y elige la opción "Reenviar". A continuación, aparece un selector de conversaciones donde puede elegir el destino.
2. El cliente envía al servidor el identificador del mensaje a reenviar y el identificador de la conversación destino.
3. El servidor valida que el usuario es participante en la conversación de origen del mensaje y en la conversación destino. Si no cumple alguna de las dos condiciones, la operación es rechazada con error de autorización.
4. El servidor crea un nuevo mensaje en la conversación destino con el texto del mensaje original, el `sender_id` del usuario que reenvía, y la marca `forwarded: true`.
5. El nuevo mensaje obtiene un `seq_id` propio dentro de la conversación destino y participa normalmente en el sistema de cursores y estados.
6. El mensaje original no se modifica en ningún aspecto.
7. Los participantes de la conversación destino reciben el mensaje reenviado en tiempo real a través del evento `new_message` por WebSocket.

### 2. Reenvío de un mensaje ya reenviado

1. Si el mensaje que se reenvía ya tiene `forwarded: true`, el nuevo mensaje también tendrá `forwarded: true`.
2. No se introduce una marca adicional ni se anida el indicador (no existe "Reenviado de reenviado"); la etiqueta siempre es simplemente "Reenviado".

### 3. Visualización del mensaje reenviado

1. El mensaje reenviado muestra la etiqueta "Reenviado" encima del texto de la burbuja.
2. La etiqueta aparece en ambos contextos: en la conversación origen (si el usuario que reenvió la ve) y en la conversación destino.
3. El contenido del mensaje y los estilos de la burbuja son idénticos a los de un mensaje ordinario, salvo por la etiqueta.

---

## Reglas de negocio

- El usuario debe ser participante en la conversación de origen del mensaje para poder reenviarlo.
- El usuario debe ser participante en la conversación destino para poder enviar el reenvío.
- El mensaje reenviado es un mensaje nuevo con `seq_id` propio en la conversación destino.
- El campo `forwarded: true` persiste en el nuevo mensaje independientemente de si el original también era reenviado.
- El mensaje original permanece sin modificaciones tras la operación de reenvío.
- No existe la noción de "Reenviado de reenviado": la etiqueta siempre es "Reenviado".
- El reenvío de un mensaje eliminado (tombstone) es rechazado: no se puede reenviar contenido que ya no existe.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Al clickear en la opción "Reenviar" del menú contextual de un mensaje, `app.js` abre una vista modal (creada con HTML básico, manejada mediante `display: block/none`).
- En ese modal, itera localmente sobre la cache de la lista de conversaciones y llama a `createParticipantItem(...)` nuevamente para re-escribir un string de listado simplificado con checkboxes de selección.
- Al confirmar el reenvío, recopila la lista de `conversation_id` tildados y dispara llamadas `POST` ciclando sobre ellas anexando al body un `forwarded_from: message_id`.

**Uso de moléculas en la vista:**
- **`MessageBubble` (`molecules/MessageBubble/`)**: La burbuja inyecta un pequeño indicador superior estático si se detecta el flag `is_forwarded` (o si viene acompañado del origin_name). Generalmente muestra un icono de flecha "↪ Reenviado". Esto funciona puramente actualizando el template en JS sin afectar el árbol lógico ni usar *stores* reactivos. 
- A nivel del modal de selección, se reutiliza el CSS de `ParticipantItem`, permitiendo al usuario final ver un patrón homogéneo de UI sin duplicar selectores para las avatares.

## Definition of Done

- [ ] `POST /messages/{id}/forward` valida que el usuario es participante en la conversación origen y en la destino.
- [ ] El reenvío crea un nuevo mensaje con `forwarded: true` y `seq_id` propio en la conversación destino.
- [ ] El mensaje original no se modifica tras el reenvío.
- [ ] Los participantes de la conversación destino reciben el mensaje en tiempo real via `new_message`.
- [ ] Reenviar un mensaje ya reenviado produce `forwarded: true` sin anidamiento adicional.
- [ ] La UI muestra la etiqueta "↩ Reenviado" en cualquier mensaje con `forwarded: true`.
- [ ] El selector de conversaciones en el frontend muestra todas las conversaciones del usuario.
