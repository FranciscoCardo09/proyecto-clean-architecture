# Specs de Implementación — Índice

Spec técnico para implementar el sistema de mensajería sobre el backend Go con clean architecture.

Cada archivo de fase describe backend (Go) y frontend (Svelte 5) de forma conjunta.

- **Fases 1–15:** implementación de referencia existente, marcadas como **Incompleto** hasta cerrar brechas de seguridad, límites operativos y validación E2E.
- **Fases 16–20:** features nuevas especificadas y listas para implementar.
- **Fases 21–26:** infraestructura y producción (persistencia real, auth JWT, rate limiting, tests).
- **Fases 27–28:** features futuras de administración y control de acceso.

Ver `docs/MVP.md` para la definición de alcance mínimo viable (fases 1–9 + 15).

## Estado actual del sistema

- Backend Go con persistencia en memoria (in-memory).
- API REST completa + WebSocket bidireccional.
- Frontend Svelte 5 con lectura progresiva, grupos, respuestas, reacciones, fijado y agrupación visual.
- Persistencias en disco (JSON) y SQLite fueron eliminadas.
- Servidor gRPC fue eliminado.

## Principios de arquitectura

- **Domain + Client.** El dominio contiene entidades, interfaces y lógica de negocio. Client contiene infraestructura.
- **Dependency Rule.** Nada en `domain/` puede importar nada de `client/`. Las dependencias siempre apuntan hacia adentro.
- **Dependency Inversion.** Las interfaces las define el dominio. Client las implementa.
- **Prueba de arquitectura correcta:** el dominio compila solo; se puede reemplazar cualquier persistor sin modificar domain.

### Decisión: 3 capas (domain + app + client)

La arquitectura de referencia describe **3 capas: domain → app → client**, y es la que adoptamos en este proyecto para garantizar una verdadera _Clean Architecture_. 

- **`domain/`**: Es el núcleo (reglas de negocio). Contiene las entidades (`Message`, `User`), interfaces de los repositorios y errores puros ('ErrForbidden'). No sabe de casos de uso ni de HTTP/BBDD. Compila por sí solo.
- **`app/`**: Lo que el sistema hace (casos de uso). Orquesta el dominio. Ejemplo: `SendMessageUseCase`, `ArchiveConversationUsecase`. Orquesta validación, guardado vía repositorios y eventos, sin saber si usamos Postgres o memoria. Conoce a `domain/`, pero nada de infraestructura externa.
- **`client/`**: La infraestructura (el "cómo"). Implementaciones reales de conectores: persistencia (`memory.MessageRepository`), Handlers REST/WebSocket. Llama a la capa `app/`. Conoce `app/` y `domain/`.

**Por qué 3 capas:** Aunque al principio parezca agregar más archivos, esta estructura (`client/ -> app/ -> domain/`) permite que los casos de uso escalen independientemente de las BBDD y de las reglas de dominio. De esta manera, cada capa mantiene la responsabilidad única de manera estricta.

---

## Tabla de fases

### Features del sistema (implementación en memoria)

| Fase | Nombre | Estado | Dependencias |
|------|--------|--------|--------------|
| 1 | [Identidad de Usuario](fase-1-usuarios.md) | Backend completo | — |
| 2 | [Conversaciones 1:1](fase-2-conversaciones.md) | Incompleto | Fase 1 |
| 3 | [Números de Secuencia](fase-3-secuencias.md) | Incompleto | Fase 2 |
| 4 | [Cursor de Lectura y Delivery](fase-4-cursores.md) | Incompleto | Fase 3 |
| 5 | [Estado Derivado de Mensajes](fase-5-estado-derivado.md) | Incompleto | Fase 4 |
| 6 | [WebSocket](fase-6-websocket.md) | Incompleto | Fase 5 |
| 7 | [Delivery ACK](fase-7-delivery-ack.md) | Incompleto | Fase 6 |
| 8 | [Integración — Lectura Progresiva E2E](fase-8-integracion.md) | Incompleto | Fase 7 |
| 9 | [Grupos](fase-9-grupos.md) | Incompleto | Fase 8 |
| 10 | [Respuestas (Replies)](fase-10-respuestas.md) | Incompleto | Fase 9 |
| 11 | [Reacciones](fase-11-reacciones.md) | Incompleto | Fase 10 |
| 12 | [Reenvío de Mensajes](fase-12-reenvio.md) | Incompleto | Fase 11 |
| 13 | [Mensajes Fijados](fase-13-mensajes-fijados.md) | Incompleto | Fase 12 |
| 14 | [Edición de Mensajes](fase-14-edicion.md) | Incompleto | Fase 13 |
| 15 | [Mejoras de UX](fase-15-ux.md) | Incompleto | Fase 14 |
| 16 | [Archivado de Conversaciones](fase-16-archivado.md) | Pendiente | Fase 9 |
| 17 | [Presencia y Typing Indicators](fase-17-presencia-typing.md) | Pendiente | Fase 6, 9 |
| 18 | [Privacidad del "Visto"](fase-18-privacidad-visto.md) | Pendiente | Fase 5, 8 |
| 19 | [Múltiples Dispositivos](fase-19-multiples-dispositivos.md) | Pendiente | Fase 6, 8 |
| 20 | [Búsqueda de Mensajes](fase-20-busqueda.md) | Pendiente | Fase 3, 8 |

