// === Atom: StatusBadge ===
// Contrato: createStatusBadge(status, { size })
//   status: 'online' | 'offline' | 'private'
//   size:   'sm' (8px, default) | 'md' (12px con borde)
// Retorna: string HTML — <span class="status-badge ..."></span>
function createStatusBadge(status, { size = 'sm' } = {}) {
  const state = status === 'online' ? 'online'
              : status === 'private' ? 'private'
              : 'offline';
  return `<span class="status-badge status-badge--${size} status-badge--${state}"></span>`;
}
