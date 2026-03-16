// Tests del caso de uso GetCursor.
// Casos cubiertos: happy path devuelve {0,0} para participante nuevo, refleja valores
// después de un advance, conversación inexistente (ErrConversationNotFound) y
// no participante (ErrNotParticipant).
package usecases

import (
	"errors"
	"testing"

	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

func TestGetCursor_HappyPath(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	cursorRepo := memory.NewInMemoryCursorRepository()
	convRepo.Save(entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"})

	uc := NewGetCursorUseCase(convRepo, cursorRepo)
	c, err := uc.Execute("conv-1", "alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastDeliveredSeq != 0 || c.LastReadSeq != 0 {
		t.Errorf("expected {0, 0}, got {%d, %d}", c.LastDeliveredSeq, c.LastReadSeq)
	}
}

func TestGetCursor_AfterAdvance(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	cursorRepo := memory.NewInMemoryCursorRepository()
	convRepo.Save(entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"})

	cursorRepo.AdvanceDelivery("alice", "conv-1", 3)
	cursorRepo.AdvanceRead("alice", "conv-1", 2)

	uc := NewGetCursorUseCase(convRepo, cursorRepo)
	c, err := uc.Execute("conv-1", "alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastDeliveredSeq != 3 {
		t.Errorf("expected delivered 3, got %d", c.LastDeliveredSeq)
	}
	if c.LastReadSeq != 2 {
		t.Errorf("expected read 2, got %d", c.LastReadSeq)
	}
}

func TestGetCursor_ConversationNotFound(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	cursorRepo := memory.NewInMemoryCursorRepository()

	uc := NewGetCursorUseCase(convRepo, cursorRepo)
	_, err := uc.Execute("nonexistent", "alice")
	if !errors.Is(err, domainerrors.ErrConversationNotFound) {
		t.Errorf("expected ErrConversationNotFound, got %v", err)
	}
}

func TestGetCursor_NotParticipant(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	cursorRepo := memory.NewInMemoryCursorRepository()
	convRepo.Save(entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"})

	uc := NewGetCursorUseCase(convRepo, cursorRepo)
	_, err := uc.Execute("conv-1", "carol")
	if !errors.Is(err, domainerrors.ErrNotParticipant) {
		t.Errorf("expected ErrNotParticipant, got %v", err)
	}
}
