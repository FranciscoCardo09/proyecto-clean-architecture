# Specs de Implementación — Índice

Spec técnico para implementar el sistema de mensajería sobre el backend Go con clean architecture.

Las fases 1–15 tienen implementación de referencia, pero en esta documentación quedan **marcadas como incompletas** hasta cerrar brechas de seguridad, límites operativos y validación E2E.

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

---

## Tabla de fases

| Fase | Nombre | Estado | Dependencias |
|------|--------|--------|--------------|
| 1 | [Identidad de Usuario](fase-1-usuarios.md) | Incompleto | — |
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
| 16 | Persistencia real (SQLite / PostgreSQL) | Pendiente | Fase 15 |
| 17 | Autenticación real (JWT) | Pendiente | Fase 16 |
| 18 | Migración a MQTT/Mosquitto | Pendiente | Fase 17 |
| 19 | Auditoría: IP de origen en mensajes | Pendiente | Fase 18 |
| 20 | Tests con cobertura 100% | Pendiente | Todas |

---

## Fases pendientes (resumen)

Las fases 16–20 no están especificadas en detalle aún. Son requisitos identificados en el diseño que deben implementarse antes de usar el sistema con datos reales.

| Fase | Descripción | Doc de diseño |
|------|-------------|---------------|
| 16 | Reemplazar persistencia in-memory por SQLite o PostgreSQL | — |
| 17 | Reemplazar `X-User-ID` por autenticación JWT real | `docs/design/seguridad-y-auditoria.md` |
| 18 | Reemplazar WebSocket por MQTT con Mosquitto en C | `docs/design/canal-de-comunicacion.md` |
| 19 | Guardar IP de origen en cada mensaje | `docs/design/seguridad-y-auditoria.md` |
| 20 | Tests con cobertura del 100% en domain y client | `docs/design/seguridad-y-auditoria.md` |

---

## Cómo leer los archivos de fase

Cada archivo describe:
- **Qué se construyó** y por qué en ese orden
- **Tareas concretas** con criterios de aceptación
- **Posibles errores** y cómo mitigarlos
- **Definition of Done** para considerar la fase terminada

---

## Decisiones funcionales cerradas

Estas decisiones son transversales y deben respetarse en todas las fases:

- **Estado `enviando`**: se muestra inmediatamente al crear el mensaje local con emoji de reloj (o equivalente), y se mantiene visible un mínimo breve para evitar parpadeo (`120-250 ms`). No se espera "un par de segundos" para mostrarlo.
- **Orden de chats**: se ordenan por actividad más reciente confirmada por servidor (orden estable y consistente entre dispositivos).
- **Offline al enviar**: se conserva hora de creación para display; el orden final de conversación lo define el sistema al confirmar recepción/entrega.
- **Múltiples dispositivos**: prevalece el orden confirmado por servidor, no el reloj local de cada dispositivo.
- **Metadatos de origen**: se debe conservar información de origen del envío para auditoría (IP y contexto de cliente/sesión).
- **Mensaje parcialmente visible**: no se considera leído si solo se ve una fracción mínima (por ejemplo, primera línea).
- **App en segundo plano**: no se envían `read_ack`; solo con app en primer plano y conversación activa.
- **Scroll arriba**: si el usuario no está viendo lo último, los mensajes nuevos fuera de viewport no se marcan como leídos y no se fuerza auto-scroll.
- **Borrado de mensajes**: no hay borrado destructivo por usuario final; el historial es inmutable y solo admite marcación visible de desestimado/tachado cuando aplique.
- **Relojes desincronizados**: hora de usuario para contexto visual; orden y lógica de estados siempre por referencia del sistema.
- **Canal bidireccional**: el cliente envía de forma asíncrona `send_message`, `delivery_ack`, `read_ack` y señales de sincronización/reconexión para mantener convergencia.
