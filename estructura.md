# Estructura del proyecto

```
Chat-Quantex/
├── index.html          — punto de entrada HTML; define el DOM completo (sidebar, mensajes, modales) y carga estilos/scripts
├── app.js              — lógica principal: estado global, renderizado, envío de mensajes, búsqueda, menús contextuales y scroll
├── styles.css          — estilos globales: variables CSS, layout base, panel de participantes, barras de búsqueda, modales
├── quantex1.png        — asset de imagen del proyecto (logo/imagen de referencia)
├── package.json        — configuración de dependencias npm
├── package-lock.json   — lockfile de dependencias npm
├── README.md           — documentación general del proyecto
├── estructura.md       — este archivo; referencia de estructura de carpetas y componentes
├── atoms/
│   ├── Avatar/
│   │   ├── Avatar.js       — createAvatar(initials, color, online)
│   │   └── Avatar.css      — estilos del círculo con iniciales y punto de estado
│   ├── DateSeparator/
│   │   ├── DateSeparator.js    — createDateSeparator(label)
│   │   └── DateSeparator.css   — estilos del divisor de fecha entre mensajes
│   ├── MessageStatus/
│   │   ├── MessageStatus.js    — createMessageStatus(status)
│   │   └── MessageStatus.css   — estilos del ícono de estado (sent/delivered/read)
│   ├── StatusBadge/
│   │   ├── StatusBadge.js      — createStatusBadge(online)
│   │   └── StatusBadge.css     — estilos del punto de presencia online/offline
│   └── UnreadBadge/
│       ├── UnreadBadge.js      — createUnreadBadge(count) / createUnreadDivider(count)
│       └── UnreadBadge.css     — estilos del contador de mensajes no leídos
└── molecules/
    ├── FilterChip/
    │   ├── FilterChip.js       — initFilterChips()
    │   └── FilterChip.css      — estilos de chips de filtro y dropdowns
    ├── InputBar/
    │   ├── InputBar.js         — initInputBar()
    │   └── InputBar.css        — estilos de la barra de input y emoji picker
    ├── MessageBubble/
    │   ├── MessageBubble.js    — createMessageBubble(msg, opts)
    │   └── MessageBubble.css   — estilos de burbujas (recibida/enviada/eliminada, quote, reacciones)
    └── ParticipantItem/
        ├── ParticipantItem.js  — createParticipantItem(p, role)
        └── ParticipantItem.css — estilos del ítem de participante en el panel lateral
```

---

## Raíz

| Archivo | Descripción |
|---|---|
| `index.html` | Punto de entrada. Define el DOM completo de la app: sidebar, área de mensajes, modales. Carga estilos y scripts en orden (átomos → moléculas → `app.js`). |
| `app.js` | Lógica principal. Maneja estado global (chats, filtros, selección de mensajes), renderizado, envío de mensajes, búsqueda, contexto de menús y scroll. |
| `styles.css` | Estilos globales y de contenedores. Variables CSS, layout base, panel de participantes, barras de búsqueda, modales. Los estilos de componentes viven en sus propias carpetas. |
| `quantex1.png` | Asset de imagen del proyecto (logo/imagen de referencia). |
| `package.json` / `package-lock.json` | Configuración y lockfile de dependencias npm. |
| `README.md` | Documentación general del proyecto. |

---

## `atoms/`

Componentes visuales mínimos, sin estado. Cada uno expone una función `create*()` que devuelve HTML como string, y un CSS que lo estiliza.

| Componente | JS | CSS | Función expuesta |
|---|---|---|---|
| `Avatar/` | `Avatar.js` | `Avatar.css` | `createAvatar(initials, color, online)` — círculo con iniciales y punto de estado |
| `DateSeparator/` | `DateSeparator.js` | `DateSeparator.css` | `createDateSeparator(label)` — divisor de fecha entre mensajes |
| `MessageStatus/` | `MessageStatus.js` | `MessageStatus.css` | `createMessageStatus(status)` — ícono de estado del mensaje (sent/delivered/read) |
| `StatusBadge/` | `StatusBadge.js` | `StatusBadge.css` | `createStatusBadge(online)` — punto de presencia online/offline |
| `UnreadBadge/` | `UnreadBadge.js` | `UnreadBadge.css` | `createUnreadBadge(count)` / `createUnreadDivider(count)` — contador de mensajes no leídos |

---

## `molecules/`

Componentes compuestos que combinan átomos o elementos simples en una unidad funcional. Siguen el mismo patrón: función `create*()` o `init*()` + CSS.

| Componente | JS | CSS | Función expuesta |
|---|---|---|---|
| `FilterChip/` | `FilterChip.js` | `FilterChip.css` | `initFilterChips()` — registra listeners de chips de filtro y lógica de dropdowns (grupo, órdenes) |
| `InputBar/` | `InputBar.js` | `InputBar.css` | `initInputBar()` — registra listeners de envío (botón, Enter) y emoji picker del input |
| `MessageBubble/` | `MessageBubble.js` | `MessageBubble.css` | `createMessageBubble(msg, opts)` — burbuja de mensaje completa (recibida/enviada/eliminada, con quote de respuesta, reacciones y estado) |
| `ParticipantItem/` | `ParticipantItem.js` | `ParticipantItem.css` | `createParticipantItem(p, role)` — ítem de participante en el panel lateral (avatar, nombre, estado, badge de bot) |
