// Capa: app/usecases
//
// Caso de uso: listar los mensajes de una conversación.
// Verifica que la conversación existe y que quien solicita es participante (403 si no lo es).
// Los mensajes se devuelven en orden de inserción; el enriquecimiento con sender_name
// ocurre en el handler, donde se dispone del UserRepository para resolver nombres.
package usecases

import (
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/repository"
)

type ListMessagesUseCase struct {
	convRepo repository.ConversationRepository
	msgRepo  repository.MessageRepository
}

func NewListMessagesUseCase(convRepo repository.ConversationRepository, msgRepo repository.MessageRepository) *ListMessagesUseCase {
	return &ListMessagesUseCase{convRepo: convRepo, msgRepo: msgRepo}
}

func (uc *ListMessagesUseCase) Execute(conversationID, requesterID string, afterSeq uint64, limit int) ([]entities.Message, error) {
	conv, err := uc.convRepo.FindByID(conversationID)
	if err != nil {
		return nil, domainerrors.ErrConversationNotFound
	}

	if !conv.HasParticipant(requesterID) {
		return nil, domainerrors.ErrNotParticipant
	}

	return uc.msgRepo.FindByConversationIDAfterSeq(conversationID, afterSeq, limit)
}
