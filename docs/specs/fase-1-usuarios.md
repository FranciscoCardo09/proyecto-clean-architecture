# Fase 1 — Identidad de Usuario

## Objetivo

Esta fase introduce la entidad `User` como base de toda la identidad en el sistema de chat. Sin un usuario registrado, ninguna otra operación tiene sentido. No hay autenticación real: la identidad se transmite mediante el header `X-User-ID` en cada request. El objetivo es poder registrar un participante con nombre, obtener la lista de participantes y que el sistema sepa siempre quién está realizando cada acción.

## Estado: Incompleto

## Dependencias: ninguna

---

## Comportamiento del sistema

### 1. Registro de usuario

1. El cliente envía `POST /users` con `{"name": "María"}`. El servidor valida que `User.Name` tenga entre 2 y 30 caracteres; si no cumple, devuelve `ErrEmptyName` o un error de longitud y responde `400`.
2. Si la validación es exitosa, el servidor genera un UUID v4 como valor de `User.ID`.
3. El servidor persiste el usuario vía `UserRepository.Save(User) error` y responde `201`:

```json
{ "id": "a1b2c3...", "name": "María" }
```

4. Dos usuarios pueden tener el mismo `User.Name`; el sistema los distingue por `User.ID`.

### 2. Listado de usuarios

1. `GET /users → 200` devuelve un array de objetos `{ id, name }`. No requiere `X-User-ID`.
2. El handler llama a `UserRepository.GetAll() ([]User, error)` y serializa el resultado.

### 3. Identificación por header

1. Todos los endpoints que modifican estado o acceden a recursos privados requieren el header `X-User-ID`.
2. Si el header está ausente, el servidor responde `400` sin llegar a ejecutar lógica de dominio.
3. El handler extrae `User.ID` del header y lo pasa a la Capa de aplicación / Casos de uso (`app/`) para validar que el usuario exista vía `UserRepository.GetByID(id string) (User, error)`; si no existe, devuelve `ErrUserNotFound`.

---

## Reglas de negocio

- `User.Name` debe tener entre 2 y 30 caracteres (inclusive); longitud fuera de rango produce `ErrEmptyName` o error de validación.
- `User.ID` es generado exclusivamente por el servidor (UUID v4); el cliente nunca propone su propio ID.
- Dos usuarios pueden compartir el mismo `User.Name`; no hay restricción de unicidad en el nombre.
- El header `X-User-ID` es obligatorio en todos los endpoints que no sean consultas públicas; su ausencia produce `400`.
- `UserRepository` debe implementar: `Save(User) error`, `GetByID(id string) (User, error)`, `GetAll() ([]User, error)`.
- Un usuario, una vez creado, no puede ser eliminado en esta fase; no existe endpoint `DELETE /users/{id}`.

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

- [ ] La capa `domain/` compila sin importar nada de `client/`.
- [ ] `POST /users` y `GET /users` funcionan correctamente con el servidor en memoria.
- [ ] `NewUser("")` devuelve error. `NewUser("x")` devuelve error. `NewUser("Ma")` devuelve un User con UUID.
- [ ] Tests unitarios del constructor de usuario y del repositorio en memoria pasan.
- [ ] El header `X-User-ID` ausente en endpoints protegidos devuelve 400.
- [ ] El formulario `UserSetup` valida longitud en el cliente antes de enviar al servidor.
- [ ] `apiFetch` incluye `X-User-ID` automáticamente cuando hay usuario activo.
