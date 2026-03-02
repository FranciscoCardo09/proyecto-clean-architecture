<script>
  import { chatStore } from '../stores.svelte.js';

  let { message } = $props();

  const isMine = $derived(message.Author === chatStore.currentUser);

  function formatTime(ts) {
    return new Date(ts).toLocaleTimeString('es-AR', { hour: '2-digit', minute: '2-digit' });
  }

  function handleDelete() {
    chatStore.remove(message.ID);
  }
</script>

<div class="msg-row" class:sent={isMine} class:received={!isMine}>
  {#if !isMine}
    <div class="avatar" style="background: {chatStore.getColorForName(message.Author)}">
      <span>{chatStore.getInitials(message.Author)}</span>
    </div>
  {/if}

  <div class="bubble-wrapper">
    {#if !isMine}
      <span class="author-name">{message.Author}</span>
    {/if}
    <div class="bubble" class:sent={isMine} class:received={!isMine}>
      <p class="text">{message.Text}</p>
      <div class="meta">
        <span class="time">{formatTime(message.Timestamp)}</span>
        {#if isMine}
          <button class="delete-btn" onclick={handleDelete} title="Eliminar">
            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>
            </svg>
          </button>
        {/if}
      </div>
    </div>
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

  .text {
    font-size: 13.5px;
    line-height: 1.4;
    color: var(--text-primary);
    word-break: break-word;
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

  .delete-btn {
    background: none;
    border: none;
    color: rgba(255, 255, 255, 0.4);
    cursor: pointer;
    padding: 2px;
    display: flex;
    align-items: center;
    opacity: 0;
    transition: opacity 0.15s;
  }

  .msg-row:hover .delete-btn {
    opacity: 1;
  }

  .delete-btn:hover {
    color: #ff6b6b;
  }
</style>
