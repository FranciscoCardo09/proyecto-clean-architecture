# Cursor de Lectura

## Objetivo

Representar el progreso de lectura por usuario y conversación con un modelo compacto, estable y escalable.

## Problema que resuelve

El marcado individual por mensaje eleva costo de almacenamiento, complejidad de sincronización y riesgo de inconsistencia en historiales largos.

## Diseño funcional

Cada usuario mantiene un único punto de avance por conversación.
Ese punto indica el máximo alcance de lectura y permite derivar qué queda pendiente.

El modelo se basa en avance acumulativo:
- El progreso crece por máximo alcanzado.
- El progreso no retrocede por eventos tardíos.
- El progreso se asocia siempre a una conversación concreta.

## Invariantes del diseño

- El avance de lectura es monotónico.
- El alcance informado debe pertenecer al contexto conversacional correcto.
- La reapertura del chat debe reconstruir el primer punto no leído de forma determinística.

## Qué aporta

- Simplificación operativa en cálculo de no leídos.
- Escalabilidad para conversaciones extensas.
- Reanudación de lectura coherente al volver al chat.

## Qué no resuelve

- No define por sí solo cuándo un contenido fue realmente visto.
- No reemplaza reglas de visibilidad activa de la aplicación.
- No cubre políticas de privacidad de lectura.

## Riesgos principales

1. Registro de avance en conversación incorrecta.
2. Retrocesos aparentes por sincronización tardía.
3. Desfase entre lectura percibida por usuario y lectura confirmada.

## Mitigaciones funcionales

- Captura explícita del contexto conversacional al registrar avance.
- Regla de actualización por máximo alcanzado.
- Reconciliación al cambiar de conversación o tras reconexión.

## Criterio de éxito

El usuario siempre retoma donde corresponde y los contadores de pendientes convergen sin oscilaciones.
