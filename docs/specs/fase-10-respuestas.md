# Fase 10 — Respuestas (Replies)

## Objetivo

Esta fase permite que un usuario responda a un mensaje específico dentro de una conversación. La respuesta es un mensaje ordinario enriquecido con una referencia al mensaje original. El sistema muestra una cita del mensaje original dentro de la burbuja de la respuesta, y permite navegar al mensaje citado con un clic.

## Estado: Incompleto

## Dependencias: Fase 2 (entidad Message), Fase 3 (envío de mensajes)

---

## Comportamiento del sistema

### 1. Crear una respuesta

1. Al responder a un mensaje, el cliente envía el texto de la respuesta junto con el `reply_to_id` del mensaje original.
2. El servidor valida que el mensaje referenciado existe y pertenece a la misma conversación. Si el `reply_to_id` hace referencia a un mensaje de una conversación distinta, la operación es rechazada.
3. La respuesta es un mensaje ordinario con su propio `seq_id` y participa normalmente en el sistema de cursores y estados.
4. El servidor devuelve el nuevo mensaje junto con los datos del mensaje original (`replied_message`) para que el cliente pueda mostrar la cita sin necesidad de una segunda petición.

Ejemplo de datos del mensaje original incluidos en la respuesta:
```json
{ "sender_name": "Ana", "text": "¿Quedamos a las 5?" }
```

### 2. Respuesta a un mensaje eliminado (tombstone)

1. Si el mensaje original fue eliminado, el campo `text` del mensaje original en el historial se conserva tal como estaba en el momento de enviar la respuesta (historial inmutable).
2. Al mostrar la cita dentro de la burbuja de respuesta, si el mensaje original está marcado como eliminado, la cita muestra un indicador de "Este mensaje fue eliminado" en lugar del texto original.
3. La referencia por `reply_to_id` sigue siendo válida aunque el mensaje original haya sido eliminado.

### 3. Navegación a la cita

1. Al pulsar sobre la cita dentro de una burbuja de respuesta, el sistema desplaza la vista hasta el mensaje original.
2. La navegación se realiza buscando el elemento del DOM con el atributo `data-seq-id` correspondiente al mensaje original.
3. Si el mensaje original no está visible en el viewport (por estar fuera de la ventana cargada), el sistema lo carga y luego desplaza la vista.

---

## Reglas de negocio

- Solo se puede responder a mensajes de la misma conversación. Referenciar un mensaje de otra conversación es un error.
- Se puede responder a cualquier mensaje de la conversación: propio, ajeno o de grupos.
- Si el mensaje original es un tombstone (eliminado), la referencia sigue siendo válida pero la cita muestra el indicador de mensaje eliminado.
- La respuesta obtiene su propio `seq_id` mayor al del mensaje referenciado.
- Una respuesta no es diferente de un mensaje ordinario en cuanto a cursores, estado y unread count.
- No existe anidamiento de respuestas: una respuesta a otra respuesta referencia el mensaje inmediato anterior, no crea una jerarquía.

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

- [ ] Responder a un mensaje crea un nuevo mensaje con `reply_to_id` y `seq_id` propio.
- [ ] El servidor valida que el mensaje referenciado pertenece a la misma conversación.
- [ ] La respuesta JSON incluye `replied_message` con los datos del mensaje original.
- [ ] La cita en la burbuja de respuesta permite navegar al mensaje original con un clic.
- [ ] Respuesta a un mensaje eliminado muestra "Este mensaje fue eliminado" en la cita.
- [ ] Cancelar la `reply bar` limpia la referencia sin enviar el mensaje.
- [ ] El `seq_id` de la respuesta es siempre mayor al del mensaje referenciado.
