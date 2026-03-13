# Fase 19 — Múltiples Dispositivos

## Objetivo

Garantizar que un usuario con hasta 5 conexiones WebSocket simultáneas (distintos navegadores o dispositivos) experimente un estado consistente en todos ellos: los badges de mensajes no leídos se sincronizan automáticamente, las preferencias se propagan en tiempo real, y los acuses de entrega duplicados no generan notificaciones redundantes al emisor original.

## Estado: Pendiente

## Dependencias: Fase 8 (Integración E2E), Fase 6 (WebSocket registry)

---

## Comportamiento del sistema

### 1. Registro de múltiples conexiones

El WebSocket registry mantiene una lista de conexiones activas por usuario (no una única conexión). Cuando el mismo usuario abre la aplicación en un segundo dispositivo, ambas conexiones quedan registradas simultáneamente. Al cerrar una de ellas, solo esa conexión se elimina del registro; las demás permanecen activas.

El sistema acepta hasta 5 conexiones simultáneas por usuario. Si un usuario intenta establecer una sexta conexión, el servidor la rechaza.

### 2. Sincronización de lectura entre dispositivos

El cursor de lectura es por usuario, no por dispositivo. Cuando el usuario lee mensajes en el dispositivo A (enviando `read_ack`), el servidor avanza el cursor compartido y emite dos notificaciones:

1. Al emisor original del mensaje: el evento `status_update` habitual que actualiza el estado del mensaje a "leido".
2. A todos los demás dispositivos del mismo usuario (excepto el que envió el `read_ack`): el evento `self_cursor_update` que indica hasta qué secuencia se leyó.

Al recibir `self_cursor_update`, el dispositivo B limpia el badge de no leídos para esa conversación sin necesidad de polling.

El contrato del evento:
```json
{"type": "self_cursor_update", "conversation_id": "uuid", "last_read_seq": 50}
```

### 3. Idempotencia de los acuses de entrega

El cursor de entrega es monotónico: solo avanza hacia delante. Si el dispositivo A ya envió `delivery_ack` para el seq 55, y el dispositivo B reconecta más tarde y también envía `delivery_ack` para el seq 55, el servidor detecta que el cursor no avanzó y no emite ningún `status_update` adicional al emisor. El procesamiento duplicado es silencioso.

### 4. Sincronización de preferencias

Cuando el usuario cambia una preferencia desde cualquier dispositivo (modo invisible, confirmaciones de lectura), el servidor guarda el cambio y emite un evento `settings_update` a todos los demás dispositivos del mismo usuario.

El contrato del evento:
```json
{"type": "settings_update", "invisible_mode": false, "read_receipts_enabled": true}
```

Al recibirlo, cada dispositivo actualiza su estado local sin necesitar recargar la página ni hacer una nueva consulta al servidor.

### 5. Nuevo dispositivo que se conecta por primera vez

Al conectarse a la aplicación desde un dispositivo nuevo, el cliente obtiene el estado completo mediante las APIs REST existentes: lista de conversaciones, cursores y preferencias del usuario. No se necesita ningún mecanismo especial de sincronización inicial; el servidor siempre tiene el estado canónico.

---

## Reglas de negocio

- El cursor de lectura es por usuario; leer en un dispositivo avanza el cursor para todos.
- El máximo de conexiones simultáneas por usuario es 5; la sexta es rechazada.
- `self_cursor_update` se envía a los demás dispositivos del mismo usuario, nunca al dispositivo que originó el `read_ack`.
- `settings_update` se envía a los demás dispositivos del mismo usuario cuando se cambia una preferencia.
- Los `delivery_ack` son monotónicos: si el cursor ya está en o por encima del seq recibido, el servidor no emite `status_update`.
- El estado inicial de un nuevo dispositivo se obtiene siempre por REST, no por eventos WebSocket.
- La sincronización multi-dispositivo es transparente al usuario; no hay ninguna UI específica para gestionar dispositivos.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Al iniciarse y conectarse con WS, `app.js` envía o asigna un UUID aleatorio referenciado como `device_id` en el handshake de la Web Socket para poder ser omitido de multicasts propios si hiciera falta.
- Al recibir eventos de sí mismo (ej. *self_cursor_update* que indica que nuestro celular acaba de leer algo que teníamos abierto en la ventana del navegador web), `app.js` debe actualizar su variante local en memoria (*localStorage* o variables) y borrar el número del badge de notificaciones (volver a re-renderizar `createParticipantItem()`).

**Sincronización:**
- Los componentes visuales de "Atoms" en sí no saben que hay múltiples dispositivos. Sólo reaccionan a las inyecciones de un string cuando `app.js` detecta un paquete redibujando a la baja el `UnreadBadge` para limpiar notificaciones que ya se leyeron desde tu segundo dispositivo.

## Definition of Done

- [ ] El registry soporta múltiples conexiones por usuario sin reemplazar las anteriores.
- [ ] Leer en un dispositivo limpia el badge en todos los demás sin polling (vía `self_cursor_update`).
- [ ] `self_cursor_update` no se envía al dispositivo que originó el `read_ack`.
- [ ] Dos `delivery_ack` para el mismo seq no generan `status_update` duplicado al emisor.
- [ ] La sexta conexión simultánea de un mismo usuario es rechazada.
- [ ] Cambiar preferencias en un dispositivo actualiza los demás vía `settings_update`.
- [ ] Un dispositivo nuevo que se conecta obtiene el estado completo mediante REST.
- [ ] Tests unitarios de `Registry`: Register, Unregister, HasConnections, límite de 5 conexiones.
- [ ] Tests de integración para `self_cursor_update` y la idempotencia de `delivery_ack`.
