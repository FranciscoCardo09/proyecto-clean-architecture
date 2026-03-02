<script>
  import { chatStore } from '../stores.svelte.js';
  import MessageBubble from './MessageBubble.svelte';

  let inputText = $state('');
  let messagesEnd;

  const hasMessages = $derived(chatStore.messages.length > 0);

  $effect(() => {
    chatStore.messages;
    if (messagesEnd) {
      requestAnimationFrame(() => {
        messagesEnd.scrollIntoView({ behavior: 'smooth' });
      });
    }
  });

  function handleSend(e) {
    e.preventDefault();
    if (!inputText.trim()) return;
    chatStore.send(inputText);
    inputText = '';
  }

  function handleKeydown(e) {
    if (e.key === 'Enter' && !e.shiftKey) {
      handleSend(e);
    }
  }
</script>

<main class="chat-area">
  <div class="chat-header">
    <div class="user-info">
      <div class="avatar" style="background: {chatStore.getColorForName(chatStore.currentUser)}">
        <span>{chatStore.getInitials(chatStore.currentUser)}</span>
      </div>
      <div class="details">
        <span class="name">{chatStore.currentUser}</span>
        <div class="status">
          <span class="dot"></span>
          <span class="label">En línea</span>
        </div>
      </div>
    </div>
  </div>

  <div class="messages-area">
    {#if !hasMessages}
      <div class="empty-state">
        <p>No hay mensajes aún. Enviá el primero.</p>
      </div>
    {:else}
      {#each chatStore.messages as message (message.ID)}
        <MessageBubble {message} />
      {/each}
    {/if}
    <div bind:this={messagesEnd}></div>
  </div>

  {#if chatStore.error}
    <div class="error-bar">{chatStore.error}</div>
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

  .messages-area {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 20px 24px;
  }

  .empty-state {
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
</style>
