# Fase 2 — Conversaciones 1:1

## Objetivo

Esta fase introduce la entidad `Conversation` que vincula a dos usuarios en un canal de mensajes. Define las reglas de creación idempotente (una conversación entre A y B es única, sin importar quién la crea o cuántas veces), el modelo de acceso (cada usuario solo ve sus propias conversaciones) y la inmutabilidad del historial (los mensajes no pueden eliminarse de forma destructiva). Es la base sobre la que se construyen todas las fases de mensajería.

## Estado: Incompleto

## Dependencias: Fase 1

---

## Comportamiento del sistema

### 1. Crear una conversación

1. El cliente envía una solicitud indicando los dos participantes: el usuario que inicia (tomado del header `X-User-ID`) y el usuario destinatario.
2. El servidor verifica que los dos participantes son distintos.
3. Si ya existe una conversación entre esos dos usuarios, el servidor la devuelve sin crear una nueva.
4. Si no existe, el servidor crea la conversación con un UUID, guarda los dos participantes y devuelve 201.
5. El servidor normaliza internamente el orden de los participantes al crear y buscar, de modo que A-B y B-A apunten al mismo registro.

```json
{ "id": "conv-uuid", "participant1": "uid-a", "participant2": "uid-b" }
```

### 2. Listar conversaciones de un usuario

1. El cliente solicita la lista de conversaciones proporcionando su ID (por header o query param).
2. El servidor devuelve únicamente las conversaciones en las que ese usuario es participante.
3. Cada conversación en la lista incluye el nombre del otro participante y una vista previa del último mensaje (puede estar vacía si no hay mensajes aún).

### 3. Leer mensajes de una conversación

1. El cliente solicita los mensajes de una conversación.
2. El servidor verifica que el usuario que solicita (header `X-User-ID`) es participante de esa conversación.
3. Si no es participante, el servidor responde con 403.
4. Si es participante, el servidor devuelve la lista de mensajes ordenada por orden de llegada, cada uno con `sender_name` calculado en la capa de transporte (no en el dominio).

### 4. Enviar un mensaje

1. El cliente envía el contenido del mensaje a una conversación específica.
2. El servidor verifica que el remitente (header `X-User-ID`) es participante de la conversación.
3. Si no es participante, el servidor responde con 403.
4. El mensaje se almacena vinculado a la conversación y al remitente por ID.

### 5. Historial inmutable

1. No existe endpoint de eliminación destructiva de mensajes para el usuario final.
2. Si un mensaje debe ser desestimado visualmente, se marca con una bandera visible (por ejemplo "eliminado") pero el registro se conserva con su posición en el historial intacta.

---

## Reglas de negocio

- Una conversación entre los usuarios A y B es única: crearla dos veces devuelve el mismo objeto.
- Los dos participantes de una conversación deben ser distintos; no se puede crear una conversación consigo mismo.
- Un usuario solo puede leer y escribir en conversaciones en las que participa.
- El historial de mensajes es inmutable: no se expone borrado destructivo al usuario final.
- El campo `sender_name` en la respuesta de mensajes se calcula en el handler, no en la entidad de dominio; el dominio solo almacena `sender_id`.
- Si falta el header `X-User-ID` en endpoints que lo requieren, el servidor responde 400.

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

- [ ] La capa `domain/` compila sin importar nada de `client/`.
- [ ] `POST /conversations` entre los mismos participantes devuelve la misma conversación en llamadas repetidas (idempotencia).
- [ ] `GetByParticipants` es simétrico: A-B y B-A devuelven la misma conversación.
- [ ] No existe endpoint de borrado destructivo de mensajes para el usuario final.
- [ ] `GET /conversations/{id}/messages` incluye el campo `sender_name` en cada mensaje de la respuesta.
- [ ] Un usuario no participante recibe 403 al intentar leer mensajes de una conversación ajena.
- [ ] Tests del repositorio en memoria pasan: simetría de `GetByParticipants` e inmutabilidad del historial.
