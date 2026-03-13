# Cómo Funciona el Sistema de "Visto" en Apps de Mensajería

**Tema:** Sistema de estados de mensajes (enviado, entregado, leído) en aplicaciones de chat como WhatsApp, Telegram y Signal.

## ¿Cómo funciona el sistema de ticks?

La idea base es bastante directa. Un mensaje pasa por 4 estados, y cada uno se activa con un evento distinto:

```
PENDING  →  SENT  →  DELIVERED  →  READ
(reloj)     (✓)      (✓✓ gris)    (✓✓ azul)
```

- **Pending (reloj):** el mensaje se creó en tu teléfono pero todavía no llegó al servidor. Es un estado local, el server no sabe que existe.
- **Sent (✓ gris):** el servidor lo recibió y lo guardó. Te manda una confirmación diciendo "sí, lo tengo".
- **Delivered (✓✓ dos grises):** el mensaje llegó al teléfono del otro. Ojo: no significa que lo leyó, solo que su dispositivo lo recibió.
- **Read (✓✓ dos azules):** el otro abrió la conversación y vio el mensaje.

Lo que pasa internamente es un ida y vuelta de "avisos" (se les dice ACK, de acknowledgment). Vos mandás el mensaje para adelante, y los avisos viajan para atrás:

```mermaid
sequenceDiagram
    participant A as Pedro
    participant S as Server
    participant B as Juan

    A->>S: Enviar mensaje
    S-->>A: "Lo recibí" → ✓

    S->>B: Entregar mensaje
    B-->>S: "Me llegó"
    S-->>A: → ✓✓

    Note over B: Juan abre el chat
    B-->>S: "Lo vi"
    S-->>A: → ✓✓ azul
```

Una regla clave: **los estados solo avanzan, nunca retroceden**. Si un mensaje ya está en "leído", no puede volver a "entregado". Parece obvio, pero cuando hay muchos avisos llegando al mismo tiempo por la red, si no tenés cuidado podés pisar un estado más avanzado con uno más atrasado.

---

## ¿Cómo sabe el sistema que alguien leyó un mensaje?

El "visto" no es magia ni usa ningún sensor raro. Es un aviso explícito:

1. Juan abre el chat con Pedro
2. La app de Juan detecta que hay mensajes nuevos en pantalla
3. La app le dice al servidor: "Juan leyó hasta el mensaje tal"
4. El servidor le avisa a Pedro

Lo importante está en el paso 3. No se manda un aviso por cada mensaje individual. Se manda **un solo aviso** diciendo "leí todo hasta acá". Es como poner un señalador en un libro: no necesitás marcar cada página, solo dónde te quedaste.

A esto se le dice **cursor de lectura**, y es básicamente la solución más eficiente que hay. En vez de guardar "Juan leyó mensaje 1, mensaje 2, mensaje 3, mensaje 4...", guardás simplemente "Juan leyó hasta el mensaje 4". Todo lo anterior se asume como leído.

---

## Problemas y Soluciones

Acá viene lo interesante. Implementar esto parece fácil en teoría, pero en la práctica aparecen un montón de problemas.

---

### Problema 1: Demasiadas llamadas al servidor

**¿Qué pasa?** Si Juan tiene 50 mensajes sin leer y abre el chat, ¿mandamos 50 avisos de lectura? Si un grupo tiene 200 personas y todas leen, ¿mandamos 200 avisos por cada mensaje? Eso revienta cualquier servidor.

**Solución — El cursor de lectura:** En vez de mandar un aviso por cada mensaje, mandás uno solo que diga "leí todo hasta el mensaje número 5023". Una sola llamada cubre todos los mensajes pendientes. El servidor guarda eso como un puntero: "Juan leyó hasta 5023 en este chat". Cuando Pedro pregunta si Juan vio su mensaje (que era el 5020), el servidor compara: 5020 es menor a 5023, entonces sí, lo leyó.

**Solución — Debounce en el cliente:** Tampoco conviene mandar el aviso instantáneamente. Si Juan está scrolleando rápido, en 1 segundo puede "ver" 20 mensajes. En vez de mandar 20 avisos, la app espera medio segundo desde el último mensaje que apareció en pantalla, y recién ahí manda un solo aviso con el último que vio. Si durante ese medio segundo aparece otro mensaje, reinicia la espera. Así siempre mandás uno solo al final.

**Solución — No avisar desde el background:** Si te llega una notificación push pero no abriste la app, eso NO cuenta como "leído". Solo cuenta cuando el usuario activamente abre la conversación. Esto baja muchísimo el tráfico porque la mayoría de las notificaciones se ignoran.

---

### Problema 2: ¿Dónde guardo si alguien leyó o no?

Este es uno de los problemas más interesantes porque hay varias formas de resolverlo y ninguna sirve para todos los casos. Hay que elegir según la situación.

#### Opción A: Guardar el estado directamente en el mensaje

La más simple. Cada mensaje tiene un campo que dice "sent", "delivered" o "read". Cuando llega un aviso, lo actualizás.

**Sirve para** chats de uno a uno. Si es Pedro y Juan, solo necesitás saber si Juan lo leyó o no.

**No sirve para** grupos. Si ponés "read" en el mensaje, ¿quién lo leyó? ¿Todos? ¿Algunos? No tenés esa información.

```mermaid
sequenceDiagram
    participant B as Juan
    participant S as Server
    participant DB as Base de datos
    participant A as Pedro

    Note over DB: mensaje #42: status = "sent"
    S->>B: Entregar mensaje
    B-->>S: "Me llegó"
    S->>DB: Cambiar status a "delivered" (solo si el actual es menor)
    Note over DB: mensaje #42: status = "delivered"
    S-->>A: ✓✓

    Note over B: Juan abre el chat
    B-->>S: "Lo vi"
    S->>DB: Cambiar status a "read" (solo si el actual es menor)
    Note over DB: mensaje #42: status = "read"
    S-->>A: ✓✓ azul
```

El detalle del "solo si el actual es menor" es importante. Puede pasar que por temas de red, un aviso de "entregado" llegue después de uno de "leído". Si no verificás que el estado solo avanza, podés pisar "leído" con "entregado" y el tick azul vuelve a gris. Ese es un bug clásico.

#### Opción B: Tabla separada de recibos

Una tabla aparte donde cada fila dice: "el mensaje tal fue leído por tal persona en tal momento". Así sabés exactamente quién leyó qué.

**Sirve para** grupos donde necesitás mostrar "Visto por Pedro, Juan, Nico" (como en la info del mensaje de WhatsApp).

**No sirve para** grupos grandes (500+ personas), porque cada mensaje generaría 500 filas. 100 mensajes al día en un grupo así son 50.000 filas de recibos por día. Se acumula rapidísimo.

```mermaid
sequenceDiagram
    participant Pedro as Pedro
    participant S as Server
    participant DB as Base de datos
    participant Juan as Juan
    participant Carol as Carol

    Pedro->>S: Enviar mensaje #99 al grupo
    S->>Juan: Entregar
    S->>Carol: Entregar

    Juan-->>S: "Lo vi"
    S->>DB: Guardar recibo (msg=99, usuario=Juan, leído)
    S-->>Pedro: "Visto por Juan"

    Carol-->>S: "Lo vi"
    S->>DB: Guardar recibo (msg=99, usuario=Carol, leído)
    S-->>Pedro: "Visto por Juan, Carol"
```

#### Opción C: Cursor por conversación (la más eficiente)

La que mencioné antes. Una sola fila por persona por chat que dice "hasta dónde leyó". Para un chat con 1000 mensajes, guardás 1 fila en vez de 1000.

**Sirve para** casi todo. Es lejos la más eficiente.

**No sirve** si necesitás saber qué mensajes específicos leyó alguien de forma no lineal. Pero en la práctica, nadie lee el mensaje 5 y salta al 47. Los chats se leen de corrido.

**Requiere** que los mensajes tengan IDs ordenables (1, 2, 3...). Si usás IDs random tipo UUID, no podés decir "todo lo anterior a este ID" porque no tienen orden.

```mermaid
sequenceDiagram
    participant Juan as Juan
    participant S as Server
    participant DB as Base de datos
    participant Pedro as Pedro

    Note over DB: cursor de Juan = mensaje 50

    Note over Pedro: Pedro mandó mensajes 51, 52 y 53
    Note over Juan: Juan abre el chat, ve los 3

    Juan->>S: "Leí hasta el 53"
    S->>DB: Actualizar cursor de Juan a 53
    Note over DB: cursor de Juan = mensaje 53
    S-->>Pedro: ✓✓ azul en los 3 mensajes
```

Con un solo update, los 3 mensajes pasan a "leído". No importa si eran 3 o 300, siempre es una sola escritura. Eso es lo potente del cursor.

Además, este cursor se puede cachear en memoria (por ejemplo en Redis con un tiempo de vida de 5 minutos). Como se consulta cada vez que alguien abre un chat, tenerlo en caché evita que la base de datos reciba miles de consultas repetidas. Se invalida el caché solo cuando la persona realmente lee algo nuevo.

```mermaid
flowchart TD
    A[Pedro abre chat con Juan] --> B{¿El cursor de Juan está en caché?}
    B -->|Sí| C[Leer de caché]
    B -->|No| D[Leer de la base de datos]
    D --> E[Guardar en caché por 5 min]
    C --> F[Comparar cada mensaje con el cursor]
    E --> F
    F --> G{¿El mensaje es anterior al cursor?}
    G -->|Sí| H[Mostrar ✓✓ azul]
    G -->|No| I[Mostrar ✓✓ gris o ✓]
```

#### Opción D: Solo contadores

Guardás un número: "este mensaje fue visto por 152 personas". Sin saber quiénes.

**Sirve para** grupos enormes donde solo mostrás "Visto por 152".

**No sirve para** chats 1:1 o grupos chicos donde querés saber quién exactamente.

#### ¿Cuál usar? Depende del caso

Lo que hacen las apps reales es combinar varias:

```mermaid
flowchart TD
    MSG[Llega un aviso de lectura] --> TIPO{¿Qué tipo de chat es?}

    TIPO -->|1 a 1| C1[Cursor: actualizar hasta dónde leyó]
    TIPO -->|Grupo chico, menos de 20| B1[Tabla de recibos: guardar quién leyó]
    TIPO -->|Grupo grande, 20 a 1024| D1[Cursor + contador: 'Visto por 45']
    TIPO -->|Canal o broadcast, más de 1024| E1[No guardar nada de lectura]
```

- **Chat 1:1:** cursor por conversación
- **Grupo chico (hasta 20):** tabla de recibos, para mostrar "Visto por Pedro, Juan, Carol"
- **Grupo grande (20 a 1024):** cursor + contador, para mostrar "Visto por 45"
- **Canal/broadcast (más de 1024):** sin receipts de lectura directamente

---

### Problema 3: Los grupos grandes explotan todo

**¿Qué pasa?** Pedro manda un mensaje a un grupo de 200 personas. Eso genera potencialmente 200 avisos de entrega y 200 avisos de lectura. Si Pedro quiere ver los ticks de su mensaje, el servidor tiene que procesar todo eso. Es un montón de escrituras y lecturas.

**Solución — Acumular avisos por ventanas de tiempo:** En vez de notificar a Pedro cada vez que alguien lee ("Juan lo leyó", "Carol lo leyó", "Dave lo leyó" — 3 notificaciones en medio segundo), se acumulan en una ventana de 1-2 segundos y se manda una sola: "3 personas más leyeron tu mensaje".

**Solución — Contadores en vez de listas:** Para grupos de 50+, no guardar quién leyó cada mensaje. Solo un número: "visto por 152". Si el usuario quiere ver la lista completa (casi nadie lo hace), ahí sí se busca en la base de datos bajo demanda.

**Solución — Poner límites:** WhatsApp pone límites duros. Grupos: máximo 1024 miembros. Listas de difusión: máximo 256. Canales: sin avisos de lectura. Estos límites no son arbitrarios, son decisiones de ingeniería para que el sistema no colapse. Es una decisión práctica.

**Solución — Debounce del lado del receptor:** Si a Juan le llegan 30 mensajes del grupo de golpe (todos mandando feliz cumpleaños), su app no manda 30 avisos de entrega. Manda uno solo: "recibí todo hasta la secuencia tal". El servidor se encarga de marcar todos como entregados.

---

### Problema 4: El usuario está offline

**¿Qué pasa?** Pedro le manda un mensaje a Juan, pero Juan no tiene internet. El mensaje queda en el server con una palomita (✓) pero nunca llega al teléfono de Juan. Juan vuelve a conectarse 3 horas después. ¿Qué pasa?

**Solución para el receptor (Juan):** Cuando Juan reconecta, su app le dice al servidor "lo último que tengo es el mensaje con secuencia 4502". El servidor le manda todo lo que se perdió: mensajes 4503 al 4510 más cualquier actualización de estado pendiente. El cliente de Juan procesa todo y manda los avisos de entrega correspondientes. Recién ahí Pedro ve ✓✓.

**Solución para el sender (Pedro sin internet):** Si Pedro escribe un mensaje sin internet, la app lo guarda localmente en una "bandeja de salida" (outbox). Lo muestra en el chat con un relojito. Cuando vuelve el internet, la app envía todos los mensajes pendientes. El relojito cambia a ✓.

**El truco de la idempotencia:** Cada mensaje tiene un ID único que genera la app ANTES de enviarlo. Si Pedro reconecta y la app reenvía el mensaje (porque no sabe si llegó o no), el servidor lo detecta como duplicado por ese ID y simplemente devuelve la confirmación sin guardarlo dos veces. Podés mandar el mismo mensaje 10 veces y solo se guarda 1.

**El tema de la hora:** Si Pedro escribió a las 10:00 sin internet y reconecta a las 13:00, ¿qué hora se muestra? WhatsApp muestra la hora en que lo escribió (10:00 para display), pero internamente el servidor usa la hora de recepción (13:00) para ordenar. Son dos relojes distintos: uno para que lo vea el usuario, otro para la lógica interna.

---

### Problema 5: Mensajes duplicados

**¿Qué pasa?** Pedro manda un mensaje. El server lo recibe y lo guarda, pero la respuesta de confirmación se pierde por un corte de red. Pedro no sabe si llegó. Su app reintenta. Si el servidor no maneja esto, el mensaje queda guardado dos veces y Juan lo ve duplicado.

**Solución — Idempotency keys:** Cada mensaje lleva un ID único que genera el CLIENTE. El servidor, antes de guardar, verifica si ya existe un mensaje con ese ID. Si ya existe, no lo guarda de nuevo y simplemente devuelve la confirmación. Si no existe, lo guarda normalmente.

No importa cuántas veces Pedro reintente: el mensaje se guarda una sola vez. Lo mismo aplica para los avisos de lectura. Si Juan manda "leí el mensaje X" dos veces por un retry, el servidor ignora la segunda.

Un error clásico es usar un auto-increment del servidor como ID y no tener este mecanismo. Si el cliente reintenta, se crea un nuevo ID y se duplica el contenido. La regla es: **siempre generar el ID en el cliente**.

---

### Problema 6: Múltiples dispositivos

