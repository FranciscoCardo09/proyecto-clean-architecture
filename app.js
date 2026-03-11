// ===== DATA =====
const chats = [
  {
    id: 'private',
    name: 'Chat Privado',
    type: 'private',
    group: 'privados',
    order: 'ORD-001',
    avatar: { type: 'lock' },
    status: 'online',
    statusColor: '#0093AC',
    subtitle: 'Solo visible para participantes',
    participants: [
      { name: 'Maria Rodriguez', initials: 'MR', color: '#4A7C59', role: 'admin', online: true },
      { name: 'Carlos Lopez', initials: 'CL', color: '#6B4C8A', role: 'member', online: true },
      { name: 'Quantex Bot', type: 'bot', verified: true, online: true }
    ],
    messages: [
      { id: 'm1', type: 'received', text: 'Hola, buen día. ¿Ya pudiste revisar el reporte de ventas del Q4?', time: '12:30', reactions: [] },
      { id: 'm2', type: 'sent', text: 'Sí, lo revisé esta mañana. Los números se ven bastante bien, superamos la meta en un 12%.', time: '12:33', status: 'read', reactions: [] },
      { id: 'm3', type: 'received', text: '¡Excelente! Eso es muy buena noticia. ¿Puedes compartirme el desglose por región?', time: '12:35', reactions: [] },
      { id: 'm4', type: 'sent', text: 'Claro, te lo envío en un momento. También incluyo la comparación con Q3.', time: '12:38', status: 'delivered', reactions: [] },
      { id: 'm5', type: 'received', text: 'Perfecto, gracias. También necesito que revisemos el presupuesto del próximo trimestre.', time: '12:40', reactions: [] },
      { id: 'm6', type: 'sent', text: 'De acuerdo, ¿agendamos una reunión para el jueves?', time: '12:42', status: 'sent', reactions: [] },
      { id: 'm7', type: 'received', text: '¿Revisaste el reporte de ventas?', time: '12:45', reactions: [] }
    ]
  },
  {
    id: 'maria',
    name: 'María Rodríguez',
    type: 'normal',
    order: 'ORD-001',
    avatar: { type: 'initials', text: 'MR', color: '#4A7C59' },
    status: 'online',
    statusColor: '#4ADE80',
    statusText: 'En línea',
    lastMessage: '¿Revisaste el reporte de ventas?',
    time: '12:45',
    unread: 3,
    messages: [
      { id: 'mm1', type: 'received', text: 'Hola, buen día. ¿Ya pudiste revisar el reporte de ventas del Q4?', time: '12:30', reactions: [] },
      { id: 'mm2', type: 'sent', text: 'Sí, lo revisé esta mañana. Los números se ven bastante bien, superamos la meta en un 12%.', time: '12:33', status: 'read', reactions: [] },
      { id: 'mm3', type: 'received', text: '¡Excelente! Eso es muy buena noticia. ¿Puedes compartirme el desglose por región?', time: '12:35', reactions: [] },
      { id: 'mm4', type: 'sent', text: 'Claro, te lo envío en un momento. También incluyo la comparación con Q3.', time: '12:38', status: 'read', reactions: [] },
      { id: 'mm5', type: 'received', text: 'Perfecto, gracias. También necesito que revisemos el presupuesto del próximo trimestre.', time: '12:40', reactions: [] },
      { id: 'mm6', type: 'sent', text: 'De acuerdo, ¿agendamos una reunión para el jueves?', time: '12:42', status: 'delivered', reactions: [] },
      { id: 'mm7', type: 'received', text: '¿Revisaste el reporte de ventas?', time: '12:45', reactions: [] }
    ]
  },
  {
    id: 'carlos',
    name: 'Carlos López',
    type: 'normal',
    order: 'ORD-002',
    avatar: { type: 'initials', text: 'CL', color: '#6B4C8A' },
    status: 'online',
    statusColor: '#4ADE80',
    statusText: 'En línea',
    lastMessage: 'Perfecto, quedamos así entonces 👌',
    time: '11:47',
    messages: [
      { id: 'mc1',  type: 'received', text: 'Buenos días! ¿Pudiste revisar la propuesta que te mandé ayer?', time: '09:12', reactions: [] },
      { id: 'mc2',  type: 'sent',     text: 'Buenos días Carlos! Sí, la estuve viendo esta mañana.', time: '09:18', status: 'read', reactions: [] },
      { id: 'mc3',  type: 'sent',     text: 'En general me parece bien, pero tengo algunas dudas sobre los márgenes del Q2.', time: '09:19', status: 'read', reactions: [] },
      { id: 'mc4',  type: 'received', text: 'Claro, ¿qué dudas tenés?', time: '09:21', reactions: [] },
      { id: 'mc5',  type: 'sent',     text: 'Las proyecciones asumen un crecimiento del 18% pero el mercado viene más flat. ¿Ese número es conservador o optimista?', time: '09:24', status: 'read', reactions: [] },
      { id: 'mc6',  type: 'received', text: 'Es un promedio entre el escenario base y el optimista. Si querés puedo mandarte el detalle del modelo.', time: '09:28', reactions: [] },
      { id: 'mc7',  type: 'sent',     text: 'Sí, mandámelo así lo veo con el equipo.', time: '09:30', status: 'read', reactions: [] },
      { id: 'mc8',  type: 'received', text: 'Listo, ya te lo envié por mail. El archivo se llama "Modelo_Q2_v3.xlsx".', time: '09:33', reactions: [] },
      { id: 'mc9',  type: 'received', text: 'También incluye las sensibilidades para distintos escenarios de tipo de cambio.', time: '09:33', reactions: [] },
      { id: 'mc10', type: 'sent',     text: 'Perfecto, gracias. Lo reviso antes del mediodía.', time: '09:35', status: 'read', reactions: [] },
      { id: 'mc11', type: 'received', text: 'Dale. Cualquier cosa me avisás.', time: '09:36', reactions: [] },
      { id: 'mc12', type: 'sent',     text: 'Oye Carlos, estuve viendo el modelo. La hoja "Escenario B" tiene los costos fijos subestimados, creo.', time: '11:02', status: 'read', reactions: [] },
      { id: 'mc13', type: 'sent',     text: 'No están incluidos los gastos de logística de Q3 que habíamos acordado.', time: '11:03', status: 'read', reactions: [] },
      { id: 'mc14', type: 'received', text: 'Ay, tenés razón. Se me pasó incluir esa fila. Ahora lo corrijo y te mando la v4.', time: '11:09', reactions: [] },
      { id: 'mc15', type: 'received', text: 'Disculpá el error, fue un copy-paste mal hecho del modelo anterior.', time: '11:10', reactions: [] },
      { id: 'mc16', type: 'sent',     text: 'No te preocupes, por eso lo revisamos entre varios 😄', time: '11:12', status: 'read', reactions: [] },
      { id: 'mc17', type: 'received', text: 'Jaja sí. Ya corrijo y te mando. ¿Para cuándo necesitás tenerlo cerrado?', time: '11:15', reactions: [] },
      { id: 'mc18', type: 'sent',     text: 'Idealmente antes de las 14hs, tenemos call con el cliente a las 15.', time: '11:17', status: 'read', reactions: [] },
      { id: 'mc19', type: 'received', text: 'Llega sin problema. En 20 minutos te mando la versión corregida.', time: '11:19', reactions: [] },
      { id: 'mc20', type: 'received', text: 'Listo! Te mandé la v4 al mail. Revisá la pestaña "Costos Q3" que agregué el desglose completo.', time: '11:38', reactions: [] },
      { id: 'mc21', type: 'sent',     text: 'Perfecto, quedamos así entonces 👌', time: '11:47', status: 'read', reactions: [] }
    ]
  },
  {
    id: 'ana',
    name: 'Ana Pérez',
    type: 'normal',
    order: 'ORD-001',
    avatar: { type: 'initials', text: 'AP', color: '#C47A3B' },
    status: 'offline',
    statusColor: '#494848',
    statusText: 'Desconectado',
    lastMessage: 'Te envié los documentos del pr...',
    time: 'Ayer',
    unread: 1,
    messages: [
      { id: 'ma1', type: 'received', text: 'Te envié los documentos del proyecto.', time: '15:30', reactions: [] },
      { id: 'ma2', type: 'sent', text: 'Gracias, los reviso en un rato.', time: '15:45', status: 'read', reactions: [] }
    ]
  },
  {
    id: 'jorge',
    name: 'Jorge García',
    type: 'normal',
    order: 'ORD-003',
    avatar: { type: 'initials', text: 'JG', color: '#3B6FA0' },
    status: 'online',
    statusColor: '#4ADE80',
    statusText: 'En línea',
    lastMessage: 'Ok, quedo pendiente entonces 👍',
    time: 'Ayer',
    messages: [
      { id: 'mj1', type: 'sent', text: '¿Pudiste revisar el documento?', time: '14:00', status: 'read', reactions: [] },
      { id: 'mj2', type: 'received', text: 'Ok, quedo pendiente entonces 👍', time: '14:30', reactions: [] }
    ]
  },
  {
    id: 'laura',
    name: 'Laura Sánchez',
    type: 'normal',
    avatar: { type: 'initials', text: 'LS', color: '#8B4A5E' },
    status: 'offline',
    statusColor: '#494848',
    statusText: 'Desconectado',
    lastMessage: 'Gracias por la actualización',
    time: 'Lun',
    messages: [
      { id: 'ml1', type: 'sent', text: 'Aquí te envío la actualización.', time: '10:00', status: 'read', reactions: [] },
      { id: 'ml2', type: 'received', text: 'Gracias por la actualización', time: '10:15', reactions: [] }
    ]
  },
  {
    id: 'diego',
    name: 'Diego Martínez',
    type: 'normal',
    order: 'ORD-002',
    avatar: { type: 'initials', text: 'DM', color: '#5A7A4A' },
    status: 'online',
    statusColor: '#4ADE80',
    statusText: 'En línea',
    lastMessage: '¿Puedes enviarme el archivo?',
    time: 'Lun',
    messages: [
      { id: 'md1', type: 'received', text: '¿Puedes enviarme el archivo?', time: '09:30', reactions: [] }
    ]
  },
  {
    id: 'roberto',
    name: 'Roberto Vega',
    type: 'normal',
    avatar: { type: 'initials', text: 'RV', color: '#7A5C3B' },
    status: 'offline',
    statusColor: '#494848',
    statusText: 'Desconectado',
    lastMessage: 'Listo, ya lo subí al servidor',
    time: 'Dom',
    messages: [
      { id: 'mr1', type: 'received', text: 'Listo, ya lo subí al servidor', time: '20:00', reactions: [] }
    ]
  },
  {
    id: 'fernanda',
    name: 'Fernanda Torres',
    type: 'normal',
    avatar: { type: 'initials', text: 'FT', color: '#4A6B8A' },
    status: 'online',
    statusColor: '#4ADE80',
    statusText: 'En línea',
    lastMessage: 'Si no lo tienes, yo lo pido directamente. Solo avísame.',
    time: '10:34',
    unread: 18,
    messages: [
      { id: 'mf1',  type: 'sent',     text: 'Hola Fernanda, ¿cómo vas con el análisis de cartera?', time: '09:00', status: 'read', reactions: [] },
      { id: 'mf2',  type: 'received', text: 'Bien, estoy terminando los últimos ajustes. Los números del Q1 se ven sólidos.', time: '09:02', reactions: [] },
      { id: 'mf3',  type: 'sent',     text: 'Perfecto. ¿Ya incluiste las posiciones en renta fija?', time: '09:04', status: 'read', reactions: [] },
      { id: 'mf4',  type: 'received', text: 'Sí, todo incluido. El peso de renta fija quedó en 38%.', time: '09:06', reactions: [] },
      { id: 'mf5',  type: 'sent',     text: 'Bien, el cliente quería al menos un 35%. ¿Y las acciones tech?', time: '09:08', status: 'read', reactions: [] },
      { id: 'mf6',  type: 'received', text: 'Reduje exposición a NVDA y META, ahora están más balanceadas.', time: '09:10', reactions: [] },
      { id: 'mf7',  type: 'sent',     text: '¿Cuánto quedó en efectivo?', time: '09:12', status: 'read', reactions: [] },
      { id: 'mf8',  type: 'received', text: 'Aproximadamente un 8%. Quería dejar margen para oportunidades.', time: '09:14', reactions: [] },
      { id: 'mf9',  type: 'sent',     text: 'Tiene sentido dado el contexto de tasas. ¿Cómo quedó el rendimiento estimado anual?', time: '09:16', status: 'read', reactions: [] },
      { id: 'mf10', type: 'received', text: 'Entre 9% y 11% proyectado, conservador pero realista.', time: '09:18', reactions: [] },
      { id: 'mf11', type: 'sent',     text: 'El cliente va a estar contento con eso. ¿Tienes el reporte listo para hoy?', time: '09:20', status: 'read', reactions: [] },
      { id: 'mf12', type: 'received', text: 'Lo tengo para las 2pm. ¿Te lo mando directo a ti o al cliente?', time: '09:22', reactions: [] },
      { id: 'mf13', type: 'sent',     text: 'Primero a mí, lo reviso y después lo enviamos juntos.', time: '09:24', status: 'read', reactions: [] },
      { id: 'mf14', type: 'received', text: 'Perfecto, así lo hago.', time: '09:26', reactions: [] },
      { id: 'mf15', type: 'sent',     text: 'Oye, también quería preguntarte sobre el fondo de infraestructura que mencionaste el viernes.', time: '09:28', status: 'read', reactions: [] },
      { id: 'mf16', type: 'received', text: 'Ah sí, el de Vinci Partners. Es interesante para diversificación regional.', time: '09:30', reactions: [] },
      { id: 'mf17', type: 'sent',     text: '¿Tiene liquidez mensual o es bloqueado?', time: '09:32', status: 'read', reactions: [] },
      { id: 'mf18', type: 'received', text: 'Liquidez trimestral, con lockup de 12 meses inicial.', time: '09:34', reactions: [] },
      { id: 'mf19', type: 'sent',     text: 'Hmm, el cliente prefiere liquidez mensual como mínimo.', time: '09:36', status: 'read', reactions: [] },
      { id: 'mf20', type: 'received', text: 'Entonces no encaja bien para este perfil. Te busco una alternativa con mejor liquidez.', time: '09:38', reactions: [] },
      { id: 'mf21', type: 'sent',     text: 'Sería ideal, gracias. Que tenga exposición a LatAm si es posible.', time: '09:40', status: 'read', reactions: [] },
      { id: 'mf22', type: 'received', text: 'Hay un ETF de iShares que cubre bien esa región. Te paso el ticker.', time: '09:42', reactions: [] },
      { id: 'mf23', type: 'received', text: 'Es el ILF, iShares Latin America 40 ETF. Liquidez diaria y comisión baja.', time: '09:43', reactions: [] },
      { id: 'mf24', type: 'sent',     text: 'Excelente opción. ¿Cuál es el rendimiento histórico a 3 años?', time: '09:45', status: 'read', reactions: [] },
      { id: 'mf25', type: 'received', text: 'Alrededor de 14% anualizado en los últimos 3 años, aunque con volatilidad.', time: '09:47', reactions: [] },
      { id: 'mf26', type: 'received', text: 'El beta está en 1.2 respecto al S&P, así que hay que considerarlo en el riesgo total.', time: '09:48', reactions: [] },
      { id: 'mf27', type: 'received', text: 'Te mando el factsheet completo ahora mismo.', time: '09:49', reactions: [] },
      { id: 'mf28', type: 'received', text: 'Buena idea, lo implementamos mañana entonces. ¿Arrancamos con el 3% de la cartera?', time: '09:51', reactions: [] },
      { id: 'mf29', type: 'received', text: 'Y si el cliente lo aprueba podemos subir hasta 5% en el siguiente rebalanceo.', time: '09:52', reactions: [] },
      { id: 'mf30', type: 'received', text: 'Avísame en cuanto lo revises para coordinar la presentación.', time: '09:53', reactions: [] },
      { id: 'mf31', type: 'received', text: 'Oye, también me llegó una consulta de otro cliente sobre bonos corporativos en USD.', time: '10:05', reactions: [] },
      { id: 'mf32', type: 'received', text: '¿Tienes alguna preferencia de duración? El cliente mencionó entre 3 y 5 años.', time: '10:06', reactions: [] },
      { id: 'mf33', type: 'received', text: 'Hay opciones interesantes en investment grade con yield del 5.8% aproximado.', time: '10:08', reactions: [] },
      { id: 'mf34', type: 'received', text: 'También hay un par de high yield que pagan más pero con más riesgo obvio.', time: '10:09', reactions: [] },
      { id: 'mf35', type: 'received', text: '¿Le mandamos primero la opción conservadora o presentamos las dos juntas?', time: '10:11', reactions: [] },
      { id: 'mf36', type: 'received', text: 'Por cierto, la reunión del jueves con el equipo de riesgo quedó confirmada a las 11am.', time: '10:15', reactions: [] },
      { id: 'mf37', type: 'received', text: '¿Puedes traer el resumen de exposición por sector? Lo van a pedir seguro.', time: '10:16', reactions: [] },
      { id: 'mf38', type: 'received', text: 'Ya casi termino el análisis de Fernanda, en 20 minutos lo tienes en tu correo.', time: '10:30', reactions: [] },
      { id: 'mf39', type: 'received', text: 'Ah, y el compliance pidió el formulario KYC actualizado del cliente nuevo. ¿Lo tienes tú?', time: '10:33', reactions: [] },
      { id: 'mf40', type: 'received', text: 'Si no lo tienes, yo lo pido directamente. Solo avísame para no duplicar el trabajo.', time: '10:34', reactions: [] }
    ]
  },
  {
    id: 'oc-001',
    name: 'OC-2847 · AAPL',
    type: 'normal',
    orderType: 'order-capture',
    avatar: { type: 'initials', text: 'TR', color: '#2E6E9E' },
    status: 'online',
    statusColor: '#4ADE80',
    statusText: 'En línea',
    lastMessage: 'Confirmado, ejecutando a mercado.',
    time: '09:14',
    messages: [
      { id: 'oc1m1', type: 'received', text: 'Tenemos una orden de compra para AAPL. 500 acciones a mercado.', time: '09:10', reactions: [] },
      { id: 'oc1m2', type: 'sent', text: 'Recibido. ¿Confirmas ejecución inmediata o esperar apertura?', time: '09:11', status: 'read', reactions: [] },
      { id: 'oc1m3', type: 'received', text: 'Ejecución inmediata, el cliente ya aprobó.', time: '09:12', reactions: [] },
      { id: 'oc1m4', type: 'sent', text: 'Procesando la orden ahora mismo.', time: '09:13', status: 'read', reactions: [] },
      { id: 'oc1m5', type: 'received', text: 'Confirmado, ejecutando a mercado.', time: '09:14', reactions: [] }
    ]
  },
  {
    id: 'oc-002',
    name: 'OC-3012 · BTC/USD',
    type: 'normal',
    orderType: 'order-capture',
    avatar: { type: 'initials', text: 'PV', color: '#7A4FA0' },
    status: 'online',
    statusColor: '#4ADE80',
    statusText: 'En línea',
    lastMessage: 'El precio bajó, ¿actualizamos el límite?',
    time: '10:02',
    unread: 2,
    messages: [
      { id: 'oc2m1', type: 'received', text: 'Orden de compra BTC/USD por $80,000. Límite en 67,500.', time: '09:50', reactions: [] },
      { id: 'oc2m2', type: 'sent', text: 'Registrado. Límite a 67,500 USD. Te aviso cuando toque el precio.', time: '09:52', status: 'read', reactions: [] },
      { id: 'oc2m3', type: 'received', text: 'El precio bajó, ¿actualizamos el límite?', time: '10:02', reactions: [] }
    ]
  },
  {
    id: 'oc-003',
    name: 'OC-4455 · EUR/USD',
    type: 'normal',
    orderType: 'order-capture',
    avatar: { type: 'initials', text: 'MS', color: '#4A8A6E' },
    status: 'offline',
    statusColor: '#494848',
    statusText: 'Desconectado',
    lastMessage: 'Operación completada. P&L: +$1,240',
    time: 'Ayer',
    messages: [
      { id: 'oc3m1', type: 'received', text: 'Venta EUR/USD 1 lote a 1.0850.', time: '14:00', reactions: [] },
      { id: 'oc3m2', type: 'sent', text: 'Procesada. Stop en 1.0880, take profit en 1.0800.', time: '14:01', status: 'read', reactions: [] },
      { id: 'oc3m3', type: 'received', text: 'Take profit alcanzado.', time: '16:30', reactions: [] },
      { id: 'oc3m4', type: 'sent', text: 'Operación completada. P&L: +$1,240', time: '16:31', status: 'read', reactions: [] }
    ]
  },
  {
    id: 'fo-001',
    name: 'FO-8821 · NVDA',
    type: 'normal',
    orderType: 'flash-orders',
    avatar: { type: 'initials', text: 'AK', color: '#A04F2E' },
    status: 'online',
    statusColor: '#4ADE80',
    statusText: 'En línea',
    lastMessage: '¡Rápido! Ventana de 30 segundos.',
    time: '11:47',
    unread: 1,
    messages: [
      { id: 'fo1m1', type: 'received', text: 'Flash order NVDA. Compra 200 acciones. Ventana: 60 segundos.', time: '11:46', reactions: [] },
      { id: 'fo1m2', type: 'sent', text: 'Captando oportunidad, verificando liquidez...', time: '11:46', status: 'read', reactions: [] },
      { id: 'fo1m3', type: 'received', text: '¡Rápido! Ventana de 30 segundos.', time: '11:47', reactions: [] }
    ]
  },
  {
    id: 'fo-002',
    name: 'FO-0044 · TSLA',
    type: 'normal',
    orderType: 'flash-orders',
    avatar: { type: 'initials', text: 'LR', color: '#8A4A6B' },
    status: 'online',
    statusColor: '#4ADE80',
    statusText: 'En línea',
    lastMessage: 'Ejecutado. Entrada: $248.70',
    time: '11:20',
    messages: [
      { id: 'fo2m1', type: 'received', text: 'Flash order TSLA corto. 100 acc. Duración máx 2 min.', time: '11:18', reactions: [] },
      { id: 'fo2m2', type: 'sent', text: 'Iniciando ejecución flash.', time: '11:18', status: 'read', reactions: [] },
      { id: 'fo2m3', type: 'received', text: 'Ejecutado. Entrada: $248.70', time: '11:20', reactions: [] }
    ]
  },
  {
    id: 'fo-003',
    name: 'FO-1193 · GBP/JPY',
    type: 'normal',
    orderType: 'flash-orders',
    avatar: { type: 'initials', text: 'CB', color: '#5E8A3A' },
    status: 'offline',
    statusColor: '#494848',
    statusText: 'Desconectado',
    lastMessage: 'Cerrado por tiempo. Sin ejecución.',
    time: 'Ayer',
    messages: [
      { id: 'fo3m1', type: 'received', text: 'Flash order GBP/JPY. Compra 0.5 lote, ventana 45 seg.', time: '15:10', reactions: [] },
      { id: 'fo3m2', type: 'sent', text: 'Mercado con spread amplio, evaluando...', time: '15:10', status: 'read', reactions: [] },
      { id: 'fo3m3', type: 'received', text: 'Cerrado por tiempo. Sin ejecución.', time: '15:11', reactions: [] }
    ]
  }
];

