// Tests del caso de uso CreateConversation.
// Casos cubiertos: happy path (created=true), idempotencia desde ambos lados (created=false,
// mismo ID), mismo usuario (ErrSameParticipant) y usuario inexistente (ErrUserNotFound).
package usecases

import (
	"errors"
	"testing"

	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

func setupConvTest() (*CreateConversationUseCase, *memory.InMemoryUserRepository, *memory.InMemoryConversationRepository) {
	userRepo := memory.NewInMemoryUserRepository()
	convRepo := memory.NewInMemoryConversationRepository()
	userRepo.Save(entities.User{ID: "alice", Name: "Alice"})
	userRepo.Save(entities.User{ID: "bob", Name: "Bob"})
	uc := NewCreateConversationUseCase(convRepo, userRepo)
	return uc, userRepo, convRepo
}

func TestCreateConversation_HappyPath(t *testing.T) {
	uc, _, _ := setupConvTest()

	conv, created, err := uc.Execute("alice", "bob")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !created {
		t.Error("expected created=true")
	}
	if conv.ID == "" {
		t.Error("expected non-empty ID")
	}
}

func TestCreateConversation_Idempotent(t *testing.T) {
	uc, _, _ := setupConvTest()

	conv1, created1, _ := uc.Execute("alice", "bob")
	conv2, created2, _ := uc.Execute("bob", "alice")

	if !created1 {
		t.Error("expected first call to create")
	}
	if created2 {
		t.Error("expected second call to return existing")
	}
	if conv1.ID != conv2.ID {
		t.Errorf("expected same ID, got %s vs %s", conv1.ID, conv2.ID)
	}
}

func TestCreateConversation_SameUser(t *testing.T) {
	uc, _, _ := setupConvTest()

	_, _, err := uc.Execute("alice", "alice")
	if !errors.Is(err, domainerrors.ErrSameParticipant) {
		t.Errorf("expected ErrSameParticipant, got %v", err)
	}
}

func TestCreateConversation_UserNotFound(t *testing.T) {
	uc, _, _ := setupConvTest()

	_, _, err := uc.Execute("alice", "nonexistent")
	if !errors.Is(err, domainerrors.ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}