**¿Qué pasa?** Pedro tiene WhatsApp en el teléfono y en la computadora. Juan le manda un mensaje. Los dos dispositivos de Pedro lo reciben. Los dos mandan aviso de entrega. Cuando Pedro abre el chat en el teléfono, manda "lo vi". Después abre en la compu, y también manda "lo vi".

**Solución — Un solo recibo por persona por mensaje:** El servidor guarda los recibos con la regla de que solo puede haber uno por usuario por mensaje por tipo. Si llegan dos avisos de entrega de Pedro (uno del teléfono, otro de la web), solo se guarda el primero. El segundo se ignora.

Para el "visto", se queda con el timestamp más temprano: si el teléfono mandó "leído a las 10:00" y la web mandó "leído a las 10:02", se guarda 10:00.

**Sync entre dispositivos:** Si Pedro lee en el teléfono, la web también debería mostrar el chat como leído (sin el badge de "mensajes nuevos"). Solución: el servidor le avisa a TODOS los dispositivos de Pedro cuando ella lee en cualquiera de ellos.

---

### Problema 7: Privacidad y el "visto"

**¿Qué pasa?** A mucha gente le molesta que otros sepan si leyó el mensaje. Quiere poder desactivar el "visto". Pero si lo desactivás, ¿cómo funciona el sistema?

**Solución — Modelo recíproco (como WhatsApp):**

La regla es de reciprocidad:
- Si desactivás los avisos de lectura, vos no mandás "vistos" a nadie, **pero tampoco ves los de otros**. Es un intercambio justo.
- En grupos: tus vistos no se mandan, pero sí ves los de los demás (decisión de producto de WhatsApp).
- Mensajes de voz: los avisos de lectura siempre se envían, incluso con la opción desactivada. WhatsApp consideró que saber si alguien escuchó tu audio es importante.

**Cómo funciona por dentro:**

```mermaid
flowchart TD
    A[Juan abre un chat] --> B{¿Juan tiene 'visto' activado?}
    B -->|No| C[Marcar como leído SOLO en el teléfono de Juan]
    C --> D[No avisar al servidor ni a nadie]
    B -->|Sí| E[Avisar al servidor: 'Juan leyó hasta mensaje X']
    E --> F{¿Pedro tiene 'visto' activado?}
    F -->|No| G[El servidor NO le avisa a Pedro]
    F -->|Sí| H[Pedro ve los ticks azules]
```

Los dos tienen que tener activado para que funcione. Es como un handshake: si alguno de los dos no quiere, no pasa nada.

Un detalle importante: la configuración de privacidad se guarda en el servidor, no solo en la app. Si estuviera solo en la app, alguien con una app modificada podría saltarse la configuración y espiar.

---

### Problema 8: Casos raros pero importantes

Hay un montón de situaciones raras que igual hay que contemplar:

**Mensaje borrado antes de que lo lean:** Pedro manda un mensaje, Juan está offline, Pedro lo borra. Cuando Juan reconecta, ¿qué ve? La solución es no borrar el mensaje de la base de datos, sino marcarlo como "eliminado" (tombstone). Cuando Juan sincroniza, recibe un evento de "este mensaje fue eliminado" y muestra "Este mensaje fue eliminado". Igual que en WhatsApp.

**Los relojes no coinciden:** El teléfono de Pedro dice que son las 10:00, el de Juan dice 10:05. Si usás los relojes de los teléfonos para ordenar mensajes, se arma un lío. La solución: los timestamps del cliente solo se usan para mostrar la hora en la pantalla. Para toda la lógica de ordenamiento, se usa un número de secuencia que asigna el servidor. Así no importa qué hora tenga cada teléfono.

**3 personas mandan mensaje al mismo tiempo en un grupo:** Si Pedro, Juan y Nico mandan mensaje en el mismo segundo, cada teléfono podría recibirlos en orden distinto. La solución: el servidor le asigna a cada mensaje un número de secuencia (45, 46, 47). Todos los clientes ordenan por ese número. Así todos ven lo mismo.

**Alguien se va del grupo:** Cuando Pedro sale de un grupo, el servidor deja de enviarle mensajes nuevos. Los mensajes que no leyó quedan sin su recibo de lectura. Si otros ven "Visto por 15", Pedro no se cuenta. El chat se archiva en su teléfono.

**El servidor se cae a mitad de una escritura:** El servidor guardó el mensaje en la DB pero crasheó antes de confirmarle a Pedro. Pedro no sabe si llegó. Su app reintenta con el mismo ID, el servidor ve que ya existe, y le manda la confirmación sin guardarlo de nuevo. Idempotencia otra vez.

---

### Problema 9: ¿Cómo se envían las actualizaciones en tiempo real?

Los cambios de estado (de ✓ a ✓✓ a ✓✓ azul) tienen que llegar al instante. Hay varias formas:

**WebSockets (lo que se usa):** Una conexión permanente y bidireccional entre la app y el servidor. Los updates llegan al instante (~50 milisegundos). Es el estándar en apps de chat porque ya tenés la conexión abierta para los mensajes, así que usás la misma para los avisos de estado. Sin costo extra.

El problema es que cada conexión abierta ocupa memoria en el servidor. Con 1 millón de usuarios online son 1 millón de conexiones. Necesitás varios servidores. Y si Pedro está conectada al Servidor 1 y Juan al Servidor 2, el aviso de Juan tiene que llegar al Servidor 1 de alguna forma. Esto se resuelve con un "message bus" (como Redis o NATS) que conecta los servidores entre sí.

**Server-Sent Events (SSE):** Solo va del servidor al cliente (una sola dirección). El cliente recibe avisos, pero para mandar mensajes necesita usar HTTP aparte. Es más simple pero no ideal para chat bidireccional.

**Polling (como último recurso):** Si los WebSockets no funcionan (porque un proxy corporativo los bloquea, por ejemplo), se cae a "long polling": el cliente pregunta cada cierto tiempo "¿hay algo nuevo?". Funciona, pero con más latencia.

**Nunca usar short polling** (preguntar cada 2-3 segundos) como estrategia principal. Mata la batería del celular, desperdicia ancho de banda, y si tenés 100.000 usuarios haciendo esto, son 33.000 requests por segundo al servidor solo de preguntas vacías.

La solución real es WebSocket como canal principal y long polling como fallback.

---

### Problema 10: La base de datos se pone lenta

**¿Qué pasa?** Con millones de mensajes y millones de recibos, las consultas se empiezan a trabar.

**Solución — Índices bien puestos:** Las bases de datos buscan mucho más rápido cuando les decís por dónde buscar. Los índices más importantes para un chat son: uno para listar mensajes de una conversación (ordenados por secuencia), uno para buscar recibos de un mensaje, y uno para mensajes pendientes de entrega. Sin estos, cada vez que abrís un chat con 10.000 mensajes, la DB revisa la tabla entera buscando los que te corresponden.

**Solución — IDs que se puedan ordenar:** Si usás identificadores tipo UUID (que son random), cada vez que insertás un mensaje, la base de datos tiene que buscar dónde meterlo en el medio del índice. Eso es lento. Si en cambio usás IDs que incluyen la fecha/hora (como ULID o UUID v7), los mensajes nuevos siempre van al final del índice, como agregar páginas al final de un libro en vez de insertarlas en el medio. Mucho más eficiente.

**Solución — Cachear el cursor de lectura:** El cursor ("Juan leyó hasta 5023") se consulta cada vez que Pedro abre el chat. Si guardás eso en una caché rápida (Redis, por ejemplo) con un tiempo de vida de 5 minutos, el 99% de las consultas se resuelven desde memoria sin tocar la base de datos. Solo se invalida cuando Juan realmente lee algo nuevo.

**Solución — Particionar (sharding):** Si una sola base de datos no aguanta el volumen, se distribuye: todos los mensajes de una conversación van a la misma partición, así listar mensajes de un chat siempre consulta una sola partición. Para volúmenes extremos, se puede particionar por conversación + mes, así los mensajes viejos van a un almacenamiento más barato y las consultas de "últimos 50 mensajes" siempre pegan en el mes actual.

---

## Soluciones Recomendadas para Cada Caso

Después de investigar todo lo anterior, acá va un resumen de qué conviene usar en cada situación y por qué:

### Para chats 1 a 1

**Solución: Cursor de lectura + caché.**

Es el caso más simple. Solo necesitás saber hasta dónde leyó la otra persona. Guardás una sola fila que dice "Juan leyó hasta el mensaje 5023" y listo. Es eficiente porque no importa si hay 10 o 10.000 mensajes en el chat, siempre es una sola fila para actualizar. Conviene cachearlo en Redis porque se consulta cada vez que alguien abre el chat. Se invalida solo cuando la persona lee algo nuevo, que no pasa tan seguido.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Tabla en PostgreSQL:**

```sql
CREATE TABLE conversation_cursors (
    convo_id    UUID NOT NULL,
    user_id     UUID NOT NULL,
    last_read_seq BIGINT NOT NULL DEFAULT 0,
    updated_at  TIMESTAMPTZ DEFAULT now(),
    PRIMARY KEY (convo_id, user_id)
);
```

**Cuando Juan abre el chat y lee, el cliente manda esto por WebSocket:**

```json
{
  "type": "read",
  "conversation_id": "convo-123",
  "last_read_seq": 5023
}
```

**El servidor procesa el read receipt (Go):**

```go
// Actualizar cursor en DB — un solo UPDATE por más que haya 300 mensajes nuevos
func (r *CursorRepo) UpdateReadCursor(ctx context.Context, convoID, userID string, seqID int64) error {
    _, err := r.db.ExecContext(ctx, `
        INSERT INTO conversation_cursors (convo_id, user_id, last_read_seq, updated_at)
        VALUES ($1, $2, $3, now())
        ON CONFLICT (convo_id, user_id)
        DO UPDATE SET last_read_seq = GREATEST(conversation_cursors.last_read_seq, $3),
                      updated_at = now()
    `, convoID, userID, seqID)
    return err
}
```

El `GREATEST` es clave: si por un tema de red llega primero "leí hasta 5023" y después "leí hasta 5020" (un paquete viejo), no se retrocede. Siempre se queda con el mayor.

**Cachear en Redis:**

```go
func (r *CursorRepo) GetReadCursor(ctx context.Context, convoID, userID string) (int64, error) {
    // 1. Intentar leer de Redis
    key := fmt.Sprintf("cursor:%s:%s", convoID, userID)
    val, err := r.redis.Get(ctx, key).Int64()
    if err == nil {
        return val, nil // cache hit
    }

    // 2. Si no está en caché, ir a la DB
    var seq int64
    err = r.db.QueryRowContext(ctx, `
        SELECT last_read_seq FROM conversation_cursors
        WHERE convo_id = $1 AND user_id = $2
    `, convoID, userID).Scan(&seq)
    if err != nil {
        return 0, err
    }

    // 3. Guardar en caché con TTL de 5 minutos
    r.redis.Set(ctx, key, seq, 5*time.Minute)
    return seq, nil
}
```

**Invalidar caché cuando llega un read receipt nuevo:**

```go
func (r *CursorRepo) InvalidateCache(ctx context.Context, convoID, userID string) {
    key := fmt.Sprintf("cursor:%s:%s", convoID, userID)
    r.redis.Del(ctx, key)
}
```

**Para saber si un mensaje tiene tick azul, el frontend compara:**

```js
// React — al renderizar cada mensaje
function getTickStatus(message, otherUserCursor) {
  if (message.senderID !== currentUser.id) return null; // no mostrar ticks en mensajes ajenos

  if (message.seqID <= otherUserCursor) return 'read';       // ✓✓ azul
  if (message.deliveredAt)               return 'delivered';  // ✓✓ gris
  if (message.sentAt)                    return 'sent';       // ✓
  return 'pending';                                           // reloj
}
```

</details>

---

### Para grupos chicos (hasta 20 personas)

**Solución: Tabla de recibos individuales.**

Acá sí importa saber quién leyó, porque es un grupo donde la gente se conoce y quiere ver "Visto por Pedro, Juan, Carol". Con 20 personas o menos, la cantidad de filas es manejable: si se mandan 50 mensajes al día, son 1000 filas de recibos por día como máximo. Cualquier base de datos aguanta eso sin problemas.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Tabla en PostgreSQL:**

```sql
CREATE TABLE message_receipts (
    message_id  UUID NOT NULL REFERENCES messages(id),
    user_id     UUID NOT NULL,
    status      VARCHAR(20) NOT NULL,  -- 'delivered' o 'read'
    created_at  TIMESTAMPTZ DEFAULT now(),
    PRIMARY KEY (message_id, user_id, status)
);

-- Índice para buscar rápido "quién leyó este mensaje"
CREATE INDEX idx_receipts_message ON message_receipts(message_id, status);
```

La PRIMARY KEY compuesta `(message_id, user_id, status)` hace que si Juan manda dos veces "leí el mensaje X" (por retry), la segunda inserción simplemente no pasa. Eso es la idempotencia gratis desde la DB.

**Cuando un miembro del grupo lee, el servidor guarda:**

```go
func (r *ReceiptRepo) SaveReceipt(ctx context.Context, msgID, userID string, status string) error {
    _, err := r.db.ExecContext(ctx, `
        INSERT INTO message_receipts (message_id, user_id, status)
        VALUES ($1, $2, $3)
        ON CONFLICT (message_id, user_id, status) DO NOTHING
    `, msgID, userID, status)
    return err
}
```

**Consultar "quién leyó este mensaje" (cuando alguien toca info del mensaje):**

```go
func (r *ReceiptRepo) GetReadBy(ctx context.Context, msgID string) ([]string, error) {
    rows, err := r.db.QueryContext(ctx, `
        SELECT user_id FROM message_receipts
        WHERE message_id = $1 AND status = 'read'
        ORDER BY created_at ASC
    `, msgID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []string
    for rows.Next() {
        var uid string
        rows.Scan(&uid)
        users = append(users, uid)
    }
    return users, nil
}
```

**El status agregado del mensaje (para mostrar los ticks) se calcula así:**

```go
func (r *ReceiptRepo) GetMessageStatus(ctx context.Context, msgID string, totalMembers int) (string, error) {
    var deliveredCount, readCount int
    r.db.QueryRowContext(ctx, `
        SELECT
            COUNT(*) FILTER (WHERE status = 'delivered') as delivered,
            COUNT(*) FILTER (WHERE status = 'read') as read
        FROM message_receipts WHERE message_id = $1
    `, msgID).Scan(&deliveredCount, &readCount)

    // -1 porque el sender no cuenta
    expected := totalMembers - 1
    if readCount >= expected {
        return "read", nil        // todos leyeron → ✓✓ azul
    }
    if deliveredCount+readCount >= expected {
        return "delivered", nil   // todos recibieron → ✓✓ gris
    }
    return "sent", nil            // faltan algunos → ✓
}
```

</details>

---

### Para grupos grandes (20 a 1024 personas)

**Solución: Cursor + contador agregado.**

Acá ya no tiene sentido guardar quién leyó cada mensaje individualmente porque serían demasiadas filas. Entonces guardás el cursor de cada persona (para saber hasta dónde leyó) más un contador por mensaje que dice "visto por 152". Si alguien quiere ver la lista detallada, se busca bajo demanda, pero esto casi nunca pasa. También es clave juntar los avisos en ventanas de 1-2 segundos en vez de mandar uno por uno, para no saturar al emisor con notificaciones.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Tablas en PostgreSQL:**

