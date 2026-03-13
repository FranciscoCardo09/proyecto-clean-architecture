# Fase 5 — Estado Derivado de Mensajes

## Objetivo de la fase

Calcular el estado visible de cada mensaje (`sent`/`delivered`/`read`) en tiempo de consulta, comparando el `seq_id` del mensaje contra los cursores del receptor.
No se persiste un campo `status` en el mensaje: el estado es siempre derivado.

## Estado: Incompleto

## Tareas

- [ ] **Función `DeriveStatus` en domain**
  - Descripción: crear `domain/message/status.go` con `DeriveStatus(msg Message, requestingUserID string, otherCursor ReadCursor) string`.
  - Devuelve: `"sent"`, `"delivered"` o `"read"`.
  - Criterios de aceptación:
    - Si `msg.SenderID == requestingUserID` y `msg.SeqID <= otherCursor.LastReadSeq` → `"read"`.
    - Si `msg.SenderID == requestingUserID` y `msg.SeqID <= otherCursor.LastDeliveredSeq` → `"delivered"`.
    - Si `msg.SenderID == requestingUserID` y no aplica lo anterior → `"sent"`.
    - Si `msg.SenderID != requestingUserID` (mensaje recibido por quien consulta) → `"read"`.
  - Dependencias: Fase 4.

- [ ] **`GET /conversations/{id}/messages` incluye `status` calculado**
  - Descripción: el handler consulta cursores del otro participante y llama `DeriveStatus` antes de serializar.
  - Criterios de aceptación:
    - La respuesta JSON incluye `"status"` en cada mensaje.
    - Para mensajes propios: estado según cursores del otro.
    - Para mensajes del otro: estado `"read"`.
  - Dependencias: `DeriveStatus`, `CursorRepository`.

- [ ] **El handler identifica correctamente al otro participante**
  - Descripción: usando `X-User-ID`, el handler determina quién consulta, identifica al otro participante y carga su cursor.
  - Criterios de aceptación:
    - Si consulta Juan, usa cursor de Pedro.
    - Si consulta Pedro, usa cursor de Juan.
  - Dependencias: `ConversationRepository`, `CursorRepository`.

- [ ] **`ChatService` como orquestador multi-repositorio**
  - Descripción: `ChatService` recibe `MessageRepository`, `ConversationRepository`, `CursorRepository`, `UserRepository` por inyección de dependencias.
  - Criterios de aceptación:
    - Está en `domain/service.go`.
    - `domain/` no importa nada de `client/`.
    - Se puede testear con stubs de interfaces.
  - Dependencias: fases previas.

## Posibles errores en esta fase

1. **`DeriveStatus` en handler en vez de domain**: se fuga lógica de negocio fuera del dominio.
2. **Estado incorrecto en mensajes recibidos**: no respetar que para quien consulta esos mensajes figuran como `read`.
3. **Cursor equivocado**: usar cursor de quien consulta en vez del otro participante.
4. **N+1 de cursores**: pedir cursor por cada mensaje en vez de una sola vez por conversación.

## Soluciones propuestas

1. Mantener `DeriveStatus` como función pura en `domain/message/status.go`.
2. Aplicar regla explícita: si `msg.SenderID != requestingUserID`, devolver `"read"`.
3. Resolver `otherUserID` desde la conversación y cargar ese cursor.
4. Cargar cursor una sola vez antes de iterar mensajes.

## Errores de seguridad, límites y abuso (pendiente)

1. **Estado filtrado indebidamente**: exponer estado de mensajes a usuarios no autorizados.
2. **Derivación con cursor incorrecto**: usar cursor de actor equivocado.
3. **Inconsistencia por carreras**: derivar estados sobre datos no sincronizados.
4. **Falta de límites en listados**: permitir consultas masivas sin paginación estricta.
5. **Observabilidad insuficiente**: no registrar inconsistencias de estado derivado.

## Definition of Done

- [ ] `DeriveStatus` existe en `domain/message/status.go` como función pura.
- [ ] `GET /conversations/{id}/messages` devuelve estados correctos según cursores.
- [ ] Hay tests unitarios de `DeriveStatus` para `read`, `delivered`, `sent` y mensaje recibido.
- [ ] `domain/` compila sin importar `client/`.
