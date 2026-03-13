# Fase 7 — Delivery ACK

## Objetivo de la fase

Rastrear cuándo el dispositivo del receptor descargó los mensajes, independientemente de si los leyó. Esto habilita el estado intermedio `delivered` (doble tick gris) entre `sent` y `read`.

## Estado: Incompleto

## Tareas

- [ ] **Procesar `delivery_ack` en el handler WebSocket**
  - Descripción: cuando el cliente envía `{"type": "delivery_ack", "conversation_id": "...", "last_delivered_seq": N}`, el servidor actualiza `LastDeliveredSeq` en el cursor del usuario y notifica al emisor.
  - Payload del cliente:
    ```json
    {
      "type": "delivery_ack",
      "conversation_id": "conv-abc",
      "last_delivered_seq": 55
    }
    ```
  - Criterios de aceptación: el cursor de Juan se actualiza con `LastDeliveredSeq = max(actual, 55)`. Pedro recibe `status_update` con los nuevos valores del cursor de Juan.
  - Dependencias: Fase 6, CursorRepository.

- [ ] **Envío automático de `delivery_ack` al recibir mensajes**
  - Descripción: cuando el servidor envía `new_message` al cliente, el cliente envía automáticamente `delivery_ack` con el `seq_id` del mensaje recibido. No requiere acción del usuario.
  - Criterios de aceptación: Juan recibe `new_message` con `seq_id=55`. Sin que Juan abra el chat, Pedro ve que sus mensajes pasaron a doble tick gris.
  - Dependencias: frontend (manejo del evento `new_message`).

- [ ] **Diferencia delivery vs read en el frontend**
  - Descripción: el frontend distingue entre `status = "delivered"` (doble tick gris) y `status = "read"` (doble tick azul). El `delivery_ack` es automático; el `read_ack` requiere que el usuario abra el chat y vea los mensajes.
  - Criterios de aceptación: Juan recibe los mensajes sin abrir el chat → Pedro ve ✓✓ gris. Juan abre el chat y scrollea → Pedro ve ✓✓ azul.
  - Dependencias: DeriveStatus (Fase 5), frontend.

## Posibles errores en esta fase

1. **Delivery ACK enviado como read ACK**: el cliente envía `read_ack` al recibir `new_message` en vez de `delivery_ack`. El emisor ve ticks azules aunque el receptor no haya abierto el chat.
2. **Delivery ACK no enviado al reconectar**: cuando Juan reconecta y recibe mensajes pendientes, no envía `delivery_ack` y los mensajes quedan en `sent` para Pedro.
3. **`LastDeliveredSeq` retrocediendo**: si un `delivery_ack` con seq menor al actual sobreescribe el cursor.
4. **Notificación al emisor equivocado**: notificar al receptor (Juan) en vez del emisor (Pedro) cuando llega el delivery_ack de Juan.

## Soluciones propuestas

1. El frontend envía `delivery_ack` automáticamente al procesar `new_message`. El `read_ack` solo se envía desde el `IntersectionObserver` cuando el usuario ve los mensajes.
2. Al reconectar, el cliente envía `delivery_ack` para cada conversación con el `seq_id` máximo recibido. Esto puede hacerse en el handler de la conexión WS inicial o en la lógica de sincronización.
3. `CursorRepository.Upsert` usa `MAX(current.LastDeliveredSeq, new.LastDeliveredSeq)`.
4. Al procesar el `delivery_ack` de Juan en la conversación con Pedro, el servicio notifica a Pedro (el otro participante), no a Juan.

## Errores de seguridad, límites y abuso (pendiente)

1. **ACK fuera de rango**: aceptar `seq` inexistente o no perteneciente a la conversación.
2. **ACK de tercero**: no validar que el emisor del ACK sea participante legítimo.
3. **Replays de ACK**: permitir duplicados que generan ruido o inconsistencias.
4. **Ausencia de límites**: no controlar frecuencia de ACK por conexión.
5. **Sin trazabilidad**: no registrar eventos anómalos de confirmación.

## Definition of Done

- [ ] Juan recibe mensajes nuevos sin abrir el chat. Pedro ve ✓✓ gris.
- [ ] Juan abre el chat y ve los mensajes. Pedro ve ✓✓ azul.
- [ ] `delivery_ack` con seq menor al cursor actual no retrocede el cursor.
- [ ] Al reconectar, el cliente envía `delivery_ack` con el seq más alto recibido.
