# Autenticación y Sesiones

## Objetivo

Definir el mecanismo de verificación de identidad para REST y WebSocket, garantizando que cada operación pueda atribuirse a un usuario concreto sin posibilidad de suplantación.

## Problema que resuelve

Sin autenticación real, cualquier cliente puede enviarse el ID que quiera y actuar en nombre de otro usuario. En una plataforma financiera esto es inaceptable para producción.

---

## Estado actual (desarrollo)

El header `X-User-ID: <uuid>` identifica al usuario en todos los requests.

**Esto es inseguro y está aceptado solo para desarrollo local.** Cualquier cliente puede enviar cualquier UUID y actuar como otro usuario. No usar en staging ni producción.

---

## Producción: JWT

### Flujo general

1. El usuario se autentica con sus credenciales (contraseña, magic link u otro mecanismo definido en la fase de control de acceso).
2. El servidor valida las credenciales y emite un **JWT firmado con clave asimétrica (RS256)**.
3. El JWT se almacena en una cookie `httpOnly + Secure + SameSite=Strict` en el frontend.
4. Cada request REST incluye la cookie automáticamente. El servidor extrae y valida el JWT.
5. El JWT tiene expiración corta (15 minutos). Se renueva silenciosamente con un refresh token de vida más larga (7 días) almacenado en otra cookie httpOnly.

### Contenido del JWT (claims)

```json
{
  "sub": "user-uuid-v4",
  "name": "Pedro García",
  "iat": 1710000000,
  "exp": 1710000900
}
```

Solo claims mínimos. No se guardan permisos ni roles en el token (se derivan del servidor al validar).

### Validación en servidor (Go)

- Verificar firma con clave pública RS256.
- Verificar `exp` no expirado.
- Verificar que el `sub` existe en `UserRepository`.
- Si falla cualquier validación: HTTP 401, sin información de detalle en la respuesta (no revelar si el token fue adulterado o simplemente expiró).

---

## Autenticación WebSocket

### El problema específico

La API de `WebSocket` del navegador no permite enviar headers personalizados en el handshake HTTP. Por lo tanto, no se puede enviar el JWT como `Authorization: Bearer` directamente.

### Mecanismo: ticket de corta vida

Se usa un proceso de dos pasos:

**Paso 1 — Obtener ticket:**
```
POST /auth/ws-ticket
Cookie: jwt=<token>

Response 200:
{ "ticket": "random-string-32-chars", "expires_in": 30 }
```

- El ticket es una cadena aleatoria criptográficamente segura (32 bytes, hex o base64url).
- Tiene una vida útil de **30 segundos**.
- Es de **un solo uso**: el servidor lo invalida al primer uso.
- Se almacena en memoria del servidor (mapa con expiración).

**Paso 2 — Conectar WebSocket:**
```
GET /ws?ticket=<ticket>
```

- El handler de WebSocket valida el ticket, obtiene el `userID` asociado y establece la conexión.
- Si el ticket es inválido, expiró o ya fue usado: cierra la conexión con código 4001.
- Una vez establecida la conexión, la identidad del usuario queda fija para toda la vida de la conexión (no se puede cambiar enviando mensajes).

### Flujo completo en Svelte

```javascript
// stores.svelte.js
async function connectWebSocket() {
  // Paso 1: obtener ticket
  const res = await fetch('/auth/ws-ticket', { method: 'POST', credentials: 'include' });
  const { ticket } = await res.json();

  // Paso 2: conectar con ticket
  const ws = new WebSocket(`wss://${location.host}/ws?ticket=${ticket}`);
  // ...
}
```

### Estado actual (desarrollo con X-User-ID)

En desarrollo, el WebSocket acepta el header `X-User-ID` vía query param temporal:
```
GET /ws?user_id=<uuid>
```
Este mecanismo **no va a producción**.

---

## Sesiones múltiples (multi-device)

- Un usuario puede tener múltiples conexiones WebSocket activas (teléfono + computadora + pestaña del navegador).
- El registry de WebSocket mapea `userID → []conexiones`.
- Los eventos del servidor se envían a **todas** las conexiones activas del usuario.
- Cada ticket es de un solo uso; cada dispositivo debe obtener su propio ticket.
- Los cursores de lectura son por usuario (no por dispositivo). Si leo en mobile, el cursor avanza y el badge desaparece en desktop también.

---

## Logout y revocación

- Logout: el cliente envía `DELETE /auth/session`. El servidor invalida el refresh token.
- El JWT activo puede seguir siendo válido hasta su expiración (máximo 15 min). Para revocación inmediata (ej. cuenta comprometida): el servidor mantiene una lista negra de JTI (JWT ID) en memoria/Redis hasta que expiren.
- Al desconectar el WebSocket, la sesión de socket se cierra pero la sesión JWT sigue válida.

---

## Invariantes del diseño

- La identidad nunca se toma del payload de los mensajes WebSocket; siempre del contexto de la conexión establecida en el handshake.
- Un ticket WebSocket solo puede usarse una vez.
- El servidor es la única autoridad sobre la identidad. El cliente nunca puede declarar ser otro usuario.

---

## Qué no resuelve

- No define el mecanismo de creación de credenciales iniciales (ver `docs/design/roles-y-administracion.md`).
- No cubre autenticación de dos factores (2FA) — fase futura.
- No define SSO ni integración con proveedores externos.

---

## Criterio de éxito

Ningún usuario puede actuar en nombre de otro. Cada operación puede atribuirse a una identidad verificada por el servidor.
