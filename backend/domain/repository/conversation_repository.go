// Capa: domain/repository
//
// Define la interfaz ConversationRepository: contrato de persistencia para conversaciones.
// FindByParticipants recibe los participantes ya normalizados; la simetría A-B = B-A
// la garantiza la entidad Conversation al construirse, no el repositorio.
// FindByUserID devuelve todas las conversaciones en que un usuario participa,
// sin importar si es Participant1 o Participant2 en el registro.
package repository

import "gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"

type ConversationRepository interface {
	Save(conv entities.Conversation) error
	FindByID(id string) (entities.Conversation, error)
	FindByParticipants(p1, p2 string) (entities.Conversation, error)
	FindByUserID(userID string) ([]entities.Conversation, error)
}
