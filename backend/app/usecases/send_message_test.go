// Tests del caso de uso SendMessage.
// Casos cubiertos: happy path, no participante (ErrNotParticipant), contenido vacío
// (ErrEmptyContent), contenido demasiado largo (ErrMessageTooLong) y conversación
// inexistente (ErrConversationNotFound).
package usecases

import (
	"errors"
	"strings"
	"testing"

	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

func setupSendMsgTest() (*SendMessageUseCase, string) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	conv := entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"}
	convRepo.Save(conv)
	uc := NewSendMessageUseCase(convRepo, msgRepo)
	return uc, conv.ID
}

func TestSendMessage_HappyPath(t *testing.T) {
	uc, convID := setupSendMsgTest()

	msg, err := uc.Execute(convID, "alice", "Hola Bob!")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg.Content != "Hola Bob!" {
		t.Errorf("expected content 'Hola Bob!', got %q", msg.Content)
	}
	if msg.SenderID != "alice" {
		t.Errorf("expected sender alice, got %s", msg.SenderID)
	}
	if msg.SeqID != 1 {
		t.Errorf("expected seq_id 1, got %d", msg.SeqID)
	}
}

func TestSendMessage_NotParticipant(t *testing.T) {
	uc, convID := setupSendMsgTest()

	_, err := uc.Execute(convID, "carol", "Hola!")
	if !errors.Is(err, domainerrors.ErrNotParticipant) {
		t.Errorf("expected ErrNotParticipant, got %v", err)
	}
}

func TestSendMessage_EmptyContent(t *testing.T) {
	uc, convID := setupSendMsgTest()

	_, err := uc.Execute(convID, "alice", "")
	if !errors.Is(err, domainerrors.ErrEmptyContent) {
		t.Errorf("expected ErrEmptyContent, got %v", err)
	}
}

func TestSendMessage_TooLong(t *testing.T) {
	uc, convID := setupSendMsgTest()

	_, err := uc.Execute(convID, "alice", strings.Repeat("a", 4001))
	if !errors.Is(err, domainerrors.ErrMessageTooLong) {
		t.Errorf("expected ErrMessageTooLong, got %v", err)
	}
}

func TestSendMessage_ConversationNotFound(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	uc := NewSendMessageUseCase(convRepo, msgRepo)

	_, err := uc.Execute("nonexistent", "alice", "Hola!")
	if !errors.Is(err, domainerrors.ErrConversationNotFound) {
		t.Errorf("expected ErrConversationNotFound, got %v", err)
	}
}