```sql
-- Cursor por persona (igual que en 1:1)
CREATE TABLE conversation_cursors (
    convo_id      UUID NOT NULL,
    user_id       UUID NOT NULL,
    last_read_seq BIGINT NOT NULL DEFAULT 0,
    updated_at    TIMESTAMPTZ DEFAULT now(),
    PRIMARY KEY (convo_id, user_id)
);

-- Contador agregado por mensaje
CREATE TABLE message_stats (
    message_id     UUID PRIMARY KEY,
    delivery_count INT DEFAULT 0,
    read_count     INT DEFAULT 0
);
```

**El problema de los contadores es la idempotencia.** Si Juan manda "leí" dos veces, no queremos contar 2. Se resuelve con un Set en Redis que trackea quién ya fue contado:

```go
func (r *StatsRepo) IncrementReadCount(ctx context.Context, msgID, userID string) error {
    // 1. Verificar si ya fue contado con un Set en Redis
    key := fmt.Sprintf("msg:%s:readers", msgID)
    added, err := r.redis.SAdd(ctx, key, userID).Result()
    if err != nil {
        return err
    }
    if added == 0 {
        return nil // ya estaba en el set, no incrementar
    }

    // 2. TTL en el set para no acumular memoria infinita (7 días)
    r.redis.Expire(ctx, key, 7*24*time.Hour)

    // 3. Incrementar el contador en DB
    _, err = r.db.ExecContext(ctx, `
        INSERT INTO message_stats (message_id, read_count)
        VALUES ($1, 1)
        ON CONFLICT (message_id)
        DO UPDATE SET read_count = message_stats.read_count + 1
    `, msgID)
    return err
}
```

**Batching temporal — acumular avisos antes de notificar al sender:**

En vez de mandar una notificación por cada persona que lee, se acumulan en una ventana de tiempo:

```go
// El batcher junta receipts durante 2 segundos y después manda un solo update
type ReceiptBatcher struct {
    pending map[string]int  // messageID → cantidad acumulada
    mu      sync.Mutex
    ticker  *time.Ticker
    notifier StatusNotifier
}

func NewReceiptBatcher(notifier StatusNotifier) *ReceiptBatcher {
    b := &ReceiptBatcher{
        pending:  make(map[string]int),
        ticker:   time.NewTicker(2 * time.Second),
        notifier: notifier,
    }
    go b.flush()
    return b
}

func (b *ReceiptBatcher) Add(msgID string) {
    b.mu.Lock()
    b.pending[msgID]++
    b.mu.Unlock()
}

func (b *ReceiptBatcher) flush() {
    for range b.ticker.C {
        b.mu.Lock()
        batch := b.pending
        b.pending = make(map[string]int)
        b.mu.Unlock()

        for msgID, count := range batch {
            // Mandar UN solo update: "N personas más leyeron tu mensaje"
            b.notifier.NotifyBatchRead(msgID, count)
        }
    }
}
```

**El frontend muestra "Visto por 45":**

```js
// React — componente de ticks para grupo grande
function GroupMessageTicks({ message }) {
  if (message.stats.readCount >= message.totalMembers - 1) {
    return <DoubleTickBlue />;  // todos leyeron
  }
  return (
    <span>
      <DoubleTick color="gray" />
      <small>Visto por {message.stats.readCount}</small>
    </span>
  );
}
```

</details>

---

### Para canales o broadcasts (más de 1024 personas)

**Solución: No implementar avisos de lectura.**

Simplemente no se hace. WhatsApp, Telegram, todos lo manejan igual. Con miles de suscriptores, el costo de trackear lecturas no vale la pena. A lo sumo se muestra un contador de entregas, pero ni siquiera eso en muchos casos. Es una decisión de ingeniería pragmática.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

Es la más simple: cuando el tipo de chat es canal o broadcast, directamente no se procesa ningún read receipt.

**En el handler de WebSocket, filtrar por tipo de chat:**

```go
func (h *WSHandler) handleRead(ctx context.Context, userID string, data ReadACK) error {
    // Obtener info de la conversación
    convo, err := h.convoRepo.FindByID(ctx, data.ConversationID)
    if err != nil {
        return err
    }

    // Si es canal o broadcast, ignorar read receipts
    if convo.Type == "channel" || convo.Type == "broadcast" {
        // Solo actualizar localmente para sacar el badge de "no leídos"
        h.cursorRepo.UpdateReadCursor(ctx, data.ConversationID, userID, data.LastReadSeqID)
        return nil // no notificar a nadie
    }

    // Para otros tipos de chat, procesar normalmente...
    // ...
}
```

**Opcionalmente, si querés mostrar un contador de entregas (no de lecturas):**

```sql
-- Un simple contador en la tabla de mensajes
ALTER TABLE messages ADD COLUMN delivery_count INT DEFAULT 0;
```

```go
// Solo incrementar en delivery, no en read
func (h *WSHandler) handleDeliveryACK(ctx context.Context, userID string, data DeliveryACK) error {
    convo, _ := h.convoRepo.FindByID(ctx, data.ConversationID)

    if convo.Type == "channel" {
        // Para canales, solo actualizar un contador atómico
        h.db.ExecContext(ctx, `
            UPDATE messages SET delivery_count = delivery_count + 1
            WHERE id = $1
        `, data.MessageID)
        return nil // no notificar al sender
    }
    // ...
}
```

</details>

---

### Para el manejo de usuarios offline

**Solución: Outbox local + sincronización por secuencia.**

Del lado del que envía: la app guarda el mensaje localmente y lo reenvía al reconectar, con un ID único para evitar duplicados. Del lado del que recibe: al reconectar, le dice al servidor "lo último que tengo es la secuencia 4502" y el servidor le manda todo lo que se perdió. Es robusto porque la idempotencia garantiza que no se duplica nada aunque haya reintentos.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Tabla de mensajes con sequence ID por conversación:**

```sql
CREATE TABLE messages (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_message_id UUID NOT NULL UNIQUE,  -- idempotency key del cliente
    convo_id          UUID NOT NULL,
    sender_id         UUID NOT NULL,
    content           TEXT NOT NULL,
    seq_id            BIGINT NOT NULL,       -- secuencia por conversación
    created_at        TIMESTAMPTZ DEFAULT now()
);

-- Secuencia separada por conversación para que sea local al chat
-- Se puede usar un counter en Redis o una secuencia en Postgres
CREATE INDEX idx_messages_convo_seq ON messages(convo_id, seq_id DESC);
```

**Outbox en el frontend (React con IndexedDB):**

```js
// Guardar mensaje localmente antes de enviar
async function sendMessage(convoId, content) {
  const clientId = crypto.randomUUID(); // ID único generado ANTES de enviar

  const message = {
    clientId,
    convoId,
    content,
    status: 'pending',
    createdAt: new Date().toISOString(),
  };

  // 1. Guardar en IndexedDB (outbox local)
  await db.outbox.put(message);

  // 2. Mostrar en el chat inmediatamente con relojito
  dispatch({ type: 'ADD_MESSAGE', payload: message });

  // 3. Intentar enviar por WebSocket
  try {
    ws.send(JSON.stringify({
      type: 'send',
      client_id: clientId,
      conversation_id: convoId,
      content,
    }));
  } catch (e) {
    // Sin conexión — queda en la outbox, se reintenta al reconectar
  }
}
```

**Sync al reconectar — el servidor devuelve todo lo que el cliente se perdió:**

```go
// El cliente manda esto apenas reconecta:
type SyncRequest struct {
    ConversationID string `json:"conversation_id"`
    LastKnownSeq   int64  `json:"last_known_seq"`  // último seq_id que tiene el cliente
}

// El servidor responde con lo que falta:
func (h *WSHandler) handleSync(ctx context.Context, userID string, req SyncRequest) (*SyncResponse, error) {
    // 1. Traer mensajes nuevos que el cliente no tiene
    messages, err := h.msgRepo.ListAfterSeq(ctx, req.ConversationID, req.LastKnownSeq, 200)
    if err != nil {
        return nil, err
    }

    // 2. Traer status updates que el cliente no tiene (sus propios mensajes que fueron leídos)
    statusUpdates, err := h.statusRepo.GetPendingUpdates(ctx, userID, req.ConversationID, req.LastKnownSeq)

    return &SyncResponse{
        Messages:      messages,
        StatusUpdates: statusUpdates,
    }, nil
}
```

**Flush de la outbox al reconectar (frontend):**

```js
async function onReconnect() {
  // 1. Pedir al servidor todo lo que me perdí
  const lastSeq = await db.getLastKnownSeq(currentConvoId);
  ws.send(JSON.stringify({ type: 'sync', conversation_id: currentConvoId, last_known_seq: lastSeq }));

  // 2. Reenviar todos los mensajes pendientes de la outbox
  const pending = await db.outbox.where('status').equals('pending').toArray();
  for (const msg of pending) {
    ws.send(JSON.stringify({
      type: 'send',
      client_id: msg.clientId, // mismo ID — el server detecta duplicados
      conversation_id: msg.convoId,
      content: msg.content,
    }));
  }
}
```

**El servidor maneja el duplicado con ON CONFLICT:**

```go
func (r *MessageRepo) Save(ctx context.Context, msg *Message) error {
    err := r.db.QueryRowContext(ctx, `
        INSERT INTO messages (client_message_id, convo_id, sender_id, content, seq_id)
        VALUES ($1, $2, $3, $4, nextval('seq_' || $2))
        ON CONFLICT (client_message_id) DO NOTHING
        RETURNING id, seq_id
    `, msg.ClientID, msg.ConvoID, msg.SenderID, msg.Content).Scan(&msg.ID, &msg.SeqID)

    if err == sql.ErrNoRows {
        // Ya existía — buscar el que ya está guardado y devolver sus datos
        return r.db.QueryRowContext(ctx, `
            SELECT id, seq_id FROM messages WHERE client_message_id = $1
        `, msg.ClientID).Scan(&msg.ID, &msg.SeqID)
    }
    return err
}
```

</details>

---

### Para evitar mensajes duplicados

**Solución: Idempotency key generada por el cliente.**

Cada mensaje nace con un ID único en el teléfono del usuario, antes de enviarlo. El servidor usa ese ID para detectar duplicados. Si ya lo tiene, no lo guarda de nuevo. Esto funciona para mensajes, para avisos de entrega, y para avisos de lectura. Es la solución más simple y más robusta: no necesitás lógica compleja, solo un ID único y una restricción en la base de datos.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**El cliente genera un UUID antes de enviar:**

```js
// Frontend — React
const clientMessageId = crypto.randomUUID(); // "550e8400-e29b-41d4-a716-446655440000"

ws.send(JSON.stringify({
  type: 'send',
  client_id: clientMessageId,
  conversation_id: convoId,
  content: 'Hola!',
}));
```

**La tabla de mensajes tiene un UNIQUE en el client_id:**

```sql
CREATE TABLE messages (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_message_id UUID NOT NULL UNIQUE,  -- ← esta constraint es la magia
    convo_id          UUID NOT NULL,
    sender_id         UUID NOT NULL,
    content           TEXT NOT NULL,
    seq_id            BIGINT NOT NULL,
    created_at        TIMESTAMPTZ DEFAULT now()
);
```

**El INSERT usa ON CONFLICT para ser idempotente:**

```go
func (r *MessageRepo) Save(ctx context.Context, msg *Message) error {
    err := r.db.QueryRowContext(ctx, `
        INSERT INTO messages (client_message_id, convo_id, sender_id, content, seq_id)
        VALUES ($1, $2, $3, $4, nextval('seq_' || $2))
        ON CONFLICT (client_message_id) DO NOTHING
        RETURNING id, seq_id
    `, msg.ClientID, msg.ConvoID, msg.SenderID, msg.Content).Scan(&msg.ID, &msg.SeqID)

    if err == sql.ErrNoRows {
        // Duplicado: ya existía, devolver el que está
        return r.db.QueryRowContext(ctx, `
            SELECT id, seq_id FROM messages WHERE client_message_id = $1
        `, msg.ClientID).Scan(&msg.ID, &msg.SeqID)
    }
    return err
}
```

**Para los read receipts, la idempotencia es por la primary key compuesta:**

```sql
-- La PK (message_id, user_id, status) impide duplicados automáticamente
INSERT INTO message_receipts (message_id, user_id, status)
VALUES ('msg-456', 'juan-123', 'read')
ON CONFLICT (message_id, user_id, status) DO NOTHING;
-- Si Juan ya mandó "leí msg-456", la segunda vez no pasa nada
```

**Sobre UUID v7 vs UUID v4:** Conviene usar UUID v7 (que incluye timestamp) en vez de UUID v4 (random). El v7 es ordenable cronológicamente, lo que es ideal para la primary key de mensajes porque los inserts van siempre al final del índice B-tree.

```go
// Go — generar UUID v7 con la librería google/uuid v1.6+
import "github.com/google/uuid"

id, _ := uuid.NewV7()
```

</details>

---

### Para multi-dispositivo

**Solución: Un recibo por persona por mensaje, con sync entre dispositivos.**

No importa desde cuántos dispositivos se conecte alguien, solo se guarda un recibo por persona. Si llegan dos avisos del mismo usuario, se ignora el segundo. Para que todos los dispositivos estén sincronizados (que la web muestre el chat como leído si lo leí en el teléfono), el servidor le avisa a todos los dispositivos del usuario cuando lee en cualquiera.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**El servidor trackea todas las conexiones de un usuario:**

```go
// Mapa de conexiones: un usuario puede tener N conexiones (teléfono, web, tablet)
type ConnectionManager struct {
    mu    sync.RWMutex
    conns map[string][]*websocket.Conn // userID → lista de conexiones
}

func (cm *ConnectionManager) Add(userID string, conn *websocket.Conn) {
    cm.mu.Lock()
    cm.conns[userID] = append(cm.conns[userID], conn)
    cm.mu.Unlock()
}

// Enviar a TODOS los dispositivos de un usuario
func (cm *ConnectionManager) SendToUser(userID string, msg []byte) {
    cm.mu.RLock()
    conns := cm.conns[userID]
    cm.mu.RUnlock()

    for _, conn := range conns {
        conn.Write(context.Background(), websocket.MessageText, msg)
    }
}
```

**Cuando Pedro lee en el teléfono, el servidor avisa a la web de Pedro también:**

```go
func (h *WSHandler) handleRead(ctx context.Context, userID string, data ReadACK) error {
    // 1. Actualizar cursor en DB (idempotente con GREATEST)
    h.cursorRepo.UpdateReadCursor(ctx, data.ConversationID, userID, data.LastReadSeqID)

    // 2. Notificar al sender (Juan) para que vea ticks azules
    // ... (lógica normal de read receipt)

    // 3. Notificar a TODOS los dispositivos del mismo usuario (Pedro)
    //    para que la web y el tablet también marquen como leído
    selfUpdate, _ := json.Marshal(map[string]any{
        "type":            "self_read_sync",
        "conversation_id": data.ConversationID,
        "last_read_seq":   data.LastReadSeqID,
    })
    h.connManager.SendToUser(userID, selfUpdate)

    return nil
}
```

**El frontend escucha el sync y actualiza su estado local:**

