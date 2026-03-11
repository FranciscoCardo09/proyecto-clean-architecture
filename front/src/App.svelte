<script>
  import { chatStore } from './lib/stores.svelte.js';
  import UserSetup from './lib/components/UserSetup.svelte';
  import Sidebar from './lib/components/Sidebar.svelte';
  import ChatArea from './lib/components/ChatArea.svelte';
  import { onMount } from 'svelte';

  const loggedIn = $derived(!!chatStore.currentUser);

  onMount(() => {
    if (chatStore.currentUser) {
      chatStore.connectWS();
      chatStore.loadUsers();
      chatStore.loadConversations();
    }
  });
</script>

{#if !loggedIn}
  <UserSetup />
{:else}
  <div class="layout">
    <Sidebar />
    <ChatArea />
  </div>
{/if}

<style>
  .layout {
    display: flex;
    height: 100vh;
    overflow: hidden;
  }
</style>
