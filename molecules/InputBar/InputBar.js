// ===== MOLECULE: InputBar =====
// Registers event listeners for the message input area.
// Depends on globals defined in app.js: sendBtn, messageInput, inputEmojiBtn, inputEmojiPicker, sendMessage

const INPUT_EMOJIS = [
  '😀','😂','😍','🥰','😎','🤔','😅','🙏','👍','👎','❤️','🔥','✅','🎉','🚀',
  '💯','👀','😢','😮','😡','🤣','😇','🥳','😴','🤯','💪','🙌','✌️','👏','🫡',
  '😬','🫠','🤝','💬','📌','📎','🗓️','📊','📈','📉','💡','⚡','🎯','🏆','🌟'
];

function initInputBar() {
  sendBtn.addEventListener('click', sendMessage);
  messageInput.addEventListener('keydown', e => { if (e.key === 'Enter') sendMessage(); });

  inputEmojiBtn.addEventListener('click', (e) => {
    e.stopPropagation();
    const isVisible = inputEmojiPicker.classList.contains('visible');
    if (isVisible) {
      inputEmojiPicker.classList.remove('visible');
      return;
    }
    inputEmojiPicker.innerHTML = INPUT_EMOJIS.map(em =>
      `<button class="emoji-option" data-emoji="${em}">${em}</button>`
    ).join('');
    inputEmojiPicker.querySelectorAll('.emoji-option').forEach(btn => {
      btn.addEventListener('click', (ev) => {
        ev.stopPropagation();
        const emoji = btn.dataset.emoji;
        const start = messageInput.selectionStart;
        const end = messageInput.selectionEnd;
        const val = messageInput.value;
        messageInput.value = val.slice(0, start) + emoji + val.slice(end);
        messageInput.focus();
        messageInput.setSelectionRange(start + emoji.length, start + emoji.length);
        inputEmojiPicker.classList.remove('visible');
      });
    });
    const rect = inputEmojiBtn.getBoundingClientRect();
    const pickerH = 230;
    const topPos = Math.max(8, rect.top - pickerH - 8);
    inputEmojiPicker.style.left = rect.left + 'px';
    inputEmojiPicker.style.top = topPos + 'px';
    inputEmojiPicker.style.bottom = 'auto';
    inputEmojiPicker.classList.add('visible');
  });
}