```js
// React — cuando llega un self_read_sync, el otro dispositivo se actualiza
ws.onmessage = (event) => {
  const data = JSON.parse(event.data);

  if (data.type === 'self_read_sync') {
    // Otro dispositivo mío leyó esta conversación
    dispatch({
      type: 'MARK_CONVERSATION_READ',
      convoId: data.conversation_id,
      upToSeq: data.last_read_seq,
    });
  }
};
```

**Para multi-server (si hay más de un servidor), se usa Redis Pub/Sub:**

```go
// Cuando Pedro lee en Server 1, publicar en Redis para que Server 2 lo sepa
func (n *RedisNotifier) NotifySelfSync(ctx context.Context, userID string, update SelfSync) {
    channel := fmt.Sprintf("user:%s:devices", userID)
    data, _ := json.Marshal(update)
    n.redis.Publish(ctx, channel, data)
}
```

Cada servidor se suscribe a los canales de los usuarios que tiene conectados. Si Pedro tiene el teléfono en Server 1 y la web en Server 2, cuando Server 1 publica el sync, Server 2 lo recibe y se lo reenvía a la web de Pedro.

</details>

---

### Para privacidad

**Solución: Modelo recíproco, con la configuración guardada en el servidor.**

Si desactivás el "visto", no mandás avisos ni recibís los de otros. Para que alguien vea tus ticks azules, ambos tienen que tener la opción activada. La configuración se guarda en el servidor (no solo en la app) para que nadie pueda saltársela con una app modificada.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Tabla de configuración de privacidad:**

```sql
CREATE TABLE user_privacy (
    user_id           UUID PRIMARY KEY,
    read_receipts     BOOLEAN DEFAULT true,
    last_seen_visible BOOLEAN DEFAULT true,
    updated_at        TIMESTAMPTZ DEFAULT now()
);
```

**Lógica de decisión en el servidor:**

```go
func (h *WSHandler) handleRead(ctx context.Context, readerID string, data ReadACK) error {
    // 1. Siempre actualizar el cursor local (para sacar el badge de "no leídos" del propio usuario)
    h.cursorRepo.UpdateReadCursor(ctx, data.ConversationID, readerID, data.LastReadSeqID)

    // 2. Verificar privacidad del que lee
    readerPrivacy, _ := h.privacyRepo.GetSettings(ctx, readerID)
    if !readerPrivacy.ReadReceipts {
        return nil // el que lee tiene desactivado → no avisar a nadie
    }

    // 3. Para cada mensaje, verificar la privacidad del sender
    messages, _ := h.msgRepo.ListByConvo(ctx, data.ConversationID, data.LastReadSeqID)
    for _, msg := range messages {
        if msg.SenderID == readerID {
            continue // no mandar read receipt de tus propios mensajes
        }

        senderPrivacy, _ := h.privacyRepo.GetSettings(ctx, msg.SenderID)
        if !senderPrivacy.ReadReceipts {
            continue // el sender tiene desactivado → no notificarle
        }

        // Ambos tienen activado → notificar al sender
        h.notifier.NotifyStatusUpdate(ctx, msg.SenderID, StatusUpdate{
            MessageID: msg.ID,
            Status:    "read",
            UpdatedBy: readerID,
        })
    }
    return nil
}
```

**Cachear la configuración de privacidad** (se consulta mucho):

```go
func (r *PrivacyRepo) GetSettings(ctx context.Context, userID string) (PrivacySettings, error) {
    key := fmt.Sprintf("privacy:%s", userID)
    cached, err := r.redis.Get(ctx, key).Result()
    if err == nil {
        var settings PrivacySettings
        json.Unmarshal([]byte(cached), &settings)
        return settings, nil
    }

    // DB fallback
    var settings PrivacySettings
    r.db.QueryRowContext(ctx, `
        SELECT read_receipts, last_seen_visible FROM user_privacy WHERE user_id = $1
    `, userID).Scan(&settings.ReadReceipts, &settings.LastSeenVisible)

    data, _ := json.Marshal(settings)
    r.redis.Set(ctx, key, data, 10*time.Minute) // cachear 10 min
    return settings, nil
}
```

**Endpoint para que el usuario cambie su configuración:**

```go
func (h *HTTPHandler) UpdatePrivacy(w http.ResponseWriter, r *http.Request) {
    userID := getUserID(r)
    var req struct {
        ReadReceipts bool `json:"read_receipts"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    h.db.ExecContext(r.Context(), `
        INSERT INTO user_privacy (user_id, read_receipts, updated_at)
        VALUES ($1, $2, now())
        ON CONFLICT (user_id)
        DO UPDATE SET read_receipts = $2, updated_at = now()
    `, userID, req.ReadReceipts)

    // Invalidar caché
    h.redis.Del(r.Context(), fmt.Sprintf("privacy:%s", userID))

    w.WriteHeader(http.StatusOK)
}
```

</details>

---

### Para la base de datos

**Solución: Índices correctos + IDs ordenables + caché + sharding cuando sea necesario.**

Los índices son lo primero y más importante: sin ellos todo es lento sin importar cuántos datos tengas. Los IDs ordenables (como ULID) hacen que las inserciones sean eficientes. La caché del cursor de lectura en Redis evita golpear la DB constantemente. Y el sharding por conversación es para cuando ya nada de lo anterior alcanza y necesitás distribuir la carga en múltiples bases de datos.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Índices esenciales:**

```sql
-- 1. Listar mensajes de una conversación (LA query más frecuente de todo el sistema)
CREATE INDEX idx_messages_convo_seq ON messages(convo_id, seq_id DESC);
-- Esto hace que "dame los últimos 50 mensajes del chat X" sea instantáneo

-- 2. Buscar recibos de un mensaje
CREATE INDEX idx_receipts_message ON message_receipts(message_id, status);
-- Para "¿quién leyó este mensaje?"

-- 3. Buscar por client_message_id (para idempotencia)
-- Ya está cubierto por el UNIQUE constraint en client_message_id

-- 4. Índice parcial para mensajes pendientes de entrega (útil para sync)
CREATE INDEX idx_messages_undelivered ON messages(convo_id, seq_id)
    WHERE seq_id > 0;  -- se puede refinar según la lógica
```

**Usar UUID v7 en vez de UUID v4:**

```go
import "github.com/google/uuid"

// UUID v4 (random) — MALO para primary keys, fragmenta el índice B-tree
id := uuid.New()  // ej: "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

// UUID v7 (timestamp-based) — BUENO, los inserts siempre van al final
id, _ := uuid.NewV7()  // ej: "018f3e5c-7a00-7000-8000-000000000001"
// Los primeros 48 bits son timestamp → ordenable cronológicamente
```

**Sequence ID por conversación — dos formas de hacerlo:**

Opción 1 — Con Redis (más rápido, menos presión en la DB):

```go
func (r *MessageRepo) NextSeqID(ctx context.Context, convoID string) (int64, error) {
    key := fmt.Sprintf("seq:%s", convoID)
    return r.redis.Incr(ctx, key).Result() // atómico, retorna 1, 2, 3, ...
}
```

Opción 2 — Con una tabla en Postgres:

```sql
CREATE TABLE conversation_sequences (
    convo_id UUID PRIMARY KEY,
    last_seq BIGINT DEFAULT 0
);

-- Incrementar atómicamente
UPDATE conversation_sequences
SET last_seq = last_seq + 1
WHERE convo_id = $1
RETURNING last_seq;
```

**Sharding por conversation_id (cuando una sola DB no alcanza):**

```go
// Determinar a qué shard va una conversación
func getShardIndex(convoID string, totalShards int) int {
    h := fnv.New32a()
    h.Write([]byte(convoID))
    return int(h.Sum32()) % totalShards
}

// Ejemplo con 4 shards
func (r *ShardedRepo) getDB(convoID string) *sql.DB {
    idx := getShardIndex(convoID, len(r.shards))
    return r.shards[idx]
}

// Toda operación sobre una conversación va al mismo shard
func (r *ShardedRepo) ListMessages(ctx context.Context, convoID string, beforeSeq int64) ([]*Message, error) {
    db := r.getDB(convoID) // siempre el mismo shard para esta conversación
    return db.QueryContext(ctx, `
        SELECT ... FROM messages WHERE convo_id = $1 AND seq_id < $2
        ORDER BY seq_id DESC LIMIT 50
    `, convoID, beforeSeq)
}
```

**Particionamiento por tiempo (para volúmenes extremos):**

```sql
-- Particionar la tabla de mensajes por mes
CREATE TABLE messages (
    id         UUID,
    convo_id   UUID NOT NULL,
    seq_id     BIGINT NOT NULL,
    content    TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now()
) PARTITION BY RANGE (created_at);

-- Crear particiones mensuales
CREATE TABLE messages_2026_01 PARTITION OF messages
    FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');
CREATE TABLE messages_2026_02 PARTITION OF messages
    FOR VALUES FROM ('2026-02-01') TO ('2026-03-01');
CREATE TABLE messages_2026_03 PARTITION OF messages
    FOR VALUES FROM ('2026-03-01') TO ('2026-04-01');

-- "Dame los últimos 50 mensajes" solo toca la partición del mes actual
-- Las particiones viejas se pueden mover a disco más barato
```

</details>

---

## Problema 11: Avalancha de reconexiones (Thundering Herd)

Imaginate que tu servidor se cae 2 segundos y se reinicia. En esos 2 segundos, los 50.000 usuarios conectados perdieron su WebSocket. ¿Qué pasa cuando el servidor vuelve? Los 50.000 intentan reconectarse **al mismo tiempo**. El servidor, que recién está arrancando, recibe 50.000 conexiones simultáneas y... se vuelve a caer. Y el ciclo se repite.

Esto se llama **thundering herd** (estampida) y es uno de los problemas más clásicos de sistemas distribuidos.

**¿Por qué pasa?** Todos los clientes tienen el mismo timeout de reconexión (ej: "si pierdo conexión, reintento en 3 segundos"). Como todos perdieron conexión al mismo tiempo, todos reintentan al mismo tiempo.

**La solución: Exponential Backoff con Jitter**

La idea es que cada cliente espere un tiempo **aleatorio** antes de reconectarse, y que ese tiempo vaya creciendo si falla:

- Primer intento: esperar entre 0 y 1 segundo (aleatorio)
- Segundo intento: esperar entre 0 y 2 segundos
- Tercer intento: esperar entre 0 y 4 segundos
- Cuarto intento: esperar entre 0 y 8 segundos
- ... hasta un máximo de 30 segundos

El "jitter" es la parte aleatoria. Sin jitter, todos esperarían exactamente 1, 2, 4, 8 segundos y seguirías teniendo picos sincronizados. Con jitter, las reconexiones se **distribuyen** en el tiempo.

Además, el servidor puede usar **connection throttling**: acepta máximo N conexiones nuevas por segundo, y al resto les dice "esperá un toque" con un header `Retry-After`.

<details>
<summary>Cómo implementarlo</summary>

**Cliente (JavaScript/React):**

```javascript
class ReconnectManager {
  constructor(wsUrl) {
    this.url = wsUrl;
    this.attempt = 0;
    this.maxDelay = 30000; // 30 segundos máximo
    this.baseDelay = 1000; // 1 segundo base
  }

  getNextDelay() {
    // Exponential backoff: 1s, 2s, 4s, 8s, 16s, 30s (cap)
    const exponential = this.baseDelay * Math.pow(2, this.attempt);
    const capped = Math.min(exponential, this.maxDelay);
    // Full jitter: aleatorio entre 0 y el delay calculado
    const jitter = Math.random() * capped;
    this.attempt++;
    return jitter;
  }

  connect() {
    this.ws = new WebSocket(this.url);

    this.ws.onopen = () => {
      this.attempt = 0; // reset en conexión exitosa
      this.syncPendingMessages();
    };

    this.ws.onclose = (event) => {
      // Si el servidor mandó Retry-After, usar ese valor
      const serverDelay = event.reason?.includes('retry-after')
        ? parseInt(event.reason.split(':')[1]) * 1000
        : null;

      const delay = serverDelay || this.getNextDelay();
      console.log(`Reconectando en ${Math.round(delay)}ms (intento ${this.attempt})`);
      setTimeout(() => this.connect(), delay);
    };
  }
}
```

**Servidor (Go) — Connection Throttling:**

```go
type ConnectionThrottler struct {
    maxPerSecond int
    current      int32
    mu           sync.Mutex
}

func NewThrottler(maxPerSec int) *ConnectionThrottler {
    t := &ConnectionThrottler{maxPerSecond: maxPerSec}
    // Reset counter cada segundo
    go func() {
        ticker := time.NewTicker(time.Second)
        for range ticker.C {
            atomic.StoreInt32(&t.current, 0)
        }
    }()
    return t
}

func (t *ConnectionThrottler) Allow() (bool, int) {
    current := atomic.AddInt32(&t.current, 1)
    if int(current) > t.maxPerSecond {
        // Calcular cuánto debería esperar
        retryAfter := int(current) / t.maxPerSecond
        return false, retryAfter
    }
    return true, 0
}

// En el handler de WebSocket
func (h *WSHandler) HandleConnection(w http.ResponseWriter, r *http.Request) {
    allowed, retryAfter := h.throttler.Allow()
    if !allowed {
        w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
        http.Error(w, "Too many connections, retry later", http.StatusServiceUnavailable)
        return
    }
    // ... upgrade a WebSocket normalmente
}
```

</details>

---

## Problema 12: El badge de "mensajes sin leer"

¿Viste el numerito rojo que aparece en WhatsApp al lado de cada chat? Ese que dice "3" cuando tenés 3 mensajes sin leer. Parece simple, pero calcularlo eficientemente es más jodido de lo que parece.

**El approach ingenuo** sería: `SELECT COUNT(*) FROM messages WHERE convo_id = X AND seq_id > last_read_seq`. Pero si tenés 1000 conversaciones y abrís la app, eso son 1000 queries de COUNT al arranque. Con millones de mensajes, eso es lento.

**La solución: contador pre-calculado**

En vez de contar cada vez, mantenés un **contador materializado** por cada participante en cada conversación. Cuando llega un mensaje nuevo, incrementás el contador de todos los participantes excepto el que envió. Cuando alguien lee, ponés su contador en 0.

Así, cuando el usuario abre la app, es un simple `SELECT convo_id, unread_count FROM participant WHERE user_id = X AND unread_count > 0`. Un solo query, sin COUNT, usando índice.

Para el badge total de la app (el que aparece en el ícono), simplemente sumás: `SELECT SUM(unread_count) FROM participant WHERE user_id = X`.

**Truco extra:** Si usás Redis, guardá el unread count ahí con `INCR` y `SET 0`. Es atómico y ultra rápido. La DB solo se sincroniza periódicamente como backup.

<details>
<summary>Cómo implementarlo</summary>

**Esquema de base de datos:**

```sql
-- Agregar columna a la tabla de participantes
ALTER TABLE participants ADD COLUMN unread_count INT DEFAULT 0;

-- Índice para el query de "todas mis conversaciones con mensajes sin leer"
CREATE INDEX idx_participants_unread
ON participants(user_id) WHERE unread_count > 0;
```

**Go — UseCase para incrementar y resetear:**

```go
// Cuando llega un mensaje nuevo
func (uc *MessageUseCase) IncrementUnread(ctx context.Context, convoID, senderID string) error {
    // Incrementar para todos los participantes EXCEPTO el sender
    return uc.repo.IncrementUnreadForOthers(ctx, convoID, senderID)
}

