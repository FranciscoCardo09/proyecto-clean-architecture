// === Atom: DateSeparator ===
// createDateSeparator(label) → string HTML
//   label: 'Hoy' | 'Ayer' | 'Lun, 3 mar.' | etc.
// createUnreadDivider(count) → string HTML
function createDateSeparator(label) {
  return `<div class="date-row"><span class="date-badge">${label}</span></div>`;
}
function createUnreadDivider(count) {
  return `<div class="unread-divider"><span class="unread-divider-label">${count} mensaje${count !== 1 ? 's' : ''} no leído${count !== 1 ? 's' : ''}</span></div>`;
}
