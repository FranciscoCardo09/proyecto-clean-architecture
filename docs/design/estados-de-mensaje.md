# Estados de Mensaje

## Objetivo

Establecer una máquina de estados funcional para cada mensaje que haga explícita la transición entre envío, entrega y lectura.

## Problema que resuelve

Sin estados claros, el emisor no puede distinguir entre fallo de envío, demora de entrega o falta de lectura. Eso degrada confianza operativa.

## Diseño funcional

El ciclo de vida del mensaje es monotónico y orientado a evidencia de evento:
- Pendiente de envío.
- Enviado al sistema.
- Entregado al destinatario.
- Leído por destinatario.

La transición debe ser unidireccional. Cualquier evento tardío que sugiera retroceso debe ser ignorado.

## Invariantes del diseño

- Un estado confirmado no retrocede.
- Entregado y leído son semánticamente distintos.
- El estado visible debe reflejar hechos, no estimaciones de UI.
- El estado ENVIANDO se muestra de inmediato al crear el mensaje localmente con emoji de reloj (o equivalente); no se introduce espera artificial de segundos.
- Para evitar parpadeo, el indicador ENVIANDO permanece visible un mínimo breve de `120-250 ms` incluso si la confirmación llega casi instantánea.

## Qué aporta

- Trazabilidad funcional del ciclo completo de cada mensaje.
- Diagnóstico más claro de incidentes de comunicación.
- Menor ambigüedad para usuarios en conversaciones críticas.

## Qué no resuelve

- No garantiza que el receptor comprenda el contenido.
- No sustituye confirmaciones de negocio en procesos sensibles.
- No evita latencia de red por sí mismo.

## Restricción de inmutabilidad

La conversación no contempla borrado destructivo de mensajes por parte del usuario final.

- El historial se conserva para trazabilidad.
- Si se necesita desestimar contenido, se representa con una marca visible sin eliminar el registro.

## Riesgos principales

1. Confirmación prematura mostrada por cliente.
2. Confusión entre entrega técnica y lectura real.
3. Retrocesos aparentes por eventos desordenados.

## Mitigaciones funcionales

- Reglas estrictas de transición por precedencia de estado.
- Separación explícita entre evento de entrega y evento de lectura.
- Política de tolerancia a eventos tardíos sin degradar estado confirmado.

## Criterio de éxito

Cada mensaje conserva un estado comprensible y consistente en todos los clientes durante toda su vida útil.
