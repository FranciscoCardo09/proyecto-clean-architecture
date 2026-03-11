<script>
  import { chatStore } from '../stores.svelte.js';

  let { message, observer, readAvatars = [], showAuthor = true, onShowInfo = () => {}, onReply = () => {}, onReact = () => {}, onForward = () => {}, onPin = () => {}, onUnpin = () => {}, onEdit = () => {} } = $props();
  let rowEl = $state(null);
  let menuOpen = $state(false);
  let emojiPickerOpen = $state(false);
  let menuAbove = $state(false);

  const isMine = $derived(message.sender_id === chatStore.currentUser?.ID);
  const senderName = $derived(message.sender_name || '?');
  const canEdit = $derived(isMine && !message.deleted && (Date.now() - new Date(message.timestamp).getTime()) < 10 * 60 * 1000);

  $effect(() => {
    if (observer && rowEl && !isMine && !message.deleted) {
      observer.observe(rowEl);
      return () => observer.unobserve(rowEl);
    }
  });

  function formatTime(ts) {
    return new Date(ts).toLocaleTimeString('es-AR', { hour: '2-digit', minute: '2-digit' });
  }

  function checkSpace(e) {
    const bubble = e.currentTarget.closest('.bubble');
    const container = bubble?.closest('.messages-area');
    if (bubble && container) {
      const bubbleRect = bubble.getBoundingClientRect();
      const containerRect = container.getBoundingClientRect();
      menuAbove = (containerRect.bottom - bubbleRect.bottom) < 220;
    }
  }

  function toggleMenu(e) {
    e.stopPropagation();
    if (!menuOpen) checkSpace(e);
    menuOpen = !menuOpen;
    emojiPickerOpen = false;
  }

  function closeMenu() {
    menuOpen = false;
    emojiPickerOpen = false;
  }

  function handleMenuAction(action) {
    closeMenu();
    action();
  }

  function openEmojiPicker(e) {
    e.stopPropagation();
    if (!emojiPickerOpen) checkSpace(e);
    emojiPickerOpen = !emojiPickerOpen;
    menuOpen = false;
  }

  function handleEmojiClick(emoji) {
    emojiPickerOpen = false;
    onReact(message.id, emoji);
  }

  const emojis = ['👍', '❤️', '😂', '😮', '😢', '🙏'];

  // Close menus on click outside
  function handleWindowClick() {
    if (menuOpen || emojiPickerOpen) {
      menuOpen = false;
      emojiPickerOpen = false;
    }
  }
</script>

<svelte:window onclick={handleWindowClick} />

