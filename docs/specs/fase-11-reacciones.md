# Fase 11 — Reacciones

## Objetivo

Esta fase permite que los participantes de una conversación reaccionen a mensajes con emojis. Las reacciones son metadata del mensaje: no generan nuevos mensajes, no afectan el sistema de secuencias ni los cursores, y no incrementan el conteo de no leídos. Todos los participantes ven los cambios en las reacciones en tiempo real a través de WebSocket.

## Estado: Incompleto

## Dependencias: Fase 2 (entidad Message), Fase 3 (envío), Fase 5 (WebSocket)

---

## Comportamiento del sistema

### 1. Agregar y quitar reacciones (toggle)

1. Un participante puede reaccionar a cualquier mensaje de la conversación seleccionando un emoji.
2. La operación es un toggle: si el usuario ya reaccionó con ese emoji al mensaje, la reacción se elimina; si no reaccionó, se agrega.
3. Un usuario puede tener múltiples emojis distintos en el mismo mensaje (por ejemplo, reaccionar con "👍" y con "❤️" al mismo mensaje).
4. Está permitido que distintos usuarios reaccionen con el mismo emoji; el contador aumenta con cada usuario que lo hace.
5. Las reacciones se almacenan como parte del mensaje: una colección que mapea cada emoji a la lista de usuarios que lo usaron.

### 2. Notificación en tiempo real

1. Al agregar o quitar una reacción, el servidor emite un evento `reaction_update` a todos los participantes de la conversación.
2. El evento incluye el mensaje actualizado con la colección completa de reacciones, de modo que el cliente puede actualizar la burbuja directamente sin calcular diferencias.
3. El evento `reaction_update` no se procesa como un mensaje nuevo y no incrementa el conteo de no leídos de ningún participante.

### 3. Visualización

1. Las reacciones de un mensaje se muestran como pastillas (pills) debajo de la burbuja, con el emoji y el conteo de usuarios que lo usaron.
2. Si ningún usuario ha reaccionado a un mensaje, no se muestran pastillas.
3. Las pastillas propias (aquellas que incluyen al usuario actual) aparecen visualmente destacadas respecto a las de otros.

---

## Reglas de negocio

- Solo los participantes de la conversación pueden reaccionar a sus mensajes.
- La operación es toggle por usuario y emoji: agregar la misma reacción dos veces equivale a agregarla y luego quitarla.
- Las reacciones no modifican el `seq_id` del mensaje ni generan un nuevo mensaje.
- Las reacciones no afectan el sistema de cursores ni el conteo de no leídos.
- Un evento `reaction_update` no cuenta como mensaje nuevo para ningún fin.
- El conjunto de emojis disponibles es fijo para el MVP (no se ofrece el selector completo de Unicode).
- Cada emoji se almacena y compara en su representación canónica (NFC) para evitar duplicados por codificación.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Delegar eventos de ratón (`mouseover`/`mouseleave`) sobre los nodos de los mensajes para desplegar un "Emoji Picker" flotante sin frameworks complejos.
- Al seleccionar una reacción, interceder el evento de click sobre el emoji y disparar un `POST /messages/{id}/reactions` (o WS) al backend con la emoción codificada.
- Detectar eventos vía WebSocket con `type: "reaction_added"` o `reaction_removed` para actualizar el contador en caliente y recompilar la burbuja del DOM.

**Uso de moléculas en la vista:**
- **`MessageBubble` (`molecules/MessageBubble/`)**: Se actualiza `createMessageBubble` para aceptar un array de "reacciones agrupadas". De ser necesario, se renderizan pequeños "badges" en el margen inferior en formato `<span class="reaction-badge">😀 2</span>`. Se colorean de azul/borde especial si el usuario actual (`currentUser.id`) forma parte de ese grupo para proveer *feedback* visual de que ha reaccionado.
- Adicionalmente, el frontend maneja la lógica para "des-reaccionar" si un usuario hace click sobre su propia bolita de reacción inyectada en el DOM, orquestando el request inverso (`DELETE`).

## Definition of Done

- [ ] Agregar y quitar reacciones funciona como toggle por usuario y emoji.
- [ ] Distintos usuarios pueden reaccionar con el mismo emoji; el conteo acumula correctamente.
- [ ] Las reacciones se notifican en tiempo real a todos los participantes via `reaction_update`.
- [ ] `reaction_update` no incrementa el conteo de no leídos ni genera mensaje nuevo.
- [ ] Las pastillas propias se muestran resaltadas respecto a las de otros.
- [ ] Un no-participante recibe error de autorización al intentar reaccionar.
- [ ] La concurrencia en reacciones simultáneas no produce pérdida de datos.
