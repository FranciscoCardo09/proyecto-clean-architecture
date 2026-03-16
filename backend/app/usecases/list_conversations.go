// Capa: app/usecases
//
// Caso de uso: listar todas las conversaciones en las que participa un usuario.
// Delega en ConversationRepository.FindByUserID y ordena por actividad descendente
// (conversación con mayor seq_id primero). El enriquecimiento de la respuesta
// (nombre del otro participante, vista previa del último mensaje) es responsabilidad
// del handler, no de este caso de uso.
package usecases

import (
	"sort"

	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/repository"
)

type ListConversationsUseCase struct {
	convRepo repository.ConversationRepository
	msgRepo  repository.MessageRepository
}

func NewListConversationsUseCase(convRepo repository.ConversationRepository, msgRepo repository.MessageRepository) *ListConversationsUseCase {
	return &ListConversationsUseCase{convRepo: convRepo, msgRepo: msgRepo}
}

func (uc *ListConversationsUseCase) Execute(userID string) ([]entities.Conversation, error) {
	convs, err := uc.convRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	type convWithSeq struct {
		conv   entities.Conversation
		lastSeq uint64
	}

	items := make([]convWithSeq, len(convs))
	for i, c := range convs {
		seq, err := uc.msgRepo.GetLastSeq(c.ID)
		if err != nil {
			return nil, err
		}
		items[i] = convWithSeq{conv: c, lastSeq: seq}
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].lastSeq > items[j].lastSeq
	})

	result := make([]entities.Conversation, len(items))
	for i, item := range items {
		result[i] = item.conv
	}
	return result, nil
}
