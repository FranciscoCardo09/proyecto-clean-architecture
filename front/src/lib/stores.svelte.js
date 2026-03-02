import { fetchMessages, sendMessage, deleteMessage } from './api.js';

const AVATAR_COLORS = [
  '#4A7C59', '#6B4C8A', '#C47A3B', '#3B6FA0',
  '#8B4A5E', '#5A7A4A', '#7A5C3B', '#4A6B8A'
];

function getColorForName(name) {
  let hash = 0;
  for (let i = 0; i < name.length; i++) {
    hash = name.charCodeAt(i) + ((hash << 5) - hash);
  }
  return AVATAR_COLORS[Math.abs(hash) % AVATAR_COLORS.length];
}

function getInitials(name) {
  return name.split(' ').map(w => w[0]).join('').toUpperCase().slice(0, 2);
}

function createChatStore() {
  let messages = $state([]);
  let currentUser = $state(localStorage.getItem('chatUser') || '');
  let loading = $state(false);
  let error = $state('');
  let pollInterval = null;

  async function load() {
    try {
      loading = true;
      error = '';
      messages = await fetchMessages();
    } catch (e) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  async function send(text) {
    if (!currentUser.trim() || !text.trim()) return;
    try {
      error = '';
      const msg = await sendMessage(currentUser.trim(), text.trim());
      messages = [...messages, msg];
    } catch (e) {
      error = e.message;
    }
  }

  async function remove(id) {
    try {
      error = '';
      await deleteMessage(id);
      messages = messages.filter(m => m.ID !== id);
    } catch (e) {
      error = e.message;
    }
  }

  function setUser(name) {
    currentUser = name;
    localStorage.setItem('chatUser', name);
  }

  function startPolling() {
    load();
    pollInterval = setInterval(load, 3000);
  }

  function stopPolling() {
    if (pollInterval) clearInterval(pollInterval);
  }

  return {
    get messages() { return messages; },
    get currentUser() { return currentUser; },
    get loading() { return loading; },
    get error() { return error; },
    load,
    send,
    remove,
    setUser,
    startPolling,
    stopPolling,
    getColorForName,
    getInitials
  };
}

export const chatStore = createChatStore();
