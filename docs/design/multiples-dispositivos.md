# Múltiples Dispositivos

## Objetivo

Garantizar que un usuario que usa el chat desde varios dispositivos (teléfono, computadora, tablet) tenga una experiencia consistente: los mensajes leídos en un dispositivo se marcan en todos, los badges de no leídos se sincronizan, y el historial es idéntico en todas partes.

## Problema que resuelve

Sin sincronización entre dispositivos, el usuario lee un mensaje en el teléfono y cuando abre la computadora el badge sigue marcando no leído. O envía un mensaje desde mobile y en la computadora no aparece hasta que recarga. Esto genera confusión y pérdida de confianza en el sistema.

---

## Diseño funcional

### Principio base: el estado es por usuario, no por dispositivo

Toda la información relevante (cursores de lectura, preferencias, presencia) vive a nivel de usuario en el servidor. Los dispositivos son canales de acceso, no fuentes de verdad.

- El cursor de lectura es uno por usuario por conversación. Si avanzo en mobile, el cursor avanza para todos mis dispositivos.
- Las preferencias (invisible mode, read receipts) son por usuario. Cambiarlas en un dispositivo afecta a todos.
- El historial de mensajes es compartido: el servidor tiene todos los mensajes y cualquier dispositivo puede pedirlos.

### Múltiples conexiones WebSocket

El registry de WebSocket ya mapea `userID → []conexiones`. Cuando el servidor necesita notificar a un usuario, lo hace a **todas** sus conexiones activas. Esto cubre:

- Mensaje nuevo: aparece en todos mis dispositivos simultáneamente.
- Alguien leyó mi mensaje: el `status_update` llega a todos mis dispositivos y todos muestran el tick azul.

### Sincronización del cursor entre dispositivos propios

Cuando el usuario lee en el dispositivo A, el servidor avanza el cursor y debe notificar a los demás dispositivos **del mismo usuario** para que actualicen su badge:

```
Dispositivo A (mobile): lee mensaje 50 → envía read_ack seq=50
Servidor: avanza cursor a 50, notifica al emisor del mensaje (cursor_update)
Servidor: también emite "self_cursor_update" a todas las otras conexiones del mismo usuario
Dispositivo B (desktop): recibe "self_cursor_update" → borra badge de no leídos
```

**Evento WebSocket para auto-sincronización:**
```json
{
  "type": "self_cursor_update",
  "conversation_id": "uuid",
  "last_read_seq": 50,
  "last_delivered_seq": 50
}
```

### Outbox por dispositivo (mensajes offline)

La cola de mensajes pendientes de envío (outbox) es local a cada dispositivo. Si el usuario escribe un mensaje offline en mobile y luego lo envía, ese mensaje va al servidor desde mobile. El desktop no necesita saber nada de la outbox del mobile; simplemente recibirá el `new_message` cuando llegue al servidor.

Los IDs de los mensajes son generados en el cliente antes del envío (idempotency keys), así los reintentos desde el mismo dispositivo no duplican.

### Reconexión y sincronización inicial

Al reconectar, cada dispositivo sincroniza de forma independiente:

1. El dispositivo pide los mensajes no recibidos desde su último `seq_id` conocido.
2. El dispositivo pide el cursor actual del usuario para calcular qué tiene no leído.
3. El dispositivo envía `delivery_ack` para todos los mensajes recibidos durante la desconexión.

Dos dispositivos sincronizando simultáneamente son independientes; el servidor maneja la concurrencia con el mecanismo de cursor monotónico.

---

## Invariantes del diseño

- El estado del cursor es por usuario, no por dispositivo.
- Los mensajes nuevos se entregan a todos los dispositivos conectados del usuario.
- Las preferencias (invisible, read receipts) son por usuario; cambiar en un dispositivo afecta a todos.
- La outbox es local a cada dispositivo; el servidor no sabe de ella hasta que el mensaje llega.
- Dos dispositivos del mismo usuario no generan cursores distintos; el cursor más avanzado prevalece (monotónico).

---

## Qué aporta

- Badge de no leídos consistente en todos los dispositivos.
- Sin duplicados de mensajes ni estados incoherentes entre mobile y desktop.
- El usuario puede cambiar de dispositivo y retomar exactamente donde estaba.

## Qué no resuelve

- No sincroniza el estado de la outbox entre dispositivos (si escribiste un borrador en mobile, no aparece en desktop).
- No define límite máximo de dispositivos simultáneos más allá del límite de conexiones WebSocket (5 por usuario, ver `docs/design/limites-y-rate-limiting.md`).

---

## Criterio de éxito

El usuario puede usar cualquier dispositivo y siempre ve el mismo historial, los mismos badges y los mismos estados de mensajes, sin pasos manuales de sincronización.
