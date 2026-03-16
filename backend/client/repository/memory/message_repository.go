// Capa: client/repository/memory
//
// Implementación en memoria de MessageRepository.
// Los mensajes se almacenan en un map[conversationID][]Message donde el slice
// actúa como log de solo-adición en orden de llegada. FindLastByConversationID
// devuelve el último elemento del slice para construir vistas previas en el sidebar.
// Retorna nil (sin error) cuando la conversación no tiene mensajes aún.
package memory

import (
	"sync"

	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
)

type InMemoryMessageRepository struct {
	mu       sync.RWMutex
	messages map[string][]entities.Message // conversationID -> messages
	lastSeq  map[string]uint64            // conversationID -> último seq_id asignado
}

func NewInMemoryMessageRepository() *InMemoryMessageRepository {
	return &InMemoryMessageRepository{
		messages: make(map[string][]entities.Message),
		lastSeq:  make(map[string]uint64),
	}
}

func (r *InMemoryMessageRepository) Save(msg entities.Message) (entities.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.lastSeq[msg.ConversationID]++
	msg.SeqID = r.lastSeq[msg.ConversationID]
	r.messages[msg.ConversationID] = append(r.messages[msg.ConversationID], msg)
	return msg, nil
}

func (r *InMemoryMessageRepository) FindByConversationID(conversationID string) ([]entities.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	msgs := r.messages[conversationID]
	result := make([]entities.Message, len(msgs))
	copy(result, msgs)
	return result, nil
}

func (r *InMemoryMessageRepository) FindByConversationIDAfterSeq(conversationID string, afterSeq uint64, limit int) ([]entities.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	msgs := r.messages[conversationID]
	var result []entities.Message
	for _, m := range msgs {
		if m.SeqID > afterSeq {
			result = append(result, m)
			if limit > 0 && len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

func (r *InMemoryMessageRepository) GetLastSeq(conversationID string) (uint64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.lastSeq[conversationID], nil
}

func (r *InMemoryMessageRepository) FindLastByConversationID(conversationID string) (*entities.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	msgs := r.messages[conversationID]
	if len(msgs) == 0 {
		return nil, nil
	}
	last := msgs[len(msgs)-1]
	return &last, nil
}
