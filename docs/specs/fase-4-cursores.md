# Fase 4 — Cursores de Entrega y Lectura

## Objetivo

Esta fase introduce los cursores: estructuras que registran, por cada par usuario-conversación, hasta qué número de secuencia fue entregado el mensaje al dispositivo (`last_delivered_seq`) y hasta qué número lo leyó el usuario (`last_read_seq`). Sin cursores, no hay forma de derivar si un mensaje está en estado "enviado", "entregado" o "leído", ni de calcular cuántos mensajes no leídos tiene una conversación. Es la base del sistema de estados de mensaje que se completa en fases posteriores.

## Estado: Incompleto

## Dependencias: Fase 3

---

## Comportamiento del sistema

### 1. Estructura del cursor

Cada cursor pertenece a un par (usuario, conversación) y contiene dos contadores:

- `last_delivered_seq`: el `seq_id` más alto que el dispositivo del usuario ha acusado como recibido.
- `last_read_seq`: el `seq_id` más alto que el usuario ha marcado como leído.

```json
{ "user_id": "uid-a", "conversation_id": "conv-1", "last_delivered_seq": 5, "last_read_seq": 3 }
```

### 2. Consulta del cursor

1. El cliente puede consultar el cursor de un usuario en una conversación.
2. Si el cursor no existe aún (ningún mensaje entregado ni leído), el servidor devuelve un cursor con ambos valores en 0; no devuelve 404.

### 3. Avance del cursor de entrega (delivery)

1. Cuando el dispositivo de un usuario recibe un mensaje por WebSocket, el frontend envía automáticamente un acuse de recibo al servidor.
2. El servidor actualiza `last_delivered_seq` al valor indicado, siempre que sea mayor al valor actual.
3. Si el valor enviado es menor o igual al actual, el servidor responde 200 pero no modifica el cursor.

### 4. Avance del cursor de lectura (read)

1. El cliente envía un acuse de lectura indicando hasta qué `seq_id` el usuario ha leído.
2. El servidor actualiza `last_read_seq` al valor indicado, siempre que sea mayor al actual.
3. Si al avanzar `last_read_seq` su nuevo valor supera `last_delivered_seq`, el servidor también avanza `last_delivered_seq` para mantener la invariante.
4. La implementación del `read_ack` desde el frontend se completa en la fase 8; en esta fase se define la lógica de servidor.

### 5. Persistencia del cursor

1. Si el cursor no existe al hacer un upsert, se crea con los valores indicados.
2. Si ya existe, solo se actualizan los campos cuyo nuevo valor es mayor al actual (semántica GREATEST).
3. Un ACK tardío o duplicado no puede retroceder ningún cursor.

---

## Reglas de negocio

- Los cursores solo avanzan; nunca retroceden (monotónicos).
- `last_delivered_seq >= last_read_seq` siempre. Si se avanza `last_read_seq` por encima de `last_delivered_seq`, el servidor corrige automáticamente `last_delivered_seq` al mismo valor.
- Un cursor que no existe se trata como si existiera con ambos valores en 0.
- El cursor pertenece al par (usuario, conversación); el mismo usuario puede tener cursores distintos en conversaciones distintas.
- Solo el propio usuario puede avanzar su cursor; no se puede avanzar el cursor de otro usuario.
- El `read_ack` desde el frontend no se implementa en esta fase (se difiere a fase 8); el servidor ya debe soportarlo.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*), prescindiendo de frameworks como Svelte o React.

**Estructura y Flujo:**
- **`app.js`**: Componente central que aloja el estado global y la lógica de la aplicación.
- **Componentes (`atoms/` y `molecules/`)**: Funciones generadoras de strings HTML (ej. `createAvatar()`, `createMessageBubble()`, `createInputBar()`).
- **Renderizado**: Se actualiza el DOM directamente inyectando los *string templates* mediante `innerHTML` o `insertAdjacentHTML`.
- **Estilos**: Archivos `.css` asociados a cada componente en su respectiva carpeta.

**Manejo de Datos de esta Fase:**
- `app.js` captura eventos a través de Event Listeners directos.
- Al procesar la respuesta del servidor o WebSocket, se reconstruyen partes de la UI llamando a las funciones `createX()` correspondientes sin Virtual DOM.

## Definition of Done

- [ ] `AdvanceRead` y `AdvanceDelivery` nunca retroceden el cursor.
- [ ] `Get` de un cursor inexistente devuelve un cursor con ambos valores en 0, no error.
- [ ] `PUT` del cursor de entrega es idempotente: enviarlo dos veces con el mismo valor no cambia el estado.
- [ ] La invariante `last_delivered_seq >= last_read_seq` se mantiene en todos los casos, incluyendo cuando se avanza `last_read_seq` por encima de `last_delivered_seq`.
- [ ] Tests unitarios de avance y retroceso de cursores pasan, incluyendo casos de intento de retroceso.
- [ ] El badge de no leídos en el sidebar se calcula correctamente a partir de `last_seq - last_read_seq`.
- [ ] El delivery ACK se envía automáticamente al recibir mensajes ajenos por WebSocket.
