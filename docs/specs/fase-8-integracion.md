# Fase 8 — Integración: Lectura Progresiva de Punta a Punta

## Objetivo

Esta fase conecta todas las piezas construidas en las fases anteriores para materializar el flujo completo de lectura progresiva. El usuario abre una conversación, ve un separador que indica dónde quedaron sus mensajes no leídos, desplaza la vista hasta cubrirlos, el sistema detecta la visibilidad suficiente, espera un debounce de 800ms y envía el `read_ack` al servidor. El emisor ve cómo sus mensajes pasan a doble tic azul en tiempo real. La fase no introduce nueva lógica de dominio, sino que integra el backend Go con el frontend Svelte 5 en un escenario funcional completo.

## Estado: Incompleto

## Dependencias: Fases 1–7

---

## Comportamiento del sistema

### 1. Apertura de conversación

Cuando el usuario selecciona una conversación, el sistema ejecuta la siguiente secuencia:

1. Vacía cualquier `read_ack` pendiente de la conversación anterior mediante `flushReadAck`.
2. Consulta el servidor para obtener el `lastReadSeq` del usuario en esa conversación.
3. Carga los mensajes de la conversación.
4. Calcula el primer mensaje no leído (el primer mensaje con `seq_id` mayor a `lastReadSeq`).
5. Desplaza la vista instantáneamente hasta ese primer mensaje no leído.
6. Inserta el separador visual "— Mensajes no leídos —" entre el último mensaje leído y el primero no leído.

Si el usuario no tiene mensajes no leídos, el scroll va al final de la conversación.

### 2. Detección de visibilidad con IntersectionObserver

El componente `ChatArea` usa un `IntersectionObserver` para detectar cuándo cada mensaje no leído se vuelve suficientemente visible en pantalla. "Suficientemente visible" significa que el mensaje ocupa una fracción significativa del viewport, no un píxel en el borde. Cuando un mensaje alcanza ese umbral, se actualiza internamente el `highWaterMark` (el seq más alto visto hasta ahora). El observer se declara como variable vanilla JS (no como estado reactivo) para evitar reinicializaciones en bucle.

### 3. Debounce de 800ms con captura anticipada

Cada vez que el `highWaterMark` avanza, se programa el envío del `read_ack` con un debounce de 800ms. Si el usuario sigue desplazando la vista durante ese tiempo, el temporizador se reinicia. Cuando el temporizador vence, se envía un único `read_ack` con el `seq` más alto visto.

El `pendingConvID` y el `pendingSeq` se capturan en el momento en que el usuario hace scroll, no en el momento en que vence el debounce. Esto garantiza que si el usuario cambia de conversación durante el debounce, el `read_ack` se envía a la conversación correcta (la que estaba activa cuando el usuario vio los mensajes), no a la nueva.

### 4. Puntos de flush del cursor

`flushReadAck` se invoca desde cinco contextos distintos para garantizar que el cursor no quede desactualizado:

- Cuando vence el debounce de 800ms.
- Cuando el usuario cambia de conversación activa.
- Cuando el usuario cierra sesión.
- Cuando el componente `ChatArea` se destruye.
- En el evento `window.beforeunload` (cierre de pestaña).

En todos los casos, tras enviar el ACK, se limpian `pendingConvID` y `pendingSeq` para evitar reenvíos.

### 5. Condición de foreground

El `read_ack` solo se envía si la aplicación está en primer plano y la conversación está activa en pantalla. Si la aplicación está en segundo plano (la pestaña no es visible según `document.visibilityState`), el sistema no envía `read_ack` aunque los mensajes estén técnicamente cargados.

### 6. Badge de mensajes no leídos en el sidebar

El sidebar muestra el contador de mensajes no leídos por conversación. Este contador se actualiza desde el servidor después de cada `flushReadAck` exitoso, recargando la lista de conversaciones. El contador no se pone a cero de forma optimista al abrir el chat: desaparece solo cuando el servidor confirma que el cursor avanzó.