const EMOJIS = ['👍', '❤️', '😂', '😮', '😢', '😊', '👎'];
const ALL_EMOJIS = ['👍','❤️','😂','😮','😢','😊','👎','🔥','👏','🎉','💯','✅','👀','😍','🤔','🚀','😅','🤣','😇','😭','🤩','🥳','😎','🤯','💪','🙌','😤','🤝','⚡','🎯'];

// ===== STATE =====
let activeChat = null;
let participantsOpen = false;
let chatOpen = false;
let activeFilter = 'conectados';
let groupFilter = null;
let orderFilter = null;
let selectionMode = false;
let selectedMsgIds = new Set();
let msgIdCounter = 1000;
let chatSearchTerm = '';

// ===== DOM =====
const chatContainer = document.getElementById('chatContainer');
const chatCloseTab = document.getElementById('chatCloseTab');
const chatOpenBtn = document.getElementById('chatOpenBtn');
const chatOpenBadge = document.getElementById('chatOpenBadge');
const sidebar = document.getElementById('sidebar');
const chatList = document.getElementById('chatList');
const emptyState = document.getElementById('emptyState');
const chatView = document.getElementById('chatView');
const chatHeader = document.getElementById('chatHeader');
const messagesArea = document.getElementById('messagesArea');
const messageInput = document.getElementById('messageInput');
const sendBtn = document.getElementById('sendBtn');
const participantsPanel = document.getElementById('participantsPanel');
const participantsList = document.getElementById('participantsList');
const closeParticipantsBtn = document.getElementById('closeParticipants');
const contextMenu = document.getElementById('contextMenu');
const archivedBanner = document.getElementById('archivedBanner');
const archivedCountEl = document.getElementById('archivedCount');
const dropdownPopover = document.getElementById('dropdownPopover');
const emojiPicker = document.getElementById('emojiPicker');
emojiPicker.addEventListener('click', e => e.stopPropagation());
const searchInput = document.getElementById('searchInput');
const chipAdd = document.getElementById('chipAdd');
const newChatModal = document.getElementById('newChatModal');
const newChatClose = document.getElementById('newChatClose');
const newChatSearch = document.getElementById('newChatSearch');
const newChatList = document.getElementById('newChatList');
const chatSearchBar = document.getElementById('chatSearchBar');
const chatSearchInput = document.getElementById('chatSearchInput');
const chatSearchCount = document.getElementById('chatSearchCount');
const chatSearchClose = document.getElementById('chatSearchClose');
const inputEmojiBtn = document.getElementById('inputEmojiBtn');
const inputEmojiPicker = document.getElementById('inputEmojiPicker');

