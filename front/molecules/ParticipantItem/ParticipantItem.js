// ===== MOLECULE: ParticipantItem =====
// createParticipantItem(p, role) → HTML string
//   p: { name, initials, color, online, isBot, verified }
//   role: 'admin' | 'member' | 'system'

function createParticipantItem(p, role) {
  if (role === 'system') {
    return `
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
  }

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
