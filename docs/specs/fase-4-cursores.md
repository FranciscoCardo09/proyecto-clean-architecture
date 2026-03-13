# Fase 4 — Cursor de Lectura y Delivery

## Objetivo de la fase

Almacenar por cada usuario y conversación hasta qué número de secuencia leyó (`LastReadSeq`) y hasta qué número recibió su dispositivo (`LastDeliveredSeq`). Esta es la base del sistema de estados: sin cursores, no hay forma de derivar si un mensaje está en sent, delivered o read.

## Estado: Incompleto

## Tareas

- [ ] **Entidad `ReadCursor` en domain**
  - Descripción: crear `domain/cursor/cursor.go` con campos `ConversationID`, `UserID`, `LastReadSeq int64`, `LastDeliveredSeq int64`. Métodos `AdvanceRead(seq int64) bool` y `AdvanceDelivery(seq int64) bool` que solo avanzan si el nuevo valor es mayor al actual.
  - Criterios de aceptación: `AdvanceRead(50)` en un cursor con `LastReadSeq=60` devuelve `false` y no modifica el cursor. `AdvanceRead(70)` devuelve `true` y actualiza a 70.
  - Dependencias: Fase 3.

- [ ] **Interfaz `CursorRepository` en domain**
  - Descripción: `Upsert(cursor ReadCursor) error` y `Get(conversationID, userID string) (ReadCursor, error)`.
  - Criterios de aceptación: `Upsert` crea el cursor si no existe; si existe, actualiza solo si el nuevo valor es mayor (usando GREATEST semántico). `Get` de un cursor inexistente devuelve un cursor vacío con seq=0, no error.
  - Dependencias: entidad ReadCursor.

- [ ] **Implementación en memoria de `CursorRepository`**
  - Descripción: `client/persistence/memory/cursor_repository.go`. Mapa `map[string]ReadCursor` donde la clave es `conversationID:userID`.
  - Criterios de aceptación: `Upsert` con seq menor al actual no retrocede el cursor. Concurrencia segura con RWMutex.
  - Dependencias: interfaz CursorRepository.

- [ ] **Endpoints REST de cursor**
  - Descripción: `PUT /conversations/{id}/read` recibe `{"last_read_seq": N}`, actualiza el cursor del usuario (header `X-User-ID`). `GET /conversations/{id}/read` devuelve el cursor actual.
  - Criterios de aceptación: `PUT` con seq menor al actual devuelve 200 pero no modifica el cursor. `GET` de cursor inexistente devuelve `{last_read_seq: 0, last_delivered_seq: 0}`, no 404.
  - Dependencias: implementación en memoria, ChatService.

- [ ] **Invariante: `LastDeliveredSeq >= LastReadSeq`**
  - Descripción: el repositorio no debe permitir que `LastReadSeq > LastDeliveredSeq`. Si se actualiza el read cursor, actualizar también el delivered si es necesario.
  - Criterios de aceptación: `Upsert` con `LastReadSeq=60, LastDeliveredSeq=50` auto-corrige a `LastDeliveredSeq=60`.
  - Dependencias: entidad ReadCursor.

## Posibles errores en esta fase

1. **`Get` devuelve error para cursor inexistente**: el llamador tiene que manejar el caso "no existe" cada vez, generando código repetitivo y posibles nil panics.
2. **Upsert sin GREATEST semántico**: si el Upsert sobreescribe directamente, un ACK tardío puede retroceder el cursor.
3. **Clave del mapa no canónica**: usar `userID:conversationID` en vez de `conversationID:userID` o viceversa causa inconsistencias si se construye la clave de formas distintas en distintos lugares.
4. **No actualizar delivered al avanzar read**: viola la invariante y puede producir estados incoherentes al derivar status.

## Soluciones propuestas

1. `Get` devuelve un `ReadCursor` vacío (con seq=0) si no existe, nunca error por "not found". Solo devuelve error en fallo de infraestructura.
2. `Upsert` usa `MAX(current, new)` para ambos campos antes de guardar.
3. Definir una función helper `cursorKey(convID, userID string) string` y usarla en todos los métodos del repositorio.
4. En `AdvanceRead`, si `seq > LastDeliveredSeq`, también actualizar `LastDeliveredSeq = seq`.

## Errores de seguridad, límites y abuso (pendiente)

1. **ACK falsificado**: aceptar cursores enviados para otra conversación.
2. **Escalada de lectura**: avanzar `read`/`delivery` sin validar pertenencia.
3. **Saltos inválidos de cursor**: permitir retrocesos o saltos inconsistentes.
4. **Flood de ACKs**: no limitar frecuencia de actualizaciones por cliente.
5. **Sin rastro de cambios**: falta de auditoría de avance de cursores.

## Definition of Done

- [ ] `AdvanceRead` y `AdvanceDelivery` nunca retroceden el cursor.
- [ ] `Get` de cursor inexistente devuelve cursor con seq=0, no error.
- [ ] `PUT /conversations/{id}/read` es idempotente: enviarlo dos veces con el mismo valor no cambia el estado.
- [ ] Invariante `LastDeliveredSeq >= LastReadSeq` se mantiene en todos los casos.
- [ ] Tests unitarios de AdvanceRead/AdvanceDelivery con casos de retroceso.
