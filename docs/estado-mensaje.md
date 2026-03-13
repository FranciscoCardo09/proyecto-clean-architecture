# Sistema de "Visto" en Apps de Mensajería — Referencia Conceptual

**Propósito de este documento:** referencia conceptual y educativa sobre cómo funcionan los sistemas de estados de mensajes (enviado, entregado, leído) en aplicaciones de chat como WhatsApp, Telegram y Signal. Sirve como base para entender las decisiones de diseño del proyecto.

---

## Cómo usar esta documentación

- Para entender el **diseño de una feature**: ir a `docs/design/[nombre].md`
- Para ver las **tareas pendientes o implementadas**: ir a `docs/specs/`
- Para referenciar este documento en un prompt a Claude: citar la sección específica relevante (por ejemplo: "ver estado-mensaje.md §Problema 4: El usuario está offline")
- Para entender la arquitectura del código actual: leer `CLAUDE.md` en la raíz del proyecto

### Mapa de documentación

| Pregunta | Ir a |
|---|---|
| ¿Qué son los cuatro estados y cómo transicionan? | `docs/design/estados-de-mensaje.md` |
| ¿Cómo funciona el cursor de lectura? | `docs/design/cursor-de-lectura.md` |
| ¿Cuándo se considera que un mensaje fue leído? | `docs/design/visibilidad-y-read-acks.md` |
| ¿Qué pasa si el reloj del dispositivo está desfasado? | `docs/design/sincronizacion-relojes.md` |
| ¿Qué protocolo de comunicación usamos y por qué? | `docs/design/canal-de-comunicacion.md` |
| ¿Qué pasa si el emisor está offline al enviar? | `docs/design/offline-y-reconexion.md` |
| ¿Cómo funciona en grupos? | `docs/design/grupos.md` |
| ¿Qué son las reacciones y replies? | `docs/design/respuestas-reacciones-reenvio.md` |
| ¿Qué se guarda por razones legales y de seguridad? | `docs/design/seguridad-y-auditoria.md` |
| ¿Qué fases están implementadas? | `docs/specs/README.md` |
| ¿Cómo funciona el archivado de conversaciones? | `docs/design/archivado-conversaciones.md` |
| ¿Cómo funciona la presencia y typing? | `docs/design/presencia-y-typing.md` |
| ¿Cómo se autentica el WebSocket? | `docs/design/autenticacion-y-sesiones.md` |
| ¿Cuáles son los límites de tamaño y rate limiting? | `docs/design/limites-y-rate-limiting.md` |
| ¿Qué roles y administración hay? | `docs/design/roles-y-administracion.md` |

---

## ¿Cómo funciona el sistema de ticks?

La idea base es directa. Un mensaje pasa por 4 estados, y cada uno se activa con un evento distinto:

```
PENDING  →  SENT  →  DELIVERED  →  READ
(reloj)     (✓)      (✓✓ gris)    (✓✓ azul)
```

- **Pending (reloj):** el mensaje se creó en el dispositivo pero todavía no llegó al servidor. Estado local; el server no sabe que existe.
- **Sent (✓ gris):** el servidor lo recibió y lo guardó. Manda una confirmación.
- **Delivered (✓✓ dos grises):** el mensaje llegó al dispositivo del otro. No significa que lo leyó.
- **Read (✓✓ dos azules):** el otro abrió la conversación y vio el mensaje.

Lo que pasa internamente es un ida y vuelta de ACKs (acknowledgments). El mensaje va hacia adelante; los avisos viajan para atrás.

Una regla clave: **los estados solo avanzan, nunca retroceden**. Si un mensaje ya está en "leído", no puede volver a "entregado". En condiciones de red inestable, los ACKs pueden llegar desordenados. Sin la verificación de avance, un estado más avanzado puede pisarse con uno más atrasado.

---

## ¿Cómo sabe el sistema que alguien leyó un mensaje?

Es un aviso explícito:

1. Juan abre el chat con Pedro
2. La app de Juan detecta que hay mensajes nuevos en pantalla
3. La app le dice al servidor: "Juan leyó hasta el mensaje tal"
4. El servidor le avisa a Pedro

