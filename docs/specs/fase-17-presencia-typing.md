# Fase 17 — Presencia y Typing Indicators

## Objetivo

Implementar el estado de presencia de cada usuario (online/offline/invisible) y el indicador de escritura en tiempo real ("Fulano está escribiendo..."). La presencia se gestiona de forma efímera en memoria mediante el WebSocket registry, sin persistencia en base de datos. El modo invisible permite al usuario usar la app sin aparecer como conectado ante sus contactos. Los typing indicators se retransmiten exclusivamente a los participantes de la conversación activa.

## Estado: Pendiente

## Dependencias: Fase 6 (WebSocket), Fase 9 (Grupos)

---

## Comportamiento del sistema

### 1. Ciclo de vida de la presencia

Cuando un usuario establece una conexión WebSocket, el `PresenceManager` (en `client/server/ws/`) invoca `SetOnline(userID)` y emite el evento `presence_update` con `status: "online"` a todos los usuarios con quienes comparte al menos una conversación. El estado se modela con `UserPresence.Status` y `UserPresence.LastSeen *time.Time`.

Cuando la conexión se cierra, el sistema inicia un período de gracia de 5 segundos antes de marcar al usuario como offline. Si el usuario reconecta dentro de ese período, el timer se cancela y no se emite ningún evento de desconexión. Solo si transcurren los 5 segundos sin que se reestablezca ninguna conexión, el `PresenceManager` llama `SetOffline(userID)` y emite `presence_update` con `status: "offline"` y el timestamp en `last_seen`.

Si el usuario tiene múltiples conexiones activas (distintos dispositivos o pestañas), el sistema solo lo marca offline cuando la última conexión se cierra y expira el período de gracia. La presencia es compartida por todas las conexiones del mismo usuario.

Al reiniciar el servidor, todos los estados de presencia se pierden. Los usuarios que reconectan recuperan el estado online automáticamente.

El evento de presencia tiene el siguiente contrato:
```json
{"type": "presence_update", "user_id": "uuid", "status": "online", "last_seen": null}
```

### 2. Modo invisible

El usuario puede activar el modo invisible mediante `PUT /users/me/settings → 200`, enviando `{"invisible_mode": true}`. Esto actualiza el campo `User.InvisibleMode bool` en el dominio. Al activarlo:

1. El sistema emite `presence_update` con `status: "offline"` a sus contactos, ocultando su actividad real.
2. Internamente, el servidor registra al usuario como activo, pero `PresenceReader.Get(userID)` verifica `User.InvisibleMode` antes de devolver el estado y reporta `"offline"` a cualquier consulta externa.
3. El usuario invisible no recibe eventos `presence_update` de otros usuarios; el `PresenceManager` filtra estos eventos antes de retransmitirlos.

Al desactivar el modo invisible, el sistema emite `presence_update` con `status: "online"` a sus contactos.

El endpoint `GET /users/{id}/presence → 200` siempre responde con el estado reportado: si el usuario tiene `User.InvisibleMode` activo, la respuesta será `status: "offline"` con `last_seen: null`, sin revelar que el usuario está conectado.

### 3. Restricción de visibilidad de presencia

Los eventos de presencia solo se envían a usuarios que comparten al menos una conversación con el usuario cuyo estado cambió. La presencia no se difunde a todo el sistema.

### 4. Typing indicators

El cliente envía eventos al servidor para indicar que está escribiendo en una conversación:

- `typing_start` con `conversation_id`: el usuario comenzó a escribir.
- `typing_stop` con `conversation_id`: el usuario dejó de escribir.

El servidor valida que el emisor es participante de la conversación y retransmite el evento `user_typing` a todos los demás participantes. El emisor no recibe su propio evento.

```json
{"type": "user_typing", "conversation_id": "uuid", "user_id": "uuid", "user_name": "Pedro", "typing": true}
```

Los typing indicators no se persisten. Si el servidor reinicia mientras alguien escribe, el indicador desaparece sin efecto adverso.

### 5. Expiración y throttle del typing indicator

En el receptor: si transcurren 5 segundos desde el último evento `user_typing` con `typing: true` sin recibir otro, el indicador se elimina automáticamente. Cada nuevo `typing_start` reinicia el timer.

