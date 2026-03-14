# Estructura del proyecto

```
QChatV2/
├── backend/                    — servidor Go (Clean Architecture)
│   ├── go.mod / go.sum
│   ├── main.go                 — composition root, DI, ListenAndServe :8080
│   ├── domain/
│   │   ├── entities/
│   │   │   └── user.go         — struct User, NewUser()
│   │   ├── errors/
│   │   │   └── errors.go       — ErrInvalidName, ErrUserNotFound
│   │   └── repository/
│   │       └── user_repository.go  — interfaz UserRepository
│   ├── app/
│   │   └── usecases/
│   │       ├── create_user.go  — CreateUserUseCase
│   │       └── list_users.go   — ListUsersUseCase
│   └── client/
│       ├── server.go           — router chi, CORS middleware
│       ├── handler/
│       │   ├── user_handler.go — POST /users, GET /users
│       │   ├── middleware.go   — RequireUserID, UserIDFromContext
│       │   └── response.go     — writeJSON, writeError
│       └── repository/
│           └── memory/
│               └── user_repository.go  — InMemoryUserRepository
├── front/                      — cliente web (Vanilla JS, Atomic Design)
│   ├── index.html              — DOM completo: sidebar, mensajes, modales; carga estilos y scripts
│   ├── app.js                  — lógica principal: estado global, renderizado, envío, búsqueda, scroll
│   ├── login.js                — API_BASE, apiFetch() con X-User-ID; window.currentUser inyectado externamente
│   ├── styles.css              — variables CSS, layout base, modales, paneles
│   ├── quantex1.png            — logo del proyecto
│   ├── package.json            — npm: script `start` con serve en :5500
│   ├── atoms/
│   │   ├── Avatar/             — createAvatar(initials, color, online)
│   │   ├── DateSeparator/      — createDateSeparator(label), createUnreadDivider(count)
│   │   ├── MessageStatus/      — createMessageStatus(status)
│   │   ├── StatusBadge/        — createStatusBadge(online)
│   │   └── UnreadBadge/        — createUnreadBadge(count)
│   └── molecules/
│       ├── FilterChip/         — initFilterChips()
│       ├── InputBar/           — initInputBar()
│       ├── MessageBubble/      — createMessageBubble(msg, opts)
│       └── ParticipantItem/    — createParticipantItem(p, role)
└── docs/
    ├── specs/                  — specs de implementación por fase (README.md + fase-N-*.md)
    └── design/                 — decisiones de diseño transversales
```

---

## `backend/`

Arquitectura de 3 capas. Regla de dependencia: `client/ → app/ → domain/`. El dominio nunca importa infraestructura.

| Capa | Responsabilidad |
|---|---|
| `domain/` | Entidades, errores de negocio, interfaces de repositorio. Compila solo. |
| `app/` | Casos de uso. Orquesta dominio sin saber de HTTP ni persistencia concreta. |
| `client/` | Infraestructura: handlers HTTP, repositorios en memoria, router chi. |

Levantar: `cd backend && go run main.go` → `:8080`

---

## `front/`

UI en Vanilla JS siguiendo Atomic Design pragmático. Sin frameworks.

| Archivo | Descripción |
|---|---|
| `index.html` | Punto de entrada. Define el DOM completo de la app. Carga estilos y scripts en orden (átomos → moléculas → `login.js` → `app.js`). |
| `app.js` | Lógica principal. Estado global, renderizado, envío de mensajes, búsqueda, menús contextuales, scroll. |
| `login.js` | Define `API_BASE` y `apiFetch(path, opts)`. Inyecta `X-User-ID` automáticamente desde `window.currentUser`. El servidor externo setea `window.currentUser = { id, name }` antes de cargar este script. |
| `styles.css` | Variables CSS, layout base, paneles, modales. Los estilos de componentes viven en sus propias carpetas. |

Levantar: `cd front && npm install && npm start` → `:5500`

### `atoms/`

Componentes visuales mínimos, sin estado. Función `create*()` que devuelve HTML como string + CSS aislado.

| Componente | Función expuesta |
|---|---|
| `Avatar/` | `createAvatar(initials, color, online)` |
| `DateSeparator/` | `createDateSeparator(label)`, `createUnreadDivider(count)` |
| `MessageStatus/` | `createMessageStatus(status)` — sent/delivered/read |
| `StatusBadge/` | `createStatusBadge(online)` — punto de presencia |
| `UnreadBadge/` | `createUnreadBadge(count)` |

### `molecules/`

Componentes compuestos que combinan átomos. Mismo patrón: función `create*()` o `init*()` + CSS.

| Componente | Función expuesta |
|---|---|
| `FilterChip/` | `initFilterChips()` — chips de filtro y dropdowns |
| `InputBar/` | `initInputBar()` — listeners de envío y emoji picker |
| `MessageBubble/` | `createMessageBubble(msg, opts)` — burbuja completa con quote, reacciones y estado |
| `ParticipantItem/` | `createParticipantItem(p, role)` — ítem de sidebar con avatar, nombre y estado |
