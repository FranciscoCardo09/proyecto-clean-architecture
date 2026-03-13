# Visibilidad y Confirmación de Lectura

## Objetivo

Definir el criterio funcional para considerar un mensaje como leído con base en contexto real de uso, no solo en actividad técnica del cliente.

## Problema que resuelve

Los falsos positivos de lectura erosionan confianza: un mensaje puede marcarse como leído aunque la persona no lo haya visto en condiciones reales.

## Diseño funcional

La lectura confirmada exige simultaneidad de condiciones:
- El contenido estuvo visible.
- El usuario estaba en la conversación correcta.
- La aplicación estaba en contexto activo.

La confirmación se emite como acto deliberado de convergencia, no como efecto colateral de renderizado.

Reglas cerradas de visibilidad:

- Un mensaje parcialmente visible (por ejemplo, solo una línea) no se considera leído.
- Si la app está en segundo plano, no se envían confirmaciones de lectura.
- Si el usuario está scrolleado hacia arriba, los mensajes nuevos fuera de viewport no se marcan como leídos.

## Invariantes del diseño

- No hay confirmación de lectura en segundo plano.
- Un mensaje no se confirma como leído por mera descarga técnica.
- El estado de no leídos se actualiza tras confirmación válida.
- No se fuerza auto-scroll al llegar mensajes nuevos cuando el usuario está leyendo historial.

## Qué aporta

- Mayor credibilidad en indicadores de lectura.
- Menor conflicto entre participantes.
- Métricas de lectura más útiles para operación.

## Qué no resuelve

- No elimina diferencias de interpretación humana.
- No reemplaza acuerdos de privacidad entre participantes.
- No garantiza exactitud absoluta en dispositivos heterogéneos.

## Riesgos principales

1. Confirmación prematura por cambios rápidos de foco.
2. Confirmación omitida en contextos de transición.
3. Divergencia entre estado local y estado de servidor.

## Mitigaciones funcionales

- Reglas conservadoras para validar lectura.
- Reconciliación de estado al recuperar foco activo.
- Actualización de pendientes basada en confirmación efectiva.

## Criterio de éxito

La confirmación de lectura coincide con la percepción real del usuario y se mantiene estable entre clientes.
