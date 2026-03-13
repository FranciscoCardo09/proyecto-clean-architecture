# Fase 13 — Mensajes Fijados

## Objetivo

Permitir que cualquier participante de una conversación fije mensajes relevantes para acceso rápido. Los mensajes fijados se muestran en un panel dedicado accesible desde el encabezado del chat, con opción de expiración automática y actualización en tiempo real para todos los participantes.

## Estado: Incompleto

## Dependencias: Fase 3 (mensajes), Fase 9 (grupos)

---

## Comportamiento del sistema

### 1. Fijar un mensaje

Un participante puede fijar cualquier mensaje de la conversación enviando una solicitud con una expiración opcional. Las opciones de expiración válidas son: `12h`, `24h`, `7d`, `30d` o `permanent` (constante `MaxPins = 20`). Si no se especifica expiración, se asume `permanent`. Al fijar, todos los participantes reciben el evento WebSocket `message_pinned` en tiempo real. El servicio expone `Caso de uso (`app/`).PinMessage(userID, convID, msgID, expiry string) error`.

Los campos involucrados en `Message` son: `Pinned bool`, `PinnedAt *time.Time`, `PinnedBy string` y `PinExpiry *time.Time` (nulo cuando es permanente).

Fijar un mensaje que ya está fijado es idempotente: actualiza `PinExpiry` si cambió, pero no genera error.

No se pueden fijar mensajes eliminados (tombstones). Si el mensaje tiene estado eliminado, la operación es rechazada con un error de dominio explícito.

### 2. Desfijar un mensaje

Cualquier participante puede desfijar cualquier mensaje fijado de la conversación antes de que expire. Al desfijar, todos los participantes reciben el evento WebSocket `message_unpinned` en tiempo real.

### 3. Consultar mensajes fijados

El endpoint `GET /conversations/{id}/pinned` devuelve todos los mensajes con `Pinned = true` en la conversación, ordenados por `PinnedAt` descendente. El endpoint filtra mensajes con `PinExpiry` ya vencido aunque el job de limpieza no haya corrido aún. Solo los participantes pueden acceder a esta lista; un no-participante recibe `ErrForbidden`.

### 4. Expiración automática de pins

El job `RunPinExpirationJob` corre cada 5 minutos y evalúa si hay pins con `PinExpiry` vencido. Los pins expirados reciben `Pinned = false` y se notifica a todos los participantes de la conversación con la razón de la remoción. La granularidad de 5 minutos es aceptable; un pin puede permanecer activo hasta 5 minutos después de su `PinExpiry`.

### 5. Contrato de la API

`POST /conversations/{id}/messages/{msgID}/pin → 200` — body:
```json
{ "expiry": "24h" }
```

`GET /conversations/{id}/pinned → 200` — respuesta por elemento:
```json
{ "message_id": "uuid", "pinned_by": "uuid", "pinned_at": "2026-03-13T10:00:00Z", "pin_expiry": null }
```

`DELETE /conversations/{id}/messages/{msgID}/pin → 200` — sin body.

---

## Reglas de negocio

- Solo los participantes de la conversación pueden fijar o desfijar mensajes; los demás reciben `ErrForbidden` (HTTP 403).
- El máximo de mensajes fijados por conversación es `MaxPins = 20`. Fijar el mensaje número 21 devuelve `ErrPinLimitReached` (HTTP 409).
- Si no se especifica expiración, el valor por defecto es `permanent` y `PinExpiry` queda en nulo.
- Los valores válidos de expiración son: `12h`, `24h`, `7d`, `30d`, `permanent`.
- Los mensajes fijados siempre conservan su texto completo; el historial es inmutable y no hay tombstones que afecten el contenido del pin.
- Fijar un mensaje no modifica su `seq_id` ni el estado de lectura de la conversación.
- `RunPinExpirationJob` no se lanza más de una vez cada 5 minutos.
- Un no-participante que intente fijar o desfijar recibe `ErrForbidden` (HTTP 403); un mensaje inexistente devuelve `ErrNotFound` (HTTP 404).

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*), prescindiendo de frameworks como Svelte o React.

**Estructura y Flujo:**
- **`app.js`**: Componente central que aloja el estado global y la lógica de la aplicación.
- **Componentes (`atoms/` y `molecules/`)**: Funciones generadoras de strings HTML (ej. `createAvatar()`, `createMessageBubble()`, `createInputBar()`).
- **Renderizado**: Se actualiza el DOM directamente inyectando los *string templates* mediante `innerHTML` o `insertAdjacentHTML`.
- **Estilos**: Archivos `.css` asociados a cada componente en su respectiva carpeta.

**Manejo de Datos de esta Fase:**
- `app.js` captura eventos a través de Event Listeners directos.
- Al procesar la respuesta del servidor o WebSocket, se reconstruyen partes de la UI llamando a las funciones `createX()` correspondientes sin Virtual DOM.

## Definition of Done

- [ ] `POST /messages/{id}/pin` fija el mensaje y notifica a todos los participantes en tiempo real.
- [ ] `DELETE /messages/{id}/pin` desfija el mensaje y notifica a todos los participantes en tiempo real.
- [ ] `GET /conversations/{id}/pinned` devuelve solo mensajes fijados activos, ordenados por `PinnedAt` descendente.
- [ ] Fijar el mensaje número 21 en una conversación devuelve 409.
- [ ] No-participante recibe 403 en todas las operaciones de pin.
- [ ] No se pueden fijar mensajes eliminados.
- [ ] El job de expiración corre cada 5 minutos y elimina pins vencidos.
- [ ] El panel de fijados se actualiza en tiempo real al recibir eventos WebSocket.
- [ ] El botón "ir al mensaje" hace scroll hasta el mensaje en el historial.
- [ ] Fijar un mensaje no modifica su `seq_id` ni el conteo de no leídos.
