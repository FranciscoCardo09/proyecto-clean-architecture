# Límites Operativos y Rate Limiting

## Objetivo

Definir los límites concretos de tamaño, volumen y frecuencia que protegen al sistema de abuso, saturación de memoria y degradación de servicio.

## Problema que resuelve

Sin límites explícitos, un solo cliente puede enviar mensajes de megabytes, hacer miles de requests por segundo o crear grupos con miles de miembros, degradando o colapsando el servicio para todos.

---

## Límites de contenido

### Mensajes de texto
| Límite | Valor | Justificación |
|---|---|---|
| Longitud máxima de texto | 4.000 caracteres | Suficiente para comunicación operativa; no es un editor de documentos |
| Longitud mínima de texto | 1 carácter | No se aceptan mensajes vacíos |
| Tamaño máximo del payload JSON completo | 16 KB | Cubre el texto más todos los campos del mensaje |

### WebSocket
| Límite | Valor |
|---|---|
| Tamaño máximo de frame | 64 KB |
| Tamaño máximo de mensaje (multi-frame) | 64 KB |
| Mensajes entrantes sin autenticar | 0 (se cierra la conexión) |

### Reacciones
| Límite | Valor |
|---|---|
| Emojis distintos por mensaje | 20 |
| Caracteres máximos de un emoji (normalizado NFC) | 8 bytes |

### Grupos
| Límite | Valor | Justificación |
|---|---|---|
| Miembros máximos por grupo | 200 | Límite operativo razonable para un chat de equipo |
| Longitud máxima del nombre de grupo | 128 caracteres | |
| Mensajes fijados por conversación | 20 | Evita saturación del panel de fijados |

### Usuarios
| Límite | Valor |
|---|---|
| Longitud mínima del nombre | 2 caracteres |
| Longitud máxima del nombre | 64 caracteres |

### Paginación
| Límite | Valor |
|---|---|
| Tamaño de página por defecto | 50 mensajes |
| Tamaño máximo de página | 100 mensajes |
| Comportamiento con `limit=0` | Devuelve página por defecto (50) |
| Comportamiento con `limit > 100` | Se clampea a 100 sin error |

---

## Rate Limiting

El rate limiting se aplica por **usuario autenticado** para operaciones autenticadas, y por **IP** para operaciones de registro/autenticación.

### Por usuario (operaciones autenticadas)

| Operación | Límite | Ventana |
|---|---|---|
| Enviar mensaje | 60 mensajes | 1 minuto |
| Editar mensaje | 20 ediciones | 1 minuto |
| Reenviar mensaje | 30 reenvíos | 1 minuto |
| Agregar/quitar reacción | 60 operaciones | 1 minuto |
| Fijar/desfijar mensaje | 20 operaciones | 1 minuto |
| Archivar/desarchivar | 30 operaciones | 1 minuto |
| Actualizar cursor (read/delivery ACK) | 120 operaciones | 1 minuto |
| Crear conversación/grupo | 10 creaciones | 1 minuto |
| Agregar miembro a grupo | 30 operaciones | 1 minuto |

### Por IP (operaciones de acceso)

| Operación | Límite | Ventana |
|---|---|---|
| Registro de usuario | 5 intentos | 1 hora |
| Login | 10 intentos | 15 minutos |
| Obtener WS ticket | 20 tickets | 1 minuto |
| Requests REST generales | 300 requests | 1 minuto |

### Por conexión WebSocket

| Operación | Límite | Ventana |
|---|---|---|
| Frames entrantes | 120 frames | 1 minuto |
| Conexiones simultáneas por usuario | 5 conexiones | — |

### Respuesta al exceder límites

- HTTP: `429 Too Many Requests` con header `Retry-After: <segundos>`.
- WebSocket: mensaje de error `{"type": "error", "code": "rate_limited", "retry_after": <segundos>}`.
- El evento se registra en auditoría (`access.rate_limited`).
- No se desconecta al usuario por superar el límite; se rechaza la operación específica.

---

## Reconexión WebSocket (backoff)

Cuando el cliente pierde la conexión, aplica backoff exponencial con jitter:

| Intento | Espera base | Jitter (±20%) | Espera efectiva |
|---|---|---|---|
| 1 | 1s | ±200ms | 0.8s – 1.2s |
| 2 | 2s | ±400ms | 1.6s – 2.4s |
| 3 | 4s | ±800ms | 3.2s – 4.8s |
| 4 | 8s | ±1.6s | 6.4s – 9.6s |
| 5 | 16s | ±3.2s | 12.8s – 19.2s |
| 6 | 32s | ±6.4s | 25.6s – 38.4s |
| 7+ | 60s | ±12s | 48s – 72s (máximo) |
| 10 | — | — | **Mostrar error permanente. Requiere acción manual del usuario.** |

El jitter evita que todos los clientes reconecten simultáneamente al mismo tiempo (thundering herd).

---

## Mensajes fijados: opciones de expiración

Cuando se fija un mensaje se puede elegir cuánto tiempo permanece fijado:

| Opción | Duración |
|---|---|
| 12 horas | 12h desde el momento de fijar |
| 24 horas | 1 día |
| 7 días | 1 semana |
| 30 días | 1 mes |
| Permanente | Sin expiración (por defecto) |

Al vencer el tiempo, el mensaje se desfija automáticamente y se notifica a los participantes via WebSocket (`message_unpinned` con razón `expired`). El mensaje en sí no cambia; solo deja de aparecer en el panel de fijados.

---

## Invariantes del diseño

- Los límites se aplican en el servidor. El cliente puede validarlos para dar feedback al usuario, pero el servidor es la autoridad.
- Superar un límite no es un error de autenticación; no bloquea la cuenta ni la sesión.
- Los límites de contenido se validan antes de procesar la lógica de negocio (fail fast).

---

## Qué no resuelve

- No sustituye monitoreo de infraestructura (CPU, memoria, disco).
- No evita ataques distribuidos (DDoS) a nivel de red — eso requiere protección en capa de infraestructura.
- Los valores son punto de partida razonable; deben ajustarse con datos reales de uso.

---

## Criterio de éxito

Un usuario malicioso o un bug en el cliente no puede degradar el servicio para el resto de los usuarios ni colapsar el proceso del servidor.
