# MVP — Definición de Alcance

Este documento define qué puede y qué no puede hacer el sistema en su versión mínima viable. El MVP cubre las fases 1 a 9, más las mejoras de UX básicas de la fase 15.

El objetivo del MVP es: **dos o más personas pueden chatear en tiempo real, en chats 1:1 y grupos, con confirmación visual de entrega y lectura.**

---

## Lo que el MVP SÍ puede hacer

### Identidad
- Un usuario ingresa su nombre y queda registrado.
- El sistema lo identifica en todas las sesiones posteriores (ID guardado en el navegador).
- No hay contraseña ni login — el acceso es por nombre de usuario y dispositivo.

### Conversaciones 1:1
- Crear una conversación con otro usuario registrado.
- Ver la lista de conversaciones activas en el sidebar, ordenada por actividad más reciente.
- Ver el historial de mensajes al abrir una conversación.

### Grupos
- Crear un grupo con nombre y múltiples participantes.
- Cualquier participante puede enviar mensajes al grupo.
- El grupo aparece en el sidebar junto a las conversaciones 1:1.
- No hay roles dentro del grupo (todos son iguales).

### Mensajes de texto
- Enviar mensajes de texto (máximo 4.000 caracteres).
- Ver el mensaje aparecer inmediatamente en la propia pantalla con estado "enviando".
- Recibir mensajes de otros en tiempo real vía WebSocket.

### Estados de mensaje
- **Enviando** → reloj mientras se confirma el envío.
- **Enviado** → ✓ (el servidor lo guardó).
- **Entregado** → ✓✓ gris (el destinatario lo recibió en su dispositivo).
- **Leído** → ✓✓ azul (el destinatario abrió la conversación y lo vio).

### Lectura progresiva
- Al abrir una conversación, los mensajes no leídos se marcan con un separador visual.
- El badge de no leídos en el sidebar se actualiza automáticamente.
- Los mensajes se marcan como leídos solo si la app está en primer plano y la conversación está activa.
- Si el usuario scrollea hacia arriba, los mensajes fuera de vista no se marcan como leídos.

### Reconexión automática
- Si se pierde la conexión WebSocket, el sistema reconecta automáticamente con backoff exponencial.
- Durante la reconexión, se muestra un aviso "Reconectando...".
- Al reconectar, se cargan los mensajes perdidos durante la desconexión.

---

## Lo que el MVP NO puede hacer

### Autenticación real
- No hay contraseña, sesión JWT ni verificación de identidad.
- Cualquiera que conozca un ID puede impersonar a ese usuario.
- Esto es aceptable para el MVP en un entorno controlado; la autenticación real es fase 22.

### Persistencia de datos
- Los datos viven en memoria RAM. Si el servidor se reinicia, se pierden todas las conversaciones y mensajes.
- La persistencia en disco (SQLite/PostgreSQL) es fase 21.

### Búsqueda de mensajes
- No se puede buscar texto dentro de una conversación.
- Para encontrar un mensaje hay que scrollear manualmente.
- La búsqueda es fase 20.

### Reacciones
- No se pueden reaccionar a mensajes con emojis.
- Es fase 11.

### Respuestas (replies)
- No se puede responder a un mensaje específico (citar).
- Es fase 10.

### Reenvío de mensajes
- No se puede reenviar un mensaje a otra conversación.
- Es fase 12.

### Mensajes fijados
- No se pueden fijar mensajes en una conversación.
- Es fase 13.

### Edición de mensajes
- Una vez enviado, un mensaje no se puede editar.
- Es fase 14.

### Archivar conversaciones
- No se puede ocultar una conversación de la lista sin salir del grupo.
- Es fase 16.

### Presencia y "está escribiendo..."
- No se ve si un usuario está online u offline.
- No hay indicador de typing ("Fulano está escribiendo...").
- Es fase 17.

### Privacidad del "visto"
- No hay opción para desactivar los read receipts (doble tick azul siempre visible).
- Es fase 18.

### Sincronización entre dispositivos
- Abrir el chat en otro navegador/dispositivo no sincroniza el badge de no leídos.
- Es fase 19.

### Eliminación de mensajes
- El historial es inmutable. No hay forma de borrar un mensaje enviado.
- Esta restricción es permanente por diseño (auditoría).

### Archivos adjuntos
- Solo se pueden enviar mensajes de texto. No hay soporte para imágenes, archivos, audio ni video.

### Notificaciones push
- No hay notificaciones del sistema operativo cuando llega un mensaje.

### Panel de administración
- No hay roles de admin, no hay forma de banear usuarios ni gestionar el sistema.
- Es fase 27–28.

### Rate limiting
- No hay límites por velocidad de envío en el MVP. Se asume uso honesto en entorno controlado.
- Es fase 23.

---

## Criterio de éxito del MVP

El MVP está completo cuando:

1. Juan y Pedro pueden intercambiar mensajes en tiempo real y ver el estado (enviado / entregado / leído).
2. Juan puede crear un grupo con Pedro y María, y los tres pueden chatear.
3. Al abrir una conversación con mensajes no leídos, el badge desaparece y los ticks se vuelven azules.
4. Si se pierde la conexión, el sistema reconecta y recupera los mensajes sin intervención del usuario.
5. Todo funciona en el navegador sin instalar nada.

---

## Fases incluidas en el MVP

| Fase | Feature |
|------|---------|
| 1 | Identidad de usuario (nombre + ID) |
| 2 | Conversaciones 1:1 |
| 3 | Números de secuencia (orden correcto de mensajes) |
| 4 | Cursor de lectura y delivery |
| 5 | Estado derivado de mensajes (enviando/enviado/entregado/leído) |
| 6 | WebSocket bidireccional + reconexión |
| 7 | Delivery ACK automático |
| 8 | Lectura progresiva E2E (badge, separador visual, auto-scroll) |
| 9 | Grupos |
| 15 | UX básica (agrupación visual, estado enviando con reloj) |

---

## Fases fuera del MVP

| Fase | Feature | Motivo de exclusión |
|------|---------|---------------------|
| 10 | Replies | Mejora UX, no crítico para comunicación básica |
| 11 | Reacciones | Nice-to-have |
| 12 | Reenvío | Nice-to-have |
| 13 | Mensajes fijados | Nice-to-have |
| 14 | Edición | Nice-to-have |
| 16 | Archivado | Nice-to-have |
| 17 | Presencia y typing | Mejora UX, no bloquea comunicación |
| 18 | Privacidad del visto | Requiere autenticación real antes |
| 19 | Múltiples dispositivos | Requiere autenticación real antes |
| 20 | Búsqueda | Requiere historial extenso para ser útil |
| 21–26 | Infraestructura | Post-MVP: persistencia, auth, rate limiting, tests |
| 27–28 | Admin y acceso | Post-MVP: control de plataforma |