### Infraestructura y producción

| Fase | Nombre | Estado | Doc de diseño | Dependencias |
|------|--------|--------|---------------|--------------|
| 21 | Persistencia real (SQLite / PostgreSQL) | Pendiente | — | Fase 20 |
| 22 | Autenticación real (JWT) | Pendiente | `docs/design/autenticacion-y-sesiones.md` | Fase 21 |
| 23 | Rate Limiting | Pendiente | `docs/design/limites-y-rate-limiting.md` | Fase 22 |
| 24 | Auditoría: IP de origen en mensajes | Pendiente | `docs/design/seguridad-y-auditoria.md` | Fase 22 |
| 25 | Migración a MQTT/Mosquitto | Pendiente | `docs/design/canal-de-comunicacion.md` | Fase 22 |
| 26 | Tests con cobertura 100% | Pendiente | — | Todas |

### Features futuras (sin spec detallada aún)

| Fase | Nombre | Estado | Doc de diseño |
|------|--------|--------|---------------|
| 27 | Roles y panel de administración | Pendiente | `docs/design/roles-y-administracion.md` |
| 28 | Control de acceso e invitaciones | Pendiente | `docs/design/roles-y-administracion.md` |

---

## Decisiones funcionales cerradas

Estas decisiones son transversales y deben respetarse en todas las fases:

- **Estado `enviando`**: se muestra inmediatamente al crear el mensaje local con emoji de reloj (o equivalente), y se mantiene visible un mínimo breve para evitar parpadeo (`120-250 ms`). No se espera "un par de segundos" para mostrarlo.
- **Orden de chats**: se ordenan por actividad más reciente confirmada por servidor (orden estable y consistente entre dispositivos).
- **Offline al enviar**: se conserva hora de creación para display; el orden final de conversación lo define el sistema al confirmar recepción/entrega.
- **Múltiples dispositivos**: prevalece el orden confirmado por servidor, no el reloj local de cada dispositivo.
- **Metadatos de origen**: se debe conservar IP de origen del envío para auditoría legal. Ver `docs/design/seguridad-y-auditoria.md`.
- **Mensaje parcialmente visible**: no se considera leído si solo se ve una fracción mínima (por ejemplo, primera línea).
- **App en segundo plano**: no se envían `read_ack`; solo con app en primer plano y conversación activa.
- **Scroll arriba**: si el usuario no está viendo lo último, los mensajes nuevos fuera de viewport no se marcan como leídos y no se fuerza auto-scroll.
- **Borrado de mensajes**: no hay borrado destructivo por usuario final; el historial es inmutable. Solo se admite marcación visible de desestimado/tachado cuando aplique.
- **Edición de mensajes**: al editar, se conserva el texto anterior completo visible en la burbuja (anterior arriba, edición abajo). Ventana de edición: 10 minutos desde creación. Validado en servidor.
- **Relojes desincronizados**: hora de usuario para contexto visual; orden y lógica de estados siempre por referencia del sistema.
- **Canal bidireccional**: el cliente envía de forma asíncrona `send_message`, `delivery_ack`, `read_ack`, `typing_start`, `typing_stop` y señales de sincronización/reconexión para mantener convergencia.
- **Debounce de read_ack**: 800ms después del último mensaje visible. El `pendingConvID` se captura al momento del scroll, no al momento del flush.
- **Autenticación WebSocket**: ticket de un solo uso (30s de vida) obtenido via `POST /auth/ws-ticket`. Ver `docs/design/autenticacion-y-sesiones.md`.
- **Tamaño máximo de mensaje**: 4.000 caracteres. Ver `docs/design/limites-y-rate-limiting.md`.
- **Rate limiting**: ver `docs/design/limites-y-rate-limiting.md` para todos los valores.
- **Mensajes fijados**: máximo 20 por conversación. Expiración configurable: 12h, 24h, 7d, 30d, o permanente.
- **Archivado**: por usuario, no global. Auto-desarchivo al recibir mensaje nuevo (activado por defecto).
- **Presencia**: online al conectar WebSocket, offline 5s después de desconectar. Modo invisible disponible.
- **Typing indicator**: timeout de 5s en receptor. Throttle de 1s en emisor.
- **Privacidad del visto**: recíproco. Si desactivás read receipts, no ves los de los demás.
- **Múltiples dispositivos**: el cursor de lectura es por usuario. Leer en un dispositivo sincroniza el badge en todos via `self_cursor_update`. El límite es 5 conexiones simultáneas por usuario.
- **Búsqueda**: dentro de una conversación, texto plano case-insensitive, mínimo 2 caracteres, máximo 50 resultados. No actualiza cursores de lectura.
- **Idempotency keys**: el cliente genera el ID del mensaje antes de enviarlo. El servidor rechaza duplicados devolviendo el mensaje original.

---

## Cómo leer los archivos de fase

Cada archivo describe:
- **Qué se construye** y por qué en ese orden
- **Tareas de backend** con código Go de referencia y criterios de aceptación
- **Sección Frontend** con código Svelte 5 (`$state`, `$derived`, `$effect`) y criterios de aceptación
- **Posibles errores** y cómo mitigarlos
- **Definition of Done** para considerar la fase terminada
