// === Atom: MessageStatus ===
// createMessageStatus(status) → string HTML
//   status: 'sent' | 'delivered' | 'read'
function createMessageStatus(status) {
  const map = {
    sent:      { icon: 'check',       cls: 'status-sent'      },
    delivered: { icon: 'check-check', cls: 'status-delivered'  },
    read:      { icon: 'check-check', cls: 'status-read'       },
  };
  const entry = map[status];
  if (!entry) return '';
  return `<span class="bubble-status ${entry.cls}"><i data-lucide="${entry.icon}"></i></span>`;
}
