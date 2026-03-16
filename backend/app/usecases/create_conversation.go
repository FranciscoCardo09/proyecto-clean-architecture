// Capa: app/usecases
//
// Caso de uso: crear una conversación 1:1 entre dos usuarios (idempotente).
// Flujo: verifica que ambos usuarios existen, construye la entidad (que normaliza
// y valida), busca si ya existe una conversación entre esos participantes.
// Si existe, la devuelve con created=false. Si no, la persiste y devuelve created=true.
// La idempotencia es total: A->B y B->A resultan en el mismo registro.
package usecases

import (
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/repository"
)

type CreateConversationUseCase struct {
	convRepo repository.ConversationRepository
	userRepo repository.UserRepository
}

func NewCreateConversationUseCase(convRepo repository.ConversationRepository, userRepo repository.UserRepository) *CreateConversationUseCase {
	return &CreateConversationUseCase{convRepo: convRepo, userRepo: userRepo}
}

func (uc *CreateConversationUseCase) Execute(initiatorID, participantID string) (entities.Conversation, bool, error) {
	if _, err := uc.userRepo.FindByID(initiatorID); err != nil {
		return entities.Conversation{}, false, err
	}

	if _, err := uc.userRepo.FindByID(participantID); err != nil {
		return entities.Conversation{}, false, err
	}

	conv, err := entities.NewConversation(initiatorID, participantID)
	if err != nil {
		return entities.Conversation{}, false, err
	}

	existing, err := uc.convRepo.FindByParticipants(conv.Participant1, conv.Participant2)
	if err == nil {
		return existing, false, nil
	}

	if err := uc.convRepo.Save(conv); err != nil {
		return entities.Conversation{}, false, err
	}

	return conv, true, nil
}
