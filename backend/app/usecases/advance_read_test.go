// Tests del caso de uso AdvanceRead.
// Casos cubiertos: happy path, auto-corrección de delivery cuando read lo supera,
// idempotencia, monotonicidad, seq mayor al último mensaje (ErrSeqExceedsLast),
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

func setupAdvanceReadTest() (*AdvanceReadUseCase, *memory.InMemoryCursorRepository) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	cursorRepo := memory.NewInMemoryCursorRepository()
	convRepo.Save(entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"})
	msgRepo.Save(entities.Message{ID: "m1", ConversationID: "conv-1", SenderID: "alice", Content: "msg-1", CreatedAt: time.Now()})
	msgRepo.Save(entities.Message{ID: "m2", ConversationID: "conv-1", SenderID: "bob", Content: "msg-2", CreatedAt: time.Now()})
	msgRepo.Save(entities.Message{ID: "m3", ConversationID: "conv-1", SenderID: "alice", Content: "msg-3", CreatedAt: time.Now()})
	uc := NewAdvanceReadUseCase(convRepo, msgRepo, cursorRepo)
	return uc, cursorRepo
}

func TestAdvanceRead_HappyPath(t *testing.T) {
	uc, _ := setupAdvanceReadTest()
	c, err := uc.Execute("conv-1", "alice", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastReadSeq != 2 {
		t.Errorf("expected read 2, got %d", c.LastReadSeq)
	}
}

func TestAdvanceRead_AutoCorrectsDelivery(t *testing.T) {
	uc, cursorRepo := setupAdvanceReadTest()
	cursorRepo.AdvanceDelivery("alice", "conv-1", 1)
	c, err := uc.Execute("conv-1", "alice", 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastReadSeq != 3 {
		t.Errorf("expected read 3, got %d", c.LastReadSeq)
	}
	if c.LastDeliveredSeq != 3 {
		t.Errorf("expected delivered auto-corrected to 3, got %d", c.LastDeliveredSeq)
	}
}

func TestAdvanceRead_Idempotent(t *testing.T) {
	uc, _ := setupAdvanceReadTest()
	uc.Execute("conv-1", "alice", 2)
	c, err := uc.Execute("conv-1", "alice", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastReadSeq != 2 {
		t.Errorf("expected 2, got %d", c.LastReadSeq)
	}
}

func TestAdvanceRead_Monotonic(t *testing.T) {
	uc, _ := setupAdvanceReadTest()
	uc.Execute("conv-1", "alice", 3)
	c, err := uc.Execute("conv-1", "alice", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastReadSeq != 3 {
		t.Errorf("expected 3 (monotonic), got %d", c.LastReadSeq)
	}
}

func TestAdvanceRead_SeqExceedsLast(t *testing.T) {
	uc, _ := setupAdvanceReadTest()
	_, err := uc.Execute("conv-1", "alice", 10)
	if !errors.Is(err, domainerrors.ErrSeqExceedsLast) {
		t.Errorf("expected ErrSeqExceedsLast, got %v", err)
	}
}

func TestAdvanceRead_ConversationNotFound(t *testing.T) {
	uc, _ := setupAdvanceReadTest()
	_, err := uc.Execute("nonexistent", "alice", 1)
	if !errors.Is(err, domainerrors.ErrConversationNotFound) {
		t.Errorf("expected ErrConversationNotFound, got %v", err)
	}
}

func TestAdvanceRead_NotParticipant(t *testing.T) {
	uc, _ := setupAdvanceReadTest()
	_, err := uc.Execute("conv-1", "carol", 1)
	if !errors.Is(err, domainerrors.ErrNotParticipant) {
		t.Errorf("expected ErrNotParticipant, got %v", err)
	}
}
