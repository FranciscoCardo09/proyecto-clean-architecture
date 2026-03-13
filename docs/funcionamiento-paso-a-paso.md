# Funcionamiento del sistema — paso a paso

## Explicación corta

El sistema combina API REST y canal en tiempo real para mensajería confiable. El núcleo funcional se apoya en secuencias por conversación, cursores monotónicos y lectura progresiva para sostener volumen sin degradar UX.

## Flujo general

1. **Registro e identificación**
   - La persona usuaria obtiene identidad operativa.
   - En producción, la autenticación debe ser robusta y validada en backend.

2. **Apertura de conversaciones**
   - Se crea o reutiliza conversación según participantes.
   - Solo participantes autorizados pueden acceder al historial.

3. **Envío de mensajes**
   - El cliente envía mensaje.
   - El backend persiste, asigna `seq_id` por conversación y confirma.

4. **Sincronización por canal tiempo real**
   - Se distribuyen mensajes nuevos y cambios de estado.
   - Todos los eventos se validan por identidad, esquema y autorización.

5. **Delivery ACK**
   - El receptor confirma recepción en dispositivo.
   - El backend avanza `last_delivered_seq` y notifica al emisor.

6. **Read ACK**
   - Se envía cuando hay visibilidad real en conversación activa y app en primer plano.
   - El backend avanza `last_read_seq` sin retrocesos.

7. **Cursores y estado derivado**
   - El estado visible se calcula comparando `seq_id` con cursores.
   - No se persiste estado redundante por mensaje.

8. **Carga progresiva del historial**
   - El historial se carga de forma paginada/incremental (`after_seq`, `limit`).
   - Se evita traer todo de una vez para no romper memoria, red y tiempos de respuesta.
   - El high-water mark permite avanzar lectura por tramos.

9. **Reconexión**
   - Se aplica backoff exponencial con jitter.
   - Se sincroniza backlog de forma incremental antes de normalizar estado.

10. **Errores y riesgos principales**
    - Inputs, secuencias y referencias inválidas deben rechazarse.
    - Intentos de acceso a conversaciones ajenas deben bloquearse.
    - Eventos duplicados o fuera de orden deben ser idempotentes.
    - Se requiere rate limiting para evitar abuso y saturación.

## Interacción entre REST, tiempo real, cursores y ACKs

- **REST**: creación/listado, lecturas paginadas, cursores, operaciones administrativas.
- **Tiempo real**: distribución de eventos y ACKs de baja latencia.
- **Cursores**: contrato de consistencia para entrega y lectura.
- **ACKs**: confirmaciones incrementales, monotónicas e idempotentes.
