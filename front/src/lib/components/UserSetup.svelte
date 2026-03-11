<script>
  import { chatStore } from '../stores.svelte.js';

  let name = $state('');

  function submit(e) {
    e.preventDefault();
    if (name.trim()) {
      chatStore.register(name.trim());
    }
  }
</script>

<div class="overlay">
  <form class="card" onsubmit={submit}>
    <h1>Quantex Chat</h1>
    <p>Ingresa tu nombre para comenzar</p>
    <input
      type="text"
      placeholder="Tu nombre..."
      bind:value={name}
      autofocus
    />
    {#if chatStore.error}
      <span class="error">{chatStore.error}</span>
    {/if}
    <button type="submit" disabled={!name.trim()}>Entrar al chat</button>
  </form>
</div>

<style>
  .overlay {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100vh;
    background: var(--bg-dark);
  }

  .card {
    background: var(--bg-panel);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    padding: 40px;
    display: flex;
    flex-direction: column;
    gap: 16px;
    width: 360px;
  }

  h1 {
    font-size: 24px;
    font-weight: 700;
    color: var(--text-primary);
  }

  p {
    font-size: 14px;
    color: var(--text-secondary);
  }

  input {
    background: var(--bg-input);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 10px 14px;
    color: var(--text-primary);
    font-family: 'Inter', sans-serif;
    font-size: 14px;
    outline: none;
  }

  input:focus {
    border-color: var(--accent);
  }

  button {
    background: var(--accent);
    color: white;
    border: none;
    border-radius: 8px;
    padding: 10px;
    font-family: 'Inter', sans-serif;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
  }

  button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .error {
    color: #ff6b6b;
    font-size: 13px;
  }
</style>
