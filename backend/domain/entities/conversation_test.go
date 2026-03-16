// Tests de la entidad Conversation.
// Cubre: rechazo de mismo usuario, normalización lexicográfica (A-B = B-A),
// HasParticipant para ambos lados y OtherParticipant en cada caso.
package entities

import (
	"errors"
	"testing"

	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

func TestNewConversation_SameUser(t *testing.T) {
	_, err := NewConversation("user-1", "user-1")
	if !errors.Is(err, domainerrors.ErrSameParticipant) {
		t.Errorf("expected ErrSameParticipant, got %v", err)
	}
}

func TestNewConversation_Valid(t *testing.T) {
	conv, err := NewConversation("user-a", "user-b")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if conv.ID == "" {
		t.Error("expected non-empty ID")
	}
	if conv.Participant1 != "user-a" || conv.Participant2 != "user-b" {
		t.Errorf("expected participants user-a, user-b, got %s, %s", conv.Participant1, conv.Participant2)
	}
}

func TestNewConversation_Normalization(t *testing.T) {
	conv1, _ := NewConversation("user-b", "user-a")
	conv2, _ := NewConversation("user-a", "user-b")

	if conv1.Participant1 != conv2.Participant1 || conv1.Participant2 != conv2.Participant2 {
		t.Errorf("expected same normalized order, got (%s,%s) vs (%s,%s)",
			conv1.Participant1, conv1.Participant2, conv2.Participant1, conv2.Participant2)
	}
}

func TestConversation_HasParticipant(t *testing.T) {
	conv, _ := NewConversation("user-a", "user-b")

	if !conv.HasParticipant("user-a") {
		t.Error("expected HasParticipant to return true for user-a")
	}
	if !conv.HasParticipant("user-b") {
		t.Error("expected HasParticipant to return true for user-b")
	}
	if conv.HasParticipant("user-c") {
		t.Error("expected HasParticipant to return false for user-c")
	}
}

func TestConversation_OtherParticipant(t *testing.T) {
	conv, _ := NewConversation("user-a", "user-b")

	if other := conv.OtherParticipant("user-a"); other != "user-b" {
		t.Errorf("expected user-b, got %s", other)
	}
	if other := conv.OtherParticipant("user-b"); other != "user-a" {
		t.Errorf("expected user-a, got %s", other)
	}
}
