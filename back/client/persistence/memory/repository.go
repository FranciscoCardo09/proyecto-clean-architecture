package memory

import (
	"sync"

	"github.com/francisco/proyecto-clean-architecture/domain/message"
)

var _ message.MessageRepository = (*MemoryRepository)(nil)

type MemoryRepository struct {
	mu       sync.RWMutex
	messages []message.Message
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{}
}

func (r *MemoryRepository) Save(msg message.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages = append(r.messages, msg)
	return nil
}

func (r *MemoryRepository) GetAll() ([]message.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]message.Message, len(r.messages))
	copy(out, r.messages)
	return out, nil
}

func (r *MemoryRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, m := range r.messages {
		if m.ID == id {
			r.messages = append(r.messages[:i], r.messages[i+1:]...)
			return nil
		}
	}
	return message.ErrMessageNotFound
}
