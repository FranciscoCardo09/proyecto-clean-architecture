# Fase 2 — Conversaciones 1:1

## Objetivo

Esta fase introduce la entidad `Conversation` que vincula a dos usuarios en un canal de mensajes. Define las reglas de creación idempotente (una conversación entre A y B es única, sin importar quién la crea o cuántas veces), el modelo de acceso (cada usuario solo ve sus propias conversaciones) y la inmutabilidad del historial (los mensajes no pueden eliminarse de forma destructiva). Es la base sobre la que se construyen todas las fases de mensajería.

## Estado: Completo (backend)

## Dependencias: Fase 1

---

## Comportamiento del sistema

### 1. Crear una conversación

1. El cliente envía una solicitud indicando los dos participantes: el usuario que inicia (tomado del header `X-User-ID`) y el usuario destinatario.
2. El servidor verifica que los dos participantes son distintos.
3. Si ya existe una conversación entre esos dos usuarios, el servidor la devuelve sin crear una nueva.
4. Si no existe, el servidor crea la conversación con un UUID, guarda los dos participantes y devuelve 201.
5. El servidor normaliza internamente el orden de los participantes al crear y buscar, de modo que A-B y B-A apunten al mismo registro.

```json
{ "id": "conv-uuid", "participant1": "uid-a", "participant2": "uid-b" }
```

### 2. Listar conversaciones de un usuario

1. El cliente solicita la lista de conversaciones proporcionando su ID (por header o query param).
2. El servidor devuelve únicamente las conversaciones en las que ese usuario es participante.
3. Cada conversación en la lista incluye el nombre del otro participante y una vista previa del último mensaje (puede estar vacía si no hay mensajes aún).

### 3. Leer mensajes de una conversación

1. El cliente solicita los mensajes de una conversación.
2. El servidor verifica que el usuario que solicita (header `X-User-ID`) es participante de esa conversación.
3. Si no es participante, el servidor responde con 403.
4. Si es participante, el servidor devuelve la lista de mensajes ordenada por orden de llegada, cada uno con `sender_name` calculado en la capa de transporte (no en el dominio).

### 4. Enviar un mensaje

1. El cliente envía el contenido del mensaje a una conversación específica.
2. El servidor verifica que el remitente (header `X-User-ID`) es participante de la conversación.
3. Si no es participante, el servidor responde con 403.
4. El mensaje se almacena vinculado a la conversación y al remitente por ID.

### 5. Historial inmutable

1. No existe endpoint de eliminación destructiva de mensajes para el usuario final.
2. Si un mensaje debe ser desestimado visualmente, se marca con una bandera visible (por ejemplo "eliminado") pero el registro se conserva con su posición en el historial intacta.

---

## Reglas de negocio

- Una conversación entre los usuarios A y B es única: crearla dos veces devuelve el mismo objeto.
- Los dos participantes de una conversación deben ser distintos; no se puede crear una conversación consigo mismo.
- Un usuario solo puede leer y escribir en conversaciones en las que participa.
- El historial de mensajes es inmutable: no se expone borrado destructivo al usuario final.
- El campo `sender_name` en la respuesta de mensajes se calcula en el handler, no en la entidad de dominio; el dominio solo almacena `sender_id`.
- Si falta el header `X-User-ID` en endpoints que lo requieren, el servidor responde 400.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Al cargarse la vista del chat principal, **`app.js`** dispara un `GET /conversations` para obtener la lista de los chats del usuario actual.
- Mantener la lista de usuarios globales y cruzarla con los participantes del uno a uno, para mostrar el "nombre del otro participante".
- Gestionar un listener de clicks sobre la lista de participantes o un botón de "Nueva conversación" que dispare `POST /conversations` con el `id` seleccionado para abrir un chat directo.

**Uso de moléculas de UI:**
Para renderizar el panel lateral (Sidebar), el sistema itera sobre la lista de conversaciones y llama repetidamente a la función pura **`createParticipantItem(participant, role)`** (de `molecules/ParticipantItem/`). 
1. `createParticipantItem` construirá el string HTML retornando un wrapper con el nombre y en su interior usará **`createAvatar(initials, color, online)`** referenciando al átomo de `Avatar/`.
2. Ese listado concatenado de strings se inyecta en una sola operación en el DOM: `document.getElementById('sidebar-list').innerHTML = listHTML;`.
3. El frontend simplemente mostrará un contenedor central en blanco cuando recién se seleccione una converación, a la espera que fases futuras injecten los mensajes.

## Definition of Done

- [x] La capa `domain/` compila sin importar nada de `client/`.
- [x] `POST /conversations` entre los mismos participantes devuelve la misma conversación en llamadas repetidas (idempotencia).
- [x] `GetByParticipants` es simétrico: A-B y B-A devuelven la misma conversación.
- [x] No existe endpoint de borrado destructivo de mensajes para el usuario final.
- [x] `GET /conversations/{id}/messages` incluye el campo `sender_name` en cada mensaje de la respuesta.
- [x] Un usuario no participante recibe 403 al intentar leer mensajes de una conversación ajena.
- [x] Tests del repositorio en memoria pasan: simetría de `GetByParticipants` e inmutabilidad del historial.

## Archivos implementados (backend)

```
domain/errors/errors.go                          5 errores nuevos (ErrSameParticipant, ErrConversationNotFound, ErrNotParticipant, ErrEmptyContent, ErrMessageTooLong)
domain/entities/conversation.go                  Entidad con normalización lexicográfica y helpers HasParticipant/OtherParticipant
domain/entities/message.go                       Entidad con validación de contenido (no vacío, max 4000 chars Unicode)
domain/repository/conversation_repository.go     Interfaz: Save, FindByID, FindByParticipants, FindByUserID
domain/repository/message_repository.go          Interfaz: Save, FindByConversationID, FindLastByConversationID
app/usecases/create_conversation.go              Idempotente: verifica usuarios, normaliza, busca existente o crea
app/usecases/list_conversations.go               Lista conversaciones por usuario
app/usecases/send_message.go                     Valida participante + contenido, agrega al historial
app/usecases/list_messages.go                    Valida participante, devuelve historial
client/repository/memory/conversation_repository.go  Índice doble: por ID y por clave p1:p2 normalizada
client/repository/memory/message_repository.go       Log de solo-adición por conversationID
client/handler/conversation_handler.go           4 handlers HTTP, resolución de sender_name y other_participant
client/server.go                                 Grupo /conversations con middleware RequireUserID
main.go                                          Wiring completo de repos, use cases y handlers
```

## Cobertura de tests (backend)

47 tests en total (17 Fase 1 + 30 Fase 2). Todos pasan con `go test ./...`.