En el emisor: el cliente aplica un throttle de 1 segundo. Si el usuario sigue escribiendo continuamente, el evento `typing_start` se envía como máximo una vez por segundo. Cuando el usuario deja de escribir, se envía `typing_stop`.

---

## Reglas de negocio

- La presencia es efímera: no se persiste en base de datos y se pierde al reiniciar el servidor.
- El período de gracia es de exactamente 5 segundos; pasado ese tiempo sin reconexión, el usuario se marca offline.
- Si el usuario tiene múltiples conexiones, el sistema solo lo marca offline cuando todas cierran y expira el período de gracia.
- El modo invisible nunca expone el estado real del usuario al exterior; `Get` siempre verifica el modo invisible antes de devolver el estado.
- Los usuarios con modo invisible no reciben eventos de presencia de otros usuarios.
- Los typing indicators solo llegan a los participantes de la conversación, nunca al emisor.
- No existe persistencia de typing: un reinicio del servidor limpia todos los indicadores sin consecuencias.
- `PresenceManager` implementa la interfaz `PresenceReader` definida en `domain/presence/`, siguiendo el principio de inversión de dependencias: el dominio define la interfaz, `client/` la implementa.
- `domain/presence/` debe compilar sin imports de ningún paquete de `client/`.
- La presencia solo se difunde a usuarios con conversación en común, nunca a todos los usuarios del sistema.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Al recibir del `ws.onmessage` los eventos `presence_update` (donde cambia `status`: `online` u `offline`), se busca en el DOM del listado de conversaciones al participante y también en la vista de detalle superior del chat actual. A través de un simple `document.getElementById` u optimización manual de DOM, se cambia la clase que controla el color del circulito.
- Para el *Typing*: Al detectar entrada de teclado en `InputBar` (listener de `input`), `app.js` aplica un *debounce técnico* (de unos 2000-3000 ms). Primero envía un evento `typing_start` vía WS. El timer resetea su contador ante cada tipeo. Si deja de tipear (y timer vence) o borra el texto completamente o envía el mensaje, despacha el evento `typing_stop`.
- Recíprocamente, si `app.js` detecta `typing_start` de otra persona en el socket, levanta un temporizador en el cliente para mostrar *"Paco está escribiendo..."* en el Header del Chat y en el sub-nodo del sidebar. Si a los 5 segundos no recibe otro evento o actualización que lo prolongue, o recibe `typing_stop`, oculta de forma preventiva el string para evitar que el estado quede congelado eternamente por latencia.

**Uso de moléculas en la vista:**
- **`StatusBadge` (`atoms/StatusBadge/`)**: La función renderizadora ahora lee explícitamente el parametro `online` y retorna el punto con la clase `.online` o `.offline`.
- **Typing Indicator**: Se puede inyectar un span efímero o un bloque en el footer del `chat-area` con la leyenda de *typing* mediante HTML simple en vez de alterar persistencias pesadas de componentes reactivos.

## Definition of Done

- [ ] Al conectar WebSocket, el usuario aparece como `online` a sus contactos.
- [ ] Al desconectar, no se emite `offline` hasta que transcurran 5 segundos sin reconexión.
- [ ] Reconexión dentro del período de gracia no emite ningún evento de presencia adicional.
- [ ] Con múltiples conexiones activas, el sistema solo marca offline cuando la última cierra y expira el período de gracia.
- [ ] Modo invisible: el usuario aparece como `offline` ante sus contactos aunque esté conectado.
- [ ] Usuarios con modo invisible no reciben eventos `presence_update` de otros.
- [ ] `GET /users/{id}/presence` devuelve el estado correcto respetando el modo invisible.
- [ ] `typing_start` se retransmite solo a los participantes de la conversación, nunca al emisor.
- [ ] El indicator de typing expira en 5s si no llega nuevo `typing_start`.
- [ ] El cliente aplica throttle: máximo un `typing_start` por segundo.
- [ ] La presencia solo se difunde a usuarios con conversación en común.
- [ ] `domain/presence/` compila sin imports de `client/`.
- [ ] Tests unitarios del `PresenceManager` (SetOnline, SetOffline, Get, modo invisible, concurrencia).
- [ ] Tests de integración para el ciclo completo de conexión, desconexión y período de gracia.
