// Tests de la entidad User.
// Verifica todas las condiciones de NewUser: longitud mínima y máxima del nombre,
// soporte de caracteres Unicode y generación de ID. Cada test es independiente.
package entities

import (
	"errors"
	"strings"
	"testing"

	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

func TestNewUser_EmptyName(t *testing.T) {
	_, err := NewUser("")
	if !errors.Is(err, domainerrors.ErrInvalidName) {
		t.Errorf("expected ErrInvalidName, got %v", err)
	}
}

func TestNewUser_TooShort(t *testing.T) {
	_, err := NewUser("x")
	if !errors.Is(err, domainerrors.ErrInvalidName) {
		t.Errorf("expected ErrInvalidName for 1-char name, got %v", err)
	}
}

func TestNewUser_MinLength(t *testing.T) {
	user, err := NewUser("Ma")
	if err != nil {
		t.Fatalf("unexpected error for 2-char name: %v", err)
	}
	if user.Name != "Ma" {
		t.Errorf("expected name 'Ma', got %q", user.Name)
	}
	if user.ID == "" {
		t.Error("expected non-empty ID")
	}
}

func TestNewUser_MaxLength(t *testing.T) {
	name := strings.Repeat("a", 30)
	user, err := NewUser(name)
	if err != nil {
		t.Fatalf("unexpected error for 30-char name: %v", err)
	}
	if user.Name != name {
		t.Errorf("expected name %q, got %q", name, user.Name)
	}
}

func TestNewUser_TooLong(t *testing.T) {
	name := strings.Repeat("a", 31)
	_, err := NewUser(name)
	if !errors.Is(err, domainerrors.ErrInvalidName) {
		t.Errorf("expected ErrInvalidName for 31-char name, got %v", err)
	}
}

func TestNewUser_UnicodeSupport(t *testing.T) {
	user, err := NewUser("María")
	if err != nil {
		t.Fatalf("unexpected error for unicode name: %v", err)
	}
	if user.Name != "María" {
		t.Errorf("expected name 'María', got %q", user.Name)
	}
}
