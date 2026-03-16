// Tests del repositorio en memoria de usuarios.
// Verifica Save+FindAll, Save+FindByID y el error ErrUserNotFound cuando el ID no existe.
package memory

import (
	"errors"
	"testing"

	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

func TestSaveAndFindAll(t *testing.T) {
	repo := NewInMemoryUserRepository()

	user := entities.User{ID: "1", Name: "Alice"}
	if err := repo.Save(user); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	users, err := repo.FindAll()
	if err != nil {
		t.Fatalf("unexpected error on FindAll: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}
	if users[0].Name != "Alice" {
		t.Errorf("expected name 'Alice', got %q", users[0].Name)
	}
}

func TestSaveAndFindByID(t *testing.T) {
	repo := NewInMemoryUserRepository()

	user := entities.User{ID: "42", Name: "Bob"}
	repo.Save(user)

	found, err := repo.FindByID("42")
	if err != nil {
		t.Fatalf("unexpected error on FindByID: %v", err)
	}
	if found.Name != "Bob" {
		t.Errorf("expected name 'Bob', got %q", found.Name)
	}
}

func TestFindByID_NotFound(t *testing.T) {
	repo := NewInMemoryUserRepository()

	_, err := repo.FindByID("nonexistent")
	if !errors.Is(err, domainerrors.ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}