// ===== OPEN/CLOSE CHAT =====
chatOpenBtn.addEventListener('click', () => {
  chatOpen = true;
  chatContainer.classList.add('open');
});

chatCloseTab.addEventListener('click', () => {
  chatOpen = false;
  chatContainer.classList.remove('open');
});

// ===== UNREAD BADGE ON OPEN BUTTON =====
function updateOpenBadge() {
  const total = chats.reduce((sum, c) => sum + (c.unread || 0), 0);
  if (total > 0) {
    chatOpenBadge.textContent = total > 99 ? '+99' : total;
    chatOpenBadge.style.display = 'flex';
  } else {
    chatOpenBadge.style.display = 'none';
  }
}

// ===== RENDER CHAT LIST =====
function renderChatList() {
  const searchTerm = searchInput.value.toLowerCase();
  const archivedChats = chats.filter(c => c.archived);

  // Update archived banner visibility
  if (archivedChats.length > 0 && !viewingArchived) {
    archivedBanner.style.display = 'flex';
    archivedCountEl.textContent = archivedChats.length;
  } else {
    archivedBanner.style.display = 'none';
  }

  // ---- ARCHIVED VIEW ----
  if (viewingArchived) {
    let filtered = archivedChats;
    if (searchTerm) filtered = filtered.filter(c => c.name.toLowerCase().includes(searchTerm));
    chatList.innerHTML = `
      <div class="archived-view-header" id="archivedViewBack">
        <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="15 18 9 12 15 6"/></svg>
        <span>Archivados</span>
      </div>
    ` + filtered.map(chat => renderChatItem(chat)).join('');
    chatList.querySelector('#archivedViewBack')?.addEventListener('click', () => {
      viewingArchived = false;
      renderChatList();
    });
    chatList.querySelectorAll('.chat-item').forEach(el => {
      el.addEventListener('click', () => selectChat(el.dataset.chatId));
    });
    updateOpenBadge();
    refreshIcons();
    return;
  }

  // ---- NORMAL VIEW ----
  let filtered = chats.filter(c => !c.archived);

  if (searchTerm) {
    filtered = filtered.filter(c => c.name.toLowerCase().includes(searchTerm));
  }

  // Status filters
  if (activeFilter === 'conectados') {
    filtered = filtered.filter(c => c.status === 'online');
  } else if (activeFilter === 'desconectados') {
    filtered = filtered.filter(c => c.status === 'offline');
  } else if (activeFilter === 'no-leidos') {
    filtered = filtered.filter(c => c.unread > 0);
  }

  // Group filter
  if (groupFilter === 'privados') {
    filtered = filtered.filter(c => c.type === 'private');
  } else if (groupFilter === 'generales') {
    filtered = filtered.filter(c => c.type === 'normal');
  }

  // Order filter
  if (orderFilter === 'all') {
    filtered = filtered.filter(c => c.orderType);
  } else if (orderFilter) {
    filtered = filtered.filter(c => c.orderType === orderFilter);
  } else {
    // Hide order chats when no order filter is active
    filtered = filtered.filter(c => !c.orderType);
  }

  // Pinned chats always on top, sorted by pinOrder
  const pinned   = filtered.filter(c =>  c.pinned).sort((a, b) => (a.pinOrder || 0) - (b.pinOrder || 0));
  const unpinned = filtered.filter(c => !c.pinned);

  let html = '';
  if (pinned.length) {
    html += pinned.map(chat => renderChatItem(chat)).join('');
    html += `<div class="pinned-divider"></div>`;
  }
  html += unpinned.map(chat => renderChatItem(chat)).join('');
  chatList.innerHTML = html;

  chatList.querySelectorAll('.chat-item').forEach(el => {
    el.addEventListener('click', () => selectChat(el.dataset.chatId));
  });

  updateOpenBadge();
  refreshIcons();
}

function renderChatItem(chat) {
  const isActive = activeChat && activeChat.id === chat.id;

  if (chat.type === 'private') {
    return `
      <div class="chat-item ${isActive ? 'active' : ''}" data-chat-id="${chat.id}">
        <div class="avatar avatar-private">
          <i data-lucide="lock"></i>
        </div>
        <div class="chat-info">
          <div class="chat-top-row">
            <div class="chat-name" style="display:flex;align-items:center;gap:5px;">${chat.name}</div>
          </div>
          <div class="chat-bottom-row">
            <div class="chat-private-info">
              <span>${chat.subtitle}</span>
            </div>
          </div>
        </div>
      </div>
    `;
  }

  let bottomContent = '';
  if (chat.draft) {
    bottomContent = `
      <div class="chat-draft">
        <span class="chat-draft-label">Borrador:</span>
        <span class="chat-message-preview">${chat.draft}</span>
      </div>
    `;
  } else {
    const muteIconHTML = chat.muted ? `<svg class="chat-muted-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13.73 21a2 2 0 0 1-3.46 0"/><path d="M18.63 13A17.89 17.89 0 0 1 18 8"/><path d="M6.26 6.26A5.86 5.86 0 0 0 6 8c0 7-3 9-3 9h14"/><path d="M18 8a6 6 0 0 0-9.33-5"/><line x1="2" y1="2" x2="22" y2="22"/></svg>` : '';
    const pinnedIconHTML = chat.pinned ? `<svg class="chat-pinned-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="17" x2="12" y2="22"/><path d="M5 17h14v-1.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V6h1a2 2 0 0 0 0-4H8a2 2 0 0 0 0 4h1v4.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24Z"/></svg>` : '';
    let badgeHTML = '';
    if (chat.manualUnread && !(chat.unread > 0)) {
      badgeHTML = `<span class="badge${chat.muted ? ' badge-muted' : ''}"></span>`;
    } else if (chat.unread > 0) {
      badgeHTML = `<span class="badge${chat.muted ? ' badge-muted' : ''}">${chat.unread > 99 ? '+99' : chat.unread}</span>`;
    }
    bottomContent = `
      <span class="chat-message-preview">${chat.lastMessage ? (chat.lastMessage.startsWith('↪ ') ? '<span class="forwarded-prefix">↪</span> ' + chat.lastMessage.slice(2) : chat.lastMessage) : ''}</span>
      <div class="chat-bottom-right">${pinnedIconHTML}${muteIconHTML}${badgeHTML}</div>
    `;
  }

  return `
    <div class="chat-item ${isActive ? 'active' : ''}" data-chat-id="${chat.id}">
      <div class="avatar" style="background:${chat.avatar.color}">
        <span class="avatar-initials">${chat.avatar.text}</span>
        <span class="status-dot ${chat.status === 'online' ? 'online' : 'offline'}"></span>
      </div>
      <div class="chat-info">
        <div class="chat-top-row">
          <span class="chat-name ${(chat.unread > 0 || chat.manualUnread) ? 'unread' : ''}">${chat.name}</span>
          <div class="chat-top-right">
            <span class="chat-time${(chat.unread > 0 || chat.manualUnread) ? ' time-unread' : ''}">${chat.time}</span>
            <button class="chat-menu-btn" onclick="event.stopPropagation(); showContextMenu(event, '${chat.id}')">
              <i data-lucide="chevron-down"></i>
            </button>
          </div>
        </div>
        <div class="chat-bottom-row">
          ${bottomContent}
        </div>
      </div>
    </div>
  `;
}

