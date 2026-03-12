// === Atom: Avatar ===
// createAvatar(chat, { size }) → string HTML
//   chat: { type, avatar: { color, text }, status }
//   size: 'sidebar' (48px, default) | 'header' (40px)
function createAvatar(chat, { size = 'sidebar' } = {}) {
  const isPrivate = chat.type === 'private';
  if (isPrivate) {
    const cls = size === 'header' ? 'header-avatar-private' : 'avatar avatar-private';
    return `<div class="${cls}"><i data-lucide="lock"></i></div>`;
  }
  const cls = size === 'header' ? 'header-avatar' : 'avatar';
  return `<div class="${cls}" style="background:${chat.avatar.color}">
    <span class="avatar-initials">${chat.avatar.text}</span>
    ${createStatusBadge(chat.status, { size: 'md' })}
  </div>`;
}
