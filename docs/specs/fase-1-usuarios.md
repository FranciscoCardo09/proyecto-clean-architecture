# Fase 1 — Identidad de Usuario

## Objetivo de la fase

Agregar una entidad `User` al dominio que represente un participante del chat. Sin autenticación real; alcanza con un ID fijo por usuario para identificarlo en los requests. Todo lo que depende de "quién hace qué" (enviar mensajes, leer, etc.) necesita esta base.

## Estado: Incompleto

## Tareas

- [ ] **Entidad `User` en domain**
  - Descripción: crear `domain/user/user.go` con los campos `ID (string)`, `Name (string)` y el constructor `NewUser(name string) (User, error)` que valida nombre no vacío y genera UUID.
  - Criterios de aceptación: `NewUser("")` devuelve `ErrEmptyName`. `NewUser("Pedro")` devuelve un User con ID UUID v4.
  - Dependencias: ninguna.

- [ ] **Interfaz `UserRepository` en domain**
  - Descripción: crear `domain/user/repository.go` con `Save`, `GetAll`, `GetByID`.
  - Criterios de aceptación: la interfaz compila en domain sin importar nada de client.
  - Dependencias: entidad User.

- [ ] **Errores de dominio**
  - Descripción: crear `domain/user/errors.go` con `ErrEmptyName` y `ErrUserNotFound`.
  - Criterios de aceptación: los errores son valores sentinel (`var ErrX = errors.New("...")`), no strings.
  - Dependencias: ninguna.

- [ ] **Implementación en memoria**
  - Descripción: crear `client/persistence/memory/user_repository.go` que implementa `UserRepository` con un `map[string]User` protegido por `sync.RWMutex`.
  - Criterios de aceptación: `Save` + `GetByID` round-trip correcto. `GetAll` devuelve todos. `GetByID` de ID inexistente devuelve `ErrUserNotFound`.
  - Dependencias: interfaz UserRepository.

- [ ] **Handler REST**
  - Descripción: endpoints `POST /users` y `GET /users` en el handler REST.
  - Criterios de aceptación: `POST /users` con `{"name": "Pedro"}` devuelve 201 con el User creado. `POST /users` con nombre vacío devuelve 400. `GET /users` devuelve array de todos los usuarios.
  - Dependencias: implementación en memoria, ChatService.

- [ ] **Header `X-User-ID` en todos los requests que modifican estado**
  - Descripción: convención de identificación: el usuario que ejecuta la acción se pasa via header `X-User-ID` en todos los endpoints que no son GET de recursos públicos.
  - Criterios de aceptación: el handler extrae el header y lo usa como `senderID` en el servicio. Requests sin el header en endpoints que lo requieren devuelven 400.
  - Dependencias: handler REST.

## Posibles errores en esta fase

1. **UUID no único**: si no se usa una librería UUID correcta y se genera algo manual, pueden colisionar.
2. **Nombre de usuario duplicado**: dos usuarios con el mismo nombre pero distintos IDs. El sistema actual lo permite; puede ser confuso en la UI.
3. **Header X-User-ID olvidado en endpoints futuros**: al agregar endpoints en fases posteriores, es fácil olvidar validar el header.

## Soluciones propuestas

1. Usar `github.com/google/uuid` (ya en go.mod). `uuid.New().String()` es criptográficamente aleatorio y colisiones son estadísticamente imposibles.
2. Aceptado en el diseño actual. Si se requiere nombres únicos, agregar validación en `UserRepository.Save` con búsqueda por nombre. Fase futura.
3. Crear un middleware de extracción del header que retorne 400 automáticamente si falta. Aplicarlo a todos los endpoints que lo requieran.

## Errores de seguridad, límites y abuso (pendiente)

1. **Suplantación de identidad**: aceptar IDs de usuario sin autenticación real.
2. **Enumeración de usuarios**: exponer si un usuario existe sin controles de privacidad.
3. **Falta de rate limiting**: permitir creación o consulta masiva de identidades.
4. **Validación débil de inputs**: permitir nombres vacíos, demasiado largos o con contenido malicioso.
5. **Falta de auditoría**: no registrar altas, cambios o intentos inválidos.

## Definition of Done

- [ ] `domain/` compila sin importar nada de `client/`.
- [ ] `POST /users` + `GET /users` funcionan correctamente con el servidor en memoria.
- [ ] `NewUser("")` devuelve error. `NewUser("x")` devuelve User con UUID.
- [ ] Tests unitarios del constructor `NewUser` y del repositorio en memoria.
