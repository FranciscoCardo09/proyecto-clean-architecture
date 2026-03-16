// Capa: domain/repository
//
// Define la interfaz MessageRepository: contrato de persistencia para mensajes.
// FindByConversationID devuelve todos los mensajes de una conversación en orden
// de inserción. FindLastByConversationID retorna un puntero (nil si no hay mensajes),
// pensado para construir la vista previa del último mensaje en el listado de chats.
package repository

import "gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"

type MessageRepository interface {
	Save(msg entities.Message) (entities.Message, error)
	FindByConversationID(conversationID string) ([]entities.Message, error)
	FindByConversationIDAfterSeq(conversationID string, afterSeq uint64, limit int) ([]entities.Message, error)
	FindLastByConversationID(conversationID string) (*entities.Message, error)
	GetLastSeq(conversationID string) (uint64, error)
}
