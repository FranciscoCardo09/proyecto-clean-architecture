// Capa: app/usecases
//
// Caso de uso: obtener el cursor de un usuario en una conversación.
// Verifica que la conversación existe y que el usuario es participante antes de
// consultar el repositorio de cursores. Si el cursor no existe aún (primera vez),
// el repositorio devuelve {0,0} sin error; este use case lo propaga igual.
// Útil para que el cliente sincronice su estado local al reconectarse.
package usecases

import (
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/repository"
)

type GetCursorUseCase struct {
	convRepo   repository.ConversationRepository
	cursorRepo repository.CursorRepository
}

func NewGetCursorUseCase(convRepo repository.ConversationRepository, cursorRepo repository.CursorRepository) *GetCursorUseCase {
	return &GetCursorUseCase{convRepo: convRepo, cursorRepo: cursorRepo}
}

func (uc *GetCursorUseCase) Execute(conversationID, userID string) (entities.Cursor, error) {
	conv, err := uc.convRepo.FindByID(conversationID)
	if err != nil {
		return entities.Cursor{}, domainerrors.ErrConversationNotFound
	}

	if !conv.HasParticipant(userID) {
		return entities.Cursor{}, domainerrors.ErrNotParticipant
	}

	return uc.cursorRepo.Get(userID, conversationID)
}
