# Fase 7 — Delivery ACK

## Objetivo

Esta fase introduce el estado intermedio `entregado` (doble tic gris) entre `enviado` y `leido`. Cuando el dispositivo del receptor descarga un mensaje, envía automáticamente un `delivery_ack` por WebSocket sin ninguna acción del usuario. El servidor avanza el cursor de entrega del receptor y notifica al emisor del cambio de estado. Esto permite que el emisor sepa que el mensaje llegó al dispositivo aunque el receptor no haya abierto el chat.

## Estado: Incompleto

## Dependencias: Fase 6

---

## Comportamiento del sistema

### 1. Envío automático de delivery_ack

Cuando el servidor emite un evento `new_message` a un cliente conectado, ese cliente responde inmediatamente con un evento `delivery_ack` por la misma conexión WebSocket. El envío ocurre antes de cualquier interacción del usuario con el mensaje. No se requiere que la conversación esté abierta ni que el usuario vea el mensaje.

El payload que envía el cliente al servidor tiene la siguiente forma:


> *[Architectural Note: Detailed implementation code for json omitted. This section defines the protocol, state transitions, and expected interactions within the system.]*


### 2. Procesamiento del delivery_ack en el servidor

Cuando el servidor recibe un `delivery_ack`, actualiza el cursor de entrega del receptor usando la lógica `max(valor_actual, valor_recibido)`. El cursor nunca retrocede: si el cursor actual ya está en 60 y llega un ACK con seq 55, el cursor permanece en 60. Tras actualizar el cursor, el servidor emite un evento `status_update` al emisor original de los mensajes afectados.

### 3. Propagación al emisor

El emisor recibe el evento `status_update` y actualiza el estado visible de sus mensajes en la lista local. Los mensajes cuyo `seq_id` sea menor o igual al nuevo `LastDeliveredSeq` pasan a mostrar `"entregado"` en la interfaz.

### 4. Comportamiento al reconectar

Si el usuario estaba desconectado cuando llegaron mensajes nuevos, al reconectar recibirá esos mensajes mediante la sincronización de reconexión. En ese momento envía `delivery_ack` para los mensajes recibidos, igual que lo haría si hubiera estado conectado. El emisor verá el cambio de estado cuando eso ocurra.

### 5. Diferencia con read_ack

El `delivery_ack` es automático y ocurre en cuanto el dispositivo descarga el mensaje. El `read_ack` es distinto: solo se envía cuando el usuario abre la conversación y desplaza la vista hasta el mensaje (flujo descrito en la Fase 8). Estos dos eventos son independientes y se procesan por separado en el servidor.

---

## Reglas de negocio

- El `delivery_ack` se envía automáticamente al recibir `new_message`, nunca manualmente por el usuario.
- El cursor de entrega solo puede avanzar; nunca retrocede ante un ACK con seq inferior al actual.
- El servidor aplica `max(cursor_actual, seq_recibido)` al actualizar el cursor de entrega.
- Si el usuario estaba desconectado cuando llegó el mensaje, el `delivery_ack` se envía al reconectar y recibir los mensajes pendientes.
- El `delivery_ack` solo puede enviarlo un participante legítimo de la conversación; se rechaza si el usuario no es participante.
- El servidor notifica el `status_update` al emisor del mensaje, no al receptor que envió el ACK.
- El `delivery_ack` no implica que el usuario haya visto el mensaje; eso corresponde al `read_ack`.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Al procesar el evento `ws.onmessage` descubriendo un objeto con type "message_new", el frontend en `app.js` independientemente de si el cliente está mirando o no el chat, emite inmediatamente un mensaje por el websocket de tipo "delivery_ack", enviando en el payload la conv_id y el `seq_id` del último mensaje desencriptado.
- Si el cliente tenía la conexión muerta y vuelve a inicializar `WebSocket()` o hace fetch vía HTTP (`/messages`), al terminar su iteración de dibujado y armado al DOM de mensajes entrantes, recopila el `seq_id` más alto de `last_delivered` pendiente y emite vía FETCH `/cursor` o WS para sincronizar al backend su acuso de recibo.

Esto asegura que sin interacción humana (sin botones ni frameworks), `app.js` automatiza los ACKs rellenando el ciclo de vida del *Double Check Gris* (`MessageStatus` en "delivered").

## Definition of Done

- [ ] Juan recibe mensajes nuevos sin abrir el chat. Pedro ve ✓✓ gris.
- [ ] Juan abre el chat y ve los mensajes. Pedro ve ✓✓ azul.
- [ ] `delivery_ack` con seq menor al cursor actual no retrocede el cursor.
- [ ] Al reconectar, el cliente envía `delivery_ack` con el seq más alto recibido.
