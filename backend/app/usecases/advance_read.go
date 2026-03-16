// Capa: app/usecases
//
// Caso de uso: avanzar el cursor de lectura de un usuario en una conversación.
// "Lectura" significa que el usuario vio activamente los mensajes (app en primer plano,
// conversación abierta y mensajes en viewport). Estructura idéntica a AdvanceDelivery
// pero delega a cursorRepo.AdvanceRead, que además auto-corrige el cursor de entrega
// si read supera delivered (invariante: delivered >= read siempre).
//
// Orden de validaciones igual que AdvanceDelivery.
package usecases

import (
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/repository"
)

type AdvanceReadUseCase struct {
	convRepo   repository.ConversationRepository
	msgRepo    repository.MessageRepository
	cursorRepo repository.CursorRepository
}

func NewAdvanceReadUseCase(convRepo repository.ConversationRepository, msgRepo repository.MessageRepository, cursorRepo repository.CursorRepository) *AdvanceReadUseCase {
	return &AdvanceReadUseCase{convRepo: convRepo, msgRepo: msgRepo, cursorRepo: cursorRepo}
}

func (uc *AdvanceReadUseCase) Execute(conversationID, userID string, seq uint64) (entities.Cursor, error) {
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

	return uc.cursorRepo.AdvanceRead(userID, conversationID, seq)
}