// Repository
func (r *PostgresRepo) IncrementUnreadForOthers(ctx context.Context, convoID, senderID string) error {
    _, err := r.db.ExecContext(ctx, `
        UPDATE participants
        SET unread_count = unread_count + 1
        WHERE convo_id = $1 AND user_id != $2
    `, convoID, senderID)
    return err
}

// Cuando el usuario lee mensajes
func (r *PostgresRepo) ResetUnread(ctx context.Context, convoID, userID string) error {
    _, err := r.db.ExecContext(ctx, `
        UPDATE participants SET unread_count = 0
        WHERE convo_id = $1 AND user_id = $2
    `, convoID, userID)
    return err
}

// Obtener todas las conversaciones con unread
func (r *PostgresRepo) GetUnreadCounts(ctx context.Context, userID string) (map[string]int, error) {
    rows, err := r.db.QueryContext(ctx, `
        SELECT convo_id, unread_count FROM participants
        WHERE user_id = $1 AND unread_count > 0
    `, userID)
    // ... parsear rows a map[convoID]count
}
```

**Redis para velocidad (Go):**

```go
func (r *RedisCache) IncrementUnread(ctx context.Context, convoID, userID string) error {
    key := fmt.Sprintf("unread:%s:%s", userID, convoID)
    return r.client.Incr(ctx, key).Err()
}

func (r *RedisCache) ResetUnread(ctx context.Context, convoID, userID string) error {
    key := fmt.Sprintf("unread:%s:%s", userID, convoID)
    return r.client.Set(ctx, key, 0, 24*time.Hour).Err()
}

func (r *RedisCache) GetTotalUnread(ctx context.Context, userID string) (int, error) {
    pattern := fmt.Sprintf("unread:%s:*", userID)
    keys, _ := r.client.Keys(ctx, pattern).Result()
    total := 0
    for _, key := range keys {
        count, _ := r.client.Get(ctx, key).Int()
        total += count
    }
    return total, nil
}
```

</details>

---

## Problema 13: Rate limiting — un cliente abusivo o con bugs

¿Qué pasa si un usuario (o un bot) empieza a mandar 500 mensajes por segundo? O si un cliente con un bug entra en un loop y manda el mismo mensaje infinitas veces? Sin rate limiting, ese cliente puede tumbar tu servidor o, mínimo, degradar la experiencia para todos los demás.

**La solución: Token Bucket por usuario**

El algoritmo de token bucket es como un balde con fichas:
- El balde se llena a una tasa constante (ej: 5 fichas por segundo)
- Cada mensaje que mandás consume una ficha
- Si no hay fichas, tu mensaje es rechazado
- El balde tiene un máximo (ej: 20 fichas), así que podés tener ráfagas cortas

Esto se aplica **por usuario** y **por tipo de operación**:
- Enviar mensajes: 5/segundo, burst de 20
- Read receipts: 10/segundo, burst de 50
- Typing indicators: 2/segundo, burst de 5
- Conexiones WebSocket: 1/segundo, burst de 3

Cuando rechazás un mensaje, le mandás al cliente un error con el tiempo que tiene que esperar. Un buen cliente respeta eso; un mal cliente se desconecta.

<details>
<summary>Cómo implementarlo</summary>

**Go — Token Bucket con Redis:**

```go
type RateLimiter struct {
    redis *redis.Client
}

type RateLimit struct {
    MaxTokens  int           // Capacidad máxima del bucket
    RefillRate int           // Tokens por segundo
    Window     time.Duration // Ventana de tiempo
}

var limits = map[string]RateLimit{
    "send_message": {MaxTokens: 20, RefillRate: 5, Window: time.Second},
    "read_receipt": {MaxTokens: 50, RefillRate: 10, Window: time.Second},
    "typing":       {MaxTokens: 5, RefillRate: 2, Window: time.Second},
}

func (rl *RateLimiter) Allow(ctx context.Context, userID, action string) (bool, time.Duration, error) {
    limit := limits[action]
    key := fmt.Sprintf("ratelimit:%s:%s", userID, action)

    // Script Lua para atomicidad en Redis
    script := redis.NewScript(`
        local key = KEYS[1]
        local max_tokens = tonumber(ARGV[1])
        local refill_rate = tonumber(ARGV[2])
        local now = tonumber(ARGV[3])

        local bucket = redis.call('HMGET', key, 'tokens', 'last_refill')
        local tokens = tonumber(bucket[1]) or max_tokens
        local last_refill = tonumber(bucket[2]) or now

        -- Refill tokens based on elapsed time
        local elapsed = now - last_refill
        tokens = math.min(max_tokens, tokens + (elapsed * refill_rate))

        if tokens >= 1 then
            tokens = tokens - 1
            redis.call('HMSET', key, 'tokens', tokens, 'last_refill', now)
            redis.call('EXPIRE', key, 60)
            return {1, 0}  -- allowed, no wait
        else
            local wait_ms = math.ceil((1 - tokens) / refill_rate * 1000)
            return {0, wait_ms}  -- denied, wait this many ms
        end
    `)

    now := float64(time.Now().UnixMilli()) / 1000.0
    result, err := script.Run(ctx, rl.redis, []string{key},
        limit.MaxTokens, limit.RefillRate, now).Int64Slice()

    if err != nil {
        return true, 0, err // fail open si Redis falla
    }

    allowed := result[0] == 1
    waitTime := time.Duration(result[1]) * time.Millisecond
    return allowed, waitTime, nil
}

// Middleware para WebSocket
func (h *WSHandler) handleMessage(userID string, msg WSMessage) {
    allowed, waitTime, _ := h.rateLimiter.Allow(ctx, userID, msg.Type)
    if !allowed {
        h.sendError(userID, ErrorResponse{
            Code:       "RATE_LIMITED",
            Message:    "Demasiados mensajes, esperá un poco",
            RetryAfter: waitTime.Milliseconds(),
        })
        return
    }
    // ... procesar mensaje normalmente
}
```

</details>

---

## Problema 14: Fugas de memoria en conexiones WebSocket (goroutine leaks)

En Go, cada conexión WebSocket típicamente tiene 2 goroutines: una que lee y una que escribe. Si un cliente se desconecta abruptamente (sin cerrar limpiamente el WebSocket), esas goroutines pueden quedar colgadas **para siempre**, esperando leer o escribir en una conexión muerta.

Con 10.000 usuarios, si el 5% se desconecta mal por día, en una semana tenés 3.500 goroutines zombie comiendo memoria y sin hacer nada.

**La solución: Ping/Pong heartbeat + contextos con timeout**

El protocolo WebSocket tiene un mecanismo de ping/pong integrado. El servidor manda un "ping" cada N segundos; si no recibe un "pong" en M segundos, asume que la conexión está muerta y la cierra.

Además, siempre usá `context.Context` con deadline en las operaciones de escritura, para que si el cliente no responde, la goroutine no se quede bloqueada eternamente.

**Regla práctica:** ping cada 30 segundos, timeout de pong en 10 segundos. Si en 40 segundos no hay señales de vida, cerrá la conexión.

<details>
<summary>Cómo implementarlo</summary>

**Go — WebSocket con heartbeat y cleanup:**

```go
const (
    pingInterval = 30 * time.Second
    pongTimeout  = 10 * time.Second
    writeTimeout = 5 * time.Second
)

type WSConnection struct {
    conn   *websocket.Conn
    userID string
    send   chan []byte
    done   chan struct{}
}

func (c *WSConnection) ReadPump(hub *Hub) {
    defer func() {
        hub.Unregister(c)
        c.conn.Close()
        close(c.done)
    }()

    // Si no recibimos pong en pingInterval + pongTimeout, cerrar
    c.conn.SetReadDeadline(time.Now().Add(pingInterval + pongTimeout))
    c.conn.SetPongHandler(func(string) error {
        // Cada pong recibido extiende el deadline
        c.conn.SetReadDeadline(time.Now().Add(pingInterval + pongTimeout))
        return nil
    })

    for {
        _, message, err := c.conn.ReadMessage()
        if err != nil {
            // Conexión cerrada o timeout → salir
            return
        }
        hub.HandleMessage(c.userID, message)
    }
}

func (c *WSConnection) WritePump() {
    ticker := time.NewTicker(pingInterval)
    defer func() {
        ticker.Stop()
        c.conn.Close()
    }()

    for {
        select {
        case message, ok := <-c.send:
            if !ok {
                // Hub cerró el canal → conexión terminada
                c.conn.WriteMessage(websocket.CloseMessage, nil)
                return
            }
            c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
            if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
                return // no se pudo escribir → conexión muerta
            }

        case <-ticker.C:
            // Mandar ping periódico
            c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
            if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
                return // no se pudo enviar ping → conexión muerta
            }

        case <-c.done:
            return
        }
    }
}

// Monitoreo: contar goroutines activas
func (hub *Hub) Stats() map[string]int {
    return map[string]int{
        "active_connections": len(hub.connections),
        "goroutines":        runtime.NumGoroutine(),
    }
}
```

</details>

---

## Problema 15: Indicador de "está escribiendo..."

El indicador de typing es engañosamente complejo. Parece simple: el cliente dice "estoy escribiendo" y el otro lo ve. Pero si mandás un evento por cada tecla que el usuario presiona, estás generando una **tormenta de eventos** innecesaria. En un grupo de 50 personas donde 10 escriben a la vez, son cientos de eventos por segundo.

**La solución: Throttle + TTL automático**

Del lado del **cliente**: solo mandás "typing" como máximo una vez cada 3 segundos mientras el usuario siga escribiendo. Si para de escribir, mandás "stopped_typing" después de 2 segundos de inactividad.

Del lado del **servidor**: no guardás nada en base de datos. El typing es puramente efímero, viaja por WebSocket directo al receptor. Además, ponés un **TTL de 5 segundos**: si no recibís un nuevo evento de typing en 5 segundos, asumís que dejó de escribir. Esto previene el caso de que el cliente crashee sin mandar "stopped_typing".

**Optimización para grupos:** No mandás "Pedro está escribiendo" a los 50 miembros. Solo lo mandás a los que tienen el chat **abierto** (que es donde se muestra el indicador). Los que no tienen el chat abierto ni se enteran.

<details>
<summary>Cómo implementarlo</summary>

**Cliente (JavaScript):**

```javascript
class TypingIndicator {
  constructor(ws, convoId) {
    this.ws = ws;
    this.convoId = convoId;
    this.isTyping = false;
    this.lastSent = 0;
    this.stopTimer = null;
    this.THROTTLE = 3000; // 3 segundos entre eventos
    this.STOP_DELAY = 2000; // 2 segundos sin teclear = paró
  }

  onKeyPress() {
    // Resetear el timer de "paró de escribir"
    clearTimeout(this.stopTimer);
    this.stopTimer = setTimeout(() => this.sendStopped(), this.STOP_DELAY);

    // Throttle: no mandar más de 1 evento cada 3 segundos
    const now = Date.now();
    if (now - this.lastSent < this.THROTTLE) return;

    this.lastSent = now;
    this.isTyping = true;
    this.ws.send(JSON.stringify({
      type: 'typing',
      convo_id: this.convoId,
      action: 'started'
    }));
  }

  sendStopped() {
    if (!this.isTyping) return;
    this.isTyping = false;
    this.ws.send(JSON.stringify({
      type: 'typing',
      convo_id: this.convoId,
      action: 'stopped'
    }));
  }
}
```

**Servidor (Go) — Sin base de datos, puro in-memory:**

```go
type TypingTracker struct {
    mu      sync.RWMutex
    // map[convoID]map[userID]expiresAt
    typing  map[string]map[string]time.Time
    ttl     time.Duration
}

func NewTypingTracker() *TypingTracker {
    t := &TypingTracker{
        typing: make(map[string]map[string]time.Time),
        ttl:    5 * time.Second,
    }
    // Limpieza periódica de expirados
    go t.cleanup()
    return t
}

func (t *TypingTracker) SetTyping(convoID, userID string) {
    t.mu.Lock()
    defer t.mu.Unlock()

    if t.typing[convoID] == nil {
        t.typing[convoID] = make(map[string]time.Time)
    }
    t.typing[convoID][userID] = time.Now().Add(t.ttl)
}

func (t *TypingTracker) StopTyping(convoID, userID string) {
    t.mu.Lock()
    defer t.mu.Unlock()
    delete(t.typing[convoID], userID)
}

func (t *TypingTracker) GetTypingUsers(convoID string) []string {
    t.mu.RLock()
    defer t.mu.RUnlock()

    now := time.Now()
    var users []string
    for userID, expires := range t.typing[convoID] {
        if expires.After(now) {
            users = append(users, userID)
        }
    }
    return users
}

