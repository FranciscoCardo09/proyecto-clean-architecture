# Seguridad y Auditoría

## Objetivo

Definir controles concretos de protección, autorización, trazabilidad y evidencia para una plataforma de mensajería financiera donde la integridad del historial y la identidad de los participantes son críticas.

## Modelo de amenaza

### Actores y motivaciones

| Actor | Motivación | Superficie de ataque |
|---|---|---|
| Usuario externo no autenticado | Acceder a conversaciones ajenas, inyectar mensajes | Endpoints REST, WebSocket |
| Usuario autenticado malicioso | Leer conversaciones donde no es participante, suplantar identidad | Header X-User-ID (dev), JWT claims (producción) |
| Script de abuso interno | Spam, flood de mensajes, saturar el sistema | Rate limits, tamaño de payload |
| Atacante pasivo (red) | Interceptar mensajes en tránsito | Transporte no cifrado |
| Atacante de aplicación | XSS, inyección de contenido | Contenido de mensajes, nombres de usuario |

### Qué protegemos

1. **Confidencialidad:** solo los participantes de una conversación acceden a su historial.
2. **Integridad:** el historial es inmutable; ningún mensaje puede eliminarse o reordenarse.
3. **Trazabilidad:** cada operación sensible queda registrada con evidencia suficiente para reconstruir incidentes.
4. **Disponibilidad:** el sistema resiste abuso de volumen sin degradar servicio a usuarios legítimos.

---

## Transporte

