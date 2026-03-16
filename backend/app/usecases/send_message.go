// Capa: app/usecases
//
// Caso de uso: enviar un mensaje a una conversación existente.
// Verifica que la conversación existe y que el remitente es participante (403 si no lo es).
// Delega la validación del contenido a la entidad Message (vacío o > 4000 chars).
// El historial es inmutable: los mensajes solo se agregan, nunca se eliminan.
package usecases

import (
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/repository"
)

type SendMessageUseCase struct {
	convRepo repository.ConversationRepository
	msgRepo  repository.MessageRepository
}

func NewSendMessageUseCase(convRepo repository.ConversationRepository, msgRepo repository.MessageRepository) *SendMessageUseCase {
	return &SendMessageUseCase{convRepo: convRepo, msgRepo: msgRepo}
}

func (uc *SendMessageUseCase) Execute(conversationID, senderID, content string) (entities.Message, error) {
	conv, err := uc.convRepo.FindByID(conversationID)
	if err != nil {
		return entities.Message{}, domainerrors.ErrConversationNotFound
	}

	if !conv.HasParticipant(senderID) {
		return entities.Message{}, domainerrors.ErrNotParticipant
	}

	msg, err := entities.NewMessage(conversationID, senderID, content)
	if err != nil {
		return entities.Message{}, err
	}

	saved, err := uc.msgRepo.Save(msg)
	if err != nil {
		return entities.Message{}, err
	}

	return saved, nil
}