func (t *TypingTracker) cleanup() {
    ticker := time.NewTicker(10 * time.Second)
    for range ticker.C {
        t.mu.Lock()
        now := time.Now()
        for convoID, users := range t.typing {
            for userID, expires := range users {
                if expires.Before(now) {
                    delete(users, userID)
                }
            }
            if len(users) == 0 {
                delete(t.typing, convoID)
            }
        }
        t.mu.Unlock()
    }
}
```

</details>

---

## Problema 16: Mensajes con media (fotos, videos, audios) — estados extra

Cuando el mensaje es multimedia, el ciclo de vida es más complicado. No es solo PENDING → SENT → DELIVERED → READ. Ahora tenés estados adicionales:

- **UPLOADING**: El archivo se está subiendo al servidor/CDN
- **PROCESSING**: El servidor está generando thumbnails, transcodeando video, etc.
- **READY**: El archivo está listo, el mensaje se puede enviar
- **DOWNLOADING**: El receptor está descargando el archivo
- **DOWNLOAD_FAILED**: Falló la descarga (mala conexión, etc.)

Además, tenés el problema de subidas que se interrumpen. Si el usuario está subiendo un video de 50MB y pierde conexión al 80%, ¿tiene que empezar de cero?

**La solución: Upload resumable + estados paralelos**

El **upload resumable** permite continuar una subida desde donde se cortó. El cliente sube en chunks de 1MB. El servidor registra cuántos chunks recibió. Si se corta, el cliente pregunta "¿hasta dónde tenés?" y sigue desde ahí.

Los **estados del media** son paralelos al estado del mensaje. El mensaje tiene su estado (PENDING, SENT, etc.) y el media tiene el suyo (UPLOADING, PROCESSING, READY). El mensaje no pasa a SENT hasta que el media esté en READY.

<details>
<summary>Cómo implementarlo</summary>

**Esquema de base de datos:**

```sql
CREATE TABLE media_uploads (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id    UUID REFERENCES messages(id),
    media_type    VARCHAR(20) NOT NULL, -- 'image', 'video', 'audio', 'document'
    original_name VARCHAR(255),
    mime_type     VARCHAR(100),
    total_size    BIGINT NOT NULL,
    uploaded_size BIGINT DEFAULT 0,
    chunk_size    INT DEFAULT 1048576, -- 1MB
    total_chunks  INT,
    status        VARCHAR(20) DEFAULT 'uploading',
    -- uploading, processing, ready, failed
    cdn_url       TEXT, -- URL final cuando está listo
    thumbnail_url TEXT,
    created_at    TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_media_message ON media_uploads(message_id);
```

**Go — Upload resumable por chunks:**

```go
type MediaUploadUseCase struct {
    repo    MediaRepository
    storage ObjectStorage // S3, GCS, etc.
    cdn     CDNService
}

func (uc *MediaUploadUseCase) InitUpload(ctx context.Context, req InitUploadRequest) (*UploadSession, error) {
    totalChunks := int(math.Ceil(float64(req.TotalSize) / float64(req.ChunkSize)))

    session := &UploadSession{
        ID:          uuid.NewV7(),
        MessageID:   req.MessageID,
        TotalSize:   req.TotalSize,
        ChunkSize:   req.ChunkSize,
        TotalChunks: totalChunks,
        Status:      "uploading",
    }

    return session, uc.repo.CreateUploadSession(ctx, session)
}

func (uc *MediaUploadUseCase) UploadChunk(ctx context.Context, sessionID uuid.UUID, chunkIndex int, data []byte) error {
    session, err := uc.repo.GetSession(ctx, sessionID)
    if err != nil {
        return err
    }

    // Subir chunk a storage temporal
    key := fmt.Sprintf("uploads/%s/chunk_%d", sessionID, chunkIndex)
    if err := uc.storage.PutObject(ctx, key, data); err != nil {
        return err
    }

    // Actualizar progreso
    session.UploadedSize += int64(len(data))
    uc.repo.UpdateSession(ctx, session)

    // Si es el último chunk, ensamblar y procesar
    if chunkIndex == session.TotalChunks-1 {
        go uc.assembleAndProcess(context.Background(), session)
    }

    return nil
}

func (uc *MediaUploadUseCase) ResumeUpload(ctx context.Context, sessionID uuid.UUID) (*ResumeResponse, error) {
    session, _ := uc.repo.GetSession(ctx, sessionID)
    nextChunk := int(session.UploadedSize / int64(session.ChunkSize))
    return &ResumeResponse{
        SessionID:  sessionID,
        NextChunk:  nextChunk,
        TotalChunks: session.TotalChunks,
    }, nil
}

func (uc *MediaUploadUseCase) assembleAndProcess(ctx context.Context, session *UploadSession) {
    session.Status = "processing"
    uc.repo.UpdateSession(ctx, session)

    // Ensamblar chunks en un solo archivo
    // Generar thumbnail si es imagen/video
    // Transcodear video si es necesario
    // Subir a CDN

    finalURL, _ := uc.cdn.Upload(ctx, assembledFile)
    session.CDNURL = finalURL
    session.Status = "ready"
    uc.repo.UpdateSession(ctx, session)

    // Ahora sí, marcar el mensaje como SENT
    uc.messageRepo.UpdateStatus(ctx, session.MessageID, "SENT")
    // Notificar al receptor que hay un mensaje con media listo
}
```

**Cliente — UI con progreso:**

```javascript
async function uploadMedia(file, messageId) {
  const CHUNK_SIZE = 1024 * 1024; // 1MB
  const totalChunks = Math.ceil(file.size / CHUNK_SIZE);

  // 1. Iniciar sesión de upload
  const { sessionId } = await api.post('/uploads/init', {
    messageId, totalSize: file.size, chunkSize: CHUNK_SIZE
  });

  // 2. Subir chunk por chunk
  for (let i = 0; i < totalChunks; i++) {
    const start = i * CHUNK_SIZE;
    const end = Math.min(start + CHUNK_SIZE, file.size);
    const chunk = file.slice(start, end);

    try {
      await api.post(`/uploads/${sessionId}/chunk/${i}`, chunk);
      updateProgress((i + 1) / totalChunks * 100); // UI: "45% subido"
    } catch (err) {
      // Se cortó → guardar en qué chunk quedamos
      localStorage.setItem(`upload_${sessionId}`, i.toString());
      showRetryButton(sessionId);
      return;
    }
  }
}

// Reanudar upload
async function resumeUpload(sessionId, file) {
  const { nextChunk, totalChunks } = await api.get(`/uploads/${sessionId}/resume`);
  // Continuar desde nextChunk
  for (let i = nextChunk; i < totalChunks; i++) {
    // ... mismo loop de arriba
  }
}
```

</details>

---

## Problema 17: Mensajes que desaparecen (ephemeral messages)

Los mensajes efímeros (como los de Instagram o el modo "desaparición" de WhatsApp) tienen un timer que empieza a correr **cuando el receptor los lee**. Después de X tiempo (24 horas, 7 días, etc.), el mensaje se elimina.

**El problema** es: ¿quién se encarga de eliminarlos? No podés confiar en el cliente para borrar mensajes, porque el usuario podría hackear la app o simplemente no abrirla. Y tener un cron job que revise todos los mensajes de la base cada segundo es ineficiente.

**La solución: Cola de eliminación diferida**

Cuando un mensaje efímero es **leído** (recibe el read receipt), calculás la fecha de expiración y lo metés en una cola de eliminación. Un worker consume esa cola y borra los mensajes cuando expiran.

Pasos:
1. Pedro manda un mensaje con `ephemeral_ttl: 24h`
2. Juan lo lee → se genera el read receipt
3. Al procesar el read receipt, se calcula `expires_at = now() + 24h`
4. Se agenda la eliminación en una cola (Redis sorted set con el timestamp como score)
5. Un worker lee cada minuto: "¿hay mensajes con `expires_at` <= ahora?" → los elimina

Del lado del **cliente**, también borrás el mensaje localmente cuando expira (para UX inmediata), pero la eliminación real es server-side.

<details>
<summary>Cómo implementarlo</summary>

**Esquema de base de datos:**

```sql
ALTER TABLE messages ADD COLUMN ephemeral_ttl INTERVAL; -- NULL = permanente
ALTER TABLE messages ADD COLUMN expires_at TIMESTAMPTZ;  -- NULL = no expira
-- Se llena cuando se lee: expires_at = read_at + ephemeral_ttl

CREATE INDEX idx_messages_expiring
ON messages(expires_at) WHERE expires_at IS NOT NULL;
```

**Go — Agendar y ejecutar eliminación:**

```go
// Cuando se procesa un read receipt de un mensaje efímero
func (uc *ReadReceiptUseCase) ProcessRead(ctx context.Context, messageID, readerID string) error {
    msg, _ := uc.repo.GetMessage(ctx, messageID)

    // Si es efímero y es la primera vez que lo lee el destinatario
    if msg.EphemeralTTL != nil && msg.ExpiresAt == nil {
        expiresAt := time.Now().Add(*msg.EphemeralTTL)
        uc.repo.SetExpiration(ctx, messageID, expiresAt)

        // Agendar en Redis sorted set
        uc.redis.ZAdd(ctx, "ephemeral:expiring", redis.Z{
            Score:  float64(expiresAt.Unix()),
            Member: messageID,
        })
    }

    return uc.repo.MarkAsRead(ctx, messageID, readerID)
}

// Worker que elimina mensajes expirados
func (w *EphemeralWorker) Run(ctx context.Context) {
    ticker := time.NewTicker(30 * time.Second)
    for {
        select {
        case <-ticker.C:
            w.deleteExpired(ctx)
        case <-ctx.Done():
            return
        }
    }
}

func (w *EphemeralWorker) deleteExpired(ctx context.Context) {
    now := float64(time.Now().Unix())

    // Obtener mensajes expirados
    messageIDs, _ := w.redis.ZRangeByScore(ctx, "ephemeral:expiring", &redis.ZRangeBy{
        Min: "-inf",
        Max: fmt.Sprintf("%f", now),
    }).Result()

    for _, msgID := range messageIDs {
        // Soft delete: borrar contenido pero mantener el registro
        w.repo.SoftDeleteMessage(ctx, msgID)
        // También borrar del storage si tiene media
        w.storage.DeleteMedia(ctx, msgID)
        // Notificar a los clientes conectados
        w.hub.Broadcast(ctx, msgID, Event{Type: "message_deleted", MessageID: msgID})
    }

    // Limpiar de la cola
    w.redis.ZRemRangeByScore(ctx, "ephemeral:expiring", "-inf", fmt.Sprintf("%f", now))
}
```

**Cliente — Timer visual:**

```javascript
function EphemeralMessage({ message, ttlSeconds }) {
  const [remaining, setRemaining] = useState(ttlSeconds);

  useEffect(() => {
    if (!message.read_at || !ttlSeconds) return;

    const expiresAt = new Date(message.read_at).getTime() + ttlSeconds * 1000;

    const interval = setInterval(() => {
      const left = Math.max(0, expiresAt - Date.now());
      setRemaining(Math.ceil(left / 1000));

      if (left <= 0) {
        clearInterval(interval);
        // Borrar localmente
        removeMessageFromStore(message.id);
      }
    }, 1000);

    return () => clearInterval(interval);
  }, [message.read_at]);

  return (
    <div className="ephemeral-message">
      <p>{message.content}</p>
      <span className="timer">🕐 {formatTime(remaining)}</span>
    </div>
  );
}
```

</details>

---

## Problema 18: Usuarios bloqueados y los read receipts

¿Qué pasa cuando Pedro bloquea a Juan? Hay varias decisiones de privacidad interesantes:

1. **¿Juan debería saber que Pedro lo bloqueó?** WhatsApp no te dice directamente, solo dejás de ver la foto, el "en línea" y los ticks azules.
2. **Si Juan manda un mensaje, ¿llega?** En WhatsApp, el mensaje se manda pero nunca se entrega. Juan ve un solo tick para siempre.
3. **¿Pedro sigue recibiendo los read receipts de Juan?** Si Pedro bloqueó a Juan, Pedro ya no ve nada de Juan. Pero Juan sigue sin saber.

**La solución: Filtro silencioso**

La clave es que el bloqueo es **silencioso**. No le decís al bloqueado que fue bloqueado. Simplemente filtrás las notificaciones:

- Mensajes de Juan a Pedro: se guardan en la DB (por si Pedro desbloquea), pero NO se envían por WebSocket a Pedro. Juan ve un tick (enviado) pero nunca dos (entregado).
- Read receipts: Pedro lee mensajes de Juan (si los ve en la DB después de desbloquear), pero Juan **nunca** recibe el read receipt.
- Typing, online status: Pedro no recibe nada de Juan.
- El bloqueo se chequea a nivel del **delivery service**, no en el cliente.

<details>
<summary>Cómo implementarlo</summary>

**Esquema:**

```sql
CREATE TABLE blocked_users (
    blocker_id UUID REFERENCES users(id),
    blocked_id UUID REFERENCES users(id),
    blocked_at TIMESTAMPTZ DEFAULT now(),
    PRIMARY KEY (blocker_id, blocked_id)
);

-- Índice para chequear rápido "¿X bloqueó a Y?"
CREATE INDEX idx_blocked_pair ON blocked_users(blocker_id, blocked_id);
```

**Go — Filtro en el delivery service:**

```go
type BlockService struct {
    repo BlockRepository
    cache *redis.Client // cache para no ir a DB cada vez
}

func (s *BlockService) IsBlocked(ctx context.Context, blockerID, blockedID string) bool {
    // Primero chequear cache
    key := fmt.Sprintf("block:%s:%s", blockerID, blockedID)
    exists, err := s.cache.Exists(ctx, key).Result()
    if err == nil && exists > 0 {
        return true
    }

    // Si no está en cache, chequear DB
    blocked, _ := s.repo.IsBlocked(ctx, blockerID, blockedID)
    if blocked {
        s.cache.Set(ctx, key, "1", 1*time.Hour)
    }
    return blocked
}

// En el delivery service — filtrar antes de entregar
func (d *DeliveryService) DeliverMessage(ctx context.Context, msg *Message) error {
    for _, recipientID := range msg.Recipients {
        // ¿El receptor bloqueó al emisor?
        if d.blockService.IsBlocked(ctx, recipientID, msg.SenderID) {
            // NO entregar. El mensaje se quedó en la DB pero
            // el receptor no lo ve por WebSocket.
            // El sender sigue viendo un solo tick (SENT, nunca DELIVERED)
            continue
        }

        // Entregar normalmente
        d.hub.SendToUser(recipientID, msg)
        d.repo.MarkAsDelivered(ctx, msg.ID, recipientID)
    }
    return nil
}

// Filtrar read receipts también
func (d *DeliveryService) DeliverReadReceipt(ctx context.Context, receipt *ReadReceipt) error {
    // ¿El que leyó bloqueó al autor del mensaje?
    if d.blockService.IsBlocked(ctx, receipt.ReaderID, receipt.MessageAuthorID) {
        // El reader leyó el mensaje, se guarda en DB, pero
        // el autor NUNCA recibe la notificación de lectura
        return nil
    }

    // ¿El autor bloqueó al reader? También suprimimos
    if d.blockService.IsBlocked(ctx, receipt.MessageAuthorID, receipt.ReaderID) {
        return nil
    }

    return d.hub.SendToUser(receipt.MessageAuthorID, receipt)
}
```

</details>

---

## Problema 19: Retención de datos y GDPR

Si tu app tiene usuarios en Europa (o querés cumplir con buenas prácticas de privacidad), tenés que pensar en la retención de datos. El GDPR dice que un usuario puede pedir que **borres todos sus datos**. ¿Qué hacés con sus mensajes? ¿Los borrás de las conversaciones de todos?

Además, guardar mensajes para siempre es caro. ¿Querés pagar storage por mensajes de hace 5 años que nadie va a volver a leer?

**La solución: Soft delete + política de retención**

El borrado de datos tiene dos niveles:

1. **Soft delete por usuario:** Cuando un usuario pide borrar su cuenta, hacés un soft delete. Sus mensajes quedan en la DB pero se marcan como "contenido eliminado" (como cuando borrás un mensaje en WhatsApp y aparece "Este mensaje fue eliminado"). No borrás el registro porque sino rompés la secuencia de mensajes del otro usuario.

2. **Política de retención automática:** Los mensajes más viejos de X meses se purgan automáticamente. Usás un batch job que corre de noche y elimina mensajes en lotes pequeños para no impactar la performance de la DB.

3. **Exportación de datos (GDPR "right to portability"):** El usuario puede pedir una copia de todos sus datos. Generás un JSON/ZIP con sus mensajes, perfil, etc., y se lo mandás.

<details>
<summary>Cómo implementarlo</summary>

**Go — GDPR deletion service:**

```go
type GDPRService struct {
    userRepo    UserRepository
    messageRepo MessageRepository
    mediaStore  ObjectStorage
    exportStore ObjectStorage
}

// Derecho al olvido: borrar datos del usuario
func (s *GDPRService) DeleteUserData(ctx context.Context, userID string) error {
    // 1. Soft delete: reemplazar contenido de mensajes
    err := s.messageRepo.AnonymizeUserMessages(ctx, userID)
    // UPDATE messages SET content = '[mensaje eliminado]',
    //   sender_name = 'Usuario eliminado'
    //   WHERE sender_id = $1

    // 2. Borrar media del storage
    mediaIDs, _ := s.messageRepo.GetUserMediaIDs(ctx, userID)
    for _, id := range mediaIDs {
        s.mediaStore.Delete(ctx, id)
    }

    // 3. Borrar perfil y datos personales
    s.userRepo.DeleteProfile(ctx, userID)

    // 4. Borrar tokens, sesiones, etc.
    s.userRepo.DeleteSessions(ctx, userID)

    // 5. Registrar que se procesó la solicitud (para auditoría)
    s.userRepo.LogDeletionRequest(ctx, userID, time.Now())

    return err
}

// Exportación de datos (right to portability)
func (s *GDPRService) ExportUserData(ctx context.Context, userID string) (string, error) {
    export := UserDataExport{
        Profile:       s.userRepo.GetProfile(ctx, userID),
        Conversations: s.messageRepo.GetAllUserConversations(ctx, userID),
        Media:         s.messageRepo.GetUserMediaList(ctx, userID),
        ExportedAt:    time.Now(),
    }

    // Generar archivo JSON
    data, _ := json.MarshalIndent(export, "", "  ")

    // Subir a storage temporal (expira en 48h)
    key := fmt.Sprintf("exports/%s/%s.json", userID, time.Now().Format("2006-01-02"))
    url, _ := s.exportStore.PutWithExpiry(ctx, key, data, 48*time.Hour)

    return url, nil
}

// Batch job de retención: borrar mensajes viejos
func (s *GDPRService) PurgeOldMessages(ctx context.Context, retentionDays int) error {
    cutoff := time.Now().AddDate(0, 0, -retentionDays)
    batchSize := 1000

    for {
        // Borrar en lotes para no lockear la tabla
        deleted, err := s.messageRepo.DeleteBatch(ctx, cutoff, batchSize)
        // DELETE FROM messages WHERE created_at < $1 LIMIT $2
        if err != nil || deleted == 0 {
            break
        }
        // Pausa entre lotes para no saturar la DB
        time.Sleep(100 * time.Millisecond)
    }

    return nil
}
```

**Cron job para la retención:**

```go
// En el main o en un servicio de tareas programadas
func setupRetentionJob(gdpr *GDPRService) {
    // Correr todos los días a las 3 AM
    c := cron.New()
    c.AddFunc("0 3 * * *", func() {
        ctx := context.Background()
        // Política: borrar mensajes de más de 365 días
        if err := gdpr.PurgeOldMessages(ctx, 365); err != nil {
            log.Printf("Error en purga de retención: %v", err)
        }
    })
    c.Start()
}
```

</details>

---

### Problema 20: Respuestas a mensajes (replies)

Esto es algo que usás todo el tiempo sin pensarlo: deslizás un mensaje y respondés. Parece simple, pero hay decisiones de diseño interesantes atrás.

Cuando respondés a un mensaje, la app muestra una "cita" arriba del tuyo con el nombre del autor original y un fragmento del texto. Para implementar esto necesitás dos cosas:

1. **Guardar la referencia:** El mensaje nuevo tiene un campo `ReplyToID` que apunta al mensaje original.
2. **Devolver la info de la cita:** Cuando el servidor responde con el mensaje creado, incluye un `reply_info` con el nombre del autor y un snippet del texto original. ¿Por qué no dejás que el frontend lo busque solo? Porque el mensaje original podría estar fuera de la página actual (imaginate que respondés a algo de hace 500 mensajes), y obligar al frontend a hacer otra request es ineficiente.

```mermaid
sequenceDiagram
    participant A as Pedro
    participant S as Server
    participant B as Juan

    Note over A: Pedro desliza mensaje #42 de Juan
    A->>S: POST /conversations/{id}/messages<br/>{ content: "Totalmente!", reply_to_id: "msg-42" }
    S->>S: Buscar mensaje #42, armar reply_info
    S-->>A: 201 { id: "msg-99", reply_info: { author: "Juan", snippet: "Vamos al asado?" } }
    S->>B: WebSocket: nuevo mensaje con reply_info
    Note over B: Juan ve el mensaje de Pedro con la cita
```

Lo lindo de este diseño es que es **solo un campo más** en la entidad. No necesitás tablas nuevas ni lógica compleja. El `reply_info` se arma al vuelo cuando servís el mensaje.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Go — Entidad actualizada:**

```go
type Message struct {
    ID             string
    ConversationID string
    SenderID       string
    Content        string
    SeqID          int64
    CreatedAt      time.Time
    ReplyToID      *string // nil si no es respuesta
}

type ReplyInfo struct {
    MessageID    string `json:"message_id"`
    AuthorName   string `json:"author_name"`
    Snippet      string `json:"snippet"` // primeros 100 chars
}

type MessageResponse struct {
    ID        string     `json:"id"`
    Content   string     `json:"content"`
    SenderID  string     `json:"sender_id"`
    SeqID     int64      `json:"seq_id"`
    CreatedAt time.Time  `json:"created_at"`
    ReplyInfo *ReplyInfo `json:"reply_info,omitempty"`
}
```

**Go — Handler para enviar con respuesta:**

```go
func (h *Handler) SendMessage(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Content   string  `json:"content"`
        ReplyToID *string `json:"reply_to_id,omitempty"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    convoID := chi.URLParam(r, "conversationID")
    userID := r.Header.Get("X-User-ID")

    msg, err := h.service.SendMessage(convoID, userID, req.Content, req.ReplyToID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Armar reply_info si es una respuesta
    resp := toMessageResponse(msg)
    if msg.ReplyToID != nil {
        original, err := h.service.GetMessage(*msg.ReplyToID)
        if err == nil {
            author, _ := h.service.GetUser(original.SenderID)
            snippet := original.Content
            if len(snippet) > 100 {
                snippet = snippet[:100] + "..."
            }
            resp.ReplyInfo = &ReplyInfo{
                MessageID:  original.ID,
                AuthorName: author.Name,
                Snippet:    snippet,
            }
        }
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(resp)
}
```

**JS — Barra de respuesta en el frontend:**

```js
// Estado reactivo para la respuesta
let replyingTo = $state(null);

function startReply(message) {
    replyingTo = {
        id: message.id,
        author: message.sender_name,
        snippet: message.content.slice(0, 80)
    };
}

function cancelReply() {
    replyingTo = null;
}

async function sendMessage(content) {
    const body = { content };
    if (replyingTo) {
        body.reply_to_id = replyingTo.id;
    }

    const res = await fetch(`/conversations/${conversationId}/messages`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-User-ID': userId },
        body: JSON.stringify(body)
    });

    replyingTo = null; // Limpiar después de enviar
    return res.json();
}
```

</details>

---

### Problema 21: Reacciones con emojis

Las reacciones son esos emojis chiquitos que aparecen abajo del mensaje. Parece trivial, pero tiene una complicación: **concurrencia**. Dos personas pueden reaccionar al mismo mensaje al mismo tiempo.

El modelo es simple: cada mensaje tiene un mapa de `emoji -> lista de userIDs`. Si Pedro pone un pulgar arriba, se agrega su ID a la lista de ese emoji. Si vuelve a tocar el mismo emoji, se saca (toggle).

```mermaid
sequenceDiagram
    participant A as Pedro
    participant S as Server
    participant B as Juan

    A->>S: POST /messages/msg-42/reactions { emoji: "thumbsup" }
    S->>S: Toggle: Pedro no tenía esa reacción → agregar
    S-->>A: 200 { reactions: { "thumbsup": ["pedro-id"] } }
    S->>B: WebSocket: reaction_update msg-42

    B->>S: POST /messages/msg-42/reactions { emoji: "thumbsup" }
    S->>S: Toggle: Juan no tenía esa reacción → agregar
    S-->>B: 200 { reactions: { "thumbsup": ["pedro-id", "juan-id"] } }
    S->>A: WebSocket: reaction_update msg-42
```

El desafío real es que si dos personas reaccionan al mismo tiempo, no querés que una pise a la otra. Si usás una base de datos, esto se resuelve con operaciones atómicas (no leés-modificás-escribís, sino que hacés un INSERT o DELETE directamente). Si usás memoria, necesitás un mutex.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Go — Modelo y lógica de toggle:**

```go
// En el mensaje, las reacciones son un mapa
type Message struct {
    // ... otros campos
    Reactions map[string][]string // emoji → []userID
}

// Toggle: si ya reaccionó, sacar; si no, agregar
func (s *ChatService) ToggleReaction(messageID, userID, emoji string) (map[string][]string, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    msg, err := s.messageRepo.Get(messageID)
    if err != nil {
        return nil, err
    }

    if msg.Reactions == nil {
        msg.Reactions = make(map[string][]string)
    }

    users := msg.Reactions[emoji]
    idx := slices.Index(users, userID)

    if idx >= 0 {
        // Ya reaccionó → sacar
        msg.Reactions[emoji] = slices.Delete(users, idx, idx+1)
        if len(msg.Reactions[emoji]) == 0 {
            delete(msg.Reactions, emoji)
        }
    } else {
        // No reaccionó → agregar
        msg.Reactions[emoji] = append(users, userID)
    }

    s.messageRepo.Save(msg)
    return msg.Reactions, nil
}
```

**Go — Handler REST:**

```go
func (h *Handler) ToggleReaction(w http.ResponseWriter, r *http.Request) {
    messageID := chi.URLParam(r, "messageID")
    userID := r.Header.Get("X-User-ID")

    var req struct {
        Emoji string `json:"emoji"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    reactions, err := h.service.ToggleReaction(messageID, userID, req.Emoji)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Notificar a todos los participantes de la conversación
    h.notifier.NotifyConversation(messageID, map[string]any{
        "type":       "reaction_update",
        "message_id": messageID,
        "reactions":  reactions,
    })

    json.NewEncoder(w).Encode(map[string]any{"reactions": reactions})
}
```

**JS — Emoji picker en el frontend:**

```js
const commonEmojis = ['thumbsup', 'heart', 'laugh', 'wow', 'sad', 'fire'];

async function toggleReaction(messageId, emoji) {
    const res = await fetch(`/messages/${messageId}/reactions`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-User-ID': userId },
        body: JSON.stringify({ emoji })
    });
    const data = await res.json();
    // Actualizar las reacciones del mensaje localmente
    updateMessageReactions(messageId, data.reactions);
}

