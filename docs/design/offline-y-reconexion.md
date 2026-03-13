# Offline y Reconexión

## Objetivo

Asegurar continuidad operativa del chat bajo conectividad intermitente mediante retención temporal, reintento controlado y reconciliación de estado.

## Problema que resuelve

Sin estrategia offline, el usuario enfrenta incertidumbre sobre envío, pérdida aparente de mensajes y divergencia de estado al volver a conectarse.

## Diseño funcional

La interacción sin red conserva intención de envío y difiere confirmación hasta recuperar conectividad.

- El sistema mantiene visibilidad de pendientes para el usuario.
- La reconexión ejecuta normalización de estado y recuperación de eventos.
- La convergencia final prioriza consistencia sobre inmediatez momentánea.

Reglas temporales y de origen:

- El mensaje conserva hora de creación para visualización al usuario.
- El orden final de conversación se fija por confirmación del sistema al recibir/confirmar entrega.
- En escenarios de múltiples dispositivos, prevalece el orden confirmado por el sistema, no el reloj local.
- Se registra metadato de origen del envío (por ejemplo IP y contexto de cliente/sesión) para auditoría.

## Invariantes del diseño

- Ningún pendiente se descarta en silencio.
- La reconexión debe converger al mismo resultado observable en clientes equivalentes.
- El usuario debe distinguir pendiente, confirmado y fallido.

## Qué aporta

- Mayor resiliencia percibida del producto.
- Menor pérdida operativa ante cortes.
- Mejor trazabilidad de lo ocurrido durante desconexión.

## Qué no resuelve

- No elimina límites físicos de cobertura de red.
- No evita por sí solo duplicidad si no hay reglas de deduplicación.
- No sustituye monitoreo de infraestructura.

## Riesgos principales

1. Cola de pendientes sin drenaje correcto.
2. Duplicación de mensajes en reconexión.
3. Reconexión agresiva que degrada servicio.

## Mitigaciones funcionales

- Política de reintento escalonado y controlado.
- Reconciliación de estado con criterio de consistencia final.
- Señalización clara de estado de mensaje durante todo el ciclo offline-online.

## Criterio de éxito

Ante fallas de red, la conversación sigue siendo confiable y el usuario entiende con precisión qué se envió, qué quedó pendiente y qué se recuperó.