// ===== SELECT CHAT =====
function selectChat(chatId) {
  // Save draft and read state from current chat before switching
  if (activeChat) {
    const currentText = messageInput.value.trim();
    if (currentText) {
      activeChat.draft = currentText;
    } else {
      delete activeChat.draft;
    }
    saveReadState(activeChat);
  }

  activeChat = chats.find(c => c.id === chatId);
  if (!activeChat) return;
  if (activeChat.manualUnread) activeChat.manualUnread = false;
  emptyState.style.display = 'none';
  chatView.style.display = 'flex';
  if (participantsOpen) closeParticipants();
  msgInfoPanel.classList.remove('open');
  if (selectionMode) {
    selectionMode = false;
    selectedMsgIds = new Set();
    document.getElementById('chatHeader').style.display = '';
    document.getElementById('selectionHeader').style.display = 'none';
    document.getElementById('inputBar').style.display = '';
    document.getElementById('selectionActionBar').style.display = 'none';
    messagesArea.classList.remove('selecting');
  }
  closeChatSearch();

  // Restore draft if exists
  messageInput.value = activeChat.draft || '';

  renderChatHeader();
  renderMessages();
  renderPinnedBanner();
  renderChatList();

  // Restore scroll position or jump to first unread
  requestAnimationFrame(() => {
    if (activeChat.savedScrollTop !== undefined) {
      messagesArea.scrollTop = activeChat.savedScrollTop;
    } else if (activeChat.firstUnreadMsgId) {
      const divider = messagesArea.querySelector('.unread-divider');
      if (divider) divider.scrollIntoView({ block: 'start' });
    } else {
      messagesArea.scrollTop = messagesArea.scrollHeight;
    }
  });
}

// ===== RENDER CHAT HEADER =====
function renderChatHeader() {
  if (!activeChat) return;
  const isPrivate = activeChat.type === 'private';

  let avatarHTML = '';
  if (isPrivate) {
    avatarHTML = `<div class="header-avatar-private"><i data-lucide="lock"></i></div>`;
  } else {
    avatarHTML = `
      <div class="header-avatar" style="background:${activeChat.avatar.color}">
        <span class="avatar-initials">${activeChat.avatar.text}</span>
        <span class="status-dot ${activeChat.status === 'online' ? 'online' : 'offline'}" style="border-color:#2A2C2F;"></span>
      </div>
    `;
  }

  let statusHTML = '';
  if (isPrivate) {
    const count = activeChat.participants ? activeChat.participants.length : 0;
    statusHTML = `<span class="header-status-dot" style="background:${activeChat.statusColor}"></span><span>${count} participantes</span>`;
  } else {
    statusHTML = `<span class="header-status-dot" style="background:${activeChat.statusColor}"></span><span>${activeChat.statusText}</span>`;
  }

  chatHeader.className = `chat-header ${isPrivate ? 'private' : ''}`;
  chatHeader.innerHTML = `
    ${avatarHTML}
    <div class="header-info">
      <span class="header-name">${activeChat.name}</span>
      <div class="header-status">${statusHTML}</div>
    </div>
    <div class="header-actions">
      <i data-lucide="users" class="participants-btn" onclick="toggleParticipants()" title="Participantes"></i>
      <i data-lucide="search" title="Buscar" onclick="toggleChatSearch()" style="cursor:pointer;"></i>
    </div>
  `;
  refreshIcons();
}

// ===== CHAT SEARCH =====
function toggleChatSearch() {
  const isVisible = chatSearchBar.style.display !== 'none';
  if (isVisible) {
    closeChatSearch();
  } else {
    chatSearchBar.style.display = 'flex';
    chatSearchTerm = '';
    chatSearchInput.value = '';
    chatSearchCount.textContent = '';
    renderMessages();
    updateParticipantsPanelTop();
    setTimeout(() => chatSearchInput.focus(), 50);
  }
}

function closeChatSearch() {
  chatSearchBar.style.display = 'none';
  chatSearchTerm = '';
  chatSearchInput.value = '';
  chatSearchCount.textContent = '';
  renderMessages();
  updateParticipantsPanelTop();
}

function updateParticipantsPanelTop() {
  const searchOpen = chatSearchBar.style.display !== 'none';
  const offset = searchOpen ? 106 : 60;
  participantsPanel.style.top = offset + 'px';
  participantsPanel.style.height = `calc(100% - ${offset}px)`;
}

chatSearchClose.addEventListener('click', closeChatSearch);

chatSearchInput.addEventListener('input', () => {
  chatSearchTerm = chatSearchInput.value.trim();
  renderMessages();
  if (chatSearchTerm) {
    const matches = messagesArea.querySelectorAll('mark.chat-highlight');
    chatSearchCount.textContent = matches.length ? `${matches.length} resultado${matches.length > 1 ? 's' : ''}` : 'Sin resultados';
    if (matches.length) matches[0].scrollIntoView({ behavior: 'smooth', block: 'center' });
  } else {
    chatSearchCount.textContent = '';
  }
});

function highlightText(text, term) {
  if (!term) return text;
  const escaped = term.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const regex = new RegExp(`(${escaped})`, 'gi');
  return text.replace(regex, '<mark class="chat-highlight">$1</mark>');
}

// ===== RENDER MESSAGES =====
function renderMessages() {
  if (!activeChat) return;

  let html = `<div class="date-row"><span class="date-badge">Hoy</span></div>`;

  activeChat.messages.forEach(msg => {
    // Insert unread divider before first unread message
    if (activeChat.firstUnreadMsgId && msg.id === activeChat.firstUnreadMsgId) {
      html += `<div class="unread-divider">
        <span class="unread-divider-label">${activeChat.unread} mensaje${activeChat.unread !== 1 ? 's' : ''} no leído${activeChat.unread !== 1 ? 's' : ''}</span>
      </div>`;
    }

    const isSelected = selectionMode && selectedMsgIds.has(msg.id);
    const selClass = selectionMode ? ' selection-mode' : '';
    const selectedClass = isSelected ? ' selected' : '';
    const checkboxHTML = selectionMode ? `<div class="msg-checkbox"></div>` : '';
    const onClickRow = selectionMode ? `onclick="toggleMsgSelect('${msg.id}')"` : `ondblclick="startReply('${msg.id}')"`;
    const reactionsHTML = msg.reactions && msg.reactions.length
      ? `<div class="bubble-reactions">${msg.reactions.map(r => `<span class="bubble-reaction" onclick="removeReaction('${msg.id}', '${r}')">${r}</span>`).join('')}</div>`
      : '';

    const replyQuoteHTML = msg.replyTo
      ? `<div class="reply-quote ${msg.replyTo.type === 'sent' ? 'self' : 'other'}" onclick="scrollToMsg('${msg.replyTo.id}')">
           <div class="reply-quote-accent"></div>
           <div class="reply-quote-body">
             <span class="reply-quote-sender ${msg.replyTo.type === 'sent' ? 'self' : 'other'}">${msg.replyTo.sender}</span>
             <span class="reply-quote-text">${msg.replyTo.text}</span>
           </div>
         </div>`
      : '';

    const forwardedLabelHTML = msg.forwarded
      ? `<div class="bubble-forwarded-label"><svg xmlns="http://www.w3.org/2000/svg" width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="15 17 20 12 15 7"/><path d="M4 18v-2a4 4 0 0 1 4-4h12"/></svg>Reenviado</div>`
      : '';

    if (msg.type === 'received') {
      if (msg.deletedForAll) {
        html += `
          <div class="message-row received${selClass}${selectedClass}" id="msg-${msg.id}" data-msg-id="${msg.id}" ${onClickRow}>
            ${checkboxHTML}
            <div class="bubble-container">
              <div class="bubble bubble-received bubble-deleted">
                <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14H6L5 6"/><path d="M10 11v6"/><path d="M14 11v6"/><path d="M9 6V4h6v2"/></svg>
                <span>Este mensaje fue eliminado</span>
              </div>
            </div>
          </div>`;
        return;
      }
      html += `
        <div class="message-row received${msg.reactions && msg.reactions.length ? ' has-reactions' : ''}${selClass}${selectedClass}" id="msg-${msg.id}" data-msg-id="${msg.id}" ${onClickRow}>
          ${checkboxHTML}
          <div class="bubble-container">
            <div class="bubble bubble-received">
              ${forwardedLabelHTML}
              ${replyQuoteHTML}
              <span class="bubble-text">${highlightText(msg.text, chatSearchTerm)}<span class="bubble-spacer"></span></span>
              <span class="bubble-time bubble-time-abs">${msg.time}</span>
            </div>
            <button class="msg-menu-btn" onclick="showMsgContextMenu(event, '${msg.id}')"><i data-lucide="chevron-down"></i></button>
            ${reactionsHTML}
          </div>
          <button class="msg-reaction-btn" onclick="showEmojiPicker(event, '${msg.id}')">
            <i data-lucide="smile-plus"></i>
          </button>
        </div>
      `;
    } else {
      let statusIcon = '';
      let statusClass = '';
      if (msg.status === 'sent') { statusIcon = '<i data-lucide="check"></i>'; statusClass = 'status-sent'; }
      else if (msg.status === 'delivered') { statusIcon = '<i data-lucide="check-check"></i>'; statusClass = 'status-delivered'; }
      else if (msg.status === 'read') { statusIcon = '<i data-lucide="check-check"></i>'; statusClass = 'status-read'; }

      if (msg.deletedForAll) {
        html += `
          <div class="message-row sent${selClass}${selectedClass}" id="msg-${msg.id}" data-msg-id="${msg.id}" ${onClickRow}>
            ${checkboxHTML}
            <div class="bubble-container">
              <div class="bubble bubble-sent bubble-deleted">
                <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14H6L5 6"/><path d="M10 11v6"/><path d="M14 11v6"/><path d="M9 6V4h6v2"/></svg>
                <span>Eliminaste este mensaje</span>
              </div>
            </div>
          </div>`;
        return;
      }

      html += `
        <div class="message-row sent${msg.reactions && msg.reactions.length ? ' has-reactions' : ''}${selClass}${selectedClass}" id="msg-${msg.id}" data-msg-id="${msg.id}" ${onClickRow}>
          ${checkboxHTML}
          <button class="msg-reaction-btn" onclick="showEmojiPicker(event, '${msg.id}')">
            <i data-lucide="smile-plus"></i>
          </button>
          <div class="bubble-container">
            <div class="bubble bubble-sent">
              ${forwardedLabelHTML}
              ${replyQuoteHTML}
              <span class="bubble-text">${highlightText(msg.text, chatSearchTerm)}<span class="bubble-spacer"></span></span>
              <div class="bubble-meta bubble-meta-abs">
                <span class="bubble-time">${msg.time}</span>
                <span class="bubble-status ${statusClass}">${statusIcon}</span>
              </div>
            </div>
            <button class="msg-menu-btn sent" onclick="showMsgContextMenu(event, '${msg.id}')"><i data-lucide="chevron-down"></i></button>
            ${reactionsHTML}
          </div>
        </div>
      `;
    }
  });

  messagesArea.innerHTML = html;
  refreshIcons();
}

