// Capa: app/usecases
//
// Caso de uso: avanzar el cursor de entrega de un usuario en una conversación.
// "Entrega" significa que los mensajes llegaron al dispositivo del destinatario
// (por ejemplo, el cliente los descargó al reconectarse).
//
// Orden de validaciones:
//  1. La conversación existe.
//  2. El usuario es participante.
//  3. seq no supera el último seq_id real de la conversación (ErrSeqExceedsLast si lo hace).
//  4. Delega el advance al repositorio, que garantiza monotonicidad.
package usecases

import (
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/repository"
)

type AdvanceDeliveryUseCase struct {
	convRepo   repository.ConversationRepository
	msgRepo    repository.MessageRepository
	cursorRepo repository.CursorRepository
}

func NewAdvanceDeliveryUseCase(convRepo repository.ConversationRepository, msgRepo repository.MessageRepository, cursorRepo repository.CursorRepository) *AdvanceDeliveryUseCase {
	return &AdvanceDeliveryUseCase{convRepo: convRepo, msgRepo: msgRepo, cursorRepo: cursorRepo}
}

func (uc *AdvanceDeliveryUseCase) Execute(conversationID, userID string, seq uint64) (entities.Cursor, error) {
	conv, err := uc.convRepo.FindByID(conversationID)
	if err != nil {
		return entities.Cursor{}, domainerrors.ErrConversationNotFound
	}

	if !conv.HasParticipant(userID) {
		return entities.Cursor{}, domainerrors.ErrNotParticipant
	}

	lastSeq, err := uc.msgRepo.GetLastSeq(conversationID)
	if err != nil {
		return entities.Cursor{}, err
	}

	if seq > lastSeq {
		return entities.Cursor{}, domainerrors.ErrSeqExceedsLast
	}

	return uc.cursorRepo.AdvanceDelivery(userID, conversationID, seq)
}
