import {
  createUser, listUsers, createConversation, listConversations,
  fetchMessages, sendMessage as apiSendMessage, deleteMessage as apiDeleteMessage,
  updateReadCursor, getCursor, setCurrentUserID,
  createGroup as apiCreateGroup, getGroupMembers as apiGetGroupMembers, getAllCursors as apiGetAllCursors,
  sendReply as apiSendReply, addReaction as apiAddReaction, removeReaction as apiRemoveReaction,
  forwardMessage as apiForwardMessage, pinMessage as apiPinMessage, unpinMessage as apiUnpinMessage,
  getPinnedMessages as apiGetPinnedMessages, editMessage as apiEditMessage
} from './api.js';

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
  let currentUser = $state(null);
  let users = $state([]);
  let conversations = $state([]);
  let activeConversation = $state(null);
  let messages = $state([]);
  let lastReadSeq = $state(0);
  let loading = $state(false);
  let error = $state('');
  let groupCursors = $state([]);
  let groupMembers = $state([]);
  let replyingTo = $state(null);
  let editingMessage = $state(null);
  let pinnedMessages = $state([]);
  let ws = null;
  let highWaterMark = 0;
  let debounceTimer = null;

  function restoreSession() {
    const saved = localStorage.getItem('chatUser');
    if (saved) {
      try {
        const parsed = JSON.parse(saved);
        if (parsed && parsed.ID) {
          currentUser = parsed;
          setCurrentUserID(parsed.ID);
        }
      } catch { /* ignore */ }
    }
  }

  async function register(name) {
    try {
      error = '';
      const u = await createUser(name);
      if (u.error) { error = u.error; return; }
      currentUser = u;
      setCurrentUserID(u.ID);
      localStorage.setItem('chatUser', JSON.stringify(u));
      connectWS();
    } catch (e) {
      error = e.message;
    }
  }

  function logout() {
    flushReadAck();
    currentUser = null;
    activeConversation = null;
    messages = [];
    conversations = [];
    localStorage.removeItem('chatUser');
    if (ws) { ws.close(); ws = null; }
  }

  async function loadUsers() {
    try { users = await listUsers(); } catch (e) { error = e.message; }
  }

  async function loadConversations() {
    try {
      const result = await listConversations();
      conversations = result || [];
    } catch (e) { error = e.message; }
  }

  async function startConversation(otherUserID) {
    try {
      error = '';
      const conv = await createConversation(currentUser.ID, otherUserID);
      if (conv.error) { error = conv.error; return; }
      await loadConversations();
      selectConversation(conv.ID);
    } catch (e) { error = e.message; }
  }

  async function selectConversation(convID) {
    flushReadAck();
    activeConversation = convID;
    messages = [];
    highWaterMark = 0;
    try {
      const c = await getCursor(convID);
      lastReadSeq = c.LastReadSeq || 0;
      highWaterMark = lastReadSeq;
    } catch {
      lastReadSeq = 0;
    }
    await loadMessages();
    await loadPinned();
    // Load group data if it's a group
    const conv = conversations.find(c => c.ID === convID);
    if (conv && conv.Type === 'group') {
      try {
        groupCursors = await apiGetAllCursors(convID) || [];
        groupMembers = await apiGetGroupMembers(convID) || [];
      } catch {
        groupCursors = [];
        groupMembers = [];
      }
    } else {
      groupCursors = [];
      groupMembers = [];
    }
  }

  async function createGroup(name, memberIds) {
    try {
      error = '';
      const group = await apiCreateGroup(name, memberIds);
      if (group.error) { error = group.error; return; }
      await loadConversations();
      selectConversation(group.ID);
    } catch (e) { error = e.message; }
  }

  function isGroupConversation(conv) {
    return conv && conv.Type === 'group';
  }

  async function loadMessages() {
    if (!activeConversation) return;
    try {
      loading = true;
      error = '';
      const result = await fetchMessages(activeConversation);
      messages = result || [];
    } catch (e) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  async function send(text) {
    if (!currentUser || !activeConversation || !text.trim()) return;
    try {
      error = '';
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({
          type: 'send_message',
          conversation_id: activeConversation,
          text: text.trim()
        }));
      } else {
        await apiSendMessage(activeConversation, text.trim());
        await loadMessages();
      }
    } catch (e) {
      error = e.message;
    }
  }

  async function remove(id) {
    if (!activeConversation) return;
    try {
      error = '';
      await apiDeleteMessage(activeConversation, id);
      await loadMessages();
    } catch (e) {
      error = e.message;
    }
  }

  function setReplyingTo(msg) {
    replyingTo = msg;
  }

  function cancelReply() {
    replyingTo = null;
  }

  function setEditingMessage(msg) {
    editingMessage = msg;
    replyingTo = null;
  }

  function cancelEdit() {
    editingMessage = null;
  }

  async function edit(newText) {
    if (!editingMessage || !newText.trim()) return;
    try {
      error = '';
      await apiEditMessage(editingMessage.id, newText.trim());
      editingMessage = null;
      await loadMessages();
    } catch (e) {
      error = e.message;
    }
  }

  async function reply(text) {
    if (!currentUser || !activeConversation || !text.trim() || !replyingTo) return;
    try {
      error = '';
      await apiSendReply(activeConversation, text.trim(), replyingTo.id);
      replyingTo = null;
      await loadMessages();
    } catch (e) {
      error = e.message;
    }
  }

  async function react(messageID, emoji) {
    try {
      error = '';
      const msg = messages.find(m => m.id === messageID);
      const alreadyReacted = msg?.reactions?.[emoji]?.includes(currentUser.ID);
      if (alreadyReacted) {
        await apiRemoveReaction(messageID, emoji);
      } else {
        await apiAddReaction(messageID, emoji);
      }
      await loadMessages();
    } catch (e) {
      error = e.message;
    }
  }

  async function forward(messageID, targetConvID) {
    try {
      error = '';
      await apiForwardMessage(messageID, targetConvID);
      await loadConversations();
    } catch (e) {
      error = e.message;
    }
  }

  async function pin(messageID) {
    try {
      error = '';
      await apiPinMessage(messageID);
      await loadMessages();
      await loadPinned();
    } catch (e) {
      error = e.message;
    }
  }

  async function unpin(messageID) {
    try {
      error = '';
      await apiUnpinMessage(messageID);
      await loadMessages();
      await loadPinned();
    } catch (e) {
      error = e.message;
    }
  }

  async function loadPinned() {
    if (!activeConversation) { pinnedMessages = []; return; }
    try {
      pinnedMessages = await apiGetPinnedMessages(activeConversation) || [];
    } catch {
      pinnedMessages = [];
    }
  }

  let pendingConvID = null;
  let pendingSeq = 0;

  function flushReadAck() {
    clearTimeout(debounceTimer);
    if (!pendingConvID || pendingSeq <= 0) return;
    const convID = pendingConvID;
    const seq = pendingSeq;
    pendingConvID = null;
    pendingSeq = 0;
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'read_ack',
        conversation_id: convID,
        seq_id: seq
      }));
    } else {
      updateReadCursor(convID, seq);
    }
    loadConversations();
  }

  function markAsRead(seqId) {
    if (seqId > highWaterMark) {
      highWaterMark = seqId;
      pendingConvID = activeConversation;
      pendingSeq = highWaterMark;
      clearTimeout(debounceTimer);
      debounceTimer = setTimeout(flushReadAck, 800);
    }
  }

  if (typeof window !== 'undefined') {
    window.addEventListener('beforeunload', flushReadAck);
  }

  function connectWS() {
    if (!currentUser) return;
    if (ws) { ws.close(); ws = null; }

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    ws = new WebSocket(`${protocol}//${window.location.host}/ws?user_id=${currentUser.ID}`);

    ws.onopen = () => { loadConversations(); };

    ws.onmessage = async (event) => {
      const data = JSON.parse(event.data);

      if (data.type === 'new_message') {
        // Send delivery_ack immediately
        if (ws && ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({
            type: 'delivery_ack',
            conversation_id: data.conversation_id,
            seq_id: data.seq_id
          }));
        }

        if (data.conversation_id === activeConversation) {
          loadMessages();
        } else {
          conversations = conversations.map(c =>
            c.ID === data.conversation_id
              ? { ...c, unread_count: (c.unread_count || 0) + 1 }
              : c
          );
        }
        loadConversations();
      }

      if (data.type === 'status_update' && data.conversation_id === activeConversation) {
        loadMessages();
        // Refresh group cursors
        const conv = conversations.find(c => c.ID === activeConversation);
        if (conv && conv.Type === 'group') {
          try { groupCursors = await apiGetAllCursors(activeConversation) || []; } catch {}
        }
      }

      if (data.type === 'message_deleted') {
        if (data.conversation_id === activeConversation) {
          loadMessages();
        }
      }

      if (data.type === 'message_sent') {
        loadMessages();
      }

      if (data.type === 'reaction_update') {
        if (data.conversation_id === activeConversation) {
          loadMessages();
        }
      }

      if (data.type === 'message_edited') {
        if (data.conversation_id === activeConversation) {
          loadMessages();
        }
      }

      if (data.type === 'message_pinned') {
        if (data.conversation_id === activeConversation) {
          loadMessages();
          loadPinned();
        }
      }

      if (data.type === 'member_added' || data.type === 'member_removed') {
        loadConversations();
        if (data.conversation_id === activeConversation) {
          try {
            groupMembers = await apiGetGroupMembers(data.conversation_id) || [];
          } catch { /* ignore */ }
        }
      }
    };

    ws.onclose = () => {
      setTimeout(() => {
        if (currentUser) connectWS();
      }, 3000);
    };
  }

  function getOtherParticipant(conv) {
    if (!currentUser) return '';
    const otherID = conv.Participant1 === currentUser.ID ? conv.Participant2 : conv.Participant1;
    const u = users.find(u => u.ID === otherID);
    return u ? u.Name : otherID.slice(0, 8);
  }

  function getOtherParticipantID(conv) {
    if (!currentUser) return '';
    return conv.Participant1 === currentUser.ID ? conv.Participant2 : conv.Participant1;
  }

  restoreSession();

  return {
    get currentUser() { return currentUser; },
    get users() { return users; },
    get conversations() { return conversations; },
    get activeConversation() { return activeConversation; },
    get messages() { return messages; },
    get lastReadSeq() { return lastReadSeq; },
    get loading() { return loading; },
    get error() { return error; },
    get groupCursors() { return groupCursors; },
    get groupMembers() { return groupMembers; },
    get replyingTo() { return replyingTo; },
    get editingMessage() { return editingMessage; },
    get pinnedMessages() { return pinnedMessages; },
    register,
    logout,
    loadUsers,
    loadConversations,
    startConversation,
    selectConversation,
    loadMessages,
    send,
    reply,
    remove,
    connectWS,
    getColorForName,
    getInitials,
    markAsRead,
    flushReadAck,
    getOtherParticipant,
    getOtherParticipantID,
    createGroup,
    isGroupConversation,
    setReplyingTo,
    cancelReply,
    setEditingMessage,
    cancelEdit,
    edit,
    react,
    forward,
    pin,
    unpin,
    loadPinned
  };
}

export const chatStore = createChatStore();
