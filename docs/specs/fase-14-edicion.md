# Fase 14 — Edición de Mensajes

## Objetivo

Permitir que un usuario edite el texto de sus propios mensajes dentro de los 10 minutos posteriores al envío, preservando el texto original visible en la burbuja. La autoridad sobre la ventana temporal reside en el servidor; el historial es inmutable por diseño y siempre muestra el texto original junto al texto editado.

## Estado: Incompleto

## Dependencias: Fase 3 (mensajes)

---

## Comportamiento del sistema

### 1. Ventana de edición

Un usuario puede editar un mensaje propio mientras no hayan transcurrido 10 minutos desde su creación. La ventana se calcula contra `created_at` del mensaje, no contra la fecha de la última edición. El servidor valida la ventana con su propio reloj; la validación del cliente es solo orientativa para mejorar la experiencia, pero no reemplaza la del servidor.

Si el tiempo ha expirado, la solicitud es rechazada con el error `ErrEditWindowExpired` (HTTP 409).

### 2. Restricciones de autoría

Solo el emisor original del mensaje puede editarlo. Intentar editar un mensaje ajeno devuelve acceso denegado (HTTP 403). No se pueden editar mensajes con estado eliminado.

### 3. Historial visible

Cada edición exitosa preserva el texto anterior completo. La burbuja del mensaje siempre muestra dos bloques: el texto original arriba y el texto actual abajo. No hay límite en el número de ediciones dentro de la ventana, pero solo se conserva el texto original (el de la creación) y el texto de la edición más reciente. Un indicador de "editado" acompaña la burbuja.

### 4. Impacto sobre otros campos

La edición no modifica el `seq_id` del mensaje. La edición no avanza el cursor de lectura de ningún participante ni incrementa el conteo de no leídos.

### 5. Contrato de la API

`PUT /messages/{id}` — body:
```json
{ "text": "texto corregido" }
```

Respuesta exitosa:
```json
{ "message_id": "uuid", "text": "texto corregido", "original_text": "texto original", "edited_at": "2026-03-13T10:05:00Z" }
```

### 6. Notificación en tiempo real

Al completar la edición, todos los participantes de la conversación reciben el evento `message_edited` por WebSocket con el contenido suficiente para actualizar la burbuja: texto anterior, texto nuevo y timestamp de edición.

---

## Reglas de negocio

- Solo el emisor puede editar su propio mensaje.
- La ventana de edición es de exactamente 10 minutos contados desde `created_at`, validados en el servidor.
- Una vez vencida la ventana, ninguna edición es aceptada, sin excepciones.
- Los mensajes eliminados no son editables.
- El texto original (el de la primera versión) se conserva siempre y se muestra en la burbuja.
- No hay límite en el número de ediciones dentro de la ventana; en cada edición el texto anterior visible se reemplaza por el original, y el texto actual se actualiza al nuevo.
- La edición no cambia `seq_id`, no modifica cursores ni afecta conteos de no leídos.
- El cliente puede mostrar el tiempo restante en la ventana, pero la decisión final es del servidor.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Modificar el sistema de Event Listeners del menú contextual ("Opción: Editar") si y sólo si el mensaje cumple 2 condiciones evaluables del lado de cliente en `app.js`: pertenece al usuario actual y han pasado menos de 10 minutos desde `created_at`.
- Si se escoge editar, el flujo de UI reutiliza la zona inferior de `InputBar`: se copia temporalmente el texto actual en el `<textarea>` pero un tag flotante indica que en lugar de enviar uno nuevo, estamos sobrescribiendo por medio de un `PUT /messages/{id}`.
- Escuchar los eventos WS `message_edited`. Si llega, localizar el nodo del mensaje usando `document.getElementById('msg-' + id)` y forzar una re-inyección local llamando a la función `createMessageBubble(msg)`.

**Uso de moléculas en la vista:**
- **`MessageBubble` (`molecules/MessageBubble/`)**: La función template detecta si el parámetro `msg` expone un `is_edited == true` o data dentro de `original_text`. De ser así, se añade de forma inline la etiqueta de texto en cursiva "*(editado)*" junto al timestamp, actualizando exclusivamente la propiedad HTML en crudo.

## Definition of Done

- [ ] `PUT /messages/{id}` acepta ediciones del emisor dentro de la ventana de 10 minutos.
- [ ] `PUT /messages/{id}` devuelve 403 si el solicitante no es el emisor.
- [ ] `PUT /messages/{id}` devuelve 409 si la ventana de 10 minutos ha expirado.
- [ ] El texto original se preserva y es visible en la burbuja junto al texto editado.
- [ ] El `seq_id` del mensaje no cambia después de editar.
- [ ] La edición no modifica el conteo de no leídos de ningún participante.
- [ ] El evento `message_edited` se emite por WebSocket a todos los participantes al completar la edición.
- [ ] La UI muestra el texto original arriba y el texto editado abajo con el indicador "editado".
- [ ] La opción "Editar" en el menú contextual solo aparece en mensajes propios dentro de la ventana.
