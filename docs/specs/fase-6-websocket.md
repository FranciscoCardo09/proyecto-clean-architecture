# Fase 6 — WebSocket

## Objetivo

Esta fase agrega un canal bidireccional en tiempo real entre el servidor y los clientes. El servidor empuja eventos a los clientes conectados (nuevos mensajes, cambios de estado) sin que los clientes tengan que hacer polling. Los clientes envían ACKs y otros eventos asíncronos por el mismo canal sin el overhead de HTTP. La interfaz `Notifier` se define en `domain/` para que el dominio pueda emitir notificaciones sin depender de ningún detalle de infraestructura.

## Estado: Incompleto

## Dependencias: Fase 5

---

## Comportamiento del sistema

### 1. Interfaz Notifier en dominio

El dominio define una interfaz `Notifier` en `domain/notifier/notifier.go`. `Caso de uso (`app/`)` recibe una implementación de esta interfaz por inyección de dependencias. Esto garantiza que `domain/` compile sin importar ningún paquete de `client/` ni ninguna librería de WebSocket.

### 2. Gestión de conexiones activas

El servidor mantiene un registro de conexiones activas mapeadas por `userID`. Un mismo usuario puede tener varias conexiones simultáneas (múltiples pestañas o dispositivos). Cuando un cliente se conecta, su conexión se añade al registro. Cuando se desconecta, se elimina solo esa conexión del registro. Si era la última conexión del usuario, la entrada del usuario se elimina del registro. El registro es seguro para uso concurrente.

### 3. Eventos del servidor al cliente

El servidor emite dos tipos de evento en esta fase:

- `new_message`: se envía a todos los participantes conectados de una conversación cuando se publica un nuevo mensaje. El emisor recibe su propio mensaje confirmado; el receptor recibe el mensaje entrante.
- `status_update`: se envía al emisor de un mensaje cuando el estado de ese mensaje cambia (por ejemplo, de `enviado` a `entregado` o a `leido`).

Ejemplo de evento `new_message`:


> *[Architectural Note: Detailed implementation code for json omitted. This section defines the protocol, state transitions, and expected interactions within the system.]*


Si el usuario destinatario no está conectado en el momento del evento, el evento se pierde. No existe persistencia de eventos WebSocket.

### 4. Eventos del cliente al servidor

El cliente envía eventos al servidor por el mismo canal WebSocket. Los tipos de evento relevantes en esta fase son `delivery_ack` y `read_ack`. El servidor los procesa por tipo mediante un despachador central.

### 5. Autenticación de la conexión

En desarrollo, el cliente incluye el `user_id` como parámetro de query al conectar: `ws://localhost:8080/ws?user_id=<uuid>`. El servidor verifica que el usuario existe antes de completar el handshake.

En producción, el cliente obtiene primero un ticket de un solo uso mediante una llamada REST autenticada y lo presenta en la URL de conexión. El servidor valida el ticket, que caduca tras su primer uso. La identidad del usuario queda fija para toda la vida de la conexión y nunca se toma del payload de los mensajes entrantes.

### 6. Ciclo de vida de la conexión

Al conectar, el servidor registra la conexión con el `userID` resuelto en el handshake. Al desconectar (por cierre normal o error), el servidor elimina esa conexión del registro. Si una escritura a una conexión falla, esa conexión se elimina del registro automáticamente.

---

## Reglas de negocio

- La interfaz `Notifier` debe residir en `domain/` y no puede importar nada de `client/`.
- `domain/` compila sin dependencias de infraestructura de WebSocket.
- Si un usuario no está conectado cuando se genera un evento, el evento se descarta sin error fatal.
- La identidad del usuario se determina en el handshake HTTP y no puede ser modificada por mensajes posteriores.
- El `userID` nunca se toma del payload de mensajes entrantes.
- Las escrituras a una misma conexión deben estar serializadas para evitar carreras de datos.
- Si una escritura a una conexión falla, esa conexión se elimina del registro.
- Un usuario puede tener múltiples conexiones activas simultáneas; un evento se envía a todas ellas.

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

- [ ] Dos clientes conectados intercambian mensajes en tiempo real.
- [ ] El emisor recibe `status_update` cuando el receptor envía ACKs.
- [ ] Desconexión de un cliente no rompe el resto.
- [ ] `Notifier` permanece en domain y su implementación en client.
- [ ] `domain/` compila sin dependencias de infraestructura.
