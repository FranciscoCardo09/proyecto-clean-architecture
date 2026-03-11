<script>
  import { chatStore } from '../stores.svelte.js';

  let searchQuery = $state('');
  let activeFilter = $state('all');
  let showPopup = $state(false);
  let popupView = $state('menu');
  let groupName = $state('');
  let selectedMembers = $state([]);
  let groupSearchQuery = $state('');
  let contactSearchQuery = $state('');

  const filtered = $derived(() => {
    let list = chatStore.conversations;

    if (activeFilter === 'unread') {
      list = list.filter(c => c.unread_count > 0);
    } else if (activeFilter === 'groups') {
      list = list.filter(c => c.Type === 'group');
    }

    if (searchQuery.trim()) {
      const q = searchQuery.trim().toLowerCase();
      list = list.filter(c => {
        const isGroup = c.Type === 'group';
        const name = isGroup ? (c.group_name || c.Name || '') : (c.other_participant_name || chatStore.getOtherParticipant(c));
        return name.toLowerCase().includes(q);
      });
    }

    return list;
  });

  function selectConv(id) {
    chatStore.selectConversation(id);
  }

  function otherUsers() {
    return chatStore.users.filter(u => u.ID !== chatStore.currentUser?.ID);
  }

  function filteredContactUsers() {
    const users = otherUsers();
    if (!contactSearchQuery.trim()) return users;
    const q = contactSearchQuery.trim().toLowerCase();
    return users.filter(u => u.Name.toLowerCase().includes(q));
  }

  function filteredGroupUsers() {
    const users = otherUsers();
    if (!groupSearchQuery.trim()) return users;
    const q = groupSearchQuery.trim().toLowerCase();
    return users.filter(u => u.Name.toLowerCase().includes(q));
  }

  function openPopup(view) {
    popupView = view;
    showPopup = true;
    chatStore.loadUsers();
    if (view === 'group') {
      groupName = '';
      selectedMembers = [];
      groupSearchQuery = '';
    }
    if (view === 'contact') {
      contactSearchQuery = '';
    }
  }

  function closePopup() {
    showPopup = false;
    popupView = 'menu';
  }

  function handleNewChat(otherID) {
    chatStore.startConversation(otherID);
    closePopup();
  }

  function toggleMember(userId) {
    if (selectedMembers.includes(userId)) {
      selectedMembers = selectedMembers.filter(id => id !== userId);
    } else {
      selectedMembers = [...selectedMembers, userId];
    }
  }

  function handleCreateGroup() {
    if (!groupName.trim() || selectedMembers.length === 0) return;
    chatStore.createGroup(groupName.trim(), selectedMembers);
    closePopup();
  }

  function formatTime(ts) {
    if (!ts) return '';
    const d = new Date(ts);
    if (isNaN(d.getTime())) return '';
    return d.toLocaleTimeString('es-AR', { hour: '2-digit', minute: '2-digit' });
  }

  function handleOverlayClick(e) {
    if (e.target === e.currentTarget) closePopup();
  }
</script>

