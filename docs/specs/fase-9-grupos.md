# Fase 9 — Grupos

## Objetivo

Esta fase extiende el modelo de conversación para soportar más de dos participantes. Se introduce el concepto de grupo: una conversación con nombre, creador y lista de miembros variables. El sistema de mensajes, cursores y estados funciona igual que en 1:1, con la diferencia de que el estado de un mensaje se deriva del miembro más atrasado: "leído" solo se alcanza cuando todos los miembros han leído.

## Estado: Incompleto

## Dependencias: Fase 2, Fase 3, Fase 5 (cursores)

---

## Comportamiento del sistema

### 1. Creación de un grupo

1. El creador proporciona un nombre (entre 3 y 50 caracteres, validado contra `ErrGroupNameTooShort` y `ErrGroupNameTooLong`) y una lista de miembros iniciales (`member_ids []string`).
2. El creador queda incluido automáticamente en la lista de miembros; `Conversation.Members []string` siempre incluye a `creator_id`.
3. Se requieren al menos 2 miembros además del creador; si no se cumple se retorna `ErrNotEnoughMembers`.
4. Al crearse, todos los miembros reciben una notificación `member_added` por WebSocket. El grupo aparece en el sidebar de cada miembro sin necesidad de recargar.
5. La respuesta del servidor (`POST /groups → 201`) incluye la conversación creada con `Conversation.IsGroup = true`, `Conversation.Name string` y `Conversation.Members []string`.

Ejemplo mínimo de petición:
```json
{ "name": "Equipo frontend", "member_ids": ["user-2", "user-3"] }
```

### 2. Gestión de miembros

1. Cualquier miembro puede agregar a otro usuario al grupo mediante `POST /groups/{id}/members → 200`. No existen roles diferenciados en esta fase.
2. Agregar a un usuario que ya es miembro es idempotente: no genera `ErrAlreadyMember` ni duplicado en `Conversation.Members`.
3. Al agregar un miembro, todos los participantes actuales (incluyendo el nuevo) reciben `member_added` por WebSocket con el campo `user_id` del nuevo integrante.
4. Cualquier miembro puede abandonar el grupo mediante `DELETE /groups/{id}/members/{userID} → 200`. Al hacerlo, queda eliminado de `Conversation.Members`.
5. Al salir un miembro, los participantes restantes reciben `member_removed` por WebSocket con el `user_id` del saliente.
6. Un miembro removido no puede enviar ni leer mensajes del grupo; los intentos retornan `ErrNotMember`.

### 3. Envío y lectura de mensajes en grupos

1. Solo los miembros actuales del grupo pueden enviar mensajes. Un intento de envío por parte de un no-miembro es rechazado con `ErrForbidden`.
2. Solo los miembros actuales pueden leer el historial (`GET /conversations/{id}/messages`). Un no-miembro recibe `ErrForbidden` (HTTP 403).
3. El sistema de `seq_id` y cursores funciona igual que en 1:1: cada `Message.SeqID int64` es creciente y cada miembro tiene su propio `Cursor.LastReadSeq`.

### 4. Derivación de estado en grupos

1. El estado de un mensaje en un grupo se calcula a partir de los cursores de todos los miembros actuales (excluyendo al remitente). El método de servicio `DeriveMessageStatus(msg Message, cursors []Cursor) Status` encapsula esta lógica.
2. El estado es `leido` únicamente cuando todos los demás miembros tienen `Cursor.LastReadSeq >= Message.SeqID`.
3. Si al menos un miembro no ha leído, el estado es `entregado` (asumiendo que lo recibió) o `enviado` (si aún no tiene cursor).
4. Los cursores de ex-miembros (usuarios ausentes de `Conversation.Members`) no participan en la derivación de estado.
5. El servidor calcula el estado y lo notifica via evento `status_update`. El frontend no implementa lógica de derivación propia.

### 5. Conteo de no leídos en grupos

1. El unread count de un miembro en un grupo excluye los mensajes enviados por ese mismo miembro (`Message.SenderID != currentUserID`).
2. Se calcula como la cantidad de mensajes con `Message.SeqID > Cursor.LastReadSeq` del miembro y `Message.SenderID != miembro`.

---

## Reglas de negocio

- El nombre del grupo debe tener entre 3 y 50 caracteres; fuera de ese rango se retorna `ErrGroupNameTooShort` o `ErrGroupNameTooLong`.
- Se requieren al menos 2 miembros además del creador para crear un grupo; de lo contrario, `ErrNotEnoughMembers`.
- Agregar a un miembro ya existente es idempotente (sin `ErrAlreadyMember`).
- Solo los miembros actuales (presentes en `Conversation.Members`) pueden enviar y leer mensajes; otros reciben `ErrNotMember` o `ErrForbidden`.
- El estado `leido` solo se alcanza cuando TODOS los miembros (excepto el remitente) tienen `LastReadSeq >= SeqID`.
- Los cursores de ex-miembros no se consultan para derivar estado.
- Archivar un grupo no elimina la membresía; solo oculta la conversación del sidebar.
- No existen roles en esta fase: todos los miembros tienen los mismos permisos.
- El unread count nunca incluye los mensajes propios del usuario (`Message.SenderID == currentUserID`).

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- El handler que mapea la lista del Sidebar (llamado en `app.js` tras recibir `/conversations`) recibe soporte para procesar entidades con `is_group=true` o equivalente, pasándoselo al render.
- Al abrir un grupo y renderizar los mensajes pasados o persistentes, ahora la lógica extrae el campo `sender_name` inyectado por el backend para cada mensaje y se lo inyecta a la burbuja visual para aclarar quién habla.

**Uso de moléculas en la vista:**
- **`Avatar` (`atoms/Avatar/`)**: Soportar un renderizado especial para grupos si falla el thumbnail (un icono de "múltiples personas" o iniciales conjuntas).
- **`ParticipantItem` (`molecules/ParticipantItem/`)**: Cuando se muestra el Sidebar, para grupos, imprimir un subtítulo en su sub-nodo HTML listando "Participantes: Alice, Bob...", diferenciándolo visualmente de un diálogo directo 1-1.
- **`MessageBubble` (`molecules/MessageBubble/`)**: La función constructora ahora presta especial atención al parámetro `sender`. Si estamos en grupo (y el sender es remoto), inyecta en el string HTML un `<span>` chiquito al principio de la burbuja mostrando el nombre del usuario y le asigna estáticamente un color a ese nombre (pasado por parámetro) para tener un ancla de lectura visual.

## Definition of Done

- [ ] Crear un grupo con nombre y miembros funciona correctamente; todos los miembros ven el grupo en su sidebar en tiempo real.
- [ ] El estado del mensaje pasa a `leido` solo cuando el último miembro en leer lo hace.
- [ ] El unread count en grupos no contabiliza mensajes propios del usuario.
- [ ] Agregar o quitar un miembro notifica a todos los participantes en tiempo real via WebSocket.
- [ ] `GET /conversations/{id}/cursors` devuelve el cursor de cada miembro del grupo.
- [ ] Un no-miembro recibe error de autorización al intentar enviar o leer mensajes.
- [ ] El nombre del remitente se muestra en burbujas ajenas dentro de grupos.
- [ ] `CreateGroupModal` valida nombre (3-50 chars) y mínimo 2 miembros seleccionados.
