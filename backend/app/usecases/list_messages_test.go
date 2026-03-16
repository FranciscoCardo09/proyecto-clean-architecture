// Tests del caso de uso ListMessages.
// Casos cubiertos: happy path con múltiples mensajes, no participante (ErrNotParticipant),
// conversación inexistente (ErrConversationNotFound), filtrado por afterSeq y limit.
package usecases

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

func TestListMessages_HappyPath(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	convRepo.Save(entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"})
	msgRepo.Save(entities.Message{ID: "m1", ConversationID: "conv-1", SenderID: "alice", Content: "Hola", CreatedAt: time.Now()})
	msgRepo.Save(entities.Message{ID: "m2", ConversationID: "conv-1", SenderID: "bob", Content: "Hey", CreatedAt: time.Now()})

	uc := NewListMessagesUseCase(convRepo, msgRepo)

	msgs, err := uc.Execute("conv-1", "alice", 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 2 {
		t.Errorf("expected 2 messages, got %d", len(msgs))
	}
}

func TestListMessages_NotParticipant(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	convRepo.Save(entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"})

	uc := NewListMessagesUseCase(convRepo, msgRepo)

	_, err := uc.Execute("conv-1", "carol", 0, 0)
	if !errors.Is(err, domainerrors.ErrNotParticipant) {
		t.Errorf("expected ErrNotParticipant, got %v", err)
	}
}

func TestListMessages_ConversationNotFound(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()

	uc := NewListMessagesUseCase(convRepo, msgRepo)

	_, err := uc.Execute("nonexistent", "alice", 0, 0)
	if !errors.Is(err, domainerrors.ErrConversationNotFound) {
		t.Errorf("expected ErrConversationNotFound, got %v", err)
	}
}

func TestListMessages_AfterSeq(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	convRepo.Save(entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"})

	for i := 1; i <= 3; i++ {
		msgRepo.Save(entities.Message{ID: fmt.Sprintf("m%d", i), ConversationID: "conv-1", SenderID: "alice", Content: fmt.Sprintf("msg-%d", i), CreatedAt: time.Now()})
	}

	uc := NewListMessagesUseCase(convRepo, msgRepo)

	msgs, err := uc.Execute("conv-1", "alice", 1, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 2 {
		t.Errorf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].SeqID != 2 {
		t.Errorf("expected SeqID 2, got %d", msgs[0].SeqID)
	}
	if msgs[1].SeqID != 3 {
		t.Errorf("expected SeqID 3, got %d", msgs[1].SeqID)
	}
}

func TestListMessages_WithLimit(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	convRepo.Save(entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"})

	for i := 1; i <= 5; i++ {
		msgRepo.Save(entities.Message{ID: fmt.Sprintf("m%d", i), ConversationID: "conv-1", SenderID: "alice", Content: fmt.Sprintf("msg-%d", i), CreatedAt: time.Now()})
	}

	uc := NewListMessagesUseCase(convRepo, msgRepo)

	msgs, err := uc.Execute("conv-1", "alice", 0, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 2 {
		t.Errorf("expected 2 messages, got %d", len(msgs))
	}
}
