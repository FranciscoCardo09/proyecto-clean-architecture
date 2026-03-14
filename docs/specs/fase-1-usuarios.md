# Fase 1 — Identidad de Usuario

## Objetivo

Esta fase introduce la entidad `User` como base de toda la identidad en el sistema de chat. Sin un usuario registrado, ninguna otra operación tiene sentido. No hay autenticación real: la identidad se transmite mediante el header `X-User-ID` en cada request. El objetivo es poder registrar un participante con nombre, obtener la lista de participantes y que el sistema sepa siempre quién está realizando cada acción.

## Estado: Backend completo — Frontend pendiente (`feature/frontend`)

## Dependencias: ninguna

---

## Comportamiento del sistema

### 1. Registro de usuario

1. El cliente envía una solicitud de registro con un nombre.
2. El servidor valida que el nombre tenga entre 2 y 30 caracteres.
3. Si la validación falla, el servidor responde con error 400.
4. Si la validación es exitosa, el servidor genera un UUID v4 como identificador único del usuario.
5. El servidor persiste el usuario y responde con 201 junto a los datos del usuario creado:

```json
{ "id": "a1b2c3...", "name": "María" }
```
Tests
6. Dos usuarios pueden tener el mismo nombre; el sistema los distingue por ID.

### 2. Listado de usuarios

1. Cualquier cliente puede solicitar la lista de todos los usuarios registrados.
2. El servidor responde con un array de objetos `{ id, name }`.
3. No se requiere header de identificación para este endpoint.

### 3. Identificación por header

1. Todos los endpoints que modifican estado o acceden a recursos privados requieren el header `X-User-ID`.
2. Si el header está ausente en un endpoint que lo requiere, el servidor responde con 400.
3. El valor del header es el UUID del usuario que realiza la acción.

---

## Reglas de negocio

- El nombre de usuario debe tener entre 2 y 30 caracteres (inclusive).
- El UUID es generado exclusivamente por el servidor; el cliente nunca propone su propio ID.
- Dos usuarios pueden compartir el mismo nombre; no hay restricción de unicidad en el nombre.
- El header `X-User-ID` es obligatorio en todos los endpoints que no sean consultas públicas.
- Un usuario, una vez creado, no puede ser eliminado en esta fase.

---

## Frontend

### Interfaz en Vanilla JS

Como el frontend se basa puramente en Vanilla JS (sin frameworks), la lógica de ruteo e inicialización reside en `app.js`.

- **Pantalla de login**: Cuando la aplicación arranca (`window.onload` o el script de `app.js` es interpretado), si no existe un `user_id` en `localStorage`, se inyecta en el DOM (en el contenedor principal de `index.html`) un formulario crudo para registrar el nombre.
- **Flujo de app.js**: 
  1. Se adosa un EventListener al formulario.
  2. La validación (2 a 30 caracteres) se hace mediante un `if (name.length < 2 || name.length > 30)` en `app.js` y muestra error en un div crudo si falla.
  3. Si es correcto, utiliza `fetch('/users')` para hacer el `POST`.
  4. La respuesta 201 deposita el `{id, name}` en `localStorage` y actualiza la variable de estado global `window.currentUser` en `app.js`.
  5. Se re-crea la vista inyectando el layout principal del chat (escondiendo el login y mostrando el `sidebar` y `chat-area`).

### Helper de peticiones

En `app.js` o un archivo de utilidades importado, se define un wrapper genérico `apiFetch()` envolviendo el `fetch` nativo del navegador que lee el `window.currentUser.id` y siempre de forma transparente inyecta el header `X-User-ID: <id>`, para acoplarse con la necesidad de autenticación de la fase.

---

## Definition of Done

### Backend (`feature/fase1-identity-backend` → mergeado a `development`)

- [x] La capa `domain/` compila sin importar nada de `client/`.
  - `backend/domain/errors/errors.go` — ErrInvalidName, ErrUserNotFound
  - `backend/domain/entities/user.go` — struct User, constructor NewUser()
  - `backend/domain/repository/user_repository.go` — interfaz UserRepository
- [x] `POST /users` y `GET /users` funcionan correctamente con el servidor en memoria.
  - `backend/client/handler/user_handler.go` — HandleCreateUser, HandleListUsers
  - `backend/client/repository/memory/user_repository.go` — InMemoryUserRepository
  - `backend/client/server.go` — router chi con CORS
  - `backend/main.go` — composition root, ListenAndServe :8080
- [x] `NewUser("")` devuelve error. `NewUser("x")` devuelve error. `NewUser("Ma")` devuelve un User con UUID.
  - `backend/domain/entities/user_test.go` — 6 casos (vacío, 1 char, 2 chars, 30 chars, 31 chars, unicode)
- [x] Tests unitarios del constructor de usuario y del repositorio en memoria pasan. (17/17)
  - `backend/client/repository/memory/user_repository_test.go`
  - `backend/app/usecases/create_user_test.go`
  - `backend/app/usecases/list_users_test.go`
  - `backend/client/handler/user_handler_test.go`
- [x] El header `X-User-ID` ausente en endpoints protegidos devuelve 400.
  - `backend/client/handler/middleware.go` — RequireUserID, UserIDFromContext
  - `backend/client/handler/user_handler_test.go` — TestRequireUserID_Missing, TestRequireUserID_Present

### Frontend (`feature/frontend`)

- [ ] El formulario `UserSetup` valida longitud en el cliente antes de enviar al servidor.
- [ ] `apiFetch` incluye `X-User-ID` automáticamente cuando hay usuario activo.
