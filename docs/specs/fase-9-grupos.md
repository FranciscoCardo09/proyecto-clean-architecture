# Fase 9 — Grupos

## Objetivo de la fase

Extender el modelo de conversación para soportar más de dos participantes. Un grupo tiene nombre, creador y lista de miembros. El sistema de mensajes, cursores y estados es el mismo que en 1:1, con la diferencia de que el estado se deriva del miembro más atrasado.

## Estado: Incompleto

## Tareas

- [ ] **Extender entidad `Conversation` para grupos**
  - Descripción: agregar campos `Name string`, `CreatorID string`, `Members []string`, `IsGroup bool` a la entidad. Constructor `NewGroup(name, creatorID string, memberIDs []string) (Conversation, error)`.
  - Criterios de aceptación: `NewGroup("", ...)` devuelve error. `NewGroup("Equipo", "pedro", ["pedro", "juan"])` devuelve Conversation con `IsGroup=true` y `Members=["pedro","juan"]`. Mínimo 2 miembros.
  - Dependencias: Fase 2.

- [ ] **`ConversationRepository`: métodos para grupos**
  - Descripción: `AddMember(convID, userID string) error`, `RemoveMember(convID, userID string) error`, `GetMembers(convID string) ([]string, error)`.
  - Criterios de aceptación: `AddMember` de un miembro ya existente es idempotente. `RemoveMember` de un miembro que no está devuelve error. `GetByUser` incluye grupos donde el usuario es miembro.
  - Dependencias: entidad Conversation extendida.

- [ ] **Endpoints REST de grupos**
  - Descripción: `POST /groups` (name, member_ids), `GET /groups/{id}/members`, `POST /groups/{id}/members`, `DELETE /groups/{id}/members/{uid}`.
  - Criterios de aceptación: solo miembros actuales pueden agregar/quitar miembros (verificar header `X-User-ID`). `POST /groups` crea la conversación y envía `member_added` a todos los miembros via WS.
  - Dependencias: ChatService, Notifier.

- [ ] **Derivación de estado en grupos**
  - Descripción: extender `DeriveStatus` o crear lógica de grupo: el estado es `read` solo si todos los otros miembros tienen `LastReadSeq >= msg.SeqID`. Si uno no leyó, el estado es `delivered` o `sent`.
  - Criterios de aceptación: en grupo de 3, si 2 leyeron y 1 no, el estado del mensaje es `delivered` (no `read`).
  - Dependencias: CursorRepository, `GetMembers`.

- [ ] **Endpoint `GET /conversations/{id}/cursors`**
  - Descripción: devuelve todos los cursores de todos los miembros de una conversación (necesario para grupos con N participantes).
  - Criterios de aceptación: devuelve array de `{user_id, last_read_seq, last_delivered_seq}` para cada miembro. Solo accesible para miembros del grupo.
  - Dependencias: CursorRepository.

- [ ] **Unread count en grupos**
  - Descripción: el unread count excluye los mensajes propios del usuario.
  - Criterios de aceptación: si Pedro envió 5 mensajes en un grupo y Juan envió 3, el unread count de Pedro al abrir el grupo es 3 (solo los de Juan), no 8.
  - Dependencias: ChatService.ListConversationsWithDetails.

- [ ] **Notificaciones WS de membresía**
  - Descripción: al agregar o quitar un miembro, todos los miembros actuales reciben `member_added` o `member_removed`.
  - Criterios de aceptación: Juan ve en su sidebar que fue agregado al grupo sin necesidad de recargar.
  - Dependencias: Notifier.

## Posibles errores en esta fase

1. **Derivación de estado con N+1 queries**: cargar los cursores de todos los miembros una vez por mensaje en vez de una vez por conversación.
2. **Ex-miembros incluidos en la derivación de estado**: si el cursor de un miembro removido se consulta, el estado puede quedar en `sent` permanentemente.
3. **Unread count incluyendo mensajes propios**: el usuario ve badge por sus propios mensajes.
4. **`AddMember` sin notificación**: el nuevo miembro no se entera hasta que recarga manualmente.

## Soluciones propuestas

1. Cargar todos los cursores del grupo con una sola llamada a `GetAllCursors(convID)` antes del loop de mensajes. Pasar el mapa de cursores a `DeriveStatus`.
2. `DeriveStatus` solo consulta cursores de `GetMembers(convID)` (miembros actuales). Los ex-miembros no están en la lista de miembros.
3. En la query de unread: `WHERE sender_id != requesting_user_id AND seq_id > last_read_seq`.
4. `AddMember` en el servicio llama `Notifier.NotifyMemberAdded` para todos los miembros incluyendo el nuevo.

## Errores de seguridad, límites y abuso (pendiente)

1. **Gestión indebida de miembros**: permitir altas/bajas sin permisos.
2. **Escalada de privilegios**: no separar roles de administración.
3. **Invitaciones abusivas**: ausencia de límites para agregar miembros masivamente.
4. **Filtración de historial**: exponer mensajes previos sin política de visibilidad.
5. **Sin auditoría de cambios**: no registrar quién modificó el grupo y cuándo.

## Definition of Done

- [ ] Crear un grupo, enviar mensajes, los 3 miembros ven los mensajes en tiempo real.
- [ ] El estado pasa a `read` solo cuando el último miembro en leer lo hace.
- [ ] Unread count en grupo no cuenta mensajes propios.
- [ ] Agregar un miembro notifica a todos en tiempo real via WS.
- [ ] `GET /conversations/{id}/cursors` devuelve el cursor de cada miembro.