Cuando llega un `new_message` en una conversación que el usuario no tiene activa, el badge de esa conversación incrementa.

### 7. Auto-scroll para mensajes nuevos

Cuando llega un `new_message` por WebSocket, el frontend hace auto-scroll hasta el nuevo mensaje solo si el usuario ya estaba cerca del final de la lista (dentro de aproximadamente 100px del fondo). Si el usuario estaba desplazado hacia arriba leyendo el historial, el mensaje nuevo aparece abajo sin interrumpir la posición actual y sin marcarse automáticamente como leído.

### 8. Read receipt avatar al emisor

En el chat, el emisor ve un mini avatar (o indicador) del receptor debajo del último mensaje que ese receptor ha leído. Cuando el receptor lee más mensajes y el cursor avanza, el avatar se mueve al nuevo último mensaje leído.

---

## Reglas de negocio

- El `read_ack` solo se envía si la aplicación está en primer plano y la conversación está activa.
- Un mensaje solo se marca como visto cuando su visibilidad en pantalla supera el umbral definido; no basta con que aparezca un píxel en el borde.
- El scroll hacia arriba para leer historial antiguo no dispara auto-scroll ni marcado automático de mensajes nuevos.
- El debounce es de exactamente 800ms después del último mensaje suficientemente visible.
- `pendingConvID` se captura en el momento del scroll, no en el momento del flush.
- El badge de no leídos se actualiza solo desde el servidor, nunca de forma optimista en el cliente.
- El auto-scroll al recibir mensajes nuevos ocurre solo si el usuario estaba dentro de ~100px del final.
- El separador "— Mensajes no leídos —" se muestra entre el último mensaje leído y el primero no leído al abrir la conversación.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Configurar y utilizar un `IntersectionObserver` genérico sobre los nodos de los mensajes para capturar cuándo entran de lleno en el viewport (`threshold: 1.0`). 
- Implementar un mecanismo de *debounce* puro en `app.js` (ej. un timer de 800ms) que acumule el `seq_id` más alto observado antes de despachar el HTTP `PUT /cursor`. Si el usuario hace scroll rápido, solo se envía un request al servidor tras la pausa.
- Controlar el *autoscroll*: al inyectar HTML (`insertAdjacentHTML`) para un mensaje nuevo dentro de la conversación actual, forzar el scroll (`element.scrollIntoView()`) hacia la parte inferior, salvo que el usuario haya hecho scroll manual hacia arriba.
- Cuando hay cambio de conversación, vaciar los temporizadores pendientes (ejecutar un *flush* de la cola de ACKs pendientes correspondientes a la charla saliente).

**Uso de moléculas en la vista:**
- **Separador de no leídos (`DateSeparator`/`UnreadDivider`)**: `app.js` cruza la variable global del cursor local detectado en la primera carga contra los `seq_id` del batch de mensajes inicial y posiciona este divider antes iterar los no-leídos.
- **Read Receipt Avatar**: En lugar de depender de tildes, ahora se re-renderizará la porción del DOM debajo del último mensaje de nuestro dispositivo que el receptor haya leído. Allí, `app.js` llamará a **`createAvatar(initials, color, online)`** en versión pequeña (`atoms/Avatar/`) para graficar visualmente hasta dónde vio la otra persona.

## Definition of Done

- [ ] Flujo completo funciona: Pedro manda mensaje → Juan abre chat → scroll → debounce → flush → Pedro ve ✓✓ azul.
- [ ] Al abrir un chat con no leídos, el scroll está en el primer no leído, no al final.
- [ ] El separador "Mensajes no leídos" aparece en la posición correcta.
- [ ] Un mensaje parcialmente visible no se marca como leído.
- [ ] El mini avatar de Pedro aparece debajo del último mensaje que leyó en el chat de Juan.
- [ ] Cambiar de conversación durante el debounce no envía el ACK a la conversación equivocada.