function hasMyReaction(reactions, emoji) {
    return reactions[emoji]?.includes(userId) ?? false;
}
```

</details>

---

### Problema 22: Reenviar mensajes a otra conversación

Cuando reenviás un mensaje, estás creando un **mensaje nuevo**. No es una referencia al original, es una copia. ¿Por qué? Porque si el autor original borra su mensaje, el tuyo no debería desaparecer. Además, mantener referencias entre conversaciones crea un quilombo de permisos (¿qué pasa si el reenviado no tiene acceso a la conversación original?).

El approach simple: el mensaje reenviado tiene el mismo texto, un flag `Forwarded = true`, y listo. No llevamos info del sender original. Es lo que hacen la mayoría de las apps.

```mermaid
sequenceDiagram
    participant A as Pedro
    participant S as Server
    participant DB as Base de datos

    Note over A: Pedro ve mensaje "Nos juntamos a las 8"<br/>en conversación con Juan
    A->>S: POST /messages/msg-42/forward<br/>{ to_conversation_id: "conv-grupo" }
    S->>DB: Leer mensaje original #42
    DB-->>S: { content: "Nos juntamos a las 8" }
    S->>S: Crear NUEVO mensaje en conv-grupo<br/>sender=Pedro, forwarded=true
    S->>DB: Guardar nuevo mensaje #msg-99
    S-->>A: 201 { id: "msg-99", forwarded: true }
    Note over S: Notificar a los participantes de conv-grupo
