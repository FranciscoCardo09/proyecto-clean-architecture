// Tests de la entidad Message.
// Cubre: construcción válida, contenido vacío, límite exacto de 4000 caracteres
// y rechazo al superar 4001 caracteres. La validación usa RuneCountInString
// por lo que el conteo es por caracter Unicode, no por byte.
package entities

import (
	"errors"
	"strings"
	"testing"

	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

func TestNewMessage_Valid(t *testing.T) {
	msg, err := NewMessage("conv-1", "user-1", "Hola!")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg.ID == "" {
		t.Error("expected non-empty ID")
	}
	if msg.ConversationID != "conv-1" {
		t.Errorf("expected conversation_id conv-1, got %s", msg.ConversationID)
	}
	if msg.SenderID != "user-1" {
		t.Errorf("expected sender_id user-1, got %s", msg.SenderID)
	}
	if msg.Content != "Hola!" {
		t.Errorf("expected content 'Hola!', got %q", msg.Content)
	}
	if msg.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
}

func TestNewMessage_EmptyContent(t *testing.T) {
	_, err := NewMessage("conv-1", "user-1", "")
	if !errors.Is(err, domainerrors.ErrEmptyContent) {
		t.Errorf("expected ErrEmptyContent, got %v", err)
	}
}

func TestNewMessage_MaxLength(t *testing.T) {
	content := strings.Repeat("a", 4000)
	msg, err := NewMessage("conv-1", "user-1", content)
	if err != nil {
		t.Fatalf("unexpected error for 4000 chars: %v", err)
	}
	if len([]rune(msg.Content)) != 4000 {
		t.Errorf("expected 4000 runes, got %d", len([]rune(msg.Content)))
	}
}

func TestNewMessage_TooLong(t *testing.T) {
	content := strings.Repeat("a", 4001)
	_, err := NewMessage("conv-1", "user-1", content)
	if !errors.Is(err, domainerrors.ErrMessageTooLong) {
		t.Errorf("expected ErrMessageTooLong, got %v", err)
	}
}

func TestNewMessage_SeqIDZero(t *testing.T) {
	msg, err := NewMessage("conv-1", "user-1", "Hola")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg.SeqID != 0 {
		t.Errorf("expected SeqID 0, got %d", msg.SeqID)
	}
}