// ===== EMOJI REACTIONS =====
let currentReactionMsgId = null;

function buildEmojiPickerHTML(msgId, showAll) {
  const list = showAll ? ALL_EMOJIS : EMOJIS;
  const buttons = list.map(e =>
    '<button class="emoji-option" onclick="addReaction(\'' + msgId + '\', \'' + e + '\')">' + e + '</button>'
  ).join('');
  const more = showAll ? '' : '<button class="emoji-picker-more" onclick="expandEmojiPicker(\'' + msgId + '\')" title="Más"><i data-lucide="plus"></i></button>';
  return buttons + more;
}

function expandEmojiPicker(msgId) {
  event && event.stopPropagation && event.stopPropagation();
  emojiPicker.innerHTML = buildEmojiPickerHTML(msgId, true);
  emojiPicker.style.borderRadius = '14px';
  emojiPicker.style.flexWrap = 'wrap';
  emojiPicker.style.width = '240px';
  emojiPicker.style.padding = '8px';
}

function resetEmojiPickerStyle() {
  emojiPicker.style.borderRadius = '';
  emojiPicker.style.flexWrap = '';
  emojiPicker.style.width = '';
  emojiPicker.style.padding = '';
}

function showEmojiPicker(event, msgId) {
  event.stopPropagation();
  currentReactionMsgId = msgId;
  resetEmojiPickerStyle();
  emojiPicker.innerHTML = buildEmojiPickerHTML(msgId, false);

  const rect = event.currentTarget.getBoundingClientRect();
  emojiPicker.style.left = Math.min(rect.left, window.innerWidth - 360) + 'px';
  emojiPicker.style.top = (rect.top - 50) + 'px';
  emojiPicker.classList.add('visible');
  refreshIcons();
}

function openEmojiPickerForMsg(msgId) {
  currentReactionMsgId = msgId;
  resetEmojiPickerStyle();
  emojiPicker.innerHTML = buildEmojiPickerHTML(msgId, false);

  const row = document.getElementById('msg-' + msgId);
  if (row) {
    const bubble = row.querySelector('.bubble');
    const ref = bubble || row;
    const rect = ref.getBoundingClientRect();
    const pickerW = 370;
    const pickerH = 60;
    let left = rect.left + 24;
    if (left + pickerW > window.innerWidth - 8) left = window.innerWidth - pickerW - 8;
    if (left < 8) left = 8;
    const top = rect.top - pickerH + 4;
    emojiPicker.style.left = left + 'px';
    emojiPicker.style.top = (top < 8 ? rect.bottom + 2 : top) + 'px';
  }
  emojiPicker.classList.add('visible');
  refreshIcons();
}

function addReaction(msgId, emoji) {
  if (!activeChat) return;
  const msg = activeChat.messages.find(m => m.id === msgId);
  if (!msg) return;
  if (!msg.reactions) msg.reactions = [];
  if (!msg.reactions.includes(emoji)) {
    msg.reactions.push(emoji);
  }
  emojiPicker.classList.remove('visible');
  renderMessages();
}

function removeReaction(msgId, emoji) {
  if (!activeChat) return;
  const msg = activeChat.messages.find(m => m.id === msgId);
  if (!msg || !msg.reactions) return;
  msg.reactions = msg.reactions.filter(r => r !== emoji);
  renderMessages();
}

// ===== SEND MESSAGE =====
function sendMessage() {
  const text = messageInput.value.trim();
  if (!text || !activeChat) return;

  const now = new Date();
  const time = now.getHours().toString().padStart(2, '0') + ':' + now.getMinutes().toString().padStart(2, '0');
  const id = 'msg' + (++msgIdCounter);

  const newMsg = { id, type: 'sent', text, time, status: 'sent', reactions: [] };
  if (replyingTo) {
    newMsg.replyTo = { ...replyingTo };
  }
  activeChat.messages.push(newMsg);
  clearReply();

  // Clear draft and update last message
  delete activeChat.draft;
  if (activeChat.type !== 'private') {
    activeChat.lastMessage = text;
    activeChat.time = time;
  }

  messageInput.value = '';
  renderMessages();
  renderChatList();

  const msgIndex = activeChat.messages.length - 1;
  const chatRef = activeChat;
  setTimeout(() => {
    if (chatRef.messages[msgIndex]) {
      chatRef.messages[msgIndex].status = 'delivered';
      if (activeChat && activeChat.id === chatRef.id) renderMessages();
    }
  }, 1500);
  setTimeout(() => {
    if (chatRef.messages[msgIndex]) {
      chatRef.messages[msgIndex].status = 'read';
      if (activeChat && activeChat.id === chatRef.id) renderMessages();
    }
  }, 4000);
}

sendBtn.addEventListener('click', sendMessage);
messageInput.addEventListener('keydown', e => { if (e.key === 'Enter') sendMessage(); });

// ===== INPUT EMOJI PICKER =====
const INPUT_EMOJIS = [
  '😀','😂','😍','🥰','😎','🤔','😅','🙏','👍','👎','❤️','🔥','✅','🎉','🚀',
  '💯','👀','😢','😮','😡','🤣','😇','🥳','😴','🤯','💪','🙌','✌️','👏','🫡',
  '😬','🫠','🤝','💬','📌','📎','🗓️','📊','📈','📉','💡','⚡','🎯','🏆','🌟'
];

inputEmojiBtn.addEventListener('click', (e) => {
  e.stopPropagation();
  const isVisible = inputEmojiPicker.classList.contains('visible');
  if (isVisible) {
    inputEmojiPicker.classList.remove('visible');
    return;
  }
  inputEmojiPicker.innerHTML = INPUT_EMOJIS.map(em =>
    `<button class="emoji-option" data-emoji="${em}">${em}</button>`
  ).join('');
  inputEmojiPicker.querySelectorAll('.emoji-option').forEach(btn => {
    btn.addEventListener('click', (ev) => {
      ev.stopPropagation();
      const emoji = btn.dataset.emoji;
      const start = messageInput.selectionStart;
      const end = messageInput.selectionEnd;
      const val = messageInput.value;
      messageInput.value = val.slice(0, start) + emoji + val.slice(end);
      messageInput.focus();
      messageInput.setSelectionRange(start + emoji.length, start + emoji.length);
      inputEmojiPicker.classList.remove('visible');
    });
  });
  const rect = inputEmojiBtn.getBoundingClientRect();
  const pickerH = 230;
  const topPos = Math.max(8, rect.top - pickerH - 8);
  inputEmojiPicker.style.left = rect.left + 'px';
  inputEmojiPicker.style.top = topPos + 'px';
  inputEmojiPicker.style.bottom = 'auto';
  inputEmojiPicker.classList.add('visible');
});

// ===== PARTICIPANTS =====
function toggleParticipants() {
  participantsOpen ? closeParticipants() : openParticipants();
}

function openParticipants() {
  if (!activeChat || activeChat.type !== 'private') return;
  participantsOpen = true;
  participantsPanel.classList.add('open');
  messagesArea.classList.add('shifted');
  updateParticipantsPanelTop();
  renderParticipants();
}

function closeParticipants() {
  participantsOpen = false;
  participantsPanel.classList.remove('open');
  messagesArea.classList.remove('shifted');
}

closeParticipantsBtn.addEventListener('click', closeParticipants);

function renderParticipants() {
  if (!activeChat || !activeChat.participants) return;

  const admins = activeChat.participants.filter(p => p.role === 'admin');
  const members = activeChat.participants.filter(p => p.role === 'member');
  const bots = activeChat.participants.filter(p => p.type === 'bot');

  let html = '';

  if (admins.length) {
    html += `<span class="participants-section-title">ADMINISTRADOR</span>`;
    admins.forEach(p => { html += renderParticipantRow(p); });
  }
  if (members.length) {
    html += `<span class="participants-section-title">MIEMBROS</span>`;
    members.forEach(p => { html += renderParticipantRow(p); });
  }
  if (bots.length) {
    html += `<span class="participants-section-title">SISTEMA</span>`;
    bots.forEach(p => {
      html += `
        <div class="participant-row">
          <div class="participant-avatar-bot">
            <i data-lucide="bot"></i>
            <span class="status-dot online"></span>
          </div>
          <div class="participant-info">
            <div class="participant-name-row">
              <span class="participant-name">${p.name}</span>
              ${p.verified ? '<i data-lucide="badge-check" class="participant-verified"></i>' : ''}
            </div>
            <span class="participant-desc">Descripcion</span>
          </div>
        </div>
      `;
    });
  }
  participantsList.innerHTML = html;
  refreshIcons();
}

function renderParticipantRow(p) {
  return `
    <div class="participant-row">
      <div class="participant-avatar" style="background:${p.color}">
        <span class="avatar-initials">${p.initials}</span>
        <span class="status-dot ${p.online ? 'online' : 'offline'}"></span>
      </div>
      <div class="participant-info">
        <span class="participant-name">${p.name}</span>
        <span class="participant-desc">Descripcion</span>
      </div>
    </div>
  `;
}

// ===== CONTEXT MENU =====
let activeContextMenuChatId = null;
let viewingArchived = false;

function muteChat(chatId) {
  const chat = chats.find(c => c.id === chatId);
  if (!chat) return;
  chat.muted = !chat.muted;
  renderChatList();
}

function markUnreadChat(chatId) {
  const chat = chats.find(c => c.id === chatId);
  if (!chat) return;
  chat.manualUnread = !chat.manualUnread;
  renderChatList();
}

let deletePendingChatId = null;
function deleteChatConfirm(chatId) {
  const chat = chats.find(c => c.id === chatId);
  if (!chat) return;
  deletePendingChatId = chatId;
  document.getElementById('deleteChatDesc').textContent =
    `Se eliminará la conversación con ${chat.name}. Esta acción no se puede deshacer.`;
  document.getElementById('deleteChatOverlay').style.display = 'flex';
  refreshIcons();
}

function deleteChat() {
  if (!deletePendingChatId) return;
  const idx = chats.findIndex(c => c.id === deletePendingChatId);
  if (idx !== -1) chats.splice(idx, 1);
  if (activeChat && activeChat.id === deletePendingChatId) {
    activeChat = null;
    document.getElementById('chatView').style.display = 'none';
    document.getElementById('emptyState').style.display = '';
  }
  deletePendingChatId = null;
  document.getElementById('deleteChatOverlay').style.display = 'none';
  renderChatList();
}

