# Fase 12 — Reenvío de Mensajes

## Objetivo de la fase

Permitir que un usuario reenvíe un mensaje existente hacia otra conversación donde también sea participante, preservando el contenido original y marcando el nuevo mensaje como reenviado.

## Estado: Incompleto

## Tareas

- [ ] **Campo `Forwarded bool` en la entidad `Message`**
  - Descripción: agregar el campo `Forwarded` para identificar mensajes creados por reenvío.
  - Criterios de aceptación: al reenviar, el nuevo mensaje queda con `Forwarded = true`; los mensajes normales mantienen `Forwarded = false`.
  - Dependencias: Fase 3.

- [ ] **Caso de uso `ChatService.ForwardMessage(userID, messageID, destinationConversationID string)`**
  - Descripción: cargar mensaje origen, validar permisos sobre origen y destino, crear un nuevo mensaje en destino con el texto del original.
  - Criterios de aceptación: el mensaje nuevo tiene nuevo ID y nuevo `seq_id` en conversación destino, `SenderID = userID`, `Forwarded = true`.
  - Dependencias: MessageRepository, ConversationRepository.

- [ ] **Endpoint REST de reenvío**
  - Descripción: `POST /messages/{id}/forward` con `conversation_id` destino.
  - Criterios de aceptación: responde `200` con el mensaje creado; devuelve error de autorización si el usuario no participa en origen o destino.
  - Dependencias: ChatService.ForwardMessage.

- [ ] **Notificación en tiempo real de mensaje reenviado**
  - Descripción: emitir evento de mensaje nuevo a participantes de la conversación destino.
  - Criterios de aceptación: los clientes conectados del destino ven el mensaje reenviado sin refrescar.
  - Dependencias: Notifier, WebSocket.

- [ ] **Frontend: indicador de mensaje reenviado**
  - Descripción: mostrar etiqueta "Reenviado" en la burbuja cuando `forwarded = true`.
  - Criterios de aceptación: se distingue visualmente de mensajes normales y conserva estilos del sistema.
  - Dependencias: API de mensajes, componente de burbuja.

## Posibles errores en esta fase

1. **Reenvío entre conversaciones no autorizadas**: permitir enviar a un chat donde el usuario no participa.
2. **Pérdida de trazabilidad**: no registrar el origen del contenido reenviado.
3. **Duplicación accidental**: reintentos de red crean múltiples reenvíos idénticos sin idempotencia.
4. **Reenvío de mensajes inválidos**: permitir reenviar mensajes eliminados o inexistentes.

## Soluciones propuestas

1. Validar membresía del usuario en conversación origen y destino antes de crear el nuevo mensaje.
2. Definir metadatos mínimos de trazabilidad del reenvío en dominio o auditoría.
3. Usar claves de idempotencia o deduplicación por ventana temporal en operaciones críticas.
4. Rechazar reenvío si el mensaje origen está eliminado o no se puede resolver.

## Errores de seguridad, límites y abuso (pendiente)

1. **Reenvío masivo (spam)**: ausencia de límites por usuario/IP para cantidad de reenvíos.
2. **Filtración de contenido**: exponer mensajes de conversaciones donde el actor no tiene acceso.
3. **Payload sin límites**: permitir contenido reenviado con tamaño excesivo o metadatos maliciosos.
4. **Replays**: aceptar repeticiones del mismo request sin protección de idempotencia.
5. **Falta de auditoría**: no registrar quién reenvió qué, desde dónde y hacia qué conversación.

## Definition of Done

- [ ] Existe `Forwarded` en `Message` y se persiste correctamente.
- [ ] `POST /messages/{id}/forward` valida permisos de origen/destino.
- [ ] El reenvío crea un nuevo mensaje con `seq_id` de la conversación destino.
- [ ] Los participantes del destino reciben notificación en tiempo real.
- [ ] La UI muestra la etiqueta "Reenviado".