<div class="msg-row" class:sent={isMine} class:received={!isMine} class:hide-author={!showAuthor} bind:this={rowEl} data-seq-id={message.seq_id} data-sender-id={message.sender_id}>
  {#if !isMine && showAuthor}
    <div class="avatar" style="background: {chatStore.getColorForName(senderName)}">
      <span>{chatStore.getInitials(senderName)}</span>
    </div>
  {/if}

  <div class="bubble-wrapper">
    {#if !isMine && showAuthor}
      <span class="author-name">{senderName}</span>
    {/if}
    <div class="bubble" class:sent={isMine} class:received={!isMine} class:deleted={message.deleted}>
      {#if message.forwarded}
        <span class="forwarded-label">↪ Reenviado</span>
      {/if}

      {#if message.reply_info}
        <div class="reply-quote">
          <span class="reply-author">{message.reply_info.sender_name}</span>
          <span class="reply-text">{message.reply_info.text}</span>
        </div>
      {/if}

      {#if message.edited}
        <span class="edited-label">Editado</span>
      {/if}

      {#if message.deleted}
        <p class="text deleted-text">Este mensaje fue eliminado</p>
      {:else}
        <p class="text">{message.text}</p>
      {/if}
      <div class="meta">
        <span class="time">{formatTime(message.timestamp)}</span>
        {#if isMine && !message.deleted}
          <span class="status-tick">
            {#if message.status === 'read'}
              <svg width="18" height="12" viewBox="0 0 18 12"><path d="M1 6.5l3.5 4L12 1" fill="none" stroke="#53bdeb" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/><path d="M6 6.5l3.5 4L17 1" fill="none" stroke="#53bdeb" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>
            {:else if message.status === 'delivered'}
              <svg width="18" height="12" viewBox="0 0 18 12"><path d="M1 6.5l3.5 4L12 1" fill="none" stroke="#92a58c" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/><path d="M6 6.5l3.5 4L17 1" fill="none" stroke="#92a58c" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>
            {:else}
              <svg width="12" height="12" viewBox="0 0 12 12"><path d="M1 6.5l3.5 4L11 1" fill="none" stroke="#92a58c" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>
            {/if}
          </span>
        {/if}
      </div>

      {#if !message.deleted}
        <button class="menu-trigger" onclick={toggleMenu}>
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M6 9l6 6 6-6"/></svg>
        </button>

        {#if menuOpen}
          <div class="context-menu" class:above={menuAbove} onclick={(e) => e.stopPropagation()}>
            <button class="menu-item" onclick={() => handleMenuAction(() => onReply(message))}>
              <span>↩</span> Responder
            </button>
            <button class="menu-item" onclick={openEmojiPicker}>
              <span>😊</span> Reaccionar
            </button>
            <button class="menu-item" onclick={() => handleMenuAction(() => onForward(message))}>
              <span>↪</span> Reenviar
            </button>
            {#if message.pinned}
              <button class="menu-item" onclick={() => handleMenuAction(() => onUnpin(message.id))}>
                <span>📌</span> Desfijar
              </button>
            {:else}
              <button class="menu-item" onclick={() => handleMenuAction(() => onPin(message.id))}>
                <span>📌</span> Fijar
              </button>
            {/if}
            <button class="menu-item" onclick={() => handleMenuAction(() => onShowInfo(message))}>
              <span>ℹ</span> Info
            </button>
            {#if canEdit}
              <button class="menu-item" onclick={() => handleMenuAction(() => onEdit(message))}>
                <span>✏</span> Editar
              </button>
            {/if}
            {#if isMine}
              <button class="menu-item danger" onclick={() => handleMenuAction(() => chatStore.remove(message.id))}>
                <span>🗑</span> Eliminar
              </button>
            {/if}
          </div>
        {/if}

        {#if emojiPickerOpen}
          <div class="emoji-picker" class:above={menuAbove} onclick={(e) => e.stopPropagation()}>
            {#each emojis as emoji}
              <button class="emoji-btn" onclick={() => handleEmojiClick(emoji)}>{emoji}</button>
            {/each}
          </div>
        {/if}
      {/if}
    </div>

    {#if message.reactions && Object.keys(message.reactions).length > 0}
      <div class="reactions-row">
        {#each Object.entries(message.reactions) as [emoji, userIds]}
          <button
            class="reaction-pill"
            class:mine={userIds.includes(chatStore.currentUser?.ID)}
            onclick={() => onReact(message.id, emoji)}
          >
            <span class="reaction-emoji">{emoji}</span>
            <span class="reaction-count">{userIds.length}</span>
          </button>
        {/each}
      </div>
    {/if}

    {#if readAvatars.length > 0}
      <div class="read-avatars">
        {#each readAvatars.slice(0, 3) as reader}
          <div class="read-avatar" style="background: {chatStore.getColorForName(reader.name)}">
            <span>{chatStore.getInitials(reader.name)}</span>
          </div>
        {/each}
        {#if readAvatars.length > 3}
          <div class="read-avatar overflow">+{readAvatars.length - 3}</div>
        {/if}
      </div>
    {/if}
  </div>
</div>

<style>
  .msg-row {
    display: flex;
    gap: 8px;
    max-width: 70%;
  }

  .msg-row.sent {
    align-self: flex-end;
  }

  .msg-row.received {
    align-self: flex-start;
  }

  .msg-row.received.hide-author {
    margin-left: 40px;
  }

  .avatar {
    width: 32px;
    height: 32px;
    min-width: 32px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    align-self: flex-end;
  }

  .avatar span {
    color: white;
    font-size: 11px;
    font-weight: 600;
  }

  .bubble-wrapper {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .author-name {
    font-size: 11px;
    font-weight: 600;
    color: var(--text-secondary);
    padding-left: 14px;
  }

  .bubble {
    padding: 10px 14px;
    display: flex;
    flex-direction: column;
    gap: 4px;
    position: relative;
  }

  .bubble.received {
    background: var(--bubble-received);
    border-radius: 0 18px 18px 18px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.19);
  }

  .bubble.sent {
    background: linear-gradient(135deg, var(--bubble-sent-start), var(--bubble-sent-end));
    border-radius: 18px 0 18px 18px;
  }

  .bubble.deleted {
    opacity: 0.6;
  }

  .text {
    font-size: 13.5px;
    line-height: 1.4;
    color: var(--text-primary);
    word-break: break-word;
  }

  .deleted-text {
    font-style: italic;
    color: var(--text-muted);
  }

  .meta {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 6px;
  }

  .time {
    font-size: 10px;
    color: rgba(255, 255, 255, 0.6);
  }

  .status-tick {
    display: flex;
    align-items: center;
  }

  /* Edited label */
  .edited-label {
    font-size: 10px;
    font-style: italic;
    color: rgba(255, 255, 255, 0.45);
  }

  /* Forwarded label */
  .forwarded-label {
    font-size: 11px;
    font-style: italic;
    color: rgba(255, 255, 255, 0.5);
    margin-bottom: 2px;
  }

  /* Reply quote */
  .reply-quote {
    background: rgba(255, 255, 255, 0.08);
    border-left: 3px solid #7fdbea;
    border-radius: 4px;
    padding: 6px 10px;
    margin-bottom: 4px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .reply-author {
    font-size: 11px;
    font-weight: 600;
    color: #7fdbea;
  }

  .bubble.sent .reply-author {
    color: #b2f0ff;
  }

  .reply-text {
    font-size: 12px;
    color: rgba(255, 255, 255, 0.6);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 250px;
  }

  /* Menu trigger */
  .menu-trigger {
    position: absolute;
    top: 4px;
    right: 4px;
    background: rgba(0, 0, 0, 0.25);
    border: none;
    border-radius: 50%;
    width: 22px;
    height: 22px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    color: rgba(255, 255, 255, 0.7);
    opacity: 0;
    transition: opacity 0.15s;
  }

  .msg-row:hover .menu-trigger {
    opacity: 1;
  }

  .menu-trigger:hover {
    background: rgba(0, 0, 0, 0.4);
    color: white;
  }

  /* Context menu */
  .context-menu {
    position: absolute;
    top: 28px;
    background: #2b2c2f;
    border: 1px solid var(--border-color, #3a3b3e);
    border-radius: 8px;
    padding: 4px 0;
    min-width: 160px;
    z-index: 100;
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.4);
  }

  .context-menu.above {
    top: auto;
    bottom: 28px;
  }

  .bubble.sent .context-menu {
    right: 4px;
  }

  .bubble.received .context-menu {
    left: 4px;
  }

  .menu-item {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 8px 14px;
    background: none;
    border: none;
    color: var(--text-primary, #e4e6eb);
    font-size: 13px;
    cursor: pointer;
    text-align: left;
  }

  .menu-item:hover {
    background: rgba(255, 255, 255, 0.08);
  }

  .menu-item.danger {
    color: #ff6b6b;
  }

  .menu-item.danger:hover {
    background: rgba(255, 107, 107, 0.1);
  }

  /* Emoji picker */
  .emoji-picker {
    position: absolute;
    top: 28px;
    background: #2b2c2f;
    border: 1px solid var(--border-color, #3a3b3e);
    border-radius: 12px;
    padding: 6px 8px;
    display: flex;
    gap: 4px;
    z-index: 100;
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.4);
  }

  .emoji-picker.above {
    top: auto;
    bottom: 28px;
  }

  .bubble.sent .emoji-picker {
    right: 4px;
  }

  .bubble.received .emoji-picker {
    left: 4px;
  }

  .emoji-btn {
    background: none;
    border: none;
    font-size: 20px;
    cursor: pointer;
    padding: 4px;
    border-radius: 6px;
    line-height: 1;
  }

  .emoji-btn:hover {
    background: rgba(255, 255, 255, 0.1);
  }

  /* Reactions row */
  .reactions-row {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin-top: 2px;
  }

  .reaction-pill {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 2px 8px;
    border-radius: 12px;
    background: rgba(255, 255, 255, 0.08);
    border: 1px solid transparent;
    cursor: pointer;
    font-size: 12px;
    color: var(--text-primary, #e4e6eb);
  }

  .reaction-pill:hover {
    background: rgba(255, 255, 255, 0.14);
  }

  .reaction-pill.mine {
    border-color: var(--accent, #25d366);
    background: rgba(37, 211, 102, 0.12);
  }

  .reaction-emoji {
    font-size: 14px;
    line-height: 1;
  }

  .reaction-count {
    font-size: 11px;
    font-weight: 600;
  }

  /* Read avatars */
  .read-avatars {
    display: flex;
    align-self: flex-end;
    margin-top: 4px;
    gap: 0;
  }

  .read-avatar {
    width: 16px;
    height: 16px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-left: -4px;
    border: 1.5px solid #222222;
  }

  .read-avatar:first-child {
    margin-left: 0;
  }

  .read-avatar span {
    color: white;
    font-size: 7px;
    font-weight: 700;
    line-height: 1;
  }

  .read-avatar.overflow {
    background: #555;
    font-size: 7px;
    color: white;
  }
</style>
