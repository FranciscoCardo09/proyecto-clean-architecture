# Búsqueda de Mensajes

## Objetivo

Permitir que un usuario encuentre mensajes dentro de sus conversaciones sin tener que scrollear manualmente el historial.

## Problema que resuelve

En conversaciones activas con historial largo, encontrar un mensaje específico (un acuerdo, un número, una instrucción) requiere scrollear manualmente durante mucho tiempo. La búsqueda resuelve esto en segundos.

---

## Diseño funcional

### Alcance de la búsqueda

Hay dos niveles de búsqueda, implementados en fases distintas:

**Nivel 1 — Búsqueda dentro de una conversación:**
El usuario tiene un chat abierto y busca dentro de ese chat. Es el caso más frecuente y el más simple de implementar.

**Nivel 2 — Búsqueda global (futura):**
El usuario busca en todas sus conversaciones a la vez. Devuelve resultados agrupados por conversación. Se documenta aquí como extensión futura; la spec de esta fase cubre solo el Nivel 1.

### Qué se busca

- Texto plano, sin distinción de mayúsculas/minúsculas.
- Mínimo 2 caracteres de query.
- Máximo 100 caracteres de query.
- Se busca en el contenido del mensaje (`text`). No en nombres de usuario ni metadatos.
- Los mensajes soft-deleted (tombstones) no aparecen en resultados.
- No se soporta regex ni operadores especiales (eso es un vector de ataques y complejidad innecesaria).

### Resultado de búsqueda

Cada resultado incluye:
- El mensaje completo (para mostrarlo en contexto)
- El `seq_id` (para poder navegar a él en el chat)
- El nombre del emisor

Al hacer click en un resultado, el chat hace scroll hasta ese mensaje.

### Paginación de resultados

- Máximo 50 resultados por búsqueda.
- Ordenados por `seq_id` descendente (más recientes primero).
- Si hay más de 50 coincidencias, se muestra "Más de 50 resultados — refiná la búsqueda".

### Persistencia y rendimiento

- **In-memory (fases 1–18):** búsqueda lineal sobre el slice de mensajes de la conversación. Aceptable para historiales de tamaño razonable.
- **SQLite (fase 19+):** usar FTS5 (Full Text Search) con índice sobre el campo `text`. Consulta: `SELECT * FROM messages WHERE conversation_id = ? AND text MATCH ? AND deleted = 0 ORDER BY seq_id DESC LIMIT 50`.
- **PostgreSQL (fase 19+):** usar `tsvector` + `GIN` index. O búsqueda con `ILIKE` para simplicidad inicial.

---

## Invariantes del diseño

- La búsqueda solo devuelve mensajes de conversaciones donde el usuario es participante. No hay acceso cruzado.
- Los tombstones (mensajes soft-deleted) no aparecen en resultados.
- La búsqueda es de solo lectura; no modifica ningún estado.
- Los resultados no actualizan cursores de lectura (buscar no es lo mismo que leer).

---

## Qué aporta

- Ahorro de tiempo en encontrar información crítica en conversaciones largas.
- Evita reenvíos innecesarios de información que ya fue compartida.
- Mejora la confianza en el sistema como herramienta operativa.

## Qué no resuelve

- No es búsqueda semántica (no entiende sinónimos ni variaciones).
- No cubre archivos adjuntos (el sistema es actualmente text-only).
- No reemplaza un sistema de gestión documental.

---

## Criterio de éxito

El usuario puede encontrar cualquier mensaje de su historial escribiendo una palabra clave, en menos de 2 segundos, sin importar qué tan largo sea el historial.
