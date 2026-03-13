# Fase 16 — Archivado de Conversaciones

## Objetivo

Permitir que cada usuario archive conversaciones individuales o grupales para ocultarlas de su lista principal sin perder historial ni membresía. El archivado es por usuario y no afecta a los demás participantes. Las conversaciones archivadas quedan accesibles en una sección separada del sidebar con indicador de no leídos.

## Estado: Pendiente

## Dependencias: Fase 9 (grupos)

---

## Comportamiento del sistema

### 1. Archivar una conversación

Un participante puede archivar cualquier conversación de la que forme parte. La operación es por usuario: archivar una conversación de grupo no afecta a los demás miembros ni modifica la membresía. Archivar una conversación ya archivada es idempotente y no devuelve error. Solo los participantes pueden archivar.

### 2. Desarchivar una conversación

Un participante puede desarchivar manualmente cualquiera de sus conversaciones archivadas. La operación también es idempotente.

### 3. Auto-desarchivado al recibir mensaje nuevo

Por defecto, cuando llega un mensaje nuevo en una conversación archivada, el sistema desarchiva automáticamente esa conversación para el receptor. El emisor del mensaje no se desarchiva a sí mismo. Este comportamiento puede desactivarse por conversación: si el usuario tiene `auto_unarchive = false`, la conversación permanece archivada aunque lleguen mensajes nuevos. Cuando el auto-desarchivado ocurre, el cliente del usuario afectado recibe un evento WebSocket que le permite mover la conversación de la sección archivada a la principal sin polling.

### 4. Filtrado en la lista de conversaciones

`GET /conversations` no devuelve conversaciones archivadas por defecto. Para obtener solo las archivadas se usa el parámetro `?archived=true`. En ambos casos el filtro se aplica por el usuario autenticado, no por un parámetro de usuario en la URL.

### 5. Total de no leídos en archivadas

El cálculo del total de mensajes no leídos en las conversaciones archivadas del usuario lo realiza `Caso de uso (`app/`)`, coordinando los repositorios de configuración, cursores y mensajes. Este cálculo no pertenece al repositorio de configuración porque requiere acceso a múltiples repositorios, lo que violaría el principio de responsabilidad única.

### 6. Contrato de la API

`POST /conversations/{id}/archive` — respuesta:
```json
{ "archived": true, "archived_at": "2026-03-13T10:00:00Z" }
```

`DELETE /conversations/{id}/archive` — respuesta:
```json
{ "archived": false }
```

`PUT /conversations/{id}/auto-unarchive` — body:
```json
{ "auto_unarchive": false }
```

---

## Reglas de negocio

- El archivado es por usuario; no es una propiedad global de la conversación.
- Archivar un grupo no elimina al usuario del grupo ni modifica la lista de miembros.
- El valor por defecto de `auto_unarchive` es verdadero.
- Si `auto_unarchive = false`, la conversación permanece archivada aunque lleguen mensajes nuevos.
- El emisor de un mensaje nunca se auto-desarchiva a sí mismo por su propio mensaje.
- Un no-participante no puede archivar ni desarchivar una conversación ajena (HTTP 403).
- `GET /conversations` sin parámetros nunca devuelve conversaciones archivadas.
- `GET /conversations?archived=true` devuelve solo las conversaciones archivadas del usuario autenticado.
- El total de no leídos en archivadas (`archivedUnreadTotal`) se calcula en `Caso de uso (`app/`)`, no en `SettingsRepository`.
- Archivar o desarchivar dos veces seguidas es idempotente; no genera error.

---

## Frontend

La implementación en el cliente utiliza una arquitectura **Vanilla JS** (Proyecto *Chat-Quantex*).

**Responsabilidades de app.js en esta fase:**
- Modificar el fetch de inicio `GET /conversations` para que el render estándar ya no monte conversaciones cuyo `is_archived` sea `true`.
- Crear un nuevo botón secundario o pestaña superior "Archivados" en el Sidebar. Al clickear, `app.js` dispara un fetch manual a `GET /conversations?archived=true`, vacía la lista de Sidebar de un tirón y carga este otro dataset.
- Agregar en el menú contextual de conversación en el Sidebar el disparador `POST /archive` y el recíproco `DELETE /archive`.

**Uso de moléculas en la vista:**
- Todo se renderiza reusando íntegramente de la template pura `createParticipantItem()`, aunque idealmente pasándole quizá un ícono de "desarchivar" en reemplazo de otras acciones rápidas de estar visibles durante ese modo de visualización de la lista.

## Definition of Done

- [ ] `POST /conversations/{id}/archive` y `DELETE /conversations/{id}/archive` funcionan correctamente.
- [ ] `GET /conversations` no devuelve conversaciones archivadas.
- [ ] `GET /conversations?archived=true` devuelve solo las conversaciones archivadas del usuario autenticado.
- [ ] Auto-desarchivado al recibir mensaje nuevo cuando `auto_unarchive = true`.
- [ ] La conversación permanece archivada cuando `auto_unarchive = false` y llega un mensaje nuevo.
- [ ] Archivar un grupo no modifica la membresía del usuario.
- [ ] El emisor de un mensaje no se auto-desarchiva por su propio mensaje.
- [ ] Un no-participante recibe 403 al intentar archivar.
- [ ] El sidebar muestra la sección "Archivado" solo si hay al menos una conversación archivada.
- [ ] El badge en la sección archivada muestra el total de no leídos correcto.
- [ ] El evento WebSocket `conversation_unarchived` mueve la conversación a la lista principal en tiempo real.
- [ ] `GetArchivedUnreadTotal` está implementado en `Caso de uso (`app/`)`, no en `SettingsRepository`.
