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

## Endpoints actuales (Fase 4)

```
POST /users                                     Registra un usuario { name }         → 201 { id, name }
GET  /users                                     Lista todos los usuarios              → 200 [{ id, name }]

POST /conversations                             Crea conversación (idempotente)       → 201 nueva / 200 existente
GET  /conversations                             Lista conversaciones ordenadas por    → 200 [{ id, other_participant,
                                                actividad (mayor seq_id primero)            last_message, unread_count }]
POST /conversations/{id}/messages               Envía mensaje { content }             → 201 { id, conversation_id, seq_id, sender_id, content, created_at }
GET  /conversations/{id}/messages               Lista mensajes desde after_seq        → 200 [{ id, ..., seq_id, sender_name }]
  ?after_seq=N                                  Solo mensajes con seq_id > N (default 0)
  ?limit=N                                      Máximo N mensajes (default 100)
GET  /conversations/{id}/cursor                 Lee cursor de lectura/entrega         → 200 { user_id, conversation_id, last_delivered_seq, last_read_seq }
PUT  /conversations/{id}/cursor/delivery        Avanza cursor de entrega { seq: N }   → 200 { cursor actualizado }
PUT  /conversations/{id}/cursor/read            Avanza cursor de lectura { seq: N }   → 200 { cursor actualizado }
```

Los endpoints de `/conversations` requieren el header `X-User-ID`. Sin él devuelven 400.

## Fases de implementación

Ver `docs/specs/README.md` para la tabla completa de fases (1–28).

**Fase 1 (completa — backend):** identidad de usuario, POST/GET /users, middleware X-User-ID.
**Fase 2 (completa — backend):** conversaciones 1:1 idempotentes, mensajes con historial inmutable.
**Fase 3 (completa — backend):** `seq_id` atómico por conversación, filtrado por secuencia, orden de chats por actividad.
**Fase 4 (completa — backend):** cursores de entrega y lectura, `unread_count` en listado, 3 endpoints nuevos, 121 tests.
