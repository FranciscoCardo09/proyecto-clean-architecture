// Capa: client/repository/memory
//
// Implementación en memoria de ConversationRepository.
// Mantiene dos índices: uno por ID de conversación y otro por clave "p1:p2" para
// búsquedas simétricas. La clave siempre se construye con participantes normalizados,
// lo que garantiza que A-B y B-A accedan al mismo registro sin lógica extra en el dominio.
// Thread-safe mediante sync.RWMutex.
package memory

import (
	"sync"

	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

type InMemoryConversationRepository struct {
	mu            sync.RWMutex
	conversations map[string]entities.Conversation
	participants  map[string]string // "p1:p2" -> conversation ID
}

func NewInMemoryConversationRepository() *InMemoryConversationRepository {
	return &InMemoryConversationRepository{
		conversations: make(map[string]entities.Conversation),
		participants:  make(map[string]string),
	}
}

func participantKey(p1, p2 string) string {
	n1, n2 := entities.NormalizeParticipants(p1, p2)
	return n1 + ":" + n2
}

func (r *InMemoryConversationRepository) Save(conv entities.Conversation) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.conversations[conv.ID] = conv
	r.participants[participantKey(conv.Participant1, conv.Participant2)] = conv.ID
	return nil
}

func (r *InMemoryConversationRepository) FindByID(id string) (entities.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	conv, ok := r.conversations[id]
	if !ok {
		return entities.Conversation{}, domainerrors.ErrConversationNotFound
	}
	return conv, nil
}

func (r *InMemoryConversationRepository) FindByParticipants(p1, p2 string) (entities.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := participantKey(p1, p2)
	id, ok := r.participants[key]
	if !ok {
		return entities.Conversation{}, domainerrors.ErrConversationNotFound
	}
	return r.conversations[id], nil
}

func (r *InMemoryConversationRepository) FindByUserID(userID string) ([]entities.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []entities.Conversation
	for _, conv := range r.conversations {
		if conv.HasParticipant(userID) {
			result = append(result, conv)
		}
	}
	return result, nil
}
