# Chat-Quantex

Interfaz de chat web construida con HTML, CSS y JavaScript vanilla.

## Objetivo

Este proyecto implementa una experiencia de chat tipo mensajería (sidebar, vista de conversación, estados, badges, menú contextual, búsqueda, reacciones y más) manteniendo una arquitectura inspirada en **Atomic Design** para que los elementos de UI sean reutilizables y escalables.

## Stack

- HTML5
- CSS3
- JavaScript (sin framework)
- Lucide Icons (CDN)

## Estructura del proyecto

```text
Chat-Quantex/
├── index.html
├── styles.css
├── app.js
├── atoms/
│   ├── Avatar/
│   │   ├── Avatar.js
│   │   └── Avatar.css
│   ├── DateSeparator/
│   │   ├── DateSeparator.js
│   │   └── DateSeparator.css
│   ├── MessageStatus/
│   │   ├── MessageStatus.js
│   │   └── MessageStatus.css
│   ├── StatusBadge/
│   │   ├── StatusBadge.js
│   │   └── StatusBadge.css
│   └── UnreadBadge/
│       ├── UnreadBadge.js
│       └── UnreadBadge.css
└── README.md
```

---

## Ejecutar en local

### Opción 1 (rápida): Python

```bash
cd /Users/nico/Documents/Chat-Quantex
python3 -m http.server 5500
```

Abrir: `http://localhost:5500`

### Opción 2: con npm

Para cualquier persona que quiera probar el proyecto:

1. Clonar el repositorio y entrar en la carpeta:

```bash
git clone https://github.com/NicoPagani27/Chat-Quantex.git
cd Chat-Quantex
```

2. Instalar dependencias:

```bash
npm install
```

3. Ejecutar:

```bash
npm start
```

Abrir: `http://localhost:5500`

Para detener el servidor: `Ctrl + C`

---

## Atomic Design en este proyecto

Este repositorio aplica Atomic Design de forma pragmática: los **átomos** sí están separados por carpeta y luego se **componen** desde `app.js` para formar piezas más grandes (moléculas/organismos) dentro de una sola capa de render.

### 1) Átomos (Atoms)

Los átomos son la unidad mínima reutilizable. Cada átomo tiene su propio `*.js` y `*.css`.

- `atoms/Avatar/Avatar.js` → `createAvatar(chat, { size })`
- `atoms/StatusBadge/StatusBadge.js` → `createStatusBadge(status, { size })`
- `atoms/UnreadBadge/UnreadBadge.js` → `createUnreadBadge(count, { muted, dot })`
- `atoms/DateSeparator/DateSeparator.js` → `createDateSeparator(label)` y `createUnreadDivider(count)`
- `atoms/MessageStatus/MessageStatus.js` → `createMessageStatus(status)`

Características clave de estos átomos:

- Reciben datos por parámetros (patrón de “contrato”).
- Devuelven HTML pequeño y predecible.
- No manejan estado global ni eventos complejos por sí solos.

### 2) Moléculas (Molecules)

Las moléculas combinan varios átomos para resolver una necesidad visual concreta.

Ejemplos en `app.js`:

- `renderChatItem(chat)`
	- Combina `createAvatar(...)` + `createUnreadBadge(...)` para construir una fila de chat.
- Meta de mensaje en burbujas enviadas
	- Combina hora + `createMessageStatus(...)`.
- Header de conversación
	- Combina `createAvatar(...)` + `createStatusBadge(...)`.

### 3) Organismos (Organisms)

Los organismos orquestan múltiples moléculas/átomos y además conectan estado + eventos.

Ejemplos en `app.js`:

- `renderChatList()`
- `renderChatHeader()`
- `renderMessages()`
- `renderParticipants()`

Aquí ocurre la mayor parte de la lógica de UI: filtros, búsqueda, selección, reacciones, unread, fijados, archivados, etc.

### 4) Template / Page

- `index.html` define la estructura macro (sidebar, panel de mensajes, paneles laterales, modales, overlays).
- `app.js` inyecta/actualiza contenido en esa estructura según el estado en memoria.

En términos de Atomic Design:

- **Template**: la disposición general de layout (`index.html`).
- **Page**: el estado renderizado final con datos de chats y mensajes (`app.js`).

---

## Flujo de composición (resumen)

1. Se definen funciones atómicas en `atoms/*`.
2. `app.js` usa esas funciones para construir piezas más ricas.
3. Los render principales (`renderChatList`, `renderChatHeader`, `renderMessages`) actualizan el DOM.
4. Eventos del usuario vuelven a mutar estado y disparan re-render.

---

## Guía para mantener Atomic Design al crecer

Cuando agregues UI nueva:

1. Si es una pieza mínima y reutilizable, crearla en `atoms/NuevoAtomo/`.
2. Exponer una función clara (ej: `createNuevoAtomo(props)`).
3. Añadir su CSS aislado en el mismo directorio del átomo.
4. Componerlo desde funciones de render en `app.js`.
5. Evitar lógica global dentro del átomo (dejarla en organismos/render principal).

Esto mantiene consistencia, facilita refactor y evita duplicación de HTML/CSS.

---

## Mejoras futuras sugeridas

- Separar explícitamente `molecules/` y `organisms/` en carpetas físicas.
- Modularizar `app.js` por dominio (chat-list, chat-view, participants, context-menu, etc.).
- Incorporar tests unitarios de funciones atómicas y de render.

---