<aside class="sidebar">
  <div class="header">
    <span class="title">Quantex Chat</span>
    <button class="new-chat-btn" onclick={() => openPopup('menu')} title="Nuevo">
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M12 5v14"/><path d="M5 12h14"/>
      </svg>
    </button>
  </div>

  <div class="search-bar">
    <svg class="search-icon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
      <circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/>
    </svg>
    <input
      type="text"
      placeholder="Buscar chat o contacto..."
      bind:value={searchQuery}
    />
  </div>

  <div class="filter-tabs">
    <button class="filter-tab" class:active={activeFilter === 'all'} onclick={() => activeFilter = 'all'}>Todos</button>
    <button class="filter-tab" class:active={activeFilter === 'unread'} onclick={() => activeFilter = 'unread'}>No leidos</button>
    <button class="filter-tab" class:active={activeFilter === 'groups'} onclick={() => activeFilter = 'groups'}>Grupos</button>
  </div>

  <div class="chat-list">
    {#each filtered() as conv}
      {@const isGroup = conv.Type === 'group'}
      {@const name = isGroup ? (conv.group_name || conv.Name) : (conv.other_participant_name || chatStore.getOtherParticipant(conv))}
      <div
        class="chat-item"
        class:active={chatStore.activeConversation === conv.ID}
        onclick={() => selectConv(conv.ID)}
        role="button"
        tabindex="0"
      >
        <div class="avatar" class:group-avatar={isGroup} style="background: {chatStore.getColorForName(name)}">
          {#if isGroup}
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>
            </svg>
          {:else}
            <span>{chatStore.getInitials(name)}</span>
          {/if}
        </div>
        <div class="info">
          <div class="top-row">
            <span class="name">{name}</span>
            {#if conv.last_message_time}
              <span class="time">{formatTime(conv.last_message_time)}</span>
            {/if}
          </div>
          <div class="bottom-row">
            {#if conv.last_message_text}
              <span class="preview">{conv.last_message_text}</span>
            {:else if isGroup && conv.member_count}
              <span class="preview">{conv.member_count} miembros</span>
            {/if}
            {#if conv.unread_count > 0}
              <span class="badge">{conv.unread_count}</span>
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

  <div class="user-bar">
    <div class="user-bar-left">
      <div class="user-bar-avatar" style="background: {chatStore.getColorForName(chatStore.currentUser?.Name || '')}">
        <span>{chatStore.getInitials(chatStore.currentUser?.Name || '')}</span>
      </div>
      <span class="user-label">{chatStore.currentUser?.Name}</span>
    </div>
    <button class="logout-btn" onclick={() => chatStore.logout()}>Salir</button>
  </div>
</aside>

{#if showPopup}
  <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
  <div class="popup-overlay" onclick={handleOverlayClick}>
    <div class="popup">
      <div class="popup-header">
        {#if popupView === 'menu'}
          <span class="popup-title">Nuevo</span>
        {:else if popupView === 'contact'}
          <button class="popup-back" onclick={() => popupView = 'menu'}>
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="m15 18-6-6 6-6"/>
            </svg>
          </button>
          <span class="popup-title">Nueva conversacion</span>
        {:else if popupView === 'group'}
          <button class="popup-back" onclick={() => popupView = 'menu'}>
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="m15 18-6-6 6-6"/>
            </svg>
          </button>
          <span class="popup-title">Crear grupo</span>
        {/if}
        <button class="popup-close" onclick={closePopup}>
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M18 6 6 18"/><path d="m6 6 12 12"/>
          </svg>
        </button>
      </div>

      <div class="popup-body">
        {#if popupView === 'menu'}
          <button class="popup-option" onclick={() => openPopup('contact')}>
            <div class="popup-option-icon">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>
              </svg>
            </div>
            <div class="popup-option-text">
              <span class="popup-option-label">Nueva conversacion</span>
              <span class="popup-option-desc">Chatea con un contacto</span>
            </div>
          </button>
          <button class="popup-option" onclick={() => openPopup('group')}>
            <div class="popup-option-icon">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>
              </svg>
            </div>
            <div class="popup-option-text">
              <span class="popup-option-label">Crear grupo</span>
              <span class="popup-option-desc">Crea un chat grupal</span>
            </div>
          </button>

        {:else if popupView === 'contact'}
          <div class="popup-search">
            <svg class="search-icon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/>
            </svg>
            <input type="text" placeholder="Buscar contacto..." bind:value={contactSearchQuery} />
          </div>
          <div class="popup-list">
            {#each filteredContactUsers() as u}
              <button class="popup-user" onclick={() => handleNewChat(u.ID)}>
                <div class="avatar-sm" style="background: {chatStore.getColorForName(u.Name)}">
                  <span>{chatStore.getInitials(u.Name)}</span>
                </div>
                <span class="popup-user-name">{u.Name}</span>
              </button>
            {/each}
            {#if filteredContactUsers().length === 0}
              <p class="popup-empty">No se encontraron contactos</p>
            {/if}
          </div>

        {:else if popupView === 'group'}
          <div class="group-form">
            <input
              class="group-name-input"
              type="text"
              placeholder="Nombre del grupo"
              bind:value={groupName}
            />
            <div class="popup-search">
              <svg class="search-icon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/>
              </svg>
              <input type="text" placeholder="Buscar contacto..." bind:value={groupSearchQuery} />
            </div>

            {#if selectedMembers.length > 0}
              <div class="selected-chips">
                {#each selectedMembers as memberId}
                  {@const u = otherUsers().find(u => u.ID === memberId)}
                  {#if u}
                    <div class="chip">
                      <span>{u.Name}</span>
                      <button class="chip-remove" onclick={() => toggleMember(u.ID)}>
                        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
                          <path d="M18 6 6 18"/><path d="m6 6 12 12"/>
                        </svg>
                      </button>
                    </div>
                  {/if}
                {/each}
              </div>
            {/if}

            <div class="popup-list">
              {#each filteredGroupUsers() as u}
                <label class="popup-member">
                  <div class="avatar-sm" style="background: {chatStore.getColorForName(u.Name)}">
                    <span>{chatStore.getInitials(u.Name)}</span>
                  </div>
                  <span class="popup-user-name">{u.Name}</span>
                  <input
                    type="checkbox"
                    checked={selectedMembers.includes(u.ID)}
                    onchange={() => toggleMember(u.ID)}
                  />
                </label>
              {/each}
              {#if filteredGroupUsers().length === 0}
                <p class="popup-empty">No se encontraron contactos</p>
              {/if}
            </div>
          </div>
          <div class="popup-footer">
            <button
              class="create-group-btn"
              onclick={handleCreateGroup}
              disabled={!groupName.trim() || selectedMembers.length === 0}
            >
              Crear grupo ({selectedMembers.length})
            </button>
          </div>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .sidebar {
    width: 332px;
    min-width: 332px;
    height: 100%;
    background: #2b2c2f;
    display: flex;
    flex-direction: column;
    border-right: 1px solid var(--border-color);
    position: relative;
    z-index: 50;
  }

  .header {
    height: 60px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 16px;
  }

  .title {
    font-size: 20px;
    font-weight: 700;
    color: var(--text-primary);
  }

  .new-chat-btn {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 6px;
    border-radius: 8px;
  }

  .new-chat-btn:hover {
    background: var(--bg-input);
    color: var(--text-primary);
  }

  .user-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 16px;
    border-top: 1px solid var(--border-color);
    font-size: 13px;
  }

  .user-bar-left {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .user-bar-avatar {
    width: 32px;
    height: 32px;
    min-width: 32px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .user-bar-avatar span {
    color: white;
    font-size: 11px;
    font-weight: 600;
  }

  .user-label {
    color: var(--text-primary);
    font-weight: 500;
  }

  .logout-btn {
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
    font-size: 12px;
    font-family: 'Inter', sans-serif;
  }

  .logout-btn:hover {
    color: #ff6b6b;
  }

  /* Search bar */
  .search-bar {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 10px 16px;
    padding: 8px 12px;
    background: var(--bg-input);
    border: 1px solid var(--border-color);
    border-radius: 10px;
  }

  .search-bar .search-icon {
    color: var(--text-muted);
    flex-shrink: 0;
  }

  .search-bar input {
    flex: 1;
    background: none;
    border: none;
    color: var(--text-primary);
    font-family: 'Inter', sans-serif;
    font-size: 13px;
    outline: none;
  }

  .search-bar input::placeholder {
    color: var(--text-muted);
  }

  /* Filter tabs */
  .filter-tabs {
    display: flex;
    gap: 6px;
    padding: 6px 16px 10px;
    justify-content: center;
  }

  .filter-tab {
    background: none;
    border: 1px solid var(--border-color);
    color: var(--text-secondary);
    font-family: 'Inter', sans-serif;
    font-size: 12px;
    font-weight: 500;
    padding: 5px 14px;
    border-radius: 16px;
    cursor: pointer;
    transition: all 0.15s;
  }

  .filter-tab:hover {
    background: var(--bg-input);
    color: var(--text-primary);
  }

  .filter-tab.active {
    background: var(--accent);
    border-color: var(--accent);
    color: white;
  }

  /* Chat list */
  .chat-list {
    flex: 1;
    overflow-y: auto;
  }

  .chat-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 16px;
    cursor: pointer;
  }

  .chat-item:hover {
    background: var(--bg-input);
  }

  .chat-item.active {
    background: var(--bg-input);
    border-left: 3px solid var(--accent);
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

  .group-avatar {
    border-radius: 12px;
  }

  .info {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .top-row {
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
    color: var(--text-muted);
    white-space: nowrap;
  }

  .bottom-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .preview {
    font-size: 12px;
    color: var(--text-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    flex: 1;
    min-width: 0;
  }

  .badge {
    background: var(--accent, #25d366);
    color: white;
    font-size: 11px;
    font-weight: 600;
    min-width: 20px;
    height: 20px;
    border-radius: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0 6px;
    flex-shrink: 0;
  }

  .empty-list {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 40px 16px;
    color: var(--text-muted);
    font-size: 14px;
  }

  /* Popup overlay */
  .popup-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.6);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 100;
  }

  .popup {
    width: 400px;
    max-height: 520px;
    background: #2b2c2f;
    border-radius: 16px;
    border: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
    box-shadow: 0 16px 48px rgba(0, 0, 0, 0.4);
    overflow: hidden;
  }

  .popup-header {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 16px 20px;
    border-bottom: 1px solid var(--border-color);
  }

  .popup-title {
    font-size: 16px;
    font-weight: 600;
    color: var(--text-primary);
    flex: 1;
  }

  .popup-back,
  .popup-close {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 4px;
    border-radius: 6px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .popup-back:hover,
  .popup-close:hover {
    background: var(--bg-input);
    color: var(--text-primary);
  }

  .popup-body {
    flex: 1;
    overflow-y: auto;
    padding: 8px 0;
  }

  /* Menu options */
  .popup-option {
    display: flex;
    align-items: center;
    gap: 14px;
    width: 100%;
    padding: 14px 20px;
    background: none;
    border: none;
    cursor: pointer;
    text-align: left;
    color: var(--text-primary);
    font-family: 'Inter', sans-serif;
  }

  .popup-option:hover {
    background: var(--bg-input);
  }

  .popup-option-icon {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background: var(--accent);
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    flex-shrink: 0;
  }

  .popup-option-text {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .popup-option-label {
    font-size: 14px;
    font-weight: 500;
  }

  .popup-option-desc {
    font-size: 12px;
    color: var(--text-muted);
  }

  /* Popup search */
  .popup-search {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 4px 16px 8px;
    padding: 8px 12px;
    background: var(--bg-input);
    border-radius: 10px;
    border: 1px solid var(--border-color);
  }

  .popup-search .search-icon {
    color: var(--text-muted);
    flex-shrink: 0;
  }

  .popup-search input {
    flex: 1;
    background: none;
    border: none;
    color: var(--text-primary);
    font-family: 'Inter', sans-serif;
    font-size: 13px;
    outline: none;
  }

  .popup-search input::placeholder {
    color: var(--text-muted);
  }

  /* Popup user list */
  .popup-list {
    display: flex;
    flex-direction: column;
  }

  .popup-user {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 20px;
    background: none;
    border: none;
    cursor: pointer;
    color: var(--text-primary);
    font-family: 'Inter', sans-serif;
    width: 100%;
    text-align: left;
  }

  .popup-user:hover {
    background: var(--bg-input);
  }

  .popup-member {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 20px;
    cursor: pointer;
    color: var(--text-primary);
    font-size: 14px;
  }

  .popup-member:hover {
    background: var(--bg-input);
  }

  .popup-member input[type="checkbox"] {
    margin-left: auto;
    accent-color: var(--accent);
    width: 16px;
    height: 16px;
  }

  .popup-user-name {
    font-size: 14px;
    font-weight: 500;
  }

  .popup-empty {
    padding: 20px;
    text-align: center;
    color: var(--text-muted);
    font-size: 13px;
  }

  .avatar-sm {
    width: 36px;
    height: 36px;
    min-width: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .avatar-sm span {
    color: white;
    font-size: 12px;
    font-weight: 600;
  }

  /* Group form */
  .group-form {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 4px 0;
  }

  .group-name-input {
    height: 40px;
    background: var(--bg-input);
    border: 1px solid var(--border-color);
    border-radius: 10px;
    padding: 0 14px;
    margin: 0 16px;
    color: var(--text-primary);
    font-family: 'Inter', sans-serif;
    font-size: 14px;
    outline: none;
    box-sizing: border-box;
  }

  .group-name-input:focus {
    border-color: var(--accent);
  }

  .group-name-input::placeholder {
    color: var(--text-muted);
  }

  /* Selected member chips */
  .selected-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    padding: 0 16px;
  }

  .chip {
    display: flex;
    align-items: center;
    gap: 4px;
    background: var(--accent);
    color: white;
    font-size: 12px;
    font-weight: 500;
    padding: 4px 8px 4px 10px;
    border-radius: 14px;
  }

  .chip-remove {
    background: none;
    border: none;
    color: rgba(255, 255, 255, 0.7);
    cursor: pointer;
    padding: 0;
    display: flex;
    align-items: center;
    line-height: 1;
  }

  .chip-remove:hover {
    color: white;
  }

  /* Popup footer */
  .popup-footer {
    padding: 12px 16px;
    border-top: 1px solid var(--border-color);
  }

  .create-group-btn {
    width: 100%;
    height: 40px;
    background: var(--accent);
    border: none;
    border-radius: 10px;
    color: white;
    font-family: 'Inter', sans-serif;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
  }

  .create-group-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .create-group-btn:hover:not(:disabled) {
    opacity: 0.9;
  }
</style>
