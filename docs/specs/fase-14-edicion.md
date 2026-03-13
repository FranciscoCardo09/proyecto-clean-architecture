# Fase 14 — Edición de Mensajes

## Objetivo de la fase

Permitir que un usuario edite sus propios mensajes dentro de una ventana de tiempo definida, manteniendo consistencia de negocio, trazabilidad y sincronización en tiempo real.
La edición debe conservar historial visible: en la burbuja se muestran siempre ambos textos completos, con el contenido anterior arriba y la edición abajo.

## Estado: Incompleto

## Tareas

- [ ] **Historial de edición en `Message`**
  - Descripción: además de `Edited` y `EditedAt`, persistir contenido anterior para mostrar historial visible en UI.
  - Criterios de aceptación: al editar exitosamente se conserva `text` anterior completo y `text` nuevo completo; `Edited = true`; `EditedAt` con timestamp servidor.
  - Dependencias: Fase 3.

- [ ] **Ventana de edición en dominio**
  - Descripción: validar regla de negocio de edición dentro de ventana temporal (por ejemplo, 10 minutos desde creación).
  - Criterios de aceptación: fuera de la ventana devuelve error de dominio (`ErrEditWindowExpired`).
  - Dependencias: ChatService, entidades de mensaje.

- [ ] **Caso de uso `ChatService.EditMessage(userID, messageID, newText string)`**
  - Descripción: validar autoría, estado del mensaje y ventana temporal; almacenar historial y luego actualizar contenido actual.
  - Criterios de aceptación: solo el emisor puede editar; no se edita mensaje eliminado; persistencia por `MessageRepository.Update`; historial disponible para renderizar anterior/edición.
  - Dependencias: MessageRepository, ConversationRepository.

- [ ] **Endpoint REST de edición**
  - Descripción: `PUT /messages/{id}` con nuevo `text`.
  - Criterios de aceptación: mapea errores de dominio a códigos HTTP consistentes (`403`/`404`/`409` según política) y devuelve datos suficientes para mostrar ambos textos completos (anterior y editado).
  - Dependencias: Handler REST, ChatService.EditMessage.

- [ ] **Notificación en tiempo real `message_edited`**
  - Descripción: informar a participantes de la conversación sobre cambios de contenido con payload de historial visible.
  - Criterios de aceptación: receptores conectados actualizan burbuja sin recargar y ven texto anterior completo + texto editado completo.
  - Dependencias: Notifier, WebSocket.

- [ ] **Frontend: bloque visual de historial de edición**
  - Descripción: renderizar la edición igual al patrón visual de respuesta: bloque superior con el mensaje anterior completo y bloque inferior con la edición completa.
  - Criterios de aceptación: orden fijo `anterior arriba` y `edición abajo`; ambos textos se muestran completos, sin truncado por defecto; consistencia visual con componente de reply.
  - Dependencias: API de mensajes, componentes de chat.

## Posibles errores en esta fase

1. **Edición por usuario no emisor**: no validar autoría del mensaje.
2. **Edición fuera de ventana**: aceptar cambios tardíos contra la política definida.
3. **Edición de mensaje eliminado**: permitir modificar tombstones.
4. **Inconsistencia de sincronización**: actualizar backend sin propagar evento en tiempo real.
5. **Pérdida de historial visible**: sobrescribir el texto original y no poder mostrar ambos contenidos.

## Soluciones propuestas

1. Verificar `SenderID == userID` antes de editar.
2. Validar ventana temporal con reloj del servidor.
3. Rechazar operación si `Deleted = true` con error de dominio explícito.
4. Emitir `message_edited` al completar la actualización y refrescar estado en frontend.
5. Persistir y exponer estructura de historial de edición para renderizar "anterior/edición" en cada mensaje editado.

## Errores de seguridad, límites y abuso (pendiente)

1. **Manipulación de autoría**: confiar en identidad enviada por cliente en lugar de contexto autenticado.
2. **Inyección de contenido**: no sanear texto editado (XSS, payload malicioso).
3. **Flood de ediciones**: ausencia de límites por usuario/mensaje/ventana temporal.
4. **Bypass de ventana temporal**: uso de relojes cliente o validación incompleta en servidor.
5. **Auditoría insuficiente**: no registrar historial mínimo de ediciones y rechazos.

## Definition of Done

- [ ] Se persisten `Edited`, `EditedAt` y el contenido anterior completo para historial.
- [ ] Solo el emisor puede editar y solo dentro de la ventana definida.
- [ ] No se pueden editar mensajes eliminados.
- [ ] `PUT /messages/{id}` devuelve errores consistentes según regla de negocio.
- [ ] Los clientes reciben `message_edited` en tiempo real con datos para historial visible.
- [ ] La UI muestra siempre ambos textos completos: anterior arriba y edición abajo.
- [ ] La UI de edición reutiliza el patrón visual de mensajes de respuesta para mantener consistencia.

## Regla funcional obligatoria (historial visible)

Cuando un mensaje sea editado, el cliente debe mostrar ambos textos completos de forma permanente en la burbuja:

- Bloque superior: **Anterior** (texto original completo).
- Bloque inferior: **Edición** (texto nuevo completo).

Ejemplo:

- Anterior: `jola, codo estan?`
- Edición: `hola, como estan?`
