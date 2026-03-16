// Capa: domain/entities
//
// Define la entidad Message: la unidad atómica de comunicación.
// Un mensaje pertenece a una conversación, tiene un remitente y un contenido
// validado (no vacío, máximo 4000 caracteres Unicode). El campo CreatedAt se
// asigna en el momento de construcción; el dominio no expone edición ni borrado.
// sender_name NO vive aquí: es responsabilidad del handler resolverlo al responder.
package entities

import (
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	SeqID          uint64    `json:"seq_id"`
	SenderID       string    `json:"sender_id"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
}

func NewMessage(conversationID, senderID, content string) (Message, error) {
	if content == "" {
		return Message{}, domainerrors.ErrEmptyContent
	}

	if utf8.RuneCountInString(content) > 4000 {
		return Message{}, domainerrors.ErrMessageTooLong
	}

	return Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		SenderID:       senderID,
		Content:        content,
		CreatedAt:      time.Now(),
	}, nil
}
