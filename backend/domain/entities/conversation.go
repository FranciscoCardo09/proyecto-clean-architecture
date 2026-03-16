// Capa: domain/entities
//
// Define la entidad Conversation: el canal de mensajes entre dos usuarios.
// La regla central es la idempotencia: una conversación entre A y B es única
// sin importar el orden en que se provean los participantes. Para garantizarlo,
// NormalizeParticipants ordena lexicográficamente antes de persistir o buscar.
// HasParticipant y OtherParticipant encapsulan la lógica de acceso, evitando
// que las capas superiores manipulen los campos directamente.
package entities

import (
	"github.com/google/uuid"

	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

type Conversation struct {
	ID           string `json:"id"`
	Participant1 string `json:"participant1"`
	Participant2 string `json:"participant2"`
}

func NormalizeParticipants(p1, p2 string) (string, string) {
	if p1 < p2 {
		return p1, p2
	}
	return p2, p1
}

func NewConversation(p1, p2 string) (Conversation, error) {
	if p1 == p2 {
		return Conversation{}, domainerrors.ErrSameParticipant
	}

	n1, n2 := NormalizeParticipants(p1, p2)

	return Conversation{
		ID:           uuid.New().String(),
		Participant1: n1,
		Participant2: n2,
	}, nil
}

func (c Conversation) HasParticipant(userID string) bool {
	return c.Participant1 == userID || c.Participant2 == userID
}

func (c Conversation) OtherParticipant(userID string) string {
	if c.Participant1 == userID {
		return c.Participant2
	}
	return c.Participant1
}
