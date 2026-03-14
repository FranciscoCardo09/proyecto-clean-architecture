# QChatV2

Sistema de mensajería real-time con Clean Architecture. Backend en Go, frontend en Vanilla JS.

## Stack

**Backend**
- Go — Clean Architecture (domain / app / client)
- Router: chi
- Transporte actual: REST (WebSocket en Fase 6)
- Persistencia actual: en memoria (SQLite/PostgreSQL en Fase 21)

**Frontend**
- HTML5 + CSS3 + JavaScript (sin framework)
- Atomic Design (atoms / molecules)
- Lucide Icons

## Estructura

```
QChatV2/
├── backend/    ← servidor Go (:8080)
├── front/      ← cliente web (:5500)
└── docs/       ← specs y decisiones de diseño
```

Ver `estructura.md` para el detalle completo de carpetas y archivos.

## Levantar en local

**Backend:**
```bash
cd backend
go run main.go
# → http://localhost:8080
```

**Frontend:**
```bash
cd front
npm install
npm start
# → http://localhost:5500
```

El servidor externo debe inyectar el usuario antes de cargar el frontend:
```html
<script>
  window.currentUser = { id: "uuid-del-usuario", name: "Nombre" };
</script>
```

## Endpoints actuales (Fase 1)

```
POST /users        Registra un usuario { name }  → 201 { id, name }
GET  /users        Lista todos los usuarios       → 200 [{ id, name }]
```

## Fases de implementación

Ver `docs/specs/README.md` para la tabla completa de fases (1–28).

**Fase 1 (completa — backend):** identidad de usuario, POST/GET /users, middleware X-User-ID.
