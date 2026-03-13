# Fase 8 — Integración: Lectura Progresiva de Punta a Punta

## Objetivo de la fase

Conectar el backend Go con el frontend Svelte 5 para que el flujo completo de lectura progresiva funcione: abrir un chat, ver los mensajes no leídos, scrollear, actualizar el cursor, y que el emisor vea los ticks actualizarse en tiempo real.

## Estado: Incompleto

## Tareas

- [ ] **Flujo del receptor al abrir un chat**
  - Descripción: implementar en el frontend la secuencia completa de apertura de conversación.
  - Secuencia:
    1. `selectConversation(convID)` llama `flushReadAck()` para vaciar cualquier ACK pendiente del chat anterior.
    2. `GET /conversations/{id}/read` para obtener `lastReadSeq`.
    3. `GET /conversations/{id}/messages` para cargar los mensajes.
    4. `ChatArea` calcula `firstUnreadSeq` (primer mensaje con `seq_id > lastReadSeq`).
    5. Scroll instantáneo al primer mensaje no leído (`scrollIntoView({ behavior: 'instant', block: 'start' })`).
    6. Muestra separador visual "Mensajes no leídos" entre mensajes leídos y no leídos.
  - Criterios de aceptación: al abrir un chat con 60 mensajes donde el cursor está en 40, el scroll posiciona en el mensaje 41. Los mensajes 1–40 están arriba (requieren scroll manual para verlos). Los mensajes 41–60 están visibles con el separador antes del 41.
  - Dependencias: Fases 1–7.

- [ ] **Detección de lectura con visibilidad suficiente**
  - Descripción: `ChatArea` usa observación de visibilidad para marcar lectura solo cuando el mensaje cumple umbral suficiente de lectura (no alcanza con ver solo una línea). El observer es `let observer` (NO `$state`).
  - Criterios de aceptación: un mensaje parcialmente visible no actualiza `highWaterMark`. Scrollear hasta que el mensaje sea suficientemente visible sí lo actualiza. No se envía nada al servidor hasta que pase el debounce.
  - Dependencias: frontend.

- [ ] **Debounce de 800ms con captura anticipada**
  - Descripción: implementar `markAsRead` con debounce. El `pendingConvID` y `pendingSeq` se capturan al momento del scroll, no al momento del flush.
  - Criterios de aceptación: scrollear por 60 mensajes en 2 segundos envía un solo `read_ack`. Cambiar de conversación durante el debounce envía el ACK a la conversación correcta (la que estaba activa al scrollear).
  - Dependencias: frontend, stores.

- [ ] **Puntos de flush del cursor**
  - Descripción: `flushReadAck` se invoca desde: debounce timeout (800ms), cambio de conversación, logout, `onDestroy` de `ChatArea`, `window.beforeunload`.
  - Criterios de aceptación: ninguno de los cinco casos de flush envía el ACK a la conversación equivocada. Todos limpian `pendingConvID` y `pendingSeq` después del envío. No se envían `read_ack` con app en segundo plano.
  - Dependencias: frontend, stores.

- [ ] **Read receipt avatar (estilo Instagram)**
  - Descripción: `ChatArea` calcula `lastReadByOtherSeq`: el seq del último mensaje del usuario actual que tiene `status === 'read'`. `MessageBubble` muestra un mini avatar (16px) del otro usuario debajo de ese mensaje.
  - Criterios de aceptación: cuando Pedro lee el mensaje 50 de Juan, Juan ve el mini avatar de Pedro debajo del mensaje 50.
  - Dependencias: DeriveStatus, frontend.

- [ ] **Sidebar: unread count desde el servidor**
  - Descripción: el unread count en el sidebar se actualiza desde el servidor después de cada `flushReadAck`, via `loadConversations()`. No se pone en 0 de forma optimista.
  - Criterios de aceptación: abrir el chat no quita el badge de inmediato. El badge desaparece solo después del primer `flushReadAck` exitoso y la recarga de conversaciones.
  - Dependencias: `GET /conversations?user_id=X` con campo `unread_count`.

- [ ] **Auto-scroll para mensajes nuevos**
  - Descripción: cuando llegan mensajes nuevos via `new_message` WS, el frontend hace auto-scroll solo si el usuario ya estaba near-bottom (dentro de ~100px del final). De lo contrario, no interrumpe.
  - Criterios de aceptación: si Juan está leyendo el historial antiguo, los mensajes nuevos de Pedro aparecen abajo sin mover el scroll y sin marcarse como leídos automáticamente. Si Juan está al final, el scroll baja automáticamente.
  - Dependencias: frontend.

## Posibles errores en esta fase

1. **IntersectionObserver como `$state`**: genera re-inicialización infinita del observer al reaccionar a su propio cambio.
2. **Flush al chat equivocado**: cambiar de conversación durante el debounce y que el ACK se envíe a la nueva conversación con el seq de la anterior.
3. **firstUnreadSeq calculado antes de que carguen los mensajes**: el scroll ocurre antes de que el DOM esté listo, y no llega al primer no leído.
4. **Sidebar zeroed optimistamente**: el badge desaparece al abrir el chat, el usuario cierra sin leer todo, el badge nunca vuelve.
5. **Falso positivo de lectura por visibilidad parcial**: marcar leído por ver una fracción mínima del mensaje.

## Soluciones propuestas

1. Declarar el observer como `let observer` (vanilla JS). Inicializarlo en `$effect` y destruirlo en el cleanup del efecto.
2. Capturar `pendingConvID = activeConversation` al momento del scroll. El flush usa `pendingConvID`, no `activeConversation` actual.
3. Calcular `firstUnreadSeq` solo después de que los mensajes estén en el DOM. Usar `tick()` de Svelte o el callback del observer inicial para scrollear.
4. Actualizar el sidebar solo desde el servidor, via `loadConversations()` después del flush. Nunca actualizar localmente.
5. Aplicar criterio de visibilidad suficiente antes de ejecutar `markAsRead`.

## Errores de seguridad, límites y abuso (pendiente)

1. **Integración sin controles homogéneos**: validaciones distintas entre REST y tiempo real.
2. **Desborde por sincronización**: no limitar tamaño/frecuencia de sincronizaciones.
3. **Reconexión abusiva**: bucles agresivos sin backoff ni límites.
4. **Errores silenciosos**: no registrar fallas de integración entre capas.
5. **Falta de pruebas de abuso**: no cubrir escenarios de estrés y uso malicioso.

## Definition of Done

- [ ] Flujo completo funciona: Pedro manda mensaje → Juan abre chat → scroll → debounce → flush → Pedro ve ✓✓ azul.
- [ ] Al abrir un chat con no leídos, el scroll está en el primer no leído, no al final.
- [ ] El separador "Mensajes no leídos" aparece en la posición correcta.
- [ ] Un mensaje parcialmente visible no se marca como leído.
- [ ] El mini avatar de Pedro aparece debajo del último mensaje que leyó en el chat de Juan.
- [ ] Cambiar de conversación durante el debounce no envía el ACK a la conversación equivocada.
