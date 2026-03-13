# Fase 20 — Búsqueda de Mensajes

## Objetivo

Permitir que el usuario busque texto dentro de una conversación abierta y navegue directamente al mensaje encontrado. La búsqueda es de texto plano, sin soporte para expresiones regulares ni operadores especiales. Los resultados se ordenan del más reciente al más antiguo, se limitan a 50, y no afectan en ningún caso el cursor de lectura del usuario.

## Estado: Pendiente

## Dependencias: Fase 3 (Secuencias), Fase 8 (Integración frontend)

---

## Comportamiento del sistema

### 1. Endpoint de búsqueda

El sistema expone `GET /conversations/{id}/messages/search?q=<query>` para buscar dentro de una conversación. La búsqueda es insensible a mayúsculas y minúsculas. Los mensajes eliminados (tombstones) nunca aparecen en los resultados.

Los resultados se ordenan por `seq_id` descendente (más recientes primero) y se limitan a un máximo de 50. Cuando se devuelven exactamente 50 resultados, el campo `truncated` en la respuesta es `true`, indicando que puede haber más coincidencias no devueltas.

Contrato de respuesta exitosa:
```json
{"query": "pago", "results": [...], "total": 3, "truncated": false}
```

### 2. Validación del query

El sistema aplica las siguientes validaciones antes de ejecutar la búsqueda:

- Longitud mínima: 2 caracteres. Queries más cortos devuelven HTTP 400.
- Longitud máxima: 100 caracteres. Queries más largos devuelven HTTP 400.
- No se admiten expresiones regulares ni operadores de búsqueda; el sistema trata el query como texto literal.

### 3. Control de acceso

Solo los participantes de la conversación pueden ejecutar búsquedas en ella. Un usuario que no pertenece a la conversación recibe HTTP 403. Una conversación inexistente devuelve HTTP 404.

### 4. La búsqueda no avanza el cursor

Ejecutar una búsqueda no modifica el cursor de lectura del usuario ni el contador de mensajes no leídos. Es una operación de solo lectura que no tiene efectos secundarios sobre el estado de la conversación.

### 5. Indicador de truncamiento

Cuando la búsqueda encuentra exactamente 50 resultados, el servidor no puede saber con certeza si hay más coincidencias. En ese caso devuelve `truncated: true`. El cliente usa este valor para mostrar al usuario que debe refinar su búsqueda.

---

## Reglas de negocio

- Longitud mínima del query: 2 caracteres; longitud máxima: 100 caracteres.
- La búsqueda es insensible a mayúsculas y minúsculas (case-insensitive).
- La búsqueda nunca avanza el cursor de lectura.
- Solo los participantes de la conversación pueden buscar; los no participantes reciben 403.
- El máximo de resultados es 50; `truncated: true` cuando se devuelven exactamente 50.
- No se admiten regex ni operadores especiales; todo el query se trata como texto literal.
- El campo `sender_name` en los resultados se calcula en el handler, no se almacena en el mensaje.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Activar un `EventListener` de tipo `input` (o tecla Enter presionado/delay tipo *debounce*) en la barra de búsqueda insertada en el encabezado.
- Disparar la consulta al backend `GET /search?q={query}` y depositar los resultados devueltos en una nueva lista paralela o un modal superpuesto temporal en la UI.
- Si el usuario hace click en un resultado, `app.js` tiene que realizar un fetch de ese bloque de mensajes (usando cursores o *seq_id*) e inyectarlos localmente usando el método `scrollTo({id})` para visualizar en contexto de qué fecha era el mensaje.

**Uso de moléculas en la vista:**
- **`SearchBar` / Sidebar**: Al inyectar el HTML de los resultados buscados, el Frontend iterará reconstruyendo versiones crudas de los strings retornados. Utilizará un *highlighting*: a través de un regex en `app.js`, envuelve el tag detectado por la búsqueda con una `<mark>` u otra etiqueta de resaltado para que el CSS le aplique el color amarillo de forma pura, sin reactividad subyacente.

## Definition of Done

- [ ] `GET /conversations/{id}/messages/search?q=texto` devuelve resultados correctos y ordenados por seq_id DESC.
- [ ] La búsqueda es case-insensitive.
- [ ] Los mensajes eliminados (tombstones) no aparecen en los resultados.
- [ ] Query de 1 carácter devuelve HTTP 400; query de 2 caracteres devuelve resultados.
- [ ] Query de más de 100 caracteres devuelve HTTP 400.
- [ ] Un usuario no participante recibe HTTP 403.
- [ ] La búsqueda no modifica ningún cursor de lectura.
- [ ] `truncated: true` cuando se devuelven exactamente 50 resultados.
- [ ] El frontend aplica debounce de 400ms antes de enviar la petición.
- [ ] El frontend cancela la petición anterior con `AbortController` al modificar el query.
- [ ] Hacer clic en un resultado hace scroll al mensaje y lo resalta durante 2 segundos.
- [ ] Cerrar el panel limpia el query y los resultados.
- [ ] Tests unitarios de la búsqueda: coincidencia, sin coincidencia, tombstone excluido, case-insensitive, validación de longitud, truncamiento.
