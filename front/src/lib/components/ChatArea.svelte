<script>
  import { chatStore } from '../stores.svelte.js';
  import MessageBubble from './MessageBubble.svelte';
  import { onDestroy } from 'svelte';

  let inputText = $state('');
  let messagesEnd = $state(null);
  let messagesContainer = $state(null);
  let observer = null;
  let scrolledToUnread = false;
  let prevConversation = null;
  let infoMessage = $state(null);
  let forwardingMessage = $state(null);
  let forwardSearch = $state('');

  const hasMessages = $derived(chatStore.messages.length > 0);
  const hasConversation = $derived(!!chatStore.activeConversation);
  const firstUnreadSeq = $derived(() => {
    const msg = chatStore.messages.find(m => m.seq_id > chatStore.lastReadSeq && m.sender_id !== chatStore.currentUser?.ID);
    return msg ? msg.seq_id : null;
  });

  const isGroup = $derived(() => {
    const conv = chatStore.conversations.find(c => c.ID === chatStore.activeConversation);
    return chatStore.isGroupConversation(conv);
  });

  const headerName = $derived(() => {
    if (!chatStore.activeConversation) return '';
    const conv = chatStore.conversations.find(c => c.ID === chatStore.activeConversation);
    if (!conv) return '';
    if (chatStore.isGroupConversation(conv)) return conv.group_name || conv.Name;
    return chatStore.getOtherParticipant(conv);
  });

  const headerSubtitle = $derived(() => {
    if (!isGroup()) return '';
    return `${chatStore.groupMembers.length} miembros`;
  });

  const otherName = $derived(() => {
    if (!chatStore.activeConversation) return '';
    const conv = chatStore.conversations.find(c => c.ID === chatStore.activeConversation);
    if (!conv) return '';
    return chatStore.getOtherParticipant(conv);
  });

  const lastReadByOtherSeq = $derived(() => {
    let lastSeq = null;
    for (const m of chatStore.messages) {
      if (m.sender_id === chatStore.currentUser?.ID && m.status === 'read') {
        lastSeq = m.seq_id;
      }
    }
    return lastSeq;
  });

  const readAvatarMap = $derived(() => {
    if (!isGroup()) return {};
    const map = {};
    for (const cur of chatStore.groupCursors) {
      if (cur.UserID === chatStore.currentUser?.ID) continue;
      if (cur.LastReadSeq > 0) {
        if (!map[cur.LastReadSeq]) map[cur.LastReadSeq] = [];
        const member = chatStore.groupMembers.find(m => m.ID === cur.UserID);
        map[cur.LastReadSeq].push({ userID: cur.UserID, name: member?.Name || cur.UserID.slice(0, 8) });
      }
    }
    return map;
  });

  const messageInfoData = $derived(() => {
    if (!infoMessage) return null;
    const members = isGroup() ? chatStore.groupMembers : [];
    const cursors = isGroup() ? chatStore.groupCursors : [];
    const myID = chatStore.currentUser?.ID;
    const seqId = infoMessage.seq_id;

    if (!isGroup()) {
      const conv = chatStore.conversations.find(c => c.ID === chatStore.activeConversation);
      if (!conv) return null;
      const name = otherName();
      const status = infoMessage.status;
      return {
        readBy: status === 'read' ? [{ name }] : [],
        deliveredTo: status === 'delivered' ? [{ name }] : [],
        pending: status === 'sent' ? [{ name }] : []
      };
    }

    const readBy = [];
    const deliveredTo = [];
    const pending = [];

    for (const member of members) {
      if (member.ID === myID) continue;
      const cur = cursors.find(c => c.UserID === member.ID);
      if (cur && cur.LastReadSeq >= seqId) {
        readBy.push({ name: member.Name });
      } else if (cur && cur.LastDeliveredSeq >= seqId) {
        deliveredTo.push({ name: member.Name });
      } else {
        pending.push({ name: member.Name });
      }
    }
    return { readBy, deliveredTo, pending };
  });

  const forwardConversations = $derived(() => {
    const search = forwardSearch.toLowerCase();
    return chatStore.conversations
      .filter(c => c.ID !== chatStore.activeConversation)
      .filter(c => {
        if (!search) return true;
        const name = chatStore.isGroupConversation(c)
          ? (c.group_name || c.Name || '')
          : chatStore.getOtherParticipant(c);
        return name.toLowerCase().includes(search);
      });
  });

  function showMessageInfo(msg) {
    infoMessage = infoMessage?.id === msg.id ? null : msg;
  }

  function closeInfo() {
    infoMessage = null;
  }

  function handleInfoOverlayClick(e) {
    if (e.target === e.currentTarget) closeInfo();
  }

  function handleReply(msg) {
    chatStore.setReplyingTo(msg);
  }

  function handleReact(msgId, emoji) {
    chatStore.react(msgId, emoji);
  }

  function handleForward(msg) {
    forwardingMessage = msg;
    forwardSearch = '';
  }

  function closeForward() {
    forwardingMessage = null;
  }

  function handleForwardOverlayClick(e) {
    if (e.target === e.currentTarget) closeForward();
  }

  async function doForward(targetConvID) {
    if (!forwardingMessage) return;
    await chatStore.forward(forwardingMessage.id, targetConvID);
    closeForward();
  }

  function handleEdit(msg) {
    chatStore.setEditingMessage(msg);
    inputText = msg.text;
  }

  function handlePin(msgId) {
    chatStore.pin(msgId);
  }

  function handleUnpin(msgId) {
    chatStore.unpin(msgId);
  }

  $effect(() => {
    if (chatStore.activeConversation !== prevConversation) {
      prevConversation = chatStore.activeConversation;
      scrolledToUnread = false;
      infoMessage = null;
      forwardingMessage = null;
    }
  });

  $effect(() => {
    chatStore.messages;
    if (!messagesContainer || chatStore.messages.length === 0) return;

    requestAnimationFrame(() => {
      if (!scrolledToUnread && firstUnreadSeq()) {
        const el = messagesContainer.querySelector(`[data-seq-id="${firstUnreadSeq()}"]`);
        if (el) {
          el.scrollIntoView({ behavior: 'instant', block: 'start' });
          scrolledToUnread = true;
          return;
        }
      }
      if (messagesEnd) {
        const isNearBottom = messagesContainer.scrollHeight - messagesContainer.scrollTop - messagesContainer.clientHeight < 150;
        if (!scrolledToUnread || isNearBottom) {
          messagesEnd.scrollIntoView({ behavior: scrolledToUnread ? 'smooth' : 'instant' });
          scrolledToUnread = true;
        }
      }
    });
  });

  $effect(() => {
    chatStore.activeConversation;
    observer?.disconnect();
    observer = new IntersectionObserver((entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          const seqId = parseInt(entry.target.dataset.seqId);
          const senderId = entry.target.dataset.senderId;
          if (senderId !== chatStore.currentUser?.ID && seqId) {
            chatStore.markAsRead(seqId);
          }
          observer.unobserve(entry.target);
        }
      }
    }, { root: messagesContainer, threshold: 0.5 });
  });

  onDestroy(() => {
    observer?.disconnect();
    chatStore.flushReadAck();
  });

  function handleSend(e) {
    e.preventDefault();
    if (!inputText.trim()) return;
    if (chatStore.editingMessage) {
      chatStore.edit(inputText);
    } else if (chatStore.replyingTo) {
      chatStore.reply(inputText);
    } else {
      chatStore.send(inputText);
    }
    inputText = '';
  }

  function handleKeydown(e) {
    if (e.key === 'Enter' && !e.shiftKey) {
      handleSend(e);
    }
  }

  function getConvDisplayName(conv) {
    if (chatStore.isGroupConversation(conv)) return conv.group_name || conv.Name;
    return chatStore.getOtherParticipant(conv);
  }
