# Agrupación Visual de Mensajes

## Objetivo

Optimizar legibilidad conversacional mediante reglas de compactación visual para secuencias consecutivas de un mismo emisor.

## Problema que resuelve

La repetición constante de encabezados visuales en mensajes consecutivos eleva ruido perceptivo y dificulta escaneo rápido en chats de alta densidad.

## Diseño funcional

La interfaz trata secuencias consecutivas del mismo emisor como un bloque visual continuo.

- El primer elemento del bloque conserva la señal completa de identidad.
- Los siguientes elementos priorizan continuidad y reducción de redundancia.
- Cualquier cambio de contexto relevante corta el bloque y reinicia identidad visible.

## Invariantes del diseño

- La agrupación no altera contenido, orden ni estado de mensaje.
- El criterio de agrupación debe ser determinístico para evitar oscilaciones visuales.
- La comprensión de autoría tiene prioridad sobre densidad visual.

## Qué aporta

- Mayor velocidad de lectura.
- Menor carga cognitiva en historiales extensos.
- Mejor percepción de turnos conversacionales.

## Qué no resuelve

- No corrige problemas de jerarquía semántica del contenido.
- No reemplaza divisores de contexto funcional.
- No evita inconsistencias si la fuente de datos llega desordenada.

## Riesgos principales

1. Agrupación incorrecta en fronteras de contexto.
2. Pérdida de claridad de autoría en secuencias extensas.
3. Cambios de renderizado que alteran la percepción de continuidad.

## Mitigaciones funcionales

- Definir explícitamente eventos que rompen agrupación.
- Mantener señal mínima de identidad en transiciones críticas.
- Validar consistencia visual en escenarios con inserciones dinámicas.

## Criterio de éxito

El usuario recorre conversaciones largas con menos fricción y sin perder identificación de emisor ni contexto.
