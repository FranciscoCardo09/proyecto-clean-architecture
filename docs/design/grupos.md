# Grupos

## Objetivo

Extender el modelo conversacional a múltiples participantes preservando coherencia de estados, lectura y pertenencia.

## Problema que resuelve

La conversación multiparte introduce alta concurrencia de eventos, diferencias de ritmo de lectura y cambios de membresía que pueden romper consistencia si no hay reglas explícitas.

## Diseño funcional

Un grupo se comporta como una conversación compartida con control de membresía y visibilidad por participante.

- Cada miembro mantiene su progreso de lectura de forma independiente.
- El estado de avance colectivo se interpreta sobre la base de miembros activos.
- Las modificaciones de membresía impactan inmediatamente en permisos y visibilidad.

## Invariantes del diseño

- Solo miembros activos pueden operar sobre conversación grupal.
- El estado visible no debe depender de miembros removidos.
- Los indicadores de no leído excluyen actividad propia del usuario.

## Qué aporta

- Escalabilidad funcional del chat 1:1 a escenarios colaborativos.
- Trazabilidad de avance por participante.
- Mejor coordinación en equipos con actividad simultánea.

## Qué no resuelve

- No define por sí solo gobernanza avanzada de roles.
- No evita saturación visual en grupos masivos.
- No sustituye políticas de moderación.

## Riesgos principales

1. Interpretación ambigua de estado colectivo.
2. Desalineación de permisos tras altas y bajas.
3. Sobrecarga visual de señales de lectura.

## Mitigaciones funcionales

- Regla explícita de estado basada en miembros activos.
- Sincronización inmediata de cambios de membresía.
- Estrategia de simplificación visual para grupos de alta cardinalidad.

## Criterio de éxito

El usuario entiende con claridad qué ocurre en el grupo aunque exista alta concurrencia y cambios frecuentes de participantes.
