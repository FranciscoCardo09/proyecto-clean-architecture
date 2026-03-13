# Fase 3 — Números de Secuencia

## Objetivo

Cada mensaje en una conversación recibe un número de secuencia entero incremental (`seq_id`) asignado por el servidor en el momento de guardarlo. Este número es la fuente de verdad para el orden de los mensajes y la base del sistema de cursores de lectura y entrega. Sin `seq_id`, no es posible decir "leí hasta aquí" ni ordenar conversaciones por actividad real de servidor. Esta fase también define el criterio de ordenación de la lista de conversaciones: la más activa (mayor `seq_id` conocido) aparece primero.

## Estado: Incompleto

## Dependencias: Fase 2

---

## Comportamiento del sistema

### 1. Asignación de seq_id al guardar un mensaje

1. Cuando el repositorio guarda un mensaje, obtiene el mayor `seq_id` existente en esa conversación y asigna el siguiente entero.
2. El primer mensaje de una conversación recibe `seq_id = 1`.
3. La asignación ocurre dentro del mismo bloque de exclusión mutua (mutex o transacción) que el guardado, garantizando que dos mensajes concurrentes reciban valores distintos.
4. El constructor del mensaje no asigna `seq_id`; ese campo queda en 0 hasta que el repositorio lo persiste.
5. El repositorio devuelve el mensaje ya con su `seq_id` asignado.

### 2. Consulta de mensajes por secuencia

1. El cliente puede solicitar mensajes a partir de un `seq_id` dado: "dame todos los mensajes con `seq_id` mayor que N".
2. Con `after_seq = 0` se obtienen todos los mensajes de la conversación.
3. Los mensajes se devuelven ordenados por `seq_id` ascendente.
4. Si no hay mensajes con `seq_id > N`, se devuelve una lista vacía.

### 3. Consulta del último seq_id de una conversación

1. El servidor expone la posibilidad de consultar cuál es el `seq_id` más alto en una conversación.
2. Si la conversación no tiene mensajes, el resultado es 0 (no un error).

### 4. Orden de la lista de conversaciones

1. La lista de conversaciones se ordena por el `seq_id` más alto conocido de cada conversación, en orden descendente (la más reciente primero).
2. El criterio de orden es el último evento confirmado por el servidor, no el reloj local del cliente.
3. Dos clientes distintos con los mismos datos del servidor deben ver el mismo orden.

### 5. Comportamiento con mensajes soft-deleted

1. Cuando un mensaje se marca como eliminado (soft-delete), su `seq_id` original se conserva.
2. El contador de secuencias no se altera: el siguiente mensaje sigue desde donde estaba.
3. El hueco en la secuencia es intencional y esperado.

---

## Reglas de negocio

- Los `seq_id` son por conversación: dos conversaciones distintas tienen sus propios contadores independientes comenzando en 1.
- Los `seq_id` son monotónicamente crecientes y nunca se reutilizan, incluso si un mensaje es eliminado.
- El `seq_id` nunca retrocede; una vez asignado, es permanente.
- La asignación de `seq_id` es responsabilidad exclusiva del repositorio; el servicio y el handler no deben asignarlo.
- `GetLastSeq` en una conversación sin mensajes devuelve 0, no un error.
- Los mensajes eliminados (tombstones) conservan su `seq_id` original sin modificación.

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

- [ ] El primer mensaje de cualquier conversación recibe `seq_id = 1`.
- [ ] Dos goroutines guardando mensajes concurrentemente en la misma conversación nunca producen `seq_id` duplicados.
- [ ] `GetAfterSeq(convId, 0, 100)` devuelve todos los mensajes ordenados por `seq_id` ascendente.
- [ ] `GetLastSeq` en una conversación vacía devuelve 0, no error.
- [ ] El `seq_id` de un mensaje soft-deleted no cambia después de la eliminación.
- [ ] Los contadores de secuencia son independientes por conversación.
- [ ] Tests de concurrencia para la asignación atómica de `seq_id` pasan sin fallos.
