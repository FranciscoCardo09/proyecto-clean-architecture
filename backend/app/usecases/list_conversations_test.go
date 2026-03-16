// Tests del caso de uso ListConversations.
// Verifica slice vacío cuando no hay conversaciones, recuento correcto
// cuando el usuario es participante en varias, y orden por actividad descendente.
package usecases

import (
	"testing"
	"time"

	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
)

func TestListConversations_Empty(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	uc := NewListConversationsUseCase(convRepo, msgRepo)

	convs, err := uc.Execute("alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(convs) != 0 {
		t.Errorf("expected 0 conversations, got %d", len(convs))
	}
}

func TestListConversations_WithConversations(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	convRepo.Save(entities.Conversation{ID: "c1", Participant1: "alice", Participant2: "bob"})
	convRepo.Save(entities.Conversation{ID: "c2", Participant1: "alice", Participant2: "carol"})

	uc := NewListConversationsUseCase(convRepo, msgRepo)

	convs, err := uc.Execute("alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(convs) != 2 {
		t.Errorf("expected 2 conversations, got %d", len(convs))
	}
}

func TestListConversations_OrderedByActivity(t *testing.T) {
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()

	convRepo.Save(entities.Conversation{ID: "c1", Participant1: "alice", Participant2: "bob"})
	convRepo.Save(entities.Conversation{ID: "c2", Participant1: "alice", Participant2: "carol"})
	convRepo.Save(entities.Conversation{ID: "c3", Participant1: "alice", Participant2: "dave"})

	// c1: 1 mensaje, c2: 3 mensajes, c3: 0 mensajes
	msgRepo.Save(entities.Message{ID: "m1", ConversationID: "c1", SenderID: "alice", Content: "Hola", CreatedAt: time.Now()})
	msgRepo.Save(entities.Message{ID: "m2", ConversationID: "c2", SenderID: "alice", Content: "Hola", CreatedAt: time.Now()})
	msgRepo.Save(entities.Message{ID: "m3", ConversationID: "c2", SenderID: "carol", Content: "Hey", CreatedAt: time.Now()})
	msgRepo.Save(entities.Message{ID: "m4", ConversationID: "c2", SenderID: "alice", Content: "Qué tal", CreatedAt: time.Now()})

	uc := NewListConversationsUseCase(convRepo, msgRepo)

	convs, err := uc.Execute("alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(convs) != 3 {
		t.Fatalf("expected 3 conversations, got %d", len(convs))
	}

	// c2 (seq=3) primero, c1 (seq=1) segundo, c3 (seq=0) último
	if convs[0].ID != "c2" {
		t.Errorf("expected c2 first (most active), got %s", convs[0].ID)
	}
	if convs[1].ID != "c1" {
		t.Errorf("expected c1 second, got %s", convs[1].ID)
	}
	if convs[2].ID != "c3" {
		t.Errorf("expected c3 last (no messages), got %s", convs[2].ID)
	}
}