- **Toda comunicación debe usar TLS.** HTTPS para REST. WSS (`wss://`) para WebSocket. HTTP y WS sin cifrado están prohibidos en producción.
- El certificado TLS debe ser válido, no auto-firmado, y renovarse automáticamente (Let's Encrypt o equivalente).
- El frontend debe usar `Content-Security-Policy` para prevenir XSS y carga de recursos externos no autorizados.

---

## Autenticación

Ver `docs/design/autenticacion-y-sesiones.md` para el diseño completo.

Resumen:
- **Desarrollo:** header `X-User-ID` (inseguro, solo para desarrollo local).
- **Producción:** JWT con firma asimétrica (RS256). Token en cookie `httpOnly`+`Secure`+`SameSite=Strict` o ticket de corta vida para WebSocket.
- Sin autenticación válida, ningún endpoint devuelve datos. HTTP 401.

---

## Matriz de permisos

Estado actual: un solo rol (`user`). Futuro: rol `admin` (ver `docs/design/roles-y-administracion.md`).

| Operación | Usuario no autenticado | Usuario autenticado (participante) | Usuario autenticado (no participante) |
|---|---|---|---|
| Crear usuario | ✅ (registro abierto) | ✅ | ✅ |
| Listar usuarios | ❌ | ✅ | ✅ |
| Crear conversación | ❌ | ✅ | ✅ |
| Leer historial de conversación | ❌ | ✅ | ❌ |
| Enviar mensaje | ❌ | ✅ | ❌ |
| Editar mensaje propio | ❌ | ✅ (dentro de ventana) | ❌ |
| Fijar/desfijar mensaje | ❌ | ✅ | ❌ |
| Agregar reacción | ❌ | ✅ | ❌ |
| Reenviar mensaje | ❌ | ✅ (solo destinos donde participa) | ❌ |
| Agregar miembro a grupo | ❌ | ✅ (solo miembros actuales) | ❌ |
| Quitar miembro de grupo | ❌ | ✅ (solo miembros actuales) | ❌ |
| Archivar conversación | ❌ | ✅ (solo afecta su propia vista) | ❌ |
| Conectar WebSocket | ❌ | ✅ | ✅ |

**Regla transversal:** toda operación que modifica estado verifica primero que el `userID` autenticado sea participante de la conversación afectada. Esta verificación ocurre en la capa de servicio (`domain/service.go`), no solo en los handlers.

---

## Validación de inputs

### Contenido de mensajes
- Longitud máxima: 4.000 caracteres.
- No se renderiza HTML. El frontend trata el contenido como texto plano.
- No se ejecuta Markdown con sintaxis peligrosa (no links auto-ejecutables, no `<script>`).
- Los emojis en reacciones se normalizan a Unicode NFC antes de usarse como clave.

### Nombres de usuario
- Longitud: 2–64 caracteres.
- Se permiten letras, números, espacios, guiones y puntos.
- No se permiten caracteres de control, null bytes ni secuencias HTML.
- El nombre se sanitiza (trim + normalización Unicode) antes de persistir.

### Nombres de grupo
- Longitud: 2–128 caracteres.
- Mismas restricciones que nombre de usuario.

### IDs en rutas y payloads
- Todos los IDs son UUID v4. Se valida el formato antes de consultar repositorios.
- Un ID con formato inválido devuelve HTTP 400 sin consultar la base de datos.

---

## Catálogo de eventos auditables

Cada evento auditado persiste con: `timestamp_utc`, `actor_user_id`, `ip_origen`, `tipo_evento`, `recurso_afectado`, `resultado` (success/failure).

### Autenticación y sesiones
| Evento | Cuándo |
|---|---|
| `auth.login_success` | JWT emitido correctamente |
| `auth.login_failure` | Credenciales inválidas |
| `auth.ws_ticket_issued` | Ticket WebSocket generado |
| `auth.ws_connected` | Conexión WebSocket establecida |
| `auth.ws_disconnected` | Conexión WebSocket cerrada |
| `auth.token_expired` | Token rechazado por expiración |

### Mensajes
| Evento | Cuándo |
|---|---|
| `message.sent` | Mensaje creado y persistido |
| `message.edited` | Mensaje editado (incluye texto anterior y nuevo) |
| `message.forwarded` | Mensaje reenviado (origen y destino) |
| `message.pinned` | Mensaje fijado |
| `message.unpinned` | Mensaje desfijado |

### Conversaciones y grupos
| Evento | Cuándo |
|---|---|
| `conversation.created` | Conversación 1:1 creada |
| `group.created` | Grupo creado |
| `group.member_added` | Miembro agregado a grupo |
| `group.member_removed` | Miembro removido de grupo |
| `conversation.archived` | Conversación archivada |
| `conversation.unarchived` | Conversación desarchivada |

### Acceso indebido
| Evento | Cuándo |
|---|---|
| `access.unauthorized` | Intento de operación sin autenticación |
| `access.forbidden` | Operación sobre recurso sin permisos |
| `access.rate_limited` | Request bloqueado por rate limiting |

### Política de retención de logs de auditoría
- Los logs de auditoría **no se modifican ni eliminan** por usuarios.
- Retención mínima: 90 días en almacenamiento activo, 1 año en almacenamiento frío.
- Acceso a logs: solo rol `admin` (futuro) o acceso directo a infraestructura.

---

## Protección de datos personales

- **IP de origen:** se registra en cada mensaje para trazabilidad legal (ver `docs/design/offline-y-reconexion.md` para reglas de timestamp). En entornos con proxy/load balancer, se extrae del header `X-Forwarded-For` verificando que el proxy sea confiable.
- **Nombres de usuario:** son datos PII básicos. No se exponen en respuestas de APIs públicas más allá de lo necesario.
- **Cursores de lectura:** son datos de comportamiento. No se exponen a terceros ni participantes de otras conversaciones.
- **Historial de edición:** los textos anteriores son datos sensibles. Se exponen solo a participantes de la conversación.

---

## Riesgos principales y mitigaciones

| Riesgo | Mitigación |
|---|---|
| Suplantación de identidad | JWT con firma asimétrica; X-User-ID solo en dev |
| Acceso a conversación ajena | Verificación de membresía en capa de servicio, no solo en handler |
| Flood de mensajes | Rate limiting por usuario (ver `docs/design/limites-y-rate-limiting.md`) |
| Payload excesivo | Límite de tamaño en handler y WebSocket |
| Inyección XSS en contenido | Render como texto plano en frontend, sanitización en backend |
| Tokens robados | Expiración corta de JWT, cookie httpOnly en frontend |
| Reconexión abusiva | Backoff exponencial con jitter (ver `docs/design/offline-y-reconexion.md`) |
| Pérdida de evidencia | Logs de auditoría inmutables con retención garantizada |
| Replay de ACKs | Cursores monotónicos: ACK duplicado no tiene efecto |

---

## Invariantes del diseño

- No hay operación sensible sin verificación de identidad y pertenencia.
- No hay evento crítico sin huella de auditoría persistida.
- La evidencia de auditoría no es modificable por usuarios finales.
- Toda validación de seguridad ocurre en el servidor. El cliente puede validar para UX, pero el servidor es la autoridad.

---

## Criterio de éxito

El sistema puede responder quién hizo qué, cuándo, desde dónde y con qué resultado, con evidencia suficiente para resolver disputas en contextos financieros.
