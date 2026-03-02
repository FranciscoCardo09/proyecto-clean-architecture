<script>
  import { chatStore } from '../stores.svelte.js';

  let search = $state('');

  const authors = $derived(() => {
    const map = new Map();
    for (const msg of chatStore.messages) {
      if (msg.Author === chatStore.currentUser) continue;
      if (!map.has(msg.Author)) {
        map.set(msg.Author, {
          name: msg.Author,
          lastMessage: msg.Text,
          timestamp: msg.Timestamp,
          count: 1
        });
      } else {
        const entry = map.get(msg.Author);
        entry.lastMessage = msg.Text;
        entry.timestamp = msg.Timestamp;
        entry.count++;
      }
    }
    return Array.from(map.values()).sort((a, b) =>
      new Date(b.timestamp) - new Date(a.timestamp)
    );
  });

  const filtered = $derived(() => {
    const list = authors();
    if (!search.trim()) return list;
    const q = search.toLowerCase();
    return list.filter(a => a.name.toLowerCase().includes(q));
  });

  function formatTime(ts) {
    return new Date(ts).toLocaleTimeString('es-AR', { hour: '2-digit', minute: '2-digit' });
  }

  function truncate(text, max = 35) {
    return text.length > max ? text.slice(0, max) + '...' : text;
  }
</script>

<aside class="sidebar">
  <div class="header">
    <span class="title">Quantex Chat</span>
  </div>

  <div class="search-row">
    <div class="search-bar">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--text-muted)" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>
      </svg>
      <input type="text" placeholder="Buscar o iniciar un chat" bind:value={search} />
    </div>
  </div>

  <div class="chat-list">
    {#each filtered() as author}
      <div class="chat-item">
        <div class="avatar" style="background: {chatStore.getColorForName(author.name)}">
          <span>{chatStore.getInitials(author.name)}</span>
        </div>
        <div class="info">
          <div class="top-row">
            <span class="name">{author.name}</span>
            <span class="time">{formatTime(author.timestamp)}</span>
          </div>
          <div class="bottom-row">
            <span class="preview">{truncate(author.lastMessage)}</span>
            {#if author.count > 1}
              <span class="badge">{author.count}</span>
            {/if}
          </div>
        </div>
      </div>
    {/each}

    {#if filtered().length === 0}
      <div class="empty-list">
        <span>No hay conversaciones</span>
      </div>
    {/if}
  </div>
</aside>

<style>
  .sidebar {
    width: 332px;
    min-width: 332px;
    height: 100%;
    background: #2b2c2f;
    display: flex;
    flex-direction: column;
    border-right: 1px solid var(--border-color);
  }

  .header {
    height: 60px;
    display: flex;
    align-items: center;
    padding: 0 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .title {
    font-size: 20px;
    font-weight: 700;
    color: var(--text-primary);
  }

  .search-row {
    padding: 10px 16px;
  }

  .search-bar {
    display: flex;
    align-items: center;
    gap: 8px;
    background: var(--bg-input);
    border-radius: 8px;
    padding: 0 12px;
    height: 36px;
  }

  .search-bar input {
    background: none;
    border: none;
    color: var(--text-primary);
    font-family: 'Inter', sans-serif;
    font-size: 13px;
    outline: none;
    flex: 1;
  }

  .search-bar input::placeholder {
    color: var(--text-muted);
  }

  .chat-list {
    flex: 1;
    overflow-y: auto;
  }

  .chat-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 16px;
    cursor: default;
  }

  .chat-item:hover {
    background: var(--bg-input);
  }

  .avatar {
    width: 48px;
    height: 48px;
    min-width: 48px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .avatar span {
    color: white;
    font-size: 16px;
    font-weight: 600;
  }

  .info {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .top-row, .bottom-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .name {
    font-size: 14px;
    font-weight: 500;
    color: var(--text-primary);
  }

  .time {
    font-size: 11px;
    color: var(--text-secondary);
  }

  .preview {
    font-size: 13px;
    color: var(--text-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .badge {
    background: var(--accent);
    color: white;
    font-size: 10px;
    font-weight: 600;
    padding: 2px 6px;
    border-radius: 10px;
    min-width: 18px;
    text-align: center;
  }

  .empty-list {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 40px 16px;
    color: var(--text-muted);
    font-size: 14px;
  }
</style>
