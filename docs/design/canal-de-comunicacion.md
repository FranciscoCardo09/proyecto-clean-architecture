# Canal de Comunicación

## Objetivo

Definir la arquitectura funcional de intercambio de mensajes y eventos para garantizar inmediatez, consistencia y recuperación ante fallas de red.

## Problema que resuelve

Un chat requiere dos capacidades simultáneas:
- Actualización en tiempo real para no depender de recarga manual.
- Recuperación de estado para volver a una base consistente después de desconexiones.

Si ambas capacidades se mezclan sin criterio, aparecen duplicados, eventos fuera de contexto y diferencias entre usuarios.

## Diseño funcional

El diseño separa responsabilidades en dos flujos:
- Flujo de tiempo real: distribución inmediata de mensajes y cambios de estado.
- Flujo de sincronización: recuperación de historial y reconciliación de contexto.

Esta separación permite que el flujo en vivo priorice latencia y que el flujo de sincronización priorice consistencia.

El flujo en vivo debe ser bidireccional porque no solo el servidor emite eventos; el cliente también debe enviar señales asincrónicas de estado sin bloquear la UI.

Eventos típicos del cliente hacia servidor por canal vivo:

- envío de mensaje,
- confirmación de entrega,
- confirmación de lectura,
- sincronización al reconectar,
- señales operativas de presencia cuando aplique.

## Invariantes del diseño

- El usuario no debe refrescar manualmente para ver eventos nuevos.
- Una reconexión siempre debe converger a un estado coherente.
- La misma conversación debe converger al mismo resultado en todos los clientes.

## Qué aporta

- Menor latencia percibida.
- Menor probabilidad de desalineación entre clientes.
- Capacidad de recuperación controlada ante cortes.

## Qué no resuelve

- No elimina la necesidad de políticas de seguridad y autorización.
- No evita por sí solo congestión de red extrema.
- No corrige problemas de UX si la interfaz comunica mal los estados.

## Riesgos principales

1. Eventos duplicados en reconexiones.
2. Eventos tardíos que se muestran fuera de contexto.
3. Brecha temporal entre estado en vivo y estado de historial.

## Mitigaciones funcionales

- Reconciliación explícita de estado al reconectar.
- Normalización de eventos por conversación y orden lógico.
- Regla de convergencia: ante conflicto, prevalece el estado consistente de sincronización.

## Criterio de éxito

El usuario percibe una conversación continua: lo que envía, lo que recibe y lo que se confirma converge sin pasos manuales ni ambigüedad.