function pinChat(chatId) {
  const chat = chats.find(c => c.id === chatId);
  if (!chat) return;
  if (chat.pinned) {
    chat.pinned = false;
    delete chat.pinOrder;
  } else {
    const pinnedCount = chats.filter(c => c.pinned).length;
    if (pinnedCount >= 3) {
      showToastInfo('Solo podés fijar hasta 3 chats');
      return;
    }
    chat.pinned = true;
    chat.pinOrder = Date.now();
  }
  renderChatList();
}

function showToastInfo(msg) {
  const el = document.getElementById('undoToast');
  const textEl = document.getElementById('undoToastText');
  const bar = document.getElementById('undoToastBar');
  const btn = document.getElementById('undoToastBtn');
  if (!el) return;
  clearTimeout(window._infoToastTimer);
  textEl.textContent = msg;
  btn.style.display = 'none';
  bar.style.transition = 'none';
  bar.style.width = '100%';
  el.style.display = 'flex';
  requestAnimationFrame(() => requestAnimationFrame(() => {
    bar.style.transition = 'width 3s linear';
    bar.style.width = '0%';
  }));
  window._infoToastTimer = setTimeout(() => {
    el.style.display = 'none';
    btn.style.display = '';
  }, 3000);
}

function archiveChat(chatId) {
  const chat = chats.find(c => c.id === chatId);
  if (!chat) return;
  chat.archived = !chat.archived;
  // If we just archived the active chat, go back to main view
  if (chat.archived && activeChat && activeChat.id === chatId) {
    activeChat = null;
    chatView.style.display = 'none';
    emptyState.style.display = 'flex';
  }
  // If no more archived chats while viewing archived, exit archived view
  const archivedChats = chats.filter(c => c.archived);
  if (viewingArchived && archivedChats.length === 0) viewingArchived = false;
  renderChatList();
}

function showContextMenu(event, chatId) {
  event.preventDefault();
  event.stopPropagation();

  if (contextMenu.classList.contains('visible') && activeContextMenuChatId === chatId) {
    contextMenu.classList.remove('visible');
    activeContextMenuChatId = null;
    return;
  }

  activeContextMenuChatId = chatId;

  // Update archive label dynamically
  const chat = chats.find(c => c.id === chatId);
  const archiveItem = contextMenu.querySelector('[data-action="archive"]');
  if (archiveItem && chat) {
    archiveItem.querySelector('span').textContent = chat.archived ? 'Desarchivar chat' : 'Archivar chat';
    const icon = archiveItem.querySelector('i, svg');
    if (icon) icon.setAttribute('data-lucide', chat.archived ? 'archive-restore' : 'archive');
  }

  const muteItem = contextMenu.querySelector('[data-action="mute"]');
  if (muteItem && chat) {
    muteItem.querySelector('span').textContent = chat.muted ? 'Activar notificaciones' : 'Silenciar notificaciones';
    const muteIcon = muteItem.querySelector('i, svg');
    if (muteIcon) muteIcon.setAttribute('data-lucide', chat.muted ? 'bell' : 'bell-off');
  }

  const pinItem = contextMenu.querySelector('[data-action="pin"]');
  if (pinItem && chat) {
    pinItem.querySelector('span').textContent = chat.pinned ? 'Desfijar chat' : 'Fijar chat';
    const pinIcon = pinItem.querySelector('i, svg');
    if (pinIcon) pinIcon.setAttribute('data-lucide', chat.pinned ? 'pin-off' : 'pin');
  }

  const unreadItem = contextMenu.querySelector('[data-action="unread"]');
  if (unreadItem && chat) {
    unreadItem.querySelector('span').textContent = chat.manualUnread ? 'Marcar como leído' : 'Marcar como no leído';
    const unreadIcon = unreadItem.querySelector('i, svg');
    if (unreadIcon) unreadIcon.setAttribute('data-lucide', chat.manualUnread ? 'message-circle-check' : 'message-circle-off');
  }

  const menuW = 210;
  const menuH = 220;
  let left = event.clientX;
  let top = event.clientY;
  if (left + menuW > window.innerWidth) left = window.innerWidth - menuW - 8;
  if (top + menuH > window.innerHeight) top = window.innerHeight - menuH - 8;
  contextMenu.style.left = left + 'px';
  contextMenu.style.top = top + 'px';
  contextMenu.classList.add('visible');
  refreshIcons();
}

// Context menu item click delegation
contextMenu.addEventListener('click', e => {
  e.stopPropagation();
  const item = e.target.closest('[data-action]');
  if (!item || !activeContextMenuChatId) return;
  const action = item.dataset.action;
  const chatId = activeContextMenuChatId;
  contextMenu.classList.remove('visible');
  activeContextMenuChatId = null;
  if (action === 'archive') archiveChat(chatId);
  if (action === 'mute')    muteChat(chatId);
  if (action === 'pin')     pinChat(chatId);
  if (action === 'unread')  markUnreadChat(chatId);
  if (action === 'delete')  deleteChatConfirm(chatId);
});

// ===== MESSAGE CONTEXT MENU =====
const msgContextMenu = document.getElementById('msgContextMenu');

const MSG_MENU_ITEMS = [
  { label: 'Responder',          icon: 'corner-up-left' },
  { label: 'Reaccionar',         icon: 'smile' },
  { label: 'Fijar',              icon: 'pin' },
  { label: 'Reenviar',           icon: 'share-2' },
  { label: 'Copiar',             icon: 'copy' },
  { label: 'Info.',              icon: 'info' },
  { type: 'separator' },
  { label: 'Eliminar',           icon: 'trash-2',  danger: true },
  { type: 'separator' },
  { label: 'Seleccionar mensajes', icon: 'circle-check' }
];

function showMsgContextMenu(event, msgId) {
  event.stopPropagation();
  const isPinned = activeChat && activeChat.pinnedMsgId === msgId;

  const items = MSG_MENU_ITEMS.map(item => {
    if (item.label === 'Fijar') return isPinned ? { label: 'Desfijar', icon: 'pin-off' } : item;
    return item;
  });

  msgContextMenu.innerHTML = items.map(item => {
    if (item.type === 'separator') return `<div class="msg-context-separator"></div>`;
    return `<div class="msg-context-item${item.danger ? ' danger' : ''}" onclick="handleMsgMenuItem('${msgId}', '${item.label}')">
      <i data-lucide="${item.icon}"></i>
      <span>${item.label}</span>
    </div>`;
  }).join('');

  const rect = event.currentTarget.getBoundingClientRect();
  const menuW = 200;
  const menuH = 340;
  let left = rect.right + 4;
  let top = rect.bottom;
  if (left + menuW > window.innerWidth) left = rect.left - menuW - 4;
  if (top + menuH > window.innerHeight) top = window.innerHeight - menuH - 8;

  msgContextMenu.style.left = left + 'px';
  msgContextMenu.style.top = top + 'px';
  msgContextMenu.classList.add('visible');
  refreshIcons();
}

function handleMsgMenuItem(msgId, action) {
  msgContextMenu.classList.remove('visible');
  if (action === 'Copiar') {
    const msg = activeChat && activeChat.messages.find(m => m.id === msgId);
    if (msg) navigator.clipboard.writeText(msg.text).catch(() => {});
  } else if (action === 'Responder') {
    startReply(msgId);
  } else if (action === 'Reaccionar') {
    setTimeout(() => openEmojiPickerForMsg(msgId), 0);
  } else if (action === 'Fijar' || action === 'Desfijar') {
    pinMsg(msgId);
  } else if (action === 'Reenviar') {
    enterSelectionMode(msgId);
  } else if (action === 'Info.') {
    openMsgInfo(msgId);
  } else if (action === 'Eliminar') {
    openDeleteConfirm(msgId);
  } else if (action === 'Seleccionar mensajes') {
    enterSelectionMode(msgId);
  }
}

// ===== SELECTION MODE =====
const selectionHeader = document.getElementById('selectionHeader');
const selectionCount = document.getElementById('selectionCount');
const inputBar = document.getElementById('inputBar');
const selectionActionBar = document.getElementById('selectionActionBar');
const selForwardBtn = document.getElementById('selForwardBtn');
const selDeleteBtn = document.getElementById('selDeleteBtn');

function enterSelectionMode(firstMsgId) {
  selectionMode = true;
  selectedMsgIds = new Set();
  if (firstMsgId) selectedMsgIds.add(firstMsgId);
  document.getElementById('chatHeader').style.display = 'none';
  selectionHeader.style.display = 'flex';
  inputBar.style.display = 'none';
  selectionActionBar.style.display = 'flex';
  messagesArea.classList.add('selecting');
  updateSelectionUI();
  renderMessages();
}

function exitSelectionMode() {
  selectionMode = false;
  selectedMsgIds = new Set();
  document.getElementById('chatHeader').style.display = '';
  selectionHeader.style.display = 'none';
  inputBar.style.display = '';
  selectionActionBar.style.display = 'none';
  messagesArea.classList.remove('selecting');
  renderMessages();
}

function toggleMsgSelect(msgId) {
  if (!selectionMode) return;
  if (selectedMsgIds.has(msgId)) selectedMsgIds.delete(msgId);
  else selectedMsgIds.add(msgId);
  updateSelectionUI();
  renderMessages();
}

function updateSelectionUI() {
  const n = selectedMsgIds.size;
  selectionCount.textContent = n === 0 ? '0 seleccionados' : n === 1 ? '1 mensaje' : `${n} mensajes`;
  selForwardBtn.disabled = n === 0;
  selDeleteBtn.disabled = n === 0;
}

document.getElementById('selectionCancelBtn').addEventListener('click', exitSelectionMode);

selForwardBtn.addEventListener('click', () => {
  if (selectedMsgIds.size === 0) return;
  const ids = [...selectedMsgIds];
  exitSelectionMode();
  openForwardModal(ids);
});

selDeleteBtn.addEventListener('click', () => {
  if (selectedMsgIds.size === 0) return;
  const ids = [...selectedMsgIds];
  exitSelectionMode();
  openDeleteConfirm(ids);
});

// ===== PINNED MESSAGE =====
const pinnedBanner = document.getElementById('pinnedBanner');
const pinnedBannerText = document.getElementById('pinnedBannerText');

function pinMsg(msgId) {
  if (!activeChat) return;
  activeChat.pinnedMsgId = activeChat.pinnedMsgId === msgId ? null : msgId;
  renderPinnedBanner();
}

function renderPinnedBanner() {
  if (!activeChat || !activeChat.pinnedMsgId) {
    pinnedBanner.style.display = 'none';
    return;
  }
  const msg = activeChat.messages.find(m => m.id === activeChat.pinnedMsgId);
  if (!msg) { pinnedBanner.style.display = 'none'; return; }
  pinnedBannerText.textContent = msg.text;
  pinnedBanner.style.display = 'flex';
  refreshIcons();
}