</script>

<main class="chat-area">
  {#if hasConversation}
    <div class="chat-header">
      <div class="user-info">
        <div class="avatar" style="background: {chatStore.getColorForName(headerName())}">
          <span>{chatStore.getInitials(headerName())}</span>
        </div>
        <div class="details">
          <span class="name">{headerName()}</span>
          {#if isGroup() && headerSubtitle()}
            <span class="label">{headerSubtitle()}</span>
          {:else}
            <div class="status">
              <span class="dot"></span>
              <span class="label">En linea</span>
            </div>
          {/if}
        </div>
      </div>
    </div>

    {#if chatStore.pinnedMessages.length > 0}
      <div class="pinned-banner">
        <svg class="pin-icon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 17v5"/><path d="M9 11V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v7"/><path d="M5 11h14l-1.5 6h-11z"/>
        </svg>
        <span class="pinned-text">{chatStore.pinnedMessages[0].Text}</span>
        {#if chatStore.pinnedMessages.length > 1}
          <span class="pinned-count">{chatStore.pinnedMessages.length} fijados</span>
        {/if}
      </div>
    {/if}

    <div class="messages-area" bind:this={messagesContainer}>
      {#if !hasMessages}
        <div class="empty-state">
          <p>No hay mensajes aun. Envia el primero.</p>
        </div>
      {:else}
        {#each chatStore.messages as message, i (message.id)}
          {#if message.seq_id === firstUnreadSeq()}
            <div class="unread-divider">
              <span>Mensajes no leidos</span>
            </div>
          {/if}
          {@const prevMsg = i > 0 ? chatStore.messages[i - 1] : null}
          {@const showAuthor = !prevMsg || prevMsg.sender_id !== message.sender_id || message.seq_id === firstUnreadSeq()}
          <MessageBubble
            {message}
            {observer}
            {showAuthor}
            readAvatars={isGroup()
              ? (readAvatarMap()[message.seq_id] || [])
              : (message.seq_id === lastReadByOtherSeq() ? [{ name: otherName() }] : [])
            }
            onShowInfo={showMessageInfo}
            onReply={handleReply}
            onReact={handleReact}
            onForward={handleForward}
            onPin={handlePin}
            onUnpin={handleUnpin}
            onEdit={handleEdit}
          />
        {/each}
      {/if}
      <div bind:this={messagesEnd}></div>
    </div>

    {#if infoMessage && messageInfoData()}
      <div class="popup-overlay" onclick={handleInfoOverlayClick}>
        <div class="info-popup">
          <div class="info-popup-header">
            <span class="info-popup-title">Info del mensaje</span>
            <button class="info-popup-close" onclick={closeInfo}>
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M18 6 6 18"/><path d="m6 6 12 12"/>
              </svg>
            </button>
          </div>
          <div class="info-popup-body">
            <div class="info-msg-preview">
              <p>{infoMessage.deleted ? 'Este mensaje fue eliminado' : infoMessage.text}</p>
            </div>

            {#if messageInfoData().readBy.length > 0}
              <div class="info-section">
                <div class="info-section-label">
                  <svg width="14" height="10" viewBox="0 0 18 12"><path d="M1 6.5l3.5 4L12 1" fill="none" stroke="#53bdeb" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/><path d="M6 6.5l3.5 4L17 1" fill="none" stroke="#53bdeb" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>
                  <span>Leido por</span>
                </div>
                {#each messageInfoData().readBy as person}
                  <div class="info-person">
                    <div class="info-person-avatar" style="background: {chatStore.getColorForName(person.name)}">
                      <span>{chatStore.getInitials(person.name)}</span>
                    </div>
                    <span>{person.name}</span>
                  </div>
                {/each}
              </div>
            {/if}

            {#if messageInfoData().deliveredTo.length > 0}
              <div class="info-section">
                <div class="info-section-label">
                  <svg width="14" height="10" viewBox="0 0 18 12"><path d="M1 6.5l3.5 4L12 1" fill="none" stroke="#92a58c" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/><path d="M6 6.5l3.5 4L17 1" fill="none" stroke="#92a58c" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>
                  <span>Recibido por</span>
                </div>
                {#each messageInfoData().deliveredTo as person}
                  <div class="info-person">
                    <div class="info-person-avatar" style="background: {chatStore.getColorForName(person.name)}">
                      <span>{chatStore.getInitials(person.name)}</span>
                    </div>
                    <span>{person.name}</span>
                  </div>
                {/each}
              </div>
            {/if}

            {#if messageInfoData().pending.length > 0}
              <div class="info-section">
                <div class="info-section-label">
                  <svg width="10" height="10" viewBox="0 0 12 12"><path d="M1 6.5l3.5 4L11 1" fill="none" stroke="#92a58c" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>
                  <span>Pendiente</span>
                </div>
                {#each messageInfoData().pending as person}
                  <div class="info-person">
                    <div class="info-person-avatar" style="background: {chatStore.getColorForName(person.name)}">
                      <span>{chatStore.getInitials(person.name)}</span>
                    </div>
                    <span>{person.name}</span>
                  </div>
                {/each}
              </div>
            {/if}
          </div>
        </div>
      </div>
    {/if}

    {#if forwardingMessage}
      <div class="popup-overlay" onclick={handleForwardOverlayClick}>
        <div class="forward-popup">
          <div class="forward-popup-header">
            <span class="forward-popup-title">Reenviar a...</span>
            <button class="forward-popup-close" onclick={closeForward}>
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M18 6 6 18"/><path d="m6 6 12 12"/>
              </svg>
            </button>
          </div>
          <input
            class="forward-search"
            type="text"
            placeholder="Buscar conversacion..."
            bind:value={forwardSearch}
          />
          <div class="forward-list">
            {#each forwardConversations() as conv (conv.ID)}
              <button class="forward-item" onclick={() => doForward(conv.ID)}>
                <div class="forward-avatar" style="background: {chatStore.getColorForName(getConvDisplayName(conv))}">
                  <span>{chatStore.getInitials(getConvDisplayName(conv))}</span>
                </div>
                <span class="forward-name">{getConvDisplayName(conv)}</span>
              </button>
            {/each}
            {#if forwardConversations().length === 0}
              <p class="forward-empty">No hay conversaciones</p>
            {/if}
          </div>
        </div>
      </div>
    {/if}

    {#if chatStore.error}
      <div class="error-bar">{chatStore.error}</div>
    {/if}

    {#if chatStore.editingMessage}
      <div class="edit-bar">
        <div class="edit-bar-accent"></div>
        <div class="edit-bar-content">
          <span class="edit-bar-label">Editando mensaje</span>
          <span class="edit-bar-text">{chatStore.editingMessage.text}</span>
        </div>
        <button class="edit-bar-close" onclick={() => { chatStore.cancelEdit(); inputText = ''; }}>
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M18 6 6 18"/><path d="m6 6 12 12"/>
          </svg>
        </button>
      </div>
    {/if}

    {#if chatStore.replyingTo}
      <div class="reply-bar">
        <div class="reply-bar-accent"></div>
        <div class="reply-bar-content">
          <span class="reply-bar-author">{chatStore.replyingTo.sender_name}</span>
          <span class="reply-bar-text">{chatStore.replyingTo.text}</span>
        </div>
        <button class="reply-bar-close" onclick={() => chatStore.cancelReply()}>
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M18 6 6 18"/><path d="m6 6 12 12"/>
          </svg>
        </button>
      </div>
    {/if}

    <form class="input-bar" onsubmit={handleSend}>
      <input
        type="text"
        placeholder="Escribe un mensaje"
        bind:value={inputText}
        onkeydown={handleKeydown}
      />
      <button type="submit" class="send-btn" disabled={!inputText.trim()} aria-label="Enviar mensaje">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="m22 2-7 20-4-9-9-4z"/><path d="M22 2 11 13"/>
        </svg>
      </button>
    </form>
  {:else}
    <div class="no-chat">
      <p>Selecciona una conversacion o crea una nueva</p>
    </div>
  {/if}
</main>

<style>
  .chat-area {
    flex: 1;
    display: flex;
    flex-direction: column;
    height: 100%;
    background: #222222;
  }

  .chat-header {
    height: 60px;
    display: flex;
    align-items: center;
    padding: 0 20px;
    background: var(--bg-panel);
    border-bottom: 1px solid var(--border-color);
  }

  .user-info {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .avatar span {
    color: white;
    font-size: 14px;
    font-weight: 600;
  }

  .details {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .name {
    font-size: 15px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .status {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: #4ADE80;
  }

  .label {
    font-size: 12px;
    color: var(--text-secondary);
  }

  /* Pinned banner */
  .pinned-banner {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 20px;
    background: rgba(37, 211, 102, 0.08);
    border-bottom: 1px solid var(--border-color);
    cursor: pointer;
  }

  .pin-icon {
    color: var(--accent, #25d366);
    flex-shrink: 0;
  }

  .pinned-text {
    font-size: 13px;
    color: var(--text-primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    flex: 1;
  }

  .pinned-count {
    font-size: 11px;
    color: var(--accent, #25d366);
    font-weight: 600;
    white-space: nowrap;
  }

  .messages-area {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding: 20px 24px;
  }

  .messages-area :global(.msg-row:not(.hide-author)) {
    margin-top: 10px;
  }

  .messages-area :global(.msg-row:not(.hide-author):first-child) {
    margin-top: 0;
  }

  .unread-divider {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 4px 0;
    align-self: stretch;
  }

  .unread-divider::before,
  .unread-divider::after {
    content: '';
    flex: 1;
    height: 1px;
    background: var(--accent, #25d366);
    opacity: 0.5;
  }

  .unread-divider span {
    font-size: 12px;
    color: var(--accent, #25d366);
    white-space: nowrap;
    font-weight: 600;
  }

  .empty-state, .no-chat {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-muted);
    font-size: 16px;
  }

  .error-bar {
    padding: 8px 20px;
    background: #5c1e1e;
    color: #ff8a8a;
    font-size: 13px;
  }

  /* Edit bar */
  .edit-bar {
    display: flex;
    align-items: center;
    gap: 0;
    padding: 8px 20px;
    background: var(--bg-panel);
    border-top: 1px solid var(--border-color);
  }

  .edit-bar-accent {
    width: 3px;
    align-self: stretch;
    background: #f59e0b;
    border-radius: 2px;
    margin-right: 10px;
  }

  .edit-bar-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  .edit-bar-label {
    font-size: 12px;
    font-weight: 600;
    color: #f59e0b;
  }

  .edit-bar-text {
    font-size: 12px;
    color: var(--text-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .edit-bar-close {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 4px;
    border-radius: 4px;
    display: flex;
    align-items: center;
    margin-left: 8px;
  }

  .edit-bar-close:hover {
    color: var(--text-primary);
    background: rgba(255, 255, 255, 0.08);
  }

  /* Reply bar */
  .reply-bar {
    display: flex;
    align-items: center;
    gap: 0;
    padding: 8px 20px;
    background: var(--bg-panel);
    border-top: 1px solid var(--border-color);
  }

  .reply-bar-accent {
    width: 3px;
    align-self: stretch;
    background: var(--accent, #25d366);
    border-radius: 2px;
    margin-right: 10px;
  }

  .reply-bar-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  .reply-bar-author {
    font-size: 12px;
    font-weight: 600;
    color: var(--accent, #25d366);
  }

  .reply-bar-text {
    font-size: 12px;
    color: var(--text-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .reply-bar-close {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 4px;
    border-radius: 4px;
    display: flex;
    align-items: center;
    margin-left: 8px;
  }

  .reply-bar-close:hover {
    color: var(--text-primary);
    background: rgba(255, 255, 255, 0.08);
  }

  .input-bar {
    height: 62px;
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 0 20px;
    background: var(--bg-panel);
    border-top: 1px solid var(--border-color);
  }

  .input-bar input {
    flex: 1;
    height: 40px;
    background: #2b2c2f;
    border: 1px solid var(--text-secondary);
    border-radius: 29px;
    padding: 0 14px;
    color: var(--text-primary);
    font-family: 'Inter', sans-serif;
    font-size: 14px;
    outline: none;
  }

  .input-bar input::placeholder {
    color: var(--text-muted);
  }

  .input-bar input:focus {
    border-color: var(--accent);
  }

  .send-btn {
    width: 38px;
    height: 38px;
    border-radius: 50%;
    background: var(--accent);
    border: none;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .send-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  /* Popup overlay (shared for info and forward) */
  .popup-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 200;
  }

  /* Info popup */
  .info-popup {
    background: #2b2c2f;
    border-radius: 12px;
    width: 360px;
    max-height: 80vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.5);
  }

  .info-popup-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 20px;
    border-bottom: 1px solid var(--border-color);
    flex-shrink: 0;
  }

  .info-popup-title {
    font-size: 15px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .info-popup-close {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 2px;
    border-radius: 4px;
    display: flex;
    align-items: center;
  }

  .info-popup-close:hover {
    color: var(--text-primary);
    background: rgba(255, 255, 255, 0.08);
  }

  .info-popup-body {
    overflow-y: auto;
    padding: 14px 20px 18px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .info-msg-preview {
    background: rgba(255, 255, 255, 0.05);
    border-radius: 8px;
    padding: 10px 14px;
  }

  .info-msg-preview p {
    font-size: 13px;
    color: var(--text-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .info-section {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .info-section-label {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 11px;
    font-weight: 600;
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .info-person {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 4px 0;
    font-size: 13px;
    color: var(--text-primary);
  }

  .info-person-avatar {
    width: 28px;
    height: 28px;
    min-width: 28px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .info-person-avatar span {
    color: white;
    font-size: 10px;
    font-weight: 600;
  }

  /* Forward popup */
  .forward-popup {
    background: #2b2c2f;
    border-radius: 12px;
    width: 360px;
    max-height: 70vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.5);
  }

  .forward-popup-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 20px;
    border-bottom: 1px solid var(--border-color);
  }

  .forward-popup-title {
    font-size: 15px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .forward-popup-close {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 2px;
    border-radius: 4px;
    display: flex;
    align-items: center;
  }

  .forward-popup-close:hover {
    color: var(--text-primary);
    background: rgba(255, 255, 255, 0.08);
  }

  .forward-search {
    margin: 12px 16px 8px;
    height: 36px;
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid var(--border-color);
    border-radius: 20px;
    padding: 0 14px;
    color: var(--text-primary);
    font-size: 13px;
    outline: none;
  }

  .forward-search::placeholder {
    color: var(--text-muted);
  }

  .forward-search:focus {
    border-color: var(--accent);
  }

  .forward-list {
    overflow-y: auto;
    padding: 4px 8px 12px;
    display: flex;
    flex-direction: column;
  }

  .forward-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 12px;
    background: none;
    border: none;
    border-radius: 8px;
    cursor: pointer;
    text-align: left;
    color: var(--text-primary);
  }

  .forward-item:hover {
    background: rgba(255, 255, 255, 0.08);
  }

  .forward-avatar {
    width: 36px;
    height: 36px;
    min-width: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .forward-avatar span {
    color: white;
    font-size: 12px;
    font-weight: 600;
  }

  .forward-name {
    font-size: 14px;
    font-weight: 500;
  }

  .forward-empty {
    text-align: center;
    color: var(--text-muted);
    padding: 20px;
    font-size: 13px;
  }
</style>
