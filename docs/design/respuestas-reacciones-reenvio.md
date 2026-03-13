# Respuestas, Reacciones y Reenvío

## Objetivo

Incorporar mecanismos de contexto, señal rápida y redistribución de contenido sin romper continuidad conversacional.

## Problema que resuelve

En conversaciones activas, los hilos se mezclan, el feedback mínimo se vuelve ruido y la difusión de información entre chats requiere pasos manuales propensos a error.

## Diseño funcional

### Respuestas

Anclan un mensaje nuevo a uno previo para mantener hilo semántico.

### Reacciones

Permiten feedback de baja fricción sin crear nuevos mensajes de contenido.

### Reenvío

Habilita transferencia de información entre conversaciones con indicación explícita de origen compartido.

## Invariantes del diseño

- Las respuestas preservan trazabilidad de referencia.
- Las reacciones no alteran orden conversacional.
- El reenvío debe distinguirse de creación original para evitar ambigüedad.

## Qué aporta

- Mejor continuidad de contexto.
- Menor ruido en interacciones de confirmación simple.
- Mayor eficiencia para circular información relevante.

## Qué no resuelve

- No sustituye acuerdos formales en procesos críticos.
- No evita por sí solo mal uso de difusión entre conversaciones.
- No reemplaza moderación de contenido.

## Riesgos principales

1. Encadenamiento excesivo de respuestas difícil de seguir.
2. Reacciones usadas como señal ambigua de decisión.
3. Reenvíos fuera de contexto que distorsionan interpretación.

## Mitigaciones funcionales

- Priorización visual clara de contexto de respuesta.
- Distinción explícita entre reacción social y confirmación operativa.
- Etiquetado inequívoco del contenido reenviado.

## Criterio de éxito

Las conversaciones ganan precisión contextual y velocidad de interacción sin aumentar confusión.
