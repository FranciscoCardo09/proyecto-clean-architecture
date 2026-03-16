// Tests del caso de uso CreateUser.
// Verifica el happy path (nombre válido, usuario persiste en repo) y el rechazo
// de nombres inválidos propagando ErrInvalidName desde el dominio.
package usecases

import (
	"errors"
	"testing"

	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"

	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
)

func TestCreateUser_Valid(t *testing.T) {
	repo := memory.NewInMemoryUserRepository()
	uc := NewCreateUserUseCase(repo)

	user, err := uc.Execute("Carlos")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.Name != "Carlos" {
		t.Errorf("expected name 'Carlos', got %q", user.Name)
	}
	if user.ID == "" {
		t.Error("expected non-empty ID")
	}

	// Verify persisted
	users, _ := repo.FindAll()
	if len(users) != 1 {
		t.Errorf("expected 1 user in repo, got %d", len(users))
	}
}

func TestCreateUser_InvalidName(t *testing.T) {
	repo := memory.NewInMemoryUserRepository()
	uc := NewCreateUserUseCase(repo)

	_, err := uc.Execute("x")
	if !errors.Is(err, domainerrors.ErrInvalidName) {
		t.Errorf("expected ErrInvalidName, got %v", err)
	}
}
