# Fase 11 — Reacciones

## Objetivo de la fase

Permitir que los usuarios reaccionen a mensajes con emojis. Las reacciones son metadata del mensaje, no mensajes nuevos, y no afectan el sistema de secuencias ni cursores.

## Estado: Incompleto

## Tareas

- [ ] **Campo `Reactions map[string][]string` en la entidad `Message`**
  - Descripción: agregar el campo. La clave es el emoji, el valor es la lista de IDs de usuarios que reaccionaron con ese emoji. Inicializar como mapa vacío, no nil.
  - Criterios de aceptación: `msg.Reactions["👍"]` devuelve `[]string{}` si nadie reaccionó (no panic). `msg.Reactions["👍"] = ["pedro", "juan"]` si dos usuarios reaccionaron.
  - Dependencias: Fase 2.

- [ ] **`ChatService.AddReaction(userID, messageID, emoji string) (Message, error)`**
  - Descripción: opera como toggle. Si el usuario ya reaccionó con ese emoji, lo elimina. Si no, lo agrega. Devuelve el mensaje actualizado.
  - Criterios de aceptación: `AddReaction("pedro", "msg-1", "👍")` dos veces deja el mapa sin la reacción de Pedro para 👍. Un usuario puede tener múltiples emojis distintos en el mismo mensaje.
  - Dependencias: MessageRepository.GetByID, MessageRepository.Update.

- [ ] **Endpoints REST de reacciones**
  - Descripción: `POST /messages/{id}/reactions` con `{"emoji": "👍"}`. `DELETE /messages/{id}/reactions/{emoji}`.
  - Criterios de aceptación: `POST` es toggle (misma semántica que `AddReaction`). `DELETE` elimina explícitamente la reacción del usuario para ese emoji. Ambos notifican via WS.
  - Dependencias: ChatService.AddReaction, Notifier.

- [ ] **Notificación `reaction_update` via WebSocket**
  - Descripción: al agregar o quitar una reacción, el servidor envía `reaction_update` a todos los participantes de la conversación con el mensaje actualizado (incluyendo todas sus reacciones).
  - Criterios de aceptación: Juan reacciona al mensaje de Pedro. Pedro ve la pastilla `[👍 1]` aparecer sin recargar.
  - Dependencias: Notifier.NotifyReactionUpdate.

- [ ] **Frontend: selector de emojis y visualización de pastillas**
  - Descripción: `MessageBubble` muestra las reacciones como pastillas debajo de la burbuja. Al tocar una pastilla, toggle de la reacción del usuario actual. Botón para abrir selector de emojis.
  - Criterios de aceptación: las pastillas muestran emoji + conteo. La pastilla del usuario actual está resaltada. Tocar la propia pastilla quita la reacción.
  - Dependencias: endpoint de reacciones, WS reaction_update.

## Posibles errores en esta fase

1. **Race condition en reactions**: dos usuarios reaccionan al mismo mensaje al mismo tiempo; uno de los updates se pierde.
2. **Reactions nil en vez de mapa vacío**: `msg.Reactions["👍"]` en un mensaje recién creado panea si `Reactions` es nil.
3. **`reaction_update` incrementa unread count**: si el frontend trata `reaction_update` como un mensaje nuevo.
4. **Emoji como clave no normalizado**: el mismo emoji representado con distintos codepoints Unicode puede crear claves duplicadas en el mapa.

## Soluciones propuestas

1. Mutex en `MessageRepository.Update`. En SQL: `SELECT FOR UPDATE` antes del update de reactions.
2. Inicializar `Reactions: make(map[string][]string)` en `NewMessage`. El repositorio debe inicializar el mapa al cargar mensajes del almacenamiento.
3. El handler de `reaction_update` en el frontend actualiza la burbuja del mensaje afectado directamente, sin incrementar contadores de no leídos.
4. Normalizar el emoji antes de usarlo como clave. Usar la representación canónica Unicode (NFC).

## Errores de seguridad, límites y abuso (pendiente)

1. **Reacción de usuario no autorizado**: permitir reaccionar fuera de membresía.
2. **Spam de reacciones**: ausencia de límites por usuario/mensaje/ventana temporal.
3. **Valores de reacción inválidos**: aceptar tipos no permitidos o payloads corruptos.
4. **Condiciones de carrera**: inconsistencias en toggle/agregado concurrente.
5. **Sin auditoría mínima**: no registrar abuso o patrones anómalos.

## Definition of Done

- [ ] Reaccionar y des-reaccionar funciona como toggle.
- [ ] Dos usuarios pueden reaccionar al mismo mensaje simultáneamente sin pérdida de datos.
- [ ] Las pastillas se actualizan en tiempo real para todos los participantes.
- [ ] Un usuario puede tener múltiples emojis distintos en el mismo mensaje.
- [ ] `reaction_update` no incrementa el unread count.
