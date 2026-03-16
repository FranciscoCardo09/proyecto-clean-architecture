// Tests del repositorio en memoria de conversaciones.
// El test más importante es FindByParticipants_Symmetric: guarda con orden A-B
// y verifica que la búsqueda con orden B-A devuelve el mismo registro.
// También cubre FindByID, FindByID inexistente y FindByUserID con múltiples conversaciones.
package memory

import (
	"errors"
	"testing"

	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

func TestConvRepo_SaveAndFindByID(t *testing.T) {
	repo := NewInMemoryConversationRepository()
	conv := entities.Conversation{ID: "conv-1", Participant1: "a", Participant2: "b"}

	if err := repo.Save(conv); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	found, err := repo.FindByID("conv-1")
	if err != nil {
		t.Fatalf("unexpected error on FindByID: %v", err)
	}
	if found.ID != "conv-1" {
		t.Errorf("expected ID conv-1, got %s", found.ID)
	}
}

func TestConvRepo_FindByID_NotFound(t *testing.T) {
	repo := NewInMemoryConversationRepository()

	_, err := repo.FindByID("nonexistent")
	if !errors.Is(err, domainerrors.ErrConversationNotFound) {
		t.Errorf("expected ErrConversationNotFound, got %v", err)
	}
}

func TestConvRepo_FindByParticipants_Symmetric(t *testing.T) {
	repo := NewInMemoryConversationRepository()
	conv := entities.Conversation{ID: "conv-1", Participant1: "alice", Participant2: "bob"}
	repo.Save(conv)

	// Buscar en orden original
	found1, err := repo.FindByParticipants("alice", "bob")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found1.ID != "conv-1" {
		t.Errorf("expected conv-1, got %s", found1.ID)
	}

	// Buscar en orden inverso (simetría)
	found2, err := repo.FindByParticipants("bob", "alice")
	if err != nil {
		t.Fatalf("unexpected error on reverse lookup: %v", err)
	}
	if found2.ID != "conv-1" {
		t.Errorf("expected conv-1 on reverse, got %s", found2.ID)
	}
}

func TestConvRepo_FindByUserID(t *testing.T) {
	repo := NewInMemoryConversationRepository()
	repo.Save(entities.Conversation{ID: "c1", Participant1: "alice", Participant2: "bob"})
	repo.Save(entities.Conversation{ID: "c2", Participant1: "alice", Participant2: "carol"})
	repo.Save(entities.Conversation{ID: "c3", Participant1: "bob", Participant2: "carol"})

	convs, err := repo.FindByUserID("alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(convs) != 2 {
		t.Errorf("expected 2 conversations for alice, got %d", len(convs))
	}
}