No se manda un aviso por cada mensaje individual. Se manda **un solo aviso** que dice "leí todo hasta acá" — un **cursor de lectura**. En vez de guardar "Juan leyó mensaje 1, 2, 3...", se guarda simplemente "Juan leyó hasta el mensaje 53". Todo lo anterior se asume como leído.

---

## Problemas y Soluciones

### Problema 1: Demasiadas llamadas al servidor

**Solución — Cursor de lectura:** en vez de mandar un aviso por cada mensaje, se manda uno solo: "leí todo hasta el mensaje 5023". Una sola escritura cubre todos los mensajes pendientes.

**Solución — Debounce en el cliente:** si Juan está scrolleando por 20 mensajes, no se mandan 20 avisos. La app espera 800ms después del último mensaje visible, y recién ahí manda uno solo con el número más alto. Así siempre se manda uno al final.

**Solución — No avisar desde el background:** si llega una notificación push pero la app no está activa, no cuenta como "leído". Esto reduce enormemente el tráfico.

---

### Problema 2: ¿Dónde guardo si alguien leyó o no?

Hay varias opciones; cada una es adecuada para un escenario distinto:

**Opción A — Estado en el mensaje:** el más simple. Cada mensaje tiene un campo `status`. Sirve para chats 1:1. No sirve para grupos (¿quién lo leyó exactamente?).

**Opción B — Tabla separada de recibos:** una fila por (mensaje, usuario, tipo). Sirve para grupos chicos donde se muestra "Visto por Pedro, Juan". No escala para grupos de 500+.

**Opción C — Cursor por conversación (la más eficiente):** una sola fila por (usuario, conversación) con el seq máximo leído. Para una conversación con 10.000 mensajes, es siempre una fila. **Esta es la opción que usa este proyecto.** Requiere IDs ordenables (seq_id int, no UUID v4).

**Opción D — Solo contadores:** "visto por 152". Sin saber quiénes. Para grupos muy grandes donde la lista individual es irrelevante.

Lo que hacen las apps reales es combinar: cursor para 1:1, tabla de recibos para grupos pequeños, contadores para grupos grandes, nada para canales broadcast.

---

### Problema 3: Los grupos grandes explotan todo

**Solución — Acumular avisos por ventanas de tiempo:** en vez de notificar a Pedro cada vez que alguien del grupo lee, se acumulan en 1-2 segundos y se manda una sola notificación.

**Solución — Contadores en vez de listas:** para grupos grandes, guardar solo el número. Si el usuario quiere la lista completa, se busca bajo demanda.

**Solución — Poner límites:** WhatsApp limita grupos a 1024 miembros. Los límites no son arbitrarios; son decisiones de ingeniería para que el sistema no colapse.

---

### Problema 4: El usuario está offline

**Solución para el receptor (Juan):** cuando Juan reconecta, su app le pide al servidor todo lo que se perdió desde la última secuencia que tiene. Recibe los mensajes y manda los delivery ACKs. Pedro ve ✓✓.

**Solución para el emisor (Pedro sin internet):** la app guarda el mensaje localmente (outbox). Lo muestra con un relojito. Cuando vuelve el internet, lo envía. El relojito cambia a ✓.

**Idempotencia:** cada mensaje tiene un ID único generado en el **cliente** antes del envío. Si Pedro reintenta, el servidor detecta el duplicado y devuelve la confirmación sin guardarlo dos veces.

**El tema de la hora:** si Pedro escribió offline a las 10:00 y reconecta a las 13:00, el mensaje muestra 10:00 (hora del dispositivo), pero el `seq_id` refleja las 13:00 (hora de llegada al servidor). Son dos relojes distintos: uno para display, otro para la lógica interna.

---

### Problema 5: Mensajes duplicados

**Solución — Idempotency keys:** el cliente genera el ID. El servidor verifica si ya existe ese ID antes de guardar. Si existe, devuelve la confirmación sin guardarlo de nuevo. El mensaje se guarda exactamente una vez, sin importar cuántos reintentos haya.

