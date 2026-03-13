# Archivado de Conversaciones

## Objetivo

Permitir que un usuario oculte conversaciones de su lista principal sin perder el historial ni salir de grupos, reduciendo el ruido visual en la bandeja principal.

## Problema que resuelve

Con muchas conversaciones activas, la bandeja principal se vuelve difícil de leer. Las conversaciones de baja prioridad o inactivas empujan hacia abajo las conversaciones importantes. El archivado permite limpiar la vista sin perder nada.

---

## Diseño funcional

### Qué es archivar

Archivar una conversación la saca de la lista principal y la mueve a una sección separada "Archivado". Es una preferencia personal del usuario:

- **No afecta a los demás participantes.** Si Pedro archiva un chat con Juan, Juan sigue viéndolo en su lista normal.
- **No sale del grupo.** Si Pedro archiva un grupo, sigue siendo miembro, sigue recibiendo mensajes.
- **El historial se mantiene íntegro.** Mensajes, cursores, estados, todo intacto.

### Cuándo se desarchiva automáticamente

Cuando llega un mensaje nuevo a una conversación archivada, **se desarchiva automáticamente** y vuelve a la bandeja principal. Este es el comportamiento por defecto (igual que WhatsApp).

El usuario puede desactivar el desarchivado automático en la configuración: si desactiva esta opción, la conversación permanece archivada aunque lleguen mensajes nuevos, y el badge de no leídos aparece en la sección de archivado.

### Unread count en archivado

- La sección "Archivado" en el sidebar muestra el total de mensajes no leídos en todas las conversaciones archivadas.
- Ejemplo: si tengo 3 conversaciones archivadas con 2, 0 y 5 no leídos respectivamente, aparece un badge "7" en la sección archivado.

### Aplica a grupos y 1:1

El mecanismo es idéntico para conversaciones 1:1 y grupos. Archivar un grupo no implica salir del grupo.

---

## Invariantes del diseño

- El archivado es por usuario; no es un estado global de la conversación.
- Archivar no elimina mensajes ni altera el historial.
- Archivar un grupo no modifica la membresía del usuario.
- Los mensajes nuevos en una conversación archivada siempre son visibles en algún lugar (ya sea que vuelve a la bandeja principal por auto-desarchivado, o que el badge aparece en la sección de archivado).
- Nunca se pierde un mensaje nuevo por estar archivado.

---

## Qué aporta

- Lista principal más limpia y enfocada.
- Control sobre el ruido visual sin pérdida de información.
- Comportamiento consistente con apps de mensajería conocidas (WhatsApp, Telegram).

---

## Qué no resuelve

- No es un sistema de carpetas ni etiquetas (extensión futura).
- No permite "silenciar" notificaciones de forma granular (extensión futura).
- No es equivalente a salir de un grupo (para eso existe la operación de remoción de miembro).

---

## Riesgos principales

1. Usuario archiva y no sabe que le llegaron mensajes importantes.
2. Confusión entre archivar y salir de un grupo.
3. Badge de archivado ignorado por usuarios que no lo conocen.

## Mitigaciones funcionales

- El auto-desarchivado está activo por defecto para mensajes nuevos.
- La opción de desactivar auto-desarchivado tiene un texto explicativo claro.
- La sección de archivado siempre muestra el badge con no leídos acumulados.
- Al archivar un grupo, mostrar un tooltip o confirmación que aclare "sigues en el grupo".

---

## Criterio de éxito

El usuario puede mantener su bandeja principal con solo las conversaciones activas relevantes, sin perder mensajes ni membresías, y con plena visibilidad de que tiene conversaciones archivadas con actividad pendiente.
