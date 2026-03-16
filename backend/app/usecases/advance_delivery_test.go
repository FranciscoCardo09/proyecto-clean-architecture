// Tests del caso de uso AdvanceDelivery.
// Casos cubiertos: happy path, idempotencia (mismo seq dos veces), monotonicidad
// (seq menor no retrocede el cursor), seq mayor al último mensaje (ErrSeqExceedsLast),
// conversación inexistente (ErrConversationNotFound) y no participante (ErrNotParticipant).
package usecases

import (
	"errors"
	"testing"
	"time"

	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

func setupAdvanceDeliveryTest() (*AdvanceDeliveryUseCase, *memory.InMemoryMessageRepository) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	cursorRepo := memory.NewInMemoryCursorRepository()
	convRepo.Save(entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"})
	msgRepo.Save(entities.Message{ID: "m1", ConversationID: "conv-1", SenderID: "alice", Content: "msg-1", CreatedAt: time.Now()})
	msgRepo.Save(entities.Message{ID: "m2", ConversationID: "conv-1", SenderID: "bob", Content: "msg-2", CreatedAt: time.Now()})
	msgRepo.Save(entities.Message{ID: "m3", ConversationID: "conv-1", SenderID: "alice", Content: "msg-3", CreatedAt: time.Now()})
	uc := NewAdvanceDeliveryUseCase(convRepo, msgRepo, cursorRepo)
	return uc, msgRepo
}

func TestAdvanceDelivery_HappyPath(t *testing.T) {
	uc, _ := setupAdvanceDeliveryTest()
	c, err := uc.Execute("conv-1", "alice", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastDeliveredSeq != 2 {
		t.Errorf("expected 2, got %d", c.LastDeliveredSeq)
	}
}

func TestAdvanceDelivery_Idempotent(t *testing.T) {
	uc, _ := setupAdvanceDeliveryTest()
	uc.Execute("conv-1", "alice", 2)
	c, err := uc.Execute("conv-1", "alice", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastDeliveredSeq != 2 {
		t.Errorf("expected 2, got %d", c.LastDeliveredSeq)
	}
}

func TestAdvanceDelivery_Monotonic(t *testing.T) {
	uc, _ := setupAdvanceDeliveryTest()
	uc.Execute("conv-1", "alice", 3)
	c, err := uc.Execute("conv-1", "alice", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastDeliveredSeq != 3 {
		t.Errorf("expected 3 (monotonic), got %d", c.LastDeliveredSeq)
	}
}

func TestAdvanceDelivery_SeqExceedsLast(t *testing.T) {
	uc, _ := setupAdvanceDeliveryTest()
	_, err := uc.Execute("conv-1", "alice", 10)
	if !errors.Is(err, domainerrors.ErrSeqExceedsLast) {
		t.Errorf("expected ErrSeqExceedsLast, got %v", err)
	}
}

func TestAdvanceDelivery_ConversationNotFound(t *testing.T) {
	uc, _ := setupAdvanceDeliveryTest()
	_, err := uc.Execute("nonexistent", "alice", 1)
	if !errors.Is(err, domainerrors.ErrConversationNotFound) {
		t.Errorf("expected ErrConversationNotFound, got %v", err)
	}
}

func TestAdvanceDelivery_NotParticipant(t *testing.T) {
	uc, _ := setupAdvanceDeliveryTest()
	_, err := uc.Execute("conv-1", "carol", 1)
	if !errors.Is(err, domainerrors.ErrNotParticipant) {
		t.Errorf("expected ErrNotParticipant, got %v", err)
	}
}
