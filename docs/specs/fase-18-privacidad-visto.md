# Fase 18 — Privacidad del "Visto"

## Objetivo

Permitir que cada usuario controle si sus confirmaciones de lectura son visibles para los demás. La regla central es la reciprocidad: si un usuario desactiva los read receipts, tampoco puede ver los de sus contactos. El estado del cursor de lectura se sigue actualizando internamente en todos los casos para que el contador de mensajes no leídos del propio usuario sea siempre correcto.

## Estado: Pendiente

## Dependencias: Fase 5 (Estado Derivado), Fase 8 (Integración)

---

## Comportamiento del sistema

### 1. Comportamiento con confirmaciones activadas (por defecto)

Cuando ambos usuarios tienen las confirmaciones de lectura activadas, el flujo es el habitual: el receptor envía `read_ack` al abrir la conversación, el servidor avanza el cursor, y el emisor original recibe un `status_update` que le permite ver el estado "leido" en sus mensajes.

### 2. Comportamiento con confirmaciones desactivadas por el receptor

Cuando el receptor tiene las confirmaciones desactivadas, el servidor procesa el `read_ack` internamente para mantener actualizado el cursor propio del receptor (necesario para calcular el contador de no leídos), pero no emite `status_update` al emisor. Como consecuencia, el estado máximo que el emisor puede ver en sus mensajes es "entregado"; nunca verá "leido".

Esta restricción se aplica en `DeriveStatus` al calcular el estado de un mensaje: si el receptor tiene confirmaciones desactivadas, el resultado máximo es `"entregado"` independientemente del valor del cursor.

### 3. Reciprocidad: restricción para el emisor que desactiva

Si el usuario que desactivó las confirmaciones consulta los mensajes de una conversación, el sistema también le oculta el estado "leido" de los mensajes que él recibió de otros. La reciprocidad se aplica en el servidor durante el cálculo de `DeriveStatus`; no es posible eludirla desde el cliente.

La regla completa es: el estado "leido" solo es visible para el emisor cuando tanto el emisor como el receptor tienen las confirmaciones activadas.

### 4. El cursor interno se mantiene siempre

El `read_ack` siempre avanza el cursor de lectura interno del usuario, independientemente de la configuración de confirmaciones. Esto garantiza que:

- El contador de mensajes no leídos del propio usuario se actualiza correctamente.
- Si el usuario reactiva las confirmaciones en el futuro, el cursor ya está en su posición correcta y no se pierden lecturas pasadas.

### 5. Cambio de configuración

El usuario actualiza su preferencia mediante `PUT /users/me/settings`. El cambio tiene efecto inmediato en todas las consultas posteriores a `DeriveStatus`; no hay retroactividad sobre el historial ya mostrado. Al cambiar la configuración, el servidor emite un evento `settings_update` por WebSocket a todos los demás dispositivos del mismo usuario (ver Fase 19).

El contrato del endpoint:
```json
{"read_receipts_enabled": false}
```

---

## Reglas de negocio

- La reciprocidad se aplica en el servidor; el cliente no puede forzar el estado "leido" si tiene la configuración desactivada.
- `DeriveStatus` requiere conocer la configuración de ambos usuarios (emisor y receptor) para determinar si "leido" es visible.
- El cursor interno (`last_read_seq`) se actualiza siempre, con o sin confirmaciones habilitadas.
- La notificación `status_update` al emisor del mensaje solo se emite cuando el receptor tiene confirmaciones activadas.
- La configuración es por usuario, no por conversación; aplica a todas las conversaciones del usuario.
- El cambio de configuración tiene efecto inmediato en consultas nuevas; no se retroactivan mensajes ya visualizados.
- Los `delivery_ack` (estado "entregado") no se ven afectados por esta configuración; siempre se procesan y notifican con normalidad.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- En el panel de "Settings" principal (posiblemente un div inyectado por sobre el Sidebar), el usuario encontrará un "checkbox" manipulado vía listener que dispara una llamada `PUT` al backend modificando sus preferencias para ocultar el "Leído" a los demás.
- **Importante:** Aunque el Backend capa esto, el EventListener del `IntersectionObserver` *no debe apagarse* del lado del JS. El Frontend tiene que *seguir avanzando su cursor* (haciendo el PUT correspondiente) para borrar la insignia local del Sidebar ("Múltiples No Leídos"), delegando 100% en el backend si el aviso visual es re-transmitido al compañero.
- En caso de detectar que `window.currentUser.read_receipts_enabled` es falso, la vista de las burbujas (MessageBubble) encripta y evita pintar doble tilde azul en los mensajes emanados al exterior para dar simetría.

**Uso de moléculas en la vista:**
- **`MessageStatus`**: Como la respuesta en crudo de `messages` o eventos traerá status "delivered" incluso cuando la otra persona ya lo haya cursoreado (gracias al bloqueo en dominio de esta fase), el átomo nativo `createMessageStatus()` no necesita cambios. Ignorante de la privacidad, su input dirá "delivered" y pintará las tildes grises. Todo sucede transparentemente desde el diseño del DOM y el Backend.

## Definition of Done

- [ ] `PUT /users/me/settings` con `{"read_receipts_enabled": false}` persiste la preferencia.
- [ ] Con confirmaciones desactivadas por el receptor: el cursor interno se actualiza correctamente, el emisor no recibe `status_update` y ve como máximo `"entregado"`.
- [ ] Con confirmaciones desactivadas por el emisor: tampoco ve `"leido"` en las respuestas a sus mensajes.
- [ ] Al reactivar las confirmaciones, el estado `"leido"` vuelve a ser visible (el cursor se mantuvo).
- [ ] El cambio de configuración emite `settings_update` a los demás dispositivos del usuario.
- [ ] La UI muestra la advertencia de reciprocidad al desactivar la opción.
- [ ] Tests unitarios de `DeriveStatus` con todas las combinaciones de `receipts_enabled` para emisor y receptor.
- [ ] Tests de integración: enviar mensaje → receptor desactiva confirmaciones → emisor solo ve `"entregado"`.
