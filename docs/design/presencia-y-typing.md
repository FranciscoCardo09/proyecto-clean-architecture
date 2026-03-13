# Presencia y Typing Indicators

## Objetivo

Informar a los participantes de una conversación si el otro está conectado y si está escribiendo en este momento, mejorando la percepción de comunicación en tiempo real.

## Problema que resuelve

Sin presencia ni typing, el chat se siente como un buzón de mensajes. El usuario no sabe si la otra persona está conectada o cuándo va a responder. Esto genera ansiedad innecesaria y mensajes de seguimiento redundantes.

---

## Presencia (online/offline)

### Estados posibles

| Estado | Significado |
|---|---|
| `online` | El usuario tiene una conexión WebSocket activa y eligió mostrarse disponible |
| `offline` | El usuario no tiene conexión activa, o eligió aparecer como desconectado |

No hay estado "ausente" ni "no molestar" en esta versión. Son extensiones futuras.

### Cómo se determina la presencia

- Al **conectar** el WebSocket: el usuario pasa a `online` (salvo que tenga activado el modo invisible).
- Al **desconectar** el WebSocket: el servidor espera 5 segundos antes de marcar como `offline` (grace period para reconexiones rápidas por cambio de red).
- Si el usuario tiene **múltiples conexiones activas** (varios dispositivos), sigue siendo `online` mientras al menos una conexión esté activa.

### Privacidad: modo invisible

El usuario puede elegir aparecer como `offline` aunque esté conectado. Esto se configura en su perfil (toggle "Aparecer desconectado").

- Cuando está en modo invisible: el servidor NO emite eventos de presencia para ese usuario.
- Cuando está en modo invisible: tampoco ve la presencia de los demás (principio de reciprocidad, igual que los read receipts).
- El modo invisible persiste hasta que el usuario lo desactiva explícitamente (no se resetea al reconectar).

### `last_seen`

- Cuando un usuario pasa a `offline`, se guarda el timestamp de desconexión como `LastSeen`.
- Se muestra a otros usuarios en formato relativo: "hace 5 minutos", "ayer a las 18:30", etc.
- Si el usuario tiene modo invisible activo, `LastSeen` no se expone a otros (se devuelve `null`).

### Propagación de presencia

- Los cambios de presencia se envían **solo a usuarios que tienen conversación activa con el usuario** (1:1 o grupos en común).
- No se broadcast la presencia a todos los usuarios del sistema.
- Evento WebSocket:
  ```json
  {
    "type": "presence_update",
    "user_id": "uuid",
    "status": "online",
    "last_seen": null
  }
  ```

### Persistencia

La presencia no se persiste en base de datos. Se mantiene en memoria del proceso del servidor:
- `map[userID]PresenceInfo` con `Status` y `LastSeen`.
- Al reiniciar el servidor, todos pasan a `offline` hasta que reconecten.

---

## Typing Indicators ("Fulano está escribiendo...")

### Comportamiento

- El cliente envía un evento `typing_start` cuando el usuario empieza a escribir en el input.
- El cliente envía `typing_stop` cuando el usuario borra todo el texto, envía el mensaje, o pasa 5 segundos sin escribir.
- El servidor retransmite estos eventos a los demás participantes de la conversación.
- La indicación de typing expira automáticamente en el cliente receptor después de **5 segundos** sin recibir un nuevo `typing_start` (por si se pierde el `typing_stop`).

### Eventos WebSocket (cliente → servidor)

```json
{ "type": "typing_start", "conversation_id": "uuid" }
{ "type": "typing_stop",  "conversation_id": "uuid" }
```

### Eventos WebSocket (servidor → clientes)

```json
{
  "type": "user_typing",
  "conversation_id": "uuid",
  "user_id": "uuid",
  "user_name": "Pedro",
  "typing": true
}
```

### Throttle en el cliente

Para no saturar con eventos de teclado:
- El cliente envía `typing_start` máximo **una vez por segundo** mientras el usuario escribe (throttle 1s).
- Si el usuario sigue escribiendo, reenvía `typing_start` cada 1 segundo para resetear el timer del receptor.

### Sin persistencia

Los eventos de typing son completamente efímeros. No se guardan en ningún repositorio. Si el servidor se reinicia, los indicadores de typing simplemente desaparecen.

### En grupos

En grupos con múltiples participantes, pueden aparecer varios indicadores simultáneos:
- "Pedro está escribiendo..."
- "Juan y María están escribiendo..."

El frontend agrupa los nombres cuando son más de 2.

---

## Invariantes del diseño

- La presencia es un reflejo del estado de conexión, no una declaración de disponibilidad para trabajo.
- Los indicadores de typing son efímeros; nunca afectan el historial ni los cursores.
- El modo invisible es simétrico: no ves ni te ven.
- Un servidor reiniciado no produce estados de presencia fantasma (todos pasan a offline).

---

## Qué no resuelve

- No hay estado "ausente" o "no molestar" (extensión futura).
- No hay notificaciones push para usuarios offline (extensión futura).
- No rastrea qué mensajes se leyeron en qué dispositivo específico (solo por usuario).

---

## Criterio de éxito

El usuario sabe en todo momento si la otra persona está conectada y cuando está por responderle, sin necesidad de enviar mensajes de "estás ahí?".
