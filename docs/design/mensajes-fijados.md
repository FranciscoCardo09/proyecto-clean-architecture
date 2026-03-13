# Mensajes Fijados

## Objetivo

Proveer una capa de priorización de contenido dentro de la conversación para acceso rápido a información de referencia.

## Problema que resuelve

La información crítica se degrada en visibilidad dentro de historiales largos, obligando a búsquedas repetitivas y aumentando costo operativo.

## Diseño funcional

El fijado crea una vista de priorización sobre mensajes existentes sin alterar su ubicación original.

- El contenido fijado conserva relación con su contexto conversacional.
- La lista de fijados refleja el estado vigente de priorización.
- El acceso al mensaje original debe ser directo desde la vista de fijados.

## Invariantes del diseño

- Fijar no altera orden temporal ni estados del mensaje.
- La priorización es reversible y auditable.
- El acceso a fijados respeta permisos de conversación.

## Qué aporta

- Reducción del tiempo de búsqueda de acuerdos clave.
- Mayor continuidad operativa en conversaciones extensas.
- Mejor preservación de referencias críticas.

## Qué no resuelve

- No garantiza vigencia del contenido fijado.
- No reemplaza políticas documentales formales.
- No evita abuso si no se controlan permisos y volumen.

## Riesgos principales

1. Saturación de la lista de fijados.
2. Pérdida de confianza por contenido fijado obsoleto.
3. Ambigüedad de responsabilidad sobre quién fija y por qué.

## Expiración de mensajes fijados

El fijado puede tener un tiempo de vida opcional. Al crear el pin, se elige cuánto tiempo permanece activo:

- 12 horas
- 24 horas
- 7 días
- 30 días
- Permanente (sin vencimiento) — opción por defecto

Al vencer el tiempo, el mensaje se desfija automáticamente y todos los participantes reciben una notificación WebSocket con la razón `expired`. El mensaje en sí no cambia; solo deja de aparecer en el panel de fijados.

Dado que no hay borrado destructivo de mensajes en el sistema, los mensajes fijados siempre existen en el historial. La expiración del pin solo afecta la lista de fijados, no el mensaje.

## Mitigaciones funcionales

- Límite máximo de 20 mensajes fijados por conversación (ver `docs/design/limites-y-rate-limiting.md`).
- Expiración configurable al momento de fijar para evitar acumulación de pins obsoletos.
- Exponer trazabilidad de acciones de fijado/desfijado (quién fijó, cuándo, con qué expiración).
- Notificación en tiempo real al expirar un pin automáticamente.

## Criterio de éxito

La función de fijado reduce fricción de búsqueda y aumenta foco en información de alto valor operativo.
