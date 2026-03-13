# Roles y Administración

## Objetivo

Definir el modelo de roles del sistema y el alcance de los privilegios administrativos, con foco en lo que existe hoy y lo que viene en fases futuras.

## Estado actual

Todos los usuarios tienen el mismo nivel de acceso. No existe rol de administrador. Cualquier usuario puede:
- Crear conversaciones y grupos
- Agregar o quitar miembros de grupos donde participa
- Realizar todas las operaciones de mensajería

Esto es apropiado para el desarrollo inicial pero **no es suficiente para producción** en una plataforma controlada.

---

## Modelo futuro de roles

### Rol: Usuario (`user`)

El rol por defecto. Acceso completo a las funcionalidades de mensajería dentro de las conversaciones donde participa. No puede ver ni modificar datos de otros usuarios ni conversaciones ajenas.

### Rol: Administrador (`admin`)

Privilegios adicionales sobre la plataforma:

| Capacidad | Descripción |
|---|---|
| Ver todos los usuarios | Listar usuarios del sistema con metadatos básicos |
| Desactivar usuarios | Revocar el acceso de un usuario sin borrar su historial |
| Reactivar usuarios | Restaurar acceso a un usuario desactivado |
| Ver logs de auditoría | Acceso al catálogo de eventos auditados |
| Ver estadísticas de uso | Número de usuarios activos, mensajes por día, etc. |
| Gestionar invitaciones | Crear y revocar links de invitación (cuando aplique) |

El admin **no puede**:
- Leer el contenido de conversaciones ajenas (privacidad de los participantes).
- Modificar mensajes existentes.
- Borrar el historial de conversaciones.

---

## Control de acceso a la plataforma (fase futura)

Hoy cualquier persona puede registrarse. En el futuro, se planea que el acceso sea controlado:

### Opción A: Invitación por link
- Un admin genera un link de invitación con tiempo de expiración.
- El link puede ser de un solo uso o múltiple uso con límite.
- El usuario que usa el link completa el registro y queda vinculado a la invitación.

### Opción B: Creación de cuenta por admin
- Solo un admin puede crear cuentas nuevas.
- El admin define usuario y contraseña inicial; el usuario la cambia en el primer login.

### Opción C: Aprobación manual
- El usuario se registra y queda en estado "pendiente".
- Un admin aprueba o rechaza.

**La decisión sobre cuál implementar está pendiente de definición de negocio.** Se documenta aquí como referencia para la fase de implementación.

---

## Desactivación de usuarios

Cuando un admin desactiva un usuario:
- El usuario no puede hacer login ni conectar WebSocket.
- Los tokens JWT activos se invalidan (se agrega el JTI a la lista negra).
- El historial de mensajes enviados por ese usuario se mantiene íntegro (inmutabilidad).
- El usuario sigue apareciendo en los historiales de conversación con su nombre.
- Los cursores y estados de sus mensajes no cambian.

---

## Panel de administración

El panel de administración es una sección separada de la aplicación (ruta `/admin`) con acceso restringido al rol `admin`. No forma parte del chat en sí.

Funcionalidades mínimas del panel:
- Lista de usuarios con estado (activo/inactivo), fecha de registro, última conexión.
- Botón de desactivar/reactivar usuario.
- Vista de logs de auditoría con filtros por usuario, tipo de evento y rango de fechas.

---

## Invariantes del diseño

- Un admin no puede leer conversaciones privadas entre usuarios.
- La desactivación no borra datos; solo bloquea el acceso.
- El rol admin se asigna directamente en la base de datos por el equipo técnico, no desde la UI (al menos inicialmente).

---

## Qué no resuelve

- No define autenticación de dos factores para admins.
- No cubre roles granulares dentro de grupos (moderador de grupo, etc.).
- No define auditoría de las acciones del admin mismo (extensión futura).

---

## Criterio de éxito

Los administradores pueden gestionar el acceso a la plataforma y responder a incidentes sin comprometer la privacidad del contenido de las conversaciones.