```

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Go — Service:**

```go
func (s *ChatService) ForwardMessage(originalMsgID, senderID, toConversationID string) (*Message, error) {
    // 1. Buscar el mensaje original
    original, err := s.messageRepo.Get(originalMsgID)
    if err != nil {
        return nil, fmt.Errorf("mensaje no encontrado: %w", err)
    }

    // 2. Verificar que el sender tiene acceso a la conversación destino
    if !s.conversationRepo.IsMember(toConversationID, senderID) {
        return nil, errors.New("no sos miembro de esa conversación")
    }

    // 3. Crear mensaje nuevo con el contenido del original
    newMsg := &Message{
        ID:             uuid.NewString(),
        ConversationID: toConversationID,
        SenderID:       senderID,
        Content:        original.Content,
        Forwarded:      true,
        CreatedAt:      time.Now(),
    }

    if err := s.messageRepo.Save(newMsg); err != nil {
        return nil, err
    }

    s.notifier.NotifyConversation(toConversationID, newMsg)
    return newMsg, nil
}
```

**Go — Handler:**

```go
func (h *Handler) ForwardMessage(w http.ResponseWriter, r *http.Request) {
    messageID := chi.URLParam(r, "messageID")
    userID := r.Header.Get("X-User-ID")

    var req struct {
        ToConversationID string `json:"to_conversation_id"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    msg, err := h.service.ForwardMessage(messageID, userID, req.ToConversationID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(msg)
}
```

**JS — Frontend:**

```js
async function forwardMessage(messageId, targetConversationId) {
    const res = await fetch(`/messages/${messageId}/forward`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-User-ID': userId },
        body: JSON.stringify({ to_conversation_id: targetConversationId })
    });
    return res.json();
}
```

</details>

---

### Problema 23: Fijar mensajes (pinning)

En cualquier grupo (o incluso en un chat 1 a 1) hay mensajes importantes que querés tener a mano: una dirección, un link, una decisión. Fijar un mensaje lo saca del flujo temporal y lo pone en una lista accesible.

El modelo es simple: un flag `Pinned` en el mensaje, y un endpoint para listar los mensajes fijados de una conversación. Cuando alguien fija o desfija, se notifica en tiempo real para que todos vean el cambio.

Un detalle: conviene limitar la cantidad de mensajes fijados por conversación (WhatsApp permite 3, Telegram más). Si no ponés límite, la lista de fijados se convierte en otro chat desordenado.

```mermaid
sequenceDiagram
    participant A as Pedro
    participant S as Server
    participant B as Juan

    A->>S: POST /messages/msg-42/pin
    S->>S: Verificar límite (máx 5 pinned)
    S->>S: Marcar msg-42 como pinned
    S-->>A: 200 OK
    S->>B: WebSocket: { type: "pin_update", message_id: "msg-42", pinned: true }
    Note over B: Juan ve "Pedro fijó un mensaje"

    Note over A: Más tarde...
    A->>S: DELETE /messages/msg-42/pin
    S-->>A: 200 OK
    S->>B: WebSocket: { type: "pin_update", message_id: "msg-42", pinned: false }
```

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Go — Service:**

```go
const MaxPinnedPerConversation = 5

func (s *ChatService) PinMessage(messageID, userID string) error {
    msg, err := s.messageRepo.Get(messageID)
    if err != nil {
        return err
    }

    // Verificar que el usuario es miembro de la conversación
    if !s.conversationRepo.IsMember(msg.ConversationID, userID) {
        return errors.New("no sos miembro de esta conversación")
    }

    // Verificar límite
    pinned, _ := s.messageRepo.GetPinned(msg.ConversationID)
    if len(pinned) >= MaxPinnedPerConversation {
        return fmt.Errorf("ya hay %d mensajes fijados, desfijá uno primero", MaxPinnedPerConversation)
    }

    msg.Pinned = true
    msg.PinnedBy = userID
    msg.PinnedAt = time.Now()

    if err := s.messageRepo.Save(msg); err != nil {
        return err
    }

    s.notifier.NotifyConversation(msg.ConversationID, map[string]any{
        "type":       "pin_update",
        "message_id": messageID,
        "pinned":     true,
        "pinned_by":  userID,
    })

    return nil
}

func (s *ChatService) UnpinMessage(messageID, userID string) error {
    msg, err := s.messageRepo.Get(messageID)
    if err != nil {
        return err
    }

    msg.Pinned = false
    msg.PinnedBy = ""
    s.messageRepo.Save(msg)

    s.notifier.NotifyConversation(msg.ConversationID, map[string]any{
        "type":       "pin_update",
        "message_id": messageID,
        "pinned":     false,
    })

    return nil
}
```

**Go — Handler para listar fijados:**

```go
func (h *Handler) GetPinnedMessages(w http.ResponseWriter, r *http.Request) {
    convoID := chi.URLParam(r, "conversationID")

    pinned, err := h.service.GetPinnedMessages(convoID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(pinned)
}

// Rutas:
// POST   /messages/{messageID}/pin
// DELETE /messages/{messageID}/pin
// GET    /conversations/{conversationID}/pinned
```

**JS — Frontend:**

```js
async function pinMessage(messageId) {
    await fetch(`/messages/${messageId}/pin`, {
        method: 'POST',
        headers: { 'X-User-ID': userId }
    });
}

async function unpinMessage(messageId) {
    await fetch(`/messages/${messageId}/pin`, {
        method: 'DELETE',
        headers: { 'X-User-ID': userId }
    });
}

async function getPinnedMessages(conversationId) {
    const res = await fetch(`/conversations/${conversationId}/pinned`, {
        headers: { 'X-User-ID': userId }
    });
    return res.json();
}
```

</details>

---

### Problema 24: Editar mensajes con ventana de tiempo

Esto parece fácil pero tiene una trampa importante: **¿hasta cuándo podés editar?** Si dejás editar para siempre, alguien podría mandar "¿Vamos a comer?", esperar a que todos respondan que sí, y después cambiar el mensaje a "¿Me prestan $100.000?". Es un problema real de integridad de la conversación.

La solución estándar es una **ventana de tiempo**: podés editar dentro de los primeros 10 o 15 minutos. Después, el mensaje queda tal cual. Además, siempre se muestra un label "Editado" para que quede claro que fue modificado.

Las validaciones del servidor son:

1. **Solo el autor puede editar** — no querés que otro toque tu mensaje.
2. **El mensaje no tiene que estar borrado** — no podés editar algo que ya eliminaste.
3. **Dentro de la ventana de tiempo** — si pasaron más de 10 minutos, chau.

```mermaid
sequenceDiagram
    participant A as Pedro
    participant S as Server
    participant B as Juan

    Note over A: Pedro mandó "Hola munod" hace 2 min
    A->>S: PUT /messages/msg-42 { content: "Hola mundo" }
    S->>S: Validar: ¿es el autor? ✓<br/>¿Está borrado? No ✓<br/>¿Dentro de 10 min? ✓ (pasaron 2 min)
    S->>S: Actualizar content, edited=true, edited_at=now
    S-->>A: 200 OK
    S->>B: WebSocket: { type: "message_edited", id: "msg-42", content: "Hola mundo", edited: true }
    Note over B: Juan ve "Hola mundo" con label "Editado"
```

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Go — Lógica de validación:**

```go
const EditWindowDuration = 10 * time.Minute

func (s *ChatService) EditMessage(messageID, userID, newContent string) (*Message, error) {
    msg, err := s.messageRepo.Get(messageID)
    if err != nil {
        return nil, fmt.Errorf("mensaje no encontrado: %w", err)
    }

    // Validación 1: solo el autor puede editar
    if msg.SenderID != userID {
        return nil, errors.New("solo podés editar tus propios mensajes")
    }

    // Validación 2: no se puede editar un mensaje borrado
    if msg.Deleted {
        return nil, errors.New("no se puede editar un mensaje eliminado")
    }

    // Validación 3: ventana de tiempo
    elapsed := time.Since(msg.CreatedAt)
    if elapsed > EditWindowDuration {
        return nil, fmt.Errorf("ya pasaron %d minutos, el límite para editar es %d minutos",
            int(elapsed.Minutes()), int(EditWindowDuration.Minutes()))
    }

    // Todo OK, actualizar
    msg.Content = newContent
    msg.Edited = true
    msg.EditedAt = time.Now()

    if err := s.messageRepo.Save(msg); err != nil {
        return nil, err
    }

    // Notificar a los participantes
    s.notifier.NotifyConversation(msg.ConversationID, map[string]any{
        "type":      "message_edited",
        "id":        messageID,
        "content":   newContent,
        "edited":    true,
        "edited_at": msg.EditedAt,
    })

    return msg, nil
}
```

**Go — Handler:**

```go
func (h *Handler) EditMessage(w http.ResponseWriter, r *http.Request) {
    messageID := chi.URLParam(r, "messageID")
    userID := r.Header.Get("X-User-ID")

    var req struct {
        Content string `json:"content"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    if strings.TrimSpace(req.Content) == "" {
        http.Error(w, "el contenido no puede estar vacío", http.StatusBadRequest)
        return
    }

    msg, err := h.service.EditMessage(messageID, userID, req.Content)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    json.NewEncoder(w).Encode(msg)
}

// Ruta: PUT /messages/{messageID}
```

**JS — Modo edición en el frontend:**

```js
let editingMessageId = $state(null);
let editContent = $state('');

function startEdit(message) {
    // Solo si es mi mensaje y dentro de la ventana
    const elapsed = Date.now() - new Date(message.created_at).getTime();
    const tenMinutes = 10 * 60 * 1000;

    if (message.sender_id !== userId) return;
    if (elapsed > tenMinutes) {
        alert('Ya pasó el tiempo para editar este mensaje');
        return;
    }

    editingMessageId = message.id;
    editContent = message.content;
}

async function submitEdit() {
    await fetch(`/messages/${editingMessageId}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json', 'X-User-ID': userId },
        body: JSON.stringify({ content: editContent })
    });
    editingMessageId = null;
    editContent = '';
}

function cancelEdit() {
    editingMessageId = null;
    editContent = '';
}
```

</details>

---

### Problema 25: Conversaciones grupales

Hasta ahora todo fue pensado para chats 1 a 1, pero los grupos cambian varias cosas. El modelo de secuencia y cursores **sigue siendo el mismo** (eso está bueno), pero la interpretación de "leído" y "entregado" se complica.

En un chat 1 a 1: un mensaje está "leído" si la otra persona lo vio. Simple. En un grupo de 20 personas: ¿está "leído" cuando lo vio una persona? ¿Todas? ¿La mayoría?

La respuesta más común (la que usa WhatsApp): **se muestra el estado del miembro que menos avanzó**. Si mandaste un mensaje en un grupo de 5 y lo leyeron 4, el mensaje sigue en "entregado" hasta que el quinto lo lea. Los doble tick azul aparecen recién cuando TODOS leyeron.

```mermaid
graph TD
    A[Pedro manda mensaje #50 al grupo] --> B{¿Todos recibieron?}
    B -->|No| C["✓ sent"]
    B -->|Sí, todos los devices lo recibieron| D{¿Todos leyeron?}
    D -->|No, falta Juan| E["✓✓ delivered"]
    D -->|Sí, todos| F["✓✓ azul read"]
```

Los cursores funcionan igual: cada miembro tiene su cursor en la conversación. Para saber el estado de un mensaje, comparás contra **todos** los cursores.

Otro tema: **el unread count tiene que excluir tus propios mensajes**. Si mandaste 3 mensajes seguidos al grupo, no querés que te aparezcan 3 no leídos.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**Go — Entidad de grupo:**

```go
type Conversation struct {
    ID        string
    Name      string   // solo para grupos
    Members   []string // lista de userIDs
    IsGroup   bool
    CreatedAt time.Time
    CreatedBy string   // quien creó el grupo
}

func (s *ChatService) CreateGroup(name string, creatorID string, memberIDs []string) (*Conversation, error) {
    // Asegurarse de que el creador está en la lista
    allMembers := append(memberIDs, creatorID)
    allMembers = slices.Compact(slices.Sorted(slices.Values(allMembers)))

    group := &Conversation{
        ID:        uuid.NewString(),
        Name:      name,
        Members:   allMembers,
        IsGroup:   true,
        CreatedAt: time.Now(),
        CreatedBy: creatorID,
    }

    return group, s.conversationRepo.Save(group)
}
```

**Go — Estado derivado considerando todos los miembros:**

```go
func (s *ChatService) DeriveGroupMessageStatus(msg *Message, convoMembers []string) string {
    // Excluir al sender — no cuenta su propio cursor
    otherMembers := []string{}
    for _, m := range convoMembers {
        if m != msg.SenderID {
            otherMembers = append(otherMembers, m)
        }
    }

    allRead := true
    allDelivered := true

    for _, memberID := range otherMembers {
        cursor, err := s.cursorRepo.Get(msg.ConversationID, memberID)
        if err != nil || cursor.LastReadSeq < msg.SeqID {
            allRead = false
        }

        deliveryCursor, err := s.cursorRepo.GetDelivery(msg.ConversationID, memberID)
        if err != nil || deliveryCursor.LastDeliveredSeq < msg.SeqID {
            allDelivered = false
        }
    }

    if allRead {
        return "read"
    }
    if allDelivered {
        return "delivered"
    }
    return "sent"
}
```

**Go — Unread count excluyendo mensajes propios:**

```go
func (s *ChatService) GetUnreadCount(conversationID, userID string) (int, error) {
    cursor, _ := s.cursorRepo.Get(conversationID, userID)
    lastRead := int64(0)
    if cursor != nil {
        lastRead = cursor.LastReadSeq
    }

    // Contar mensajes con seq > lastRead, EXCLUYENDO los del propio usuario
    count, err := s.messageRepo.CountAfterSeq(conversationID, lastRead, userID)
    // SQL: SELECT COUNT(*) FROM messages
    //   WHERE conversation_id = $1 AND seq_id > $2 AND sender_id != $3
    return count, err
}
```

**Go — Endpoint para crear grupo:**

```go
func (h *Handler) CreateGroup(w http.ResponseWriter, r *http.Request) {
    userID := r.Header.Get("X-User-ID")

    var req struct {
        Name    string   `json:"name"`
        Members []string `json:"members"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    group, err := h.service.CreateGroup(req.Name, userID, req.Members)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(group)
}

// Ruta: POST /groups
```

**JS — Read receipt avatars para grupo (múltiples):**

```js
// En un grupo, mostrás el avatar de cada persona que leyó hasta ese mensaje
function getReadByAvatars(message, cursors, members) {
    return members
        .filter(m => m.id !== message.sender_id) // excluir al autor
        .filter(m => {
            const cursor = cursors[m.id];
            return cursor && cursor.last_read_seq >= message.seq_id;
        })
        .map(m => ({ id: m.id, name: m.name, avatar: m.avatar }));
}
```

</details>

---

### Problema 26: Agrupación visual de mensajes consecutivos

Este no es un problema de backend, es 100% frontend. Pero hace una diferencia visual enorme.

Cuando la misma persona manda 5 mensajes seguidos, mostrar nombre y avatar en cada uno es redundante y queda feo. La solución es **agrupar visualmente**: solo mostrás el nombre y avatar en el primer mensaje de una ráfaga del mismo sender. Los siguientes se muestran pegados, sin nombre ni avatar, solo la burbuja de texto.

¿Cómo funciona? Al renderizar la lista, comparás el `sender_id` de cada mensaje con el del mensaje anterior. Si es el mismo, es parte del grupo. Si es diferente, empieza un grupo nuevo.

```mermaid
graph LR
    subgraph "Sin agrupar (feo)"
        A1["Juan: Hola"]
        A2["Juan: Cómo andás?"]
        A3["Juan: Viste el partido?"]
        A4["María: Sí! Tremendo"]
    end

    subgraph "Agrupado (lindo)"
        B1["Juan: Hola<br/>Cómo andás?<br/>Viste el partido?"]
        B2["María: Sí! Tremendo"]
    end
```

También conviene cortar el grupo si pasa mucho tiempo entre mensajes (por ejemplo, más de 5 minutos). Si Juan mandó algo a las 10:00 y otra cosa a las 15:00, aunque sea el mismo sender tiene sentido mostrar el avatar de nuevo porque es un "bloque" nuevo de conversación.

<details>
<summary><strong>Cómo implementarlo</strong></summary>

**JS — Lógica de agrupación en el componente:**

```js
// Determinar si un mensaje es el "primero" de su grupo
function isFirstInGroup(messages, index) {
    if (index === 0) return true;

    const current = messages[index];
    const previous = messages[index - 1];

    // Diferente sender → nuevo grupo
    if (current.sender_id !== previous.sender_id) return true;

    // Mismo sender pero pasaron más de 5 minutos → nuevo grupo
    const timeDiff = new Date(current.created_at) - new Date(previous.created_at);
    const fiveMinutes = 5 * 60 * 1000;
    if (timeDiff > fiveMinutes) return true;

    return false;
}

// Similar: ¿es el último de su grupo?
function isLastInGroup(messages, index) {
    if (index === messages.length - 1) return true;

    const current = messages[index];
    const next = messages[index + 1];

    if (current.sender_id !== next.sender_id) return true;

    const timeDiff = new Date(next.created_at) - new Date(current.created_at);
    if (timeDiff > 5 * 60 * 1000) return true;

    return false;
}
```

**Svelte — Componente MessageBubble con agrupación:**

```svelte
<!-- ChatArea.svelte -->
{#each messages as message, i}
    <MessageBubble
        {message}
        showAvatar={isFirstInGroup(messages, i)}
        showName={isFirstInGroup(messages, i)}
        isLastInGroup={isLastInGroup(messages, i)}
        isFirstInGroup={isFirstInGroup(messages, i)}
    />
{/each}
```

```svelte
<!-- MessageBubble.svelte -->
<div class="message" class:grouped={!showAvatar}>
    {#if showAvatar}
        <img src={message.sender_avatar} alt="" class="avatar" />
    {:else}
        <div class="avatar-spacer"></div>
    {/if}

    <div class="bubble" class:first={isFirstInGroup} class:last={isLastInGroup}>
        {#if showName}
            <span class="sender-name">{message.sender_name}</span>
        {/if}
        <p>{message.content}</p>
    </div>
</div>

<style>
    .message { display: flex; gap: 8px; margin-bottom: 2px; }
    .message.grouped { margin-bottom: 1px; }

    .avatar { width: 32px; height: 32px; border-radius: 50%; }
    .avatar-spacer { width: 32px; } /* mismo ancho, sin imagen */

    .bubble { padding: 8px 12px; border-radius: 12px; background: #e3f2fd; }
    .bubble.first { border-top-left-radius: 12px; }
    .bubble.last { border-bottom-left-radius: 12px; margin-bottom: 8px; }

    .sender-name { font-size: 0.75rem; font-weight: 600; color: #1976d2; }
</style>
```

La diferencia visual es enorme con muy poco código. Y lo mejor: no necesitás tocar nada del backend.

</details>

---