Un error clásico: usar auto-increment del servidor como ID y no tener este mecanismo. Si el cliente reintenta, se crea un nuevo ID y el mensaje se duplica.

---

### Problema 6: Múltiples dispositivos

**Solución:** el servidor guarda recibos por usuario (no por dispositivo). Si llegan dos delivery ACKs de Pedro (teléfono + compu), se guarda solo uno. Para el "visto", se queda con el timestamp más temprano.

**Sync entre dispositivos:** si Pedro lee en el teléfono, el servidor avisa a todos los dispositivos de Pedro para que el badge desaparezca en la compu también.

---

### Problema 7: Privacidad y el "visto"

**Solución — Modelo recíproco:** si desactivás los vistos, no mandás read ACKs y tampoco ves los vistos de otros. Es un intercambio. Los delivery ACKs (doble tick gris) sí se siguen mandando.

La configuración de privacidad se guarda **en el servidor**, no solo en la app. Si estuviera solo en la app, alguien con una app modificada podría saltarse la configuración.

---

### Problema 8: Casos raros pero importantes

**Relojes no coinciden:** los timestamps del cliente solo se usan para mostrar la hora al usuario. Para ordenamiento y cursores, siempre se usa el `seq_id` asignado por el servidor.

**3 personas mandan mensaje al mismo tiempo:** el servidor asigna seq_id (45, 46, 47). Todos los clientes ordenan por ese número y ven lo mismo.

**Alguien se va del grupo:** deja de recibir mensajes nuevos. Sus lecturas anteriores no se cuentan en el estado del mensaje para los que quedan.

**El servidor se cae a mitad de una escritura:** el servidor guardó en DB pero crasheó antes de confirmar. Pedro reintenta. El servidor ve que ya existe ese ID y devuelve confirmación. Idempotencia.

---

### Problema 9: ¿Cómo se envían las actualizaciones en tiempo real?

**WebSockets:** conexión permanente bidireccional. Updates al instante (~50ms). Estándar en chat porque la conexión ya existe para los mensajes.

**MQTT:** protocolo pub/sub de bajo overhead, con QoS levels nativos y session persistence. Más eficiente que WebSocket para sistemas con muchos clientes intermitentemente conectados. **Decisión de este proyecto para producción.**

**SSE:** solo servidor → cliente. Más simple pero no bidireccional.

**Long polling:** fallback si WebSocket/MQTT no funciona (proxies corporativos). Funciona pero con más latencia.

**Nunca usar short polling** (preguntar cada 2-3 segundos) como estrategia principal. Mata la batería, desperdicia ancho de banda, revienta el servidor con preguntas vacías.

---

### Problema 10: La base de datos se pone lenta

**Solución — Índices correctos:** índice por `(conversation_id, seq_id)` para listar mensajes. Sin índice, cada consulta escanea toda la tabla.

**Solución — IDs ordenables:** usar seq_id entero o ULID. Los UUID v4 aleatorios hacen que cada INSERT reordene el índice.

**Solución — Cachear el cursor de lectura:** se consulta en cada apertura de chat. En Redis con TTL de 5 minutos, el 99% de las consultas se resuelven sin tocar la DB.

**Solución — Particionamiento:** distribuir mensajes por conversación en la misma partición. Las consultas de "últimos 50 mensajes" nunca cruzan particiones.

---

## Resumen de decisiones para este proyecto

| Criterio | Decisión |
|---|---|
| Modelo de lectura | Cursor de lectura por (usuario, conversación) |
| Identificador de orden | `seq_id int64` por conversación, asignado por el servidor |
| Canal en tiempo real | MQTT con Mosquitto en C (objetivo de producción) |
| Borrado de mensajes | No permitido. Política de inmutabilidad para producción |
| Cobertura de tests | 100% obligatorio |
| Guardar IP | Sí, en cada mensaje. Requisito legal/financiero |
| Autenticación | JWT (pendiente; actualmente X-User-ID para desarrollo) |
