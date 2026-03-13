// ===== MOLECULE: MessageBubble =====
// createMessageBubble(msg, opts) → HTML string
// opts: { selectionMode, selectedMsgIds, chatSearchTerm }
// Depends on globals: highlightText, createMessageStatus, showMsgContextMenu,
//   showEmojiPicker, toggleMsgSelect, startReply, scrollToMsg, removeReaction

function createMessageBubble(msg, { selectionMode, selectedMsgIds, chatSearchTerm }) {
  const isSelected = selectionMode && selectedMsgIds.has(msg.id);
  const selClass = selectionMode ? ' selection-mode' : '';
  const selectedClass = isSelected ? ' selected' : '';
  const checkboxHTML = selectionMode ? `<div class="msg-checkbox"></div>` : '';
  const onClickRow = selectionMode
    ? `onclick="toggleMsgSelect('${msg.id}')"`
    : `ondblclick="startReply('${msg.id}')"`;

  const reactionsHTML = msg.reactions && msg.reactions.length
    ? `<div class="bubble-reactions">${msg.reactions.map(r => `<span class="bubble-reaction" onclick="removeReaction('${msg.id}', '${r}')">${r}</span>`).join('')}</div>`
    : '';

  const replyQuoteHTML = msg.replyTo
    ? `<div class="reply-quote ${msg.replyTo.type === 'sent' ? 'self' : 'other'}" onclick="scrollToMsg('${msg.replyTo.id}')">
         <div class="reply-quote-accent"></div>
         <div class="reply-quote-body">
           <span class="reply-quote-sender ${msg.replyTo.type === 'sent' ? 'self' : 'other'}">${msg.replyTo.sender}</span>
           <span class="reply-quote-text">${msg.replyTo.text}</span>
         </div>
       </div>`
    : '';

  const forwardedLabelHTML = msg.forwarded
    ? `<div class="bubble-forwarded-label"><svg xmlns="http://www.w3.org/2000/svg" width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="15 17 20 12 15 7"/><path d="M4 18v-2a4 4 0 0 1 4-4h12"/></svg>Reenviado</div>`
    : '';

  if (msg.type === 'received') {
    if (msg.deletedForAll) {
      return `
        <div class="message-row received${selClass}${selectedClass}" id="msg-${msg.id}" data-msg-id="${msg.id}" ${onClickRow}>
          ${checkboxHTML}
          <div class="bubble-container">
            <div class="bubble bubble-received bubble-deleted">
              <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14H6L5 6"/><path d="M10 11v6"/><path d="M14 11v6"/><path d="M9 6V4h6v2"/></svg>
              <span>Este mensaje fue eliminado</span>
            </div>
          </div>
        </div>`;
    }
    return `
      <div class="message-row received${msg.reactions && msg.reactions.length ? ' has-reactions' : ''}${selClass}${selectedClass}" id="msg-${msg.id}" data-msg-id="${msg.id}" ${onClickRow}>
        ${checkboxHTML}
        <div class="bubble-container">
          <div class="bubble bubble-received">
            ${forwardedLabelHTML}
            ${replyQuoteHTML}
            <span class="bubble-text">${highlightText(msg.text, chatSearchTerm)}<span class="bubble-spacer"></span></span>
            <span class="bubble-time bubble-time-abs">${msg.time}</span>
          </div>
          <button class="msg-menu-btn" onclick="showMsgContextMenu(event, '${msg.id}')"><i data-lucide="chevron-down"></i></button>
          ${reactionsHTML}
        </div>
        <button class="msg-reaction-btn" onclick="showEmojiPicker(event, '${msg.id}')">
          <i data-lucide="smile-plus"></i>
        </button>
      </div>
    `;
  } else {
    if (msg.deletedForAll) {
      return `
        <div class="message-row sent${selClass}${selectedClass}" id="msg-${msg.id}" data-msg-id="${msg.id}" ${onClickRow}>
          ${checkboxHTML}
          <div class="bubble-container">
            <div class="bubble bubble-sent bubble-deleted">
              <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14H6L5 6"/><path d="M10 11v6"/><path d="M14 11v6"/><path d="M9 6V4h6v2"/></svg>
              <span>Eliminaste este mensaje</span>
            </div>
          </div>
        </div>`;
    }

    return `
      <div class="message-row sent${msg.reactions && msg.reactions.length ? ' has-reactions' : ''}${selClass}${selectedClass}" id="msg-${msg.id}" data-msg-id="${msg.id}" ${onClickRow}>
        ${checkboxHTML}
        <button class="msg-reaction-btn" onclick="showEmojiPicker(event, '${msg.id}')">
          <i data-lucide="smile-plus"></i>
        </button>
        <div class="bubble-container">
          <div class="bubble bubble-sent">
            ${forwardedLabelHTML}
            ${replyQuoteHTML}
            <span class="bubble-text">${highlightText(msg.text, chatSearchTerm)}<span class="bubble-spacer"></span></span>
            <div class="bubble-meta bubble-meta-abs">
              <span class="bubble-time">${msg.time}</span>
              ${createMessageStatus(msg.status)}
            </div>
          </div>
          <button class="msg-menu-btn sent" onclick="showMsgContextMenu(event, '${msg.id}')"><i data-lucide="chevron-down"></i></button>
          ${reactionsHTML}
        </div>
      </div>
    `;
  }
}
