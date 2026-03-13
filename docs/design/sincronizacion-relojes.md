# Sincronización de Relojes

## Objetivo

Garantizar coherencia temporal de conversación cuando los dispositivos presentan desfases de hora.

## Problema que resuelve

Si la plataforma depende de la hora local para ordenar conversación, distintos clientes pueden ver secuencias incompatibles y generar disputas de interpretación.

## Diseño funcional

Se separan dos dimensiones temporales:
- Hora de presentación al usuario.
- Orden lógico de conversación.

El orden de conversación se mantiene por criterio estable del sistema, independiente de desfases de reloj cliente.

Asignación funcional de tiempos:

- Tiempo de usuario: contexto visual y referencia humana de creación.
- Tiempo/orden del sistema: orden conversacional, estados, reconciliación multi-dispositivo y auditoría.

## Invariantes del diseño

- El orden conversacional debe ser único y consistente para todos.
- La hora visible no puede alterar lógica de estado.
- Ante desfase relevante, debe comunicarse advertencia funcional.

## Qué aporta

- Convergencia temporal entre clientes.
- Menor ambigüedad en historiales largos u offline.
- Mejor soporte para auditoría de secuencia.

## Qué no resuelve

- No corrige físicamente el reloj del dispositivo.
- No evita toda percepción extraña en mensajes offline.
- No reemplaza reglas de auditoría legal.

## Riesgos principales

1. Interpretación errónea por diferencia entre hora visible y orden real.
2. Falta de aviso ante desfase significativo.
3. Dudas operativas en conversaciones sensibles.

## Mitigaciones funcionales

- Comunicación explícita de desfase cuando supera umbral definido.
- Prioridad absoluta al orden lógico del sistema para renderizado de conversación.
- Trazabilidad temporal complementaria para soporte y auditoría.

## Criterio de éxito

Todos los clientes comparten el mismo orden conversacional y entienden cuándo una hora visible puede no reflejar orden real.
