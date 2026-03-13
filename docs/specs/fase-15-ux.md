# Fase 15 — Mejoras de UX

## Objetivo

Pulir la experiencia visual del chat con tres mejoras de presentación: un indicador de envío inmediato que evita el parpadeo, la agrupación visual de mensajes consecutivos del mismo emisor, y el ordenamiento del sidebar por actividad confirmada por el servidor. Estas mejoras son puramente de presentación y no requieren cambios en la lógica de negocio del backend.

## Estado: Incompleto

## Dependencias: Fase 3 (mensajes), Fase 6 (sidebar y conversaciones)

---

## Comportamiento del sistema

### 1. Indicador de envío con duración mínima

Al enviar un mensaje, el estado "enviando" se muestra de inmediato, antes de recibir confirmación del servidor. El indicador (ícono de reloj o equivalente visual) permanece visible durante un mínimo de 120 a 250 milisegundos para evitar que parpadee en conexiones rápidas. Una vez transcurrido ese mínimo y recibida la confirmación del servidor, la burbuja transiciona al estado confirmado sin saltos visuales.

### 2. Agrupación visual de mensajes consecutivos

Cuando dos mensajes consecutivos en el historial son del mismo emisor y fueron enviados con menos de 5 minutos de diferencia entre sí, el segundo mensaje y los siguientes del mismo bloque se renderizan sin avatar ni nombre de usuario. Solo el primer mensaje del bloque muestra el encabezado completo. Esto reduce el ruido visual en conversaciones fluidas.

La agrupación se rompe en cualquiera de estos casos:
- El mensaje siguiente es de un emisor distinto.
- Han pasado más de 5 minutos entre dos mensajes del mismo emisor.
- Existe un separador de no leídos entre los dos mensajes.

### 3. Orden del sidebar por actividad confirmada

Las conversaciones en el sidebar se ordenan por `last_message_at` proveniente del servidor, no por el reloj local del cliente. Esto garantiza que el orden refleja la actividad real confirmada, independientemente de desfases de reloj entre dispositivos.

---

## Reglas de negocio

- El tiempo mínimo de visibilidad del estado "enviando" es de 120 a 250 milisegundos; no puede ser menor para evitar parpadeo.
- La agrupación visual aplica cuando el emisor es el mismo y la diferencia de tiempo entre mensajes es menor a 5 minutos.
- Un separador de no leídos siempre rompe la agrupación: el mensaje inmediatamente después del separador no se agrupa con el anterior aunque sea del mismo emisor.
- El orden del sidebar se toma del campo `last_message_at` devuelto por el servidor en `GET /conversations`.
- Estos cambios no afectan la lógica de backend; son exclusivamente de presentación en el frontend.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Al momento de llamar localmente a la función de enviar el mensaje, `app.js` debe forzar una inserción "Optimista" en el contenedor de mensajes (incluso antes de invocar la API POST), generando un ID temporal usando `Date.now()`.
- Ese mensaje local debe enviarse luego al servidor, y usando `await`, se simula un artificial "delay mínimo" (ej. un `setTimeout` con *Promise* de 120ms o CSS puro) para dar sensación de materialidad a la transición (enviando -> entregado) y evitar el parpadeo de la UI (flicker). Modificando luego el tag vía DOM selector. 
- Durante la rutina de iteración de `MessageBubbles` (tanto cargando historia como via WS), `app.js` asume la responsabilidad de rastrear si el *anterior* mensaje en el DOM, del mismo sender, se envió hace menos de `5 minutos`. 
- Si cumple las condiciones de tiempo, emite un flag especial a la generadora de UI para señalizar aglomeración.

**Uso de moléculas en la vista:**
- **`MessageBubble` (`molecules/MessageBubble/`)**: La función expuesta pasa a tomar un `isChained=true`. Si esto ocurre, la molécula omite inyectar el timestamp, el nombre y el Avatar y, en cambio, sólo retorna la burbuja en sí y setea propiedades CSS más compactas de márgenes (`margin-top: 2px` en vez de `8px`), con un diseño para encajar en bloque contiguo a la burbuja superior de ese mismo autor.

## Definition of Done

- [ ] El ícono de "enviando" aparece en la burbuja inmediatamente al enviar, antes de la respuesta del servidor.
- [ ] El ícono de "enviando" permanece visible al menos 120 milisegundos antes de transicionar al estado confirmado.
- [ ] Tres mensajes consecutivos del mismo emisor muestran avatar y nombre solo en el primero.
- [ ] La agrupación se rompe si hay más de 5 minutos entre mensajes del mismo emisor.
- [ ] La agrupación se rompe si hay un separador de no leídos entre los mensajes.
- [ ] El sidebar ordena las conversaciones por `last_message_at` proveniente del servidor.
- [ ] Los mensajes agrupados tienen margen superior reducido para indicar visualmente la continuidad.
