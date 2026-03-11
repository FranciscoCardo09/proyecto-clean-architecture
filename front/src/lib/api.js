let currentUserID = '';

export function setCurrentUserID(id) {
  currentUserID = id;
}

function headers(extra = {}) {
  const h = { 'Content-Type': 'application/json', ...extra };
  if (currentUserID) h['X-User-ID'] = currentUserID;
  return h;
}

export async function createUser(name) {
  const res = await fetch('/users', {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ name })
  });
  return res.json();
}

export async function listUsers() {
  const res = await fetch('/users', { headers: headers() });
  return res.json();
}

export async function createConversation(participant1, participant2) {
  const res = await fetch('/conversations', {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ participant1, participant2 })
  });
  return res.json();
}

export async function listConversations() {
  const res = await fetch('/conversations', { headers: headers() });
  return res.json();
}

export async function fetchMessages(conversationID, afterSeq = 0, limit = 0) {
  let url = `/conversations/${conversationID}/messages`;
  const params = [];
  if (afterSeq > 0) params.push(`after_seq=${afterSeq}`);
  if (limit > 0) params.push(`limit=${limit}`);
  if (params.length) url += '?' + params.join('&');
  const res = await fetch(url, { headers: headers() });
  return res.json();
}

export async function sendMessage(conversationID, text) {
  const res = await fetch(`/conversations/${conversationID}/messages`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ text })
  });
  return res.json();
}

export async function deleteMessage(conversationID, messageID) {
  const res = await fetch(`/conversations/${conversationID}/messages/${messageID}`, {
    method: 'DELETE',
    headers: headers()
  });
  if (!res.ok) throw new Error('Failed to delete');
}

export async function updateReadCursor(conversationID, lastReadSeq) {
  const res = await fetch(`/conversations/${conversationID}/read`, {
    method: 'PUT',
    headers: headers(),
    body: JSON.stringify({ last_read_seq: lastReadSeq })
  });
  return res.json();
}

export async function getCursor(conversationID) {
  const res = await fetch(`/conversations/${conversationID}/read`, { headers: headers() });
  return res.json();
}

export async function createGroup(name, memberIds) {
  const res = await fetch('/groups', {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ name, member_ids: memberIds })
  });
  return res.json();
}

export async function getGroupMembers(conversationId) {
  const res = await fetch(`/groups/${conversationId}/members`, { headers: headers() });
  return res.json();
}

export async function addGroupMember(conversationId, userId) {
  const res = await fetch(`/groups/${conversationId}/members`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ user_id: userId })
  });
  if (!res.ok) throw new Error('Failed to add member');
}

export async function removeGroupMember(conversationId, userId) {
  const res = await fetch(`/groups/${conversationId}/members/${userId}`, {
    method: 'DELETE',
    headers: headers()
  });
  if (!res.ok) throw new Error('Failed to remove member');
}

export async function getAllCursors(conversationId) {
  const res = await fetch(`/conversations/${conversationId}/cursors`, { headers: headers() });
  return res.json();
}

export async function sendReply(conversationID, text, replyToID) {
  const res = await fetch(`/conversations/${conversationID}/messages/reply`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ text, reply_to_id: replyToID })
  });
  return res.json();
}

export async function addReaction(messageID, emoji) {
  const res = await fetch(`/messages/${messageID}/reactions`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ emoji })
  });
  if (!res.ok) throw new Error('Failed to add reaction');
}

export async function removeReaction(messageID, emoji) {
  const res = await fetch(`/messages/${messageID}/reactions/${encodeURIComponent(emoji)}`, {
    method: 'DELETE',
    headers: headers()
  });
  if (!res.ok) throw new Error('Failed to remove reaction');
}

export async function forwardMessage(messageID, targetConversationID) {
  const res = await fetch(`/messages/${messageID}/forward`, {
    method: 'POST',
    headers: headers(),
    body: JSON.stringify({ target_conversation_id: targetConversationID })
  });
  return res.json();
}

export async function pinMessage(messageID) {
  const res = await fetch(`/messages/${messageID}/pin`, {
    method: 'POST',
    headers: headers()
  });
  if (!res.ok) throw new Error('Failed to pin message');
}

export async function unpinMessage(messageID) {
  const res = await fetch(`/messages/${messageID}/pin`, {
    method: 'DELETE',
    headers: headers()
  });
  if (!res.ok) throw new Error('Failed to unpin message');
}

export async function getPinnedMessages(conversationID) {
  const res = await fetch(`/conversations/${conversationID}/pinned`, { headers: headers() });
  return res.json();
}

export async function editMessage(messageID, text) {
  const res = await fetch(`/messages/${messageID}`, {
    method: 'PUT',
    headers: headers(),
    body: JSON.stringify({ text })
  });
  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    throw new Error(data.error || 'Failed to edit message');
  }
}