pinnedBanner.addEventListener('click', (e) => {
  if (e.target.closest('#pinnedBannerClose')) return;
  if (activeChat && activeChat.pinnedMsgId) scrollToMsg(activeChat.pinnedMsgId);
});
document.getElementById('pinnedBannerClose').addEventListener('click', (e) => {
  e.stopPropagation();
  if (activeChat) activeChat.pinnedMsgId = null;
  renderPinnedBanner();
});

// ===== FORWARD MODAL =====
const forwardModal = document.getElementById('forwardModal');
let forwardMsgIds = [];
let forwardSelected = new Set();

function openForwardModal(msgIdOrIds) {
  forwardMsgIds = Array.isArray(msgIdOrIds) ? msgIdOrIds : [msgIdOrIds];
  forwardSelected.clear();
  renderForwardList('');
  forwardModal.classList.add('visible');
}

function renderForwardList(filter) {
  const contacts = chats.filter(c => !c.orderType);
  const filtered = filter
    ? contacts.filter(c => c.name.toLowerCase().includes(filter.toLowerCase()))
    : contacts;

  document.getElementById('forwardContactList').innerHTML = filtered.map(c => {
    const sel = forwardSelected.has(c.id);
    const initials = c.avatar && c.avatar.text ? c.avatar.text
      : (c.name || '?').split(' ').map(w => w[0]).join('').substring(0, 2);
    const color = c.avatar && c.avatar.color ? c.avatar.color : '#555';
    return `<div class="new-chat-item ${sel ? 'selected' : ''}" onclick="toggleForwardContact('${c.id}', '${(filter||'').replace(/'/g,"\\'")}')">
      <div class="avatar" style="background:${color}; width:40px; height:40px; min-width:40px; border-radius:20px; display:flex; align-items:center; justify-content:center; font-size:13px; font-weight:600; color:#fff;">${initials}</div>
      <div style="flex:1; min-width:0;">
        <div style="font-size:13.5px; font-weight:500; color:rgba(255,255,255,0.88);">${c.name}</div>
      </div>
      ${sel ? '<i data-lucide="check" class="forward-check"></i>' : ''}
    </div>`;
  }).join('') || '<div style="padding:20px;text-align:center;color:#8B8D91;font-size:13px;">Sin contactos</div>';
  refreshIcons();
}

function toggleForwardContact(chatId, filter) {
  if (forwardSelected.has(chatId)) forwardSelected.delete(chatId);
  else forwardSelected.add(chatId);
  renderForwardList(filter);
}

document.getElementById('forwardModalClose').addEventListener('click', () => forwardModal.classList.remove('visible'));
document.getElementById('forwardSearch').addEventListener('input', e => renderForwardList(e.target.value));
document.getElementById('forwardSendBtn').addEventListener('click', () => {
  if (!forwardMsgIds.length || forwardSelected.size === 0) return;
  const allMsgs = chats.flatMap(c => c.messages);
  const now = new Date();
  const time = now.getHours().toString().padStart(2,'0') + ':' + now.getMinutes().toString().padStart(2,'0');
  forwardSelected.forEach(chatId => {
    const chat = chats.find(c => c.id === chatId);
    if (!chat) return;
    forwardMsgIds.forEach(msgId => {
      const srcMsg = allMsgs.find(m => m.id === msgId);
      if (!srcMsg) return;
      chat.messages.push({ id: 'msg'+(++msgIdCounter), type:'sent', text:srcMsg.text, time, status:'sent', reactions:[], forwarded:true });
      chat.lastMessage = '↪ ' + srcMsg.text;
    });
    chat.time = time;
    chat.unread = 0;
  });
  forwardModal.classList.remove('visible');
  forwardSelected.clear();
  renderChatList();
  if (activeChat) renderMessages();
});
forwardModal.addEventListener('click', e => { if (e.target === forwardModal) forwardModal.classList.remove('visible'); });

// ===== INFO PANEL =====
const msgInfoPanel = document.getElementById('msgInfoPanel');

function addMinutes(timeStr, mins) {
  const [h, m] = timeStr.split(':').map(Number);
  const total = h * 60 + m + mins;
  return String(Math.floor(total/60) % 24).padStart(2,'0') + ':' + String(total % 60).padStart(2,'0');
}

function openMsgInfo(msgId) {
  const msg = activeChat && activeChat.messages.find(m => m.id === msgId);
  if (!msg) return;
  const sent = msg.time;
  const delivered = ['delivered','read'].includes(msg.status) ? addMinutes(sent, 1) : null;
  const read = msg.status === 'read' ? addMinutes(sent, 3) : null;

  document.getElementById('msgInfoBubble').innerHTML = `
    <div class="bubble-preview-text">${msg.text || ''}</div>
    <div class="bubble-preview-time">${sent}</div>
  `;

  document.getElementById('msgInfoBody').innerHTML = `
    <div class="msg-info-row">
      <div class="msg-info-icon"><i data-lucide="check"></i></div>
      <div class="msg-info-text">
        <span class="msg-info-label">Enviado</span>
        <span class="msg-info-value">${sent}</span>
      </div>
    </div>
    ${delivered ? `<div class="msg-info-row">
      <div class="msg-info-icon"><i data-lucide="check-check"></i></div>
      <div class="msg-info-text">
        <span class="msg-info-label">Recibido</span>
        <span class="msg-info-value">${delivered}</span>
      </div>
    </div>` : ''}
    ${read ? `<div class="msg-info-row">
      <div class="msg-info-icon read"><i data-lucide="check-check"></i></div>
      <div class="msg-info-text">
        <span class="msg-info-label">Le&iacute;do</span>
        <span class="msg-info-value">${read}</span>
      </div>
    </div>` : ''}
  `;
  msgInfoPanel.classList.add('open');
  refreshIcons();
}

document.getElementById('msgInfoClose').addEventListener('click', () => msgInfoPanel.classList.remove('open'));


// ===== DELETE CONFIRM =====
const deleteConfirmOverlay = document.getElementById('deleteConfirmOverlay');
const undoToast = document.getElementById('undoToast');
const undoToastText = document.getElementById('undoToastText');
const undoToastBtn = document.getElementById('undoToastBtn');
const undoToastBar = document.getElementById('undoToastBar');
let deletePendingMsgIds = [];
let undoBackup = null; // { chatId, entries: [{index, msg}] }
let undoTimer = null;
let undoBarTimer = null;

function openDeleteConfirm(msgIdOrIds) {
  deletePendingMsgIds = Array.isArray(msgIdOrIds) ? msgIdOrIds : [msgIdOrIds];
  deleteConfirmOverlay.style.display = 'flex';
  refreshIcons();
}

function doDelete(scope) {
  if (!deletePendingMsgIds.length || !activeChat) return;
  deleteConfirmOverlay.style.display = 'none';

  if (scope === 'all') {
    // Mark messages as deleted-for-all (tombstone visible to both sides)
    deletePendingMsgIds.forEach(id => {
      const msg = activeChat.messages.find(m => m.id === id);
      if (msg) msg.deletedForAll = true;
    });
    deletePendingMsgIds = [];
    renderMessages();
  } else {
    // Delete only for me — save backup for undo
    const entries = [];
    deletePendingMsgIds.forEach(id => {
      const idx = activeChat.messages.findIndex(m => m.id === id);
      if (idx !== -1) entries.push({ index: idx, msg: activeChat.messages[idx] });
    });
    // Remove in reverse order so indexes stay valid
    entries.slice().reverse().forEach(e => activeChat.messages.splice(e.index, 1));
    const n = entries.length;
    undoBackup = { chatId: activeChat.id, entries };
    deletePendingMsgIds = [];
    renderMessages();
    showUndoToast(n === 1 ? 'Mensaje eliminado' : `${n} mensajes eliminados`);
  }
}

function showUndoToast(label) {
  clearTimeout(undoTimer);
  cancelAnimationFrame(undoBarTimer);
  undoToastText.textContent = label;
  undoToastBar.style.transition = 'none';
  undoToastBar.style.width = '100%';
  undoToast.style.display = 'flex';
  // Start shrink animation
  requestAnimationFrame(() => {
    requestAnimationFrame(() => {
      undoToastBar.style.transition = 'width 5s linear';
      undoToastBar.style.width = '0%';
    });
  });
  undoTimer = setTimeout(() => {
    undoToast.style.display = 'none';
    undoBackup = null;
  }, 5000);
}

undoToastBtn.addEventListener('click', () => {
  clearTimeout(undoTimer);
  undoToast.style.display = 'none';
  if (!undoBackup) return;
  const chat = chats.find(c => c.id === undoBackup.chatId);
  if (!chat) { undoBackup = null; return; }
  // Re-insert messages at their original positions
  undoBackup.entries.forEach(e => chat.messages.splice(e.index, 0, e.msg));
  undoBackup = null;
  if (activeChat && activeChat.id === chat.id) renderMessages();
});

deleteConfirmOverlay.addEventListener('click', e => {
  if (e.target === deleteConfirmOverlay) deleteConfirmOverlay.style.display = 'none';
});

// ===== REPLY STATE =====
let replyingTo = null;

const replyBar = document.getElementById('replyBar');
const replyBarSender = document.getElementById('replyBarSender');
const replyBarText = document.getElementById('replyBarText');
const replyBarAccent = document.getElementById('replyBarAccent');

function startReply(msgId) {
  if (!activeChat) return;
  const msg = activeChat.messages.find(m => m.id === msgId);
  if (!msg) return;
  replyingTo = { id: msgId, text: msg.text, sender: msg.type === 'sent' ? 'Tú' : (activeChat.name || 'Contacto'), type: msg.type };
  replyBarSender.textContent = replyingTo.sender;
  replyBarSender.style.color = replyingTo.type === 'sent' ? '#00D4FF' : '#4ADE80';
  replyBarAccent.style.background = replyingTo.type === 'sent' ? '#00D4FF' : '#4ADE80';
  replyBarText.textContent = replyingTo.text;
  replyBar.style.display = 'flex';
  messageInput.focus();
  refreshIcons();
}

function clearReply() {
  replyingTo = null;
  replyBar.style.display = 'none';
}

replyBarClose.addEventListener('click', clearReply);

function scrollToMsg(msgId) {
  const el = document.getElementById('msg-' + msgId);
  if (!el) return;
  el.scrollIntoView({ behavior: 'smooth', block: 'center' });
  el.classList.add('msg-highlight');
  setTimeout(() => el.classList.remove('msg-highlight'), 1500);
}

// ===== FILTERS =====
const filterChips = document.querySelectorAll('.chip[data-filter]');
let activeDropdownChip = null;

