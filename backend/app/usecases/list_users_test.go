// Tests del caso de uso ListUsers.
// Verifica que devuelve slice vacío cuando no hay usuarios y la cantidad correcta
// cuando existen registros previos en el repositorio.
package usecases

import (
	"testing"

	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
)

func TestListUsers_Empty(t *testing.T) {
	repo := memory.NewInMemoryUserRepository()
	uc := NewListUsersUseCase(repo)

	users, err := uc.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users) != 0 {
		t.Errorf("expected 0 users, got %d", len(users))
	}
}

func TestListUsers_WithUsers(t *testing.T) {
	repo := memory.NewInMemoryUserRepository()
	repo.Save(entities.User{ID: "1", Name: "Alice"})
	repo.Save(entities.User{ID: "2", Name: "Bob"})

	uc := NewListUsersUseCase(repo)

	users, err := uc.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2 users, got %d", len(users))
	}
}
