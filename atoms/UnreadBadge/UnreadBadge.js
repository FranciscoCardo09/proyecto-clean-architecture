// === Atom: UnreadBadge ===
// createUnreadBadge(count, { muted, dot }) → string HTML | ''
//   count: number — unread count
//   muted: boolean — chat is muted (grey variant)
//   dot:   boolean — show empty dot (manualUnread, no count)
function createUnreadBadge(count, { muted = false, dot = false } = {}) {
  const cls = muted ? ' badge-muted' : '';
  if (dot) return `<span class="badge${cls}"></span>`;
  if (count > 0) return `<span class="badge${cls}">${count > 99 ? '+99' : count}</span>`;
  return '';
}
