# Fase 3 — Números de Secuencia

## Objetivo de la fase

Asignar a cada mensaje un número de secuencia incremental por conversación (`seq_id`). Este número es la base de los cursores de lectura y de todo el sistema de estados. Sin seq_ids ordenables, no es posible decir "leí hasta aquí".

También define la base del orden consistente de conversaciones: la lista de chats debe ordenarse por actividad confirmada por servidor, no por reloj local del cliente.

## Estado: Incompleto

## Tareas

- [ ] **Campo `SeqID int64` en la entidad `Message`**
  - Descripción: agregar el campo a la entidad. El constructor `NewMessage` no lo inicializa (queda en 0). El repositorio es quien lo asigna al guardar.
  - Criterios de aceptación: `NewMessage(...)` devuelve un mensaje con `SeqID = 0`. Después de `Save`, el mensaje tiene `SeqID > 0`.
  - Dependencias: Fase 2.

- [ ] **`MessageRepository.Save` asigna SeqID atómicamente**
  - Descripción: al guardar un mensaje, el repositorio obtiene el máximo `seq_id` actual de la conversación, le suma 1, y guarda el mensaje con ese valor. Todo bajo mutex (memory) o transacción (SQL).
  - Criterios de aceptación: dos mensajes guardados concurrentemente en la misma conversación reciben seq_ids distintos. El seq_id es monotónico (nunca decrece). `Save` devuelve el `Message` con el `SeqID` asignado.
  - Dependencias: campo SeqID en Message.

- [ ] **Métodos adicionales en `MessageRepository`**
  - Descripción: agregar `GetAfterSeq(conversationID string, afterSeq int64, limit int) ([]Message, error)` y `GetLastSeq(conversationID string) (int64, error)`.
  - Criterios de aceptación: `GetAfterSeq("conv-1", 50, 10)` devuelve hasta 10 mensajes con `seq_id > 50`, ordenados ascendentemente. `GetLastSeq` devuelve 0 si la conversación no tiene mensajes.
  - Dependencias: campo SeqID en Message.

- [ ] **Regla de orden para lista de conversaciones**
  - Descripción: la actividad reciente de una conversación se determina por último evento confirmado por servidor (último mensaje/confirmación relevante), no por timestamps de cliente.
  - Criterios de aceptación: dos clientes distintos ven el mismo orden de conversaciones con la misma data de servidor.
  - Dependencias: secuencias por conversación y servicio de listado.

- [ ] **Actualizar implementación memory de `MessageRepository`**
  - Descripción: proteger la asignación de `seq_id` con el mutex existente. Implementar `GetAfterSeq` y `GetLastSeq` en memoria.
  - Criterios de aceptación: los tests de concurrencia no producen seq_ids duplicados en la misma conversación.
  - Dependencias: interfaz actualizada.

## Posibles errores en esta fase

1. **SeqID global en vez de por conversación**: si se usa un contador global, dos conversaciones comparten el espacio de seq_ids y los cursores calculan mal el estado.
2. **Asignación de SeqID fuera del repositorio**: si el servicio o el handler asignan el seq_id, no está protegido por el mutex del repositorio, pudiendo duplicar.
3. **GetAfterSeq con orden incorrecto**: devolver mensajes en orden descendente o sin orden definido.
4. **SeqID de tombstone reutilizado**: al soft-delete, no incrementar el contador next_seq con el ID del mensaje eliminado. Los tombstones deben conservar su seq_id original.

## Soluciones propuestas

1. Mantener `seqCounters map[string]int64` (conversationID → último seq asignado) en el repositorio. Nunca compartir este contador entre conversaciones.
2. La asignación de seq_id es responsabilidad **exclusiva** del repositorio, dentro del lock. Documentarlo en la interfaz con un comentario.
3. `GetAfterSeq` ordena por `seq_id ASC` antes de retornar. Test explícito que verifica el orden.
4. Los tombstones conservan su seq_id original. El soft-delete no altera el seq_id ni el contador. Solo cambia `Deleted = true`.

## Errores de seguridad, límites y abuso (pendiente)

1. **Manipulación de orden**: permitir `seq_id` controlado por cliente.
2. **Condiciones de carrera**: generar secuencias duplicadas bajo concurrencia.
3. **Replays**: aceptar reintentos sin idempotencia y duplicar mensajes.
4. **Falta de límites de volumen**: permitir ráfagas que desbordan memoria.
5. **Sin auditoría de colisiones**: no registrar conflictos de secuencia.

## Definition of Done

- [ ] Dos goroutines guardando mensajes concurrentemente en la misma conversación nunca producen seq_ids duplicados.
- [ ] `GetAfterSeq("conv-x", 0, 100)` devuelve todos los mensajes ordenados por seq_id ASC.
- [ ] `GetLastSeq("conv-vacía")` devuelve 0, no error.
- [ ] El seq_id de un tombstone no cambia después del soft-delete.
- [ ] Tests de concurrencia para la asignación atómica.
