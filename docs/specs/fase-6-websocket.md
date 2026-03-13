# Fase 6 — WebSocket

## Objetivo de la fase

Agregar un canal bidireccional en tiempo real para que el servidor notifique a los clientes cuando cambia el estado de sus mensajes, y para que los clientes envíen ACKs sin overhead de HTTP.

> Nota: la implementación actual usa WebSocket (`gorilla/websocket`). La dirección arquitectónica de largo plazo contempla MQTT/Mosquitto (ver `docs/design/canal-de-comunicacion.md`).

Decisión funcional cerrada: el canal debe ser bidireccional porque el cliente envía eventos asincrónicos de estado (`send_message`, `delivery_ack`, `read_ack`, sincronización de reconexión) y el servidor emite actualizaciones en vivo.

## Estado: Incompleto

## Tareas

- [ ] **Interfaz `Notifier` en domain**
  - Descripción: definir `domain/notifier/notifier.go` con la interfaz de notificación requerida por el dominio.
  - Criterios de aceptación:
    - Está en `domain/`.
    - No depende de `client/`.
    - `ChatService` la recibe por inyección.

- [ ] **Registry de conexiones WebSocket**
  - Descripción: implementar `client/server/ws/registry.go` con mapeo `userID -> múltiples conexiones`.
  - Criterios de aceptación:
    - Soporta varias pestañas/dispositivos por usuario.
    - `Register` agrega una conexión.
    - `Unregister` elimina solo la conexión desconectada.
    - Limpia la clave cuando no quedan conexiones.
    - Es thread-safe.

- [ ] **Implementación de `Notifier` vía WebSocket**
  - Descripción: implementar `client/server/ws/notifier.go` para emitir eventos JSON a conexiones activas.
  - Criterios de aceptación:
    - Si usuario no conectado, retorna sin error fatal.
    - Si una conexión falla, se elimina del registry.

- [ ] **Handler WebSocket**
  - Descripción: `client/server/ws/handler.go` expone `GET /ws`, hace upgrade y procesa mensajes entrantes por `type`.
  - Tipos de cliente en esta fase:
    - `send_message`
    - `read_ack`
    - `delivery_ack`
    - `sync_state` (cuando aplique reconexión)
  - Criterios de aceptación:
    - Registra conexión con `X-User-ID` al conectar.
    - Desregistra al desconectar.

- [ ] **Eventos servidor -> cliente**
  - Descripción: emisión de:
    - `new_message`
    - `status_update`
    - `message_deleted`
    - (y confirmaciones como `message_sent` cuando aplique)
  - Criterios de aceptación:
    - `send_message` notifica al receptor y confirma al emisor.
    - `read_ack` del receptor termina notificando `status_update` al emisor.

## Posibles errores en esta fase

1. **Escritura en conexión cerrada**: error no manejado que rompe flujo de notificación.
2. **Fuga de conexiones en registry**: no limpiar conexiones muertas.
3. **Race al escribir en la misma conexión**: múltiples goroutines escribiendo en paralelo.
4. **Identidad insegura**: tomar `userID` del payload en vez del contexto de conexión.

## Soluciones propuestas

1. Manejar error de escritura y remover conexión fallida.
2. Asegurar cleanup con `defer Unregister(...)`.
3. Serializar escrituras por conexión (writer único o cola por conexión).
4. Resolver identidad en handshake HTTP y no confiar en payload para autoría.

## Errores de seguridad, límites y abuso (pendiente)

1. **Conexiones no autenticadas**: aceptar sockets sin validar identidad/sesión.
2. **Inyección de eventos**: procesar `type`/payload sin validación estricta.
3. **Falta de rate limit por conexión**: permitir flooding de mensajes.
4. **Payload excesivo**: no limitar tamaño de frame ni profundidad de JSON.
5. **Sin control de origen**: no validar origen/CORS/handshake según política.

## Definition of Done

- [ ] Dos clientes conectados intercambian mensajes en tiempo real.
- [ ] El emisor recibe `status_update` cuando el receptor envía ACKs.
- [ ] Desconexión de un cliente no rompe el resto.
- [ ] `Notifier` permanece en domain y su implementación en client.
- [ ] `domain/` compila sin dependencias de infraestructura.
