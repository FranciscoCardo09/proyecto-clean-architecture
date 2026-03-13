# Fase 15 — Mejoras de UX

## Objetivo de la fase

Pulir la experiencia de usuario con mejoras visuales: agrupación de mensajes consecutivos, corrección del conteo de no leídos, ajustes de contraste y correcciones de z-index. Fase de cierre del MVP.

## Estado: Incompleto

## Tareas

- [ ] **Indicador visual de envío (emoji de reloj) con duración mínima**
  - Descripción: al enviar un mensaje, mostrar de inmediato el estado `enviando` con emoji de reloj (o equivalente visual) durante un mínimo breve para evitar parpadeo.
  - Criterios de aceptación: el reloj aparece siempre al enviar; su visibilidad mínima es `120-250 ms`; luego transiciona a estado confirmado sin saltos visuales.
  - Dependencias: componente de burbuja de mensaje y flujo de confirmación de envío.

- [ ] **Agrupación visual de mensajes consecutivos**
  - Descripción: los mensajes consecutivos del mismo emisor se renderizan sin nombre ni avatar en los secundarios del bloque. Solo el primer mensaje del bloque muestra el encabezado.
  - Criterios de aceptación: Pedro envía 3 mensajes seguidos → el primero tiene nombre+avatar, los otros dos no. Si Juan interrumpe y Pedro envía otro, ese cuarto mensaje de Pedro muestra nombre+avatar de nuevo.
  - Dependencias: `MessageBubble.svelte`, cálculo de `isGrouped` en `ChatArea.svelte`.

- [ ] **Corrección del unread count: excluir mensajes propios**
  - Descripción: el conteo de no leídos para el usuario X en un grupo o conversación solo cuenta mensajes enviados por otros, no los propios de X.
  - Criterios de aceptación: Pedro tiene 5 mensajes enviados y Juan tiene 3 en la conversación. El unread count de Pedro al abrir es 3 (solo los de Juan).
  - Dependencias: `ChatService.ListConversationsWithDetails` con filtro `sender_id != user_id`.

- [ ] **Contraste en citas de respuesta (reply quotes)**
  - Descripción: en las burbujas de mensajes enviados (fondo de color del usuario), el texto de la cita debe tener suficiente contraste. Ajustar el color de texto de la cita para burbujas propias.
  - Criterios de aceptación: la cita es legible tanto en burbujas propias (fondo de color) como en burbujas del otro (fondo neutro).
  - Dependencias: `MessageBubble.svelte`, CSS.

- [ ] **Corrección de z-index en el menú del sidebar**
  - Descripción: el menú contextual de conversaciones en el sidebar no debe superponerse a elementos del área de chat o modales.
  - Criterios de aceptación: el menú del sidebar aparece sobre los elementos del sidebar pero debajo de modales y paneles del área de chat.
  - Dependencias: `Sidebar.svelte`, CSS.

## Posibles errores en esta fase

1. **Reloj no visible por confirmación instantánea**: el estado `enviando` se salta y no da feedback al usuario.
2. **Agrupación incorrecta con el separador de no leídos**: si el separador no se trata como un "elemento que rompe el grupo", un mensaje justo después del separador puede agruparse visualmente con el anterior cuando no debería.
3. **Unread count con query incorrecta**: si el filtro `sender_id != user_id` se aplica en el frontend en vez del backend, el sidebar puede tener datos inconsistentes.
4. **z-index roto al agregar nuevos modales**: si en fases futuras se agregan modales sin una escala de z-index documentada, pueden aparecer debajo del menú del sidebar.

## Soluciones propuestas

1. Aplicar duración mínima de visibilidad del estado `enviando` (`120-250 ms`) antes de transicionar al estado confirmado.
2. Al mapear los mensajes para calcular `isGrouped`, tratar el separador como un elemento especial que fuerza `isGrouped = false` para el mensaje siguiente.
3. El filtro de unread está en la query del servidor (`ChatService.ListConversationsWithDetails`). El frontend solo muestra el número que devuelve el servidor.
4. Documentar la escala de z-index en un comentario en el CSS principal: sidebar: 100, modales: 200, tooltips: 300.

## Errores de seguridad, límites y abuso (pendiente)

1. **Exposición visual de datos sensibles**: mostrar metadatos que no corresponden al usuario.
2. **Acciones UX sin autorización**: habilitar controles que el backend debería rechazar.
3. **Falta de límites de interacción**: permitir acciones masivas desde la UI sin freno.
4. **Manejo débil de errores**: ocultar fallas que impactan seguridad/consistencia.
5. **Sin registro de eventos críticos**: poca visibilidad de patrones abusivos desde cliente.

## Definition of Done

- [ ] Cada mensaje enviado muestra reloj de `enviando` al menos `120-250 ms` antes de pasar a estado confirmado.
- [ ] Tres mensajes consecutivos del mismo emisor muestran nombre+avatar solo en el primero.
- [ ] Unread count no incluye mensajes propios.
- [ ] Las citas de respuesta son legibles en burbujas de ambos usuarios.
- [ ] El menú del sidebar no se superpone al área de chat.
- [ ] El separador de no leídos rompe correctamente la agrupación visual.
