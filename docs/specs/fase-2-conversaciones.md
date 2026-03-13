# Fase 2 — Conversaciones 1:1

## Objetivo de la fase

Agregar la entidad `Conversation` que vincula a dos usuarios en un chat. Migrar el modelo de `Message` para que use `SenderID` (referencia a User) en vez de `Author` (string libre) y lo vincule a una conversación. Definir historial inmutable sin borrado destructivo por usuario final.

## Estado: Incompleto

## Tareas

- [ ] **Entidad `Conversation` en domain**
  - Descripción: crear `domain/conversation/conversation.go` con `ID`, `Participant1`, `Participant2`. Constructor `NewConversation(p1, p2 string) (Conversation, error)` valida que los dos participantes sean distintos.
  - Criterios de aceptación: `NewConversation("a", "a")` devuelve `ErrSameParticipants`. `NewConversation("a", "b")` devuelve Conversation con UUID.
  - Dependencias: Fase 1.

- [ ] **Interfaz `ConversationRepository` en domain**
  - Descripción: `Save`, `GetByParticipants(userID1, userID2 string)`, `GetByID`, `GetByUser(userID string)`.
  - Criterios de aceptación: `GetByUser` devuelve todas las conversaciones donde userID es Participant1 o Participant2. La interfaz compila sin importar client.
  - Dependencias: entidad Conversation.

- [ ] **Migración de `Message`: Author → SenderID + ConversationID**
  - Descripción: cambiar `Author string` por `SenderID string` (referencia a User.ID). Agregar `ConversationID string`. El endpoint de mensajes devuelve `sender_name` calculado por el handler (no en la entidad de dominio).
  - Criterios de aceptación: la entidad `Message` ya no tiene campo `Author`. El JSON de respuesta incluye `sender_name` calculado en el handler a partir de `UserRepository.GetByID`.
  - Dependencias: entidad User, entidad Conversation.

- [ ] **Metadatos de origen de envío (auditoría)**
  - Descripción: registrar metadatos mínimos del origen del mensaje (por ejemplo IP y contexto de cliente/sesión) para trazabilidad.
  - Criterios de aceptación: cada mensaje nuevo queda asociado a metadatos de origen auditables. Estos datos no se exponen en la respuesta pública por defecto.
  - Dependencias: capa de transporte + servicio de mensajes.

- [ ] **Historial inmutable de mensajes**
  - Descripción: no exponer operación de borrado de mensajes para usuario final. Si se requiere desestimar contenido, usar marca visible (por ejemplo desestimado/tachado) sin eliminar el registro ni su orden conversacional.
  - Criterios de aceptación: no existe endpoint de borrado destructivo para usuarios. La conversación conserva integridad de orden y trazabilidad.
  - Dependencias: entidad Message.

- [ ] **Implementación en memoria de ConversationRepository**
  - Descripción: `client/persistence/memory/conversation_repository.go`.
  - Criterios de aceptación: `GetByParticipants("a", "b")` es equivalente a `GetByParticipants("b", "a")` (orden no importa). Si no existe, devuelve `ErrConversationNotFound`.
  - Dependencias: interfaz ConversationRepository.

- [ ] **Endpoints REST de conversaciones**
  - Descripción: `POST /conversations` (crea o devuelve existente), `GET /conversations?user_id=X`, `GET /conversations/{id}/messages`, `POST /conversations/{id}/messages`.
  - Criterios de aceptación: `POST /conversations` es idempotente: si ya existe una conversación entre p1 y p2, la devuelve. No existe endpoint de borrado de mensaje para usuario final.
  - Dependencias: implementaciones en memoria, ChatService.

## Posibles errores en esta fase

1. **Borrado destructivo expuesto al usuario**: permitir eliminación de mensajes rompe inmutabilidad y trazabilidad funcional.
2. **GetByParticipants no simétrico**: `GetByParticipants("a", "b")` funciona pero `GetByParticipants("b", "a")` devuelve not found.
3. **sender_name calculado en domain en vez del handler**: violación de la Dependency Rule si el dominio consulta el UserRepository para calcular nombres.
4. **Crear conversación duplicada**: dos llamadas concurrentes a `POST /conversations` entre los mismos participantes crean dos conversaciones.

## Soluciones propuestas

1. Eliminar operación de borrado para usuario final y usar marca visible de desestimado cuando aplique, preservando registro.
2. En `GetByParticipants`, normalizar el orden: `min(p1,p2), max(p1,p2)` como clave de búsqueda.
3. `sender_name` se resuelve en el handler REST: `user, _ := userRepo.GetByID(msg.SenderID)`. La entidad `Message` no sabe de usuarios.
4. Mutex en `Save` de ConversationRepository que verifica existencia antes de insertar. O usar upsert semántico.

## Errores de seguridad, límites y abuso (pendiente)

1. **Acceso indebido a conversaciones**: permitir lectura/escritura sin validar membresía.
2. **Creación abusiva de conversaciones**: no limitar frecuencia por usuario/IP.
3. **Filtrado insuficiente de participantes**: aceptar IDs inválidos o duplicados.
4. **Exposición de metadatos sensibles**: devolver más información de la necesaria.
5. **Ausencia de trazabilidad**: no auditar altas, bajas o cambios de participantes.

## Definition of Done

- [ ] `domain/` compila sin importar `client/`.
- [ ] `POST /conversations` entre mismos participantes devuelve la misma conversación en llamadas repetidas.
- [ ] No existe endpoint de borrado de mensajes para usuario final.
- [ ] `GET /conversations/{id}/messages` incluye campo `sender_name` en la respuesta JSON.
- [ ] Tests del repositorio en memoria: GetByParticipants simétrico e inmutabilidad del historial.