filterChips.forEach(chip => {
  chip.addEventListener('click', (e) => {
    e.stopPropagation();
    const filter = chip.dataset.filter;

    if (filter === 'grupo') {
      if (activeDropdownChip === chip && dropdownPopover.classList.contains('visible')) {
        dropdownPopover.classList.remove('visible');
        activeDropdownChip = null;
        return;
      }
      showGroupDropdown(chip);
      return;
    }

    if (filter === 'ordenes') {
      if (activeDropdownChip === chip && dropdownPopover.classList.contains('visible')) {
        dropdownPopover.classList.remove('visible');
        activeDropdownChip = null;
        return;
      }
      showOrderDropdown(chip);
      return;
    }

    // Toggle filter
    if (activeFilter === filter) {
      activeFilter = null;
      filterChips.forEach(c => c.classList.remove('chip-active'));
    } else {
      activeFilter = filter;
      filterChips.forEach(c => { if (c.dataset.filter !== 'grupo') c.classList.remove('chip-active'); });
      chip.classList.add('chip-active');
    }

    renderChatList();
  });
});

function showGroupDropdown(chip) {
  activeDropdownChip = chip;
  const rect = chip.getBoundingClientRect();
  const options = [
    { label: 'Todos los grupos', value: null },
    { label: 'Privados', value: 'privados' },
    { label: 'Generales', value: 'generales' },
    { label: 'Favoritos', value: 'favoritos' }
  ];

  dropdownPopover.innerHTML = options.map(opt =>
    `<div class="dropdown-item ${groupFilter !== null && groupFilter === opt.value ? 'active' : ''}" data-group-value="${opt.value}">${opt.label}</div>`
  ).join('');

  dropdownPopover.style.left = rect.left + 'px';
  dropdownPopover.style.top = (rect.bottom + 4) + 'px';
  dropdownPopover.classList.add('visible');

  // Attach click handlers
  dropdownPopover.querySelectorAll('.dropdown-item').forEach(item => {
    item.addEventListener('click', (e) => {
      e.stopPropagation();
      const val = item.dataset.groupValue;
      groupFilter = val === 'null' ? null : val;

      // Update chip visual
      const grupoChip = document.querySelector('.chip[data-filter="grupo"]');
      if (groupFilter) {
        grupoChip.classList.add('has-filter');
        grupoChip.innerHTML = `${item.textContent} <i data-lucide="chevron-down"></i>`;
      } else {
        grupoChip.classList.remove('has-filter');
        grupoChip.innerHTML = `Grupo <i data-lucide="chevron-down"></i>`;
      }
      refreshIcons();

      dropdownPopover.classList.remove('visible');
      activeDropdownChip = null;
      renderChatList();
    });
  });
}

function showOrderDropdown(chip) {
  activeDropdownChip = chip;
  const rect = chip.getBoundingClientRect();
  const options = [
    { label: 'Todas las órdenes', value: 'all' },
    { label: 'Order capture', value: 'order-capture' },
    { label: 'Flash orders', value: 'flash-orders' }
  ];

  dropdownPopover.innerHTML = options.map(opt =>
    `<div class="dropdown-item ${orderFilter === opt.value ? 'active' : ''}" data-order-value="${opt.value}">${opt.label}</div>`
  ).join('');

  dropdownPopover.style.left = rect.left + 'px';
  dropdownPopover.style.top = (rect.bottom + 4) + 'px';
  dropdownPopover.classList.add('visible');

  dropdownPopover.querySelectorAll('.dropdown-item').forEach(item => {
    item.addEventListener('click', (e) => {
      e.stopPropagation();
      const clicked = item.dataset.orderValue;

      // If clicking the already-active option → deselect and show contacts
      if (clicked === orderFilter) {
        orderFilter = null;
        const ordenesChip = document.querySelector('.chip[data-filter="ordenes"]');
        ordenesChip.classList.remove('has-filter');
        ordenesChip.innerHTML = `Órdenes <i data-lucide="chevron-down"></i>`;
        refreshIcons();
        dropdownPopover.classList.remove('visible');
        activeDropdownChip = null;
        renderChatList();
        return;
      }

      orderFilter = clicked;

      const ordenesChip = document.querySelector('.chip[data-filter="ordenes"]');
      const labelMap = { 'all': 'Órdenes', 'order-capture': 'Order capture', 'flash-orders': 'Flash orders' };
      ordenesChip.classList.add('has-filter');
      ordenesChip.innerHTML = `${labelMap[orderFilter]} <i data-lucide="chevron-down"></i>`;
      refreshIcons();

      dropdownPopover.classList.remove('visible');
      activeDropdownChip = null;
      renderChatList();
    });
  });
}

let selectedGroupMembers = new Set();
const newGroupName = document.getElementById('newGroupName');
const newGroupCreateBtn = document.getElementById('newGroupCreateBtn');

chipAdd.addEventListener('click', (e) => {
  e.stopPropagation();
  selectedGroupMembers.clear();
  newChatModal.classList.add('visible');
  newChatSearch.value = '';
  newGroupName.value = '';
  renderNewChatList();
  updateCreateBtn();
  setTimeout(() => newGroupName.focus(), 100);
});

newChatClose.addEventListener('click', () => {
  newChatModal.classList.remove('visible');
});

newChatModal.addEventListener('click', (e) => {
  if (e.target === newChatModal) newChatModal.classList.remove('visible');
});

newChatSearch.addEventListener('input', renderNewChatList);
newGroupName.addEventListener('input', updateCreateBtn);

function updateCreateBtn() {
  const hasName = newGroupName.value.trim().length > 0;
  const hasMembers = selectedGroupMembers.size > 0;
  newGroupCreateBtn.disabled = !(hasName && hasMembers);
}

function renderNewChatList() {
  const term = newChatSearch.value.toLowerCase();
  const contacts = chats.filter(c => c.type === 'normal');
  const filtered = term ? contacts.filter(c => c.name.toLowerCase().includes(term)) : contacts;

  newChatList.innerHTML = filtered.map(c => `
    <div class="new-chat-item ${selectedGroupMembers.has(c.id) ? 'selected' : ''}" data-chat-id="${c.id}">
      <div class="avatar" style="background:${c.avatar.color}">
        <span class="avatar-initials">${c.avatar.text}</span>
      </div>
      <span class="new-chat-item-name">${c.name}</span>
      <i data-lucide="check" class="check-icon"></i>
    </div>
  `).join('');

  refreshIcons();
  newChatList.querySelectorAll('.new-chat-item').forEach(el => {
    el.addEventListener('click', () => {
      const id = el.dataset.chatId;
      if (selectedGroupMembers.has(id)) {
        selectedGroupMembers.delete(id);
      } else {
        selectedGroupMembers.add(id);
      }
      renderNewChatList();
      updateCreateBtn();
    });
  });
}

newGroupCreateBtn.addEventListener('click', () => {
  const name = newGroupName.value.trim();
  if (!name || selectedGroupMembers.size === 0) return;

  const members = chats.filter(c => selectedGroupMembers.has(c.id));
  const participants = [
    { name: 'Yo', initials: 'YO', color: '#4A7C59', role: 'admin', online: true },
    ...members.map(m => ({
      name: m.name,
      initials: m.avatar.text,
      color: m.avatar.color,
      role: 'member',
      online: m.status === 'online'
    }))
  ];

  const newGroup = {
    id: 'group_' + Date.now(),
    name,
    type: 'private',
    group: 'privados',
    avatar: { type: 'lock' },
    status: 'online',
    statusColor: '#0093AC',
    subtitle: `${participants.length} participantes`,
    participants,
    messages: []
  };

  chats.unshift(newGroup);
  newChatModal.classList.remove('visible');
  renderChatList();
  selectChat(newGroup.id);
});

// ===== SEARCH =====
searchInput.addEventListener('input', renderChatList);

// ===== ARCHIVED BANNER =====
archivedBanner.addEventListener('click', () => {
  viewingArchived = true;
  renderChatList();
});

// ===== GLOBAL CLICKS =====
document.addEventListener('click', () => {
  contextMenu.classList.remove('visible');
  activeContextMenuChatId = null;
  msgContextMenu.classList.remove('visible');
  dropdownPopover.classList.remove('visible');
  activeDropdownChip = null;
  emojiPicker.classList.remove('visible');
  inputEmojiPicker.classList.remove('visible');
});

// ===== KEYBOARD =====
document.addEventListener('keydown', e => {
  if (e.key === 'Escape') {
    contextMenu.classList.remove('visible');
    activeContextMenuChatId = null;
    msgContextMenu.classList.remove('visible');
    dropdownPopover.classList.remove('visible');
    activeDropdownChip = null;
    emojiPicker.classList.remove('visible');
    inputEmojiPicker.classList.remove('visible');
    if (newChatModal.classList.contains('visible')) {
      newChatModal.classList.remove('visible');
      return;
    }
    if (chatSearchBar.style.display !== 'none') {
      closeChatSearch();
      return;
    }
    if (participantsOpen) closeParticipants();
    else if (msgInfoPanel.classList.contains('open')) msgInfoPanel.classList.remove('open');
    else if (chatOpen) {
      chatOpen = false;
      chatContainer.classList.remove('open');
    }
  }
});

// ===== LUCIDE ICONS HELPER =====
function refreshIcons() {
  if (typeof lucide !== 'undefined') lucide.createIcons();
}

// ===== PARTIAL READ SYSTEM =====
function initChatReadState(chat) {
  if (!chat.unread || chat.unread === 0) { chat.firstUnreadMsgId = null; return; }
  const received = chat.messages.filter(m => m.type === 'received' && !m.deletedForAll);
  const firstUnread = received[received.length - chat.unread];
  chat.firstUnreadMsgId = firstUnread ? firstUnread.id : null;
}

function saveReadState(chat) {
  // 1. Guardar posición de scroll
  chat.savedScrollTop = messagesArea.scrollTop;

  // 2. Encontrar el último mensaje recibido completamente visible
  const containerRect = messagesArea.getBoundingClientRect();
  const rows = messagesArea.querySelectorAll('.message-row');
  let lastFullyVisibleReceivedId = null;

  for (const el of rows) {
    const rect = el.getBoundingClientRect();
    const isFullyVisible = rect.top >= containerRect.top && rect.bottom <= containerRect.bottom;
    if (isFullyVisible && el.classList.contains('received')) {
      lastFullyVisibleReceivedId = el.dataset.msgId;
    }
  }

  // 3. Actualizar firstUnreadMsgId y unread count
  if (lastFullyVisibleReceivedId) {
    const allReceived = chat.messages.filter(m => m.type === 'received' && !m.deletedForAll);
    const lastSeenIdx = allReceived.findIndex(m => m.id === lastFullyVisibleReceivedId);
    const remaining = allReceived.slice(lastSeenIdx + 1);
    if (remaining.length < (chat.unread ?? Infinity)) {
      chat.unread = remaining.length > 0 ? remaining.length : undefined;
      chat.firstUnreadMsgId = remaining.length > 0 ? remaining[0].id : null;
    }
  }

  renderChatList();
}

// Scroll listener with debounce — marks messages as read while scrolling
let scrollReadTimer = null;
messagesArea.addEventListener('scroll', () => {
  if (!activeChat || !activeChat.firstUnreadMsgId) return;
  clearTimeout(scrollReadTimer);
  scrollReadTimer = setTimeout(() => {
    saveReadState(activeChat);
  }, 400);
});

// ===== INIT =====
chats.forEach(initChatReadState);
renderChatList();
refreshIcons();
