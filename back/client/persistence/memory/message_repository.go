package memory

import (
	"sync"

	"github.com/francisco/proyecto-clean-architecture/domain/message"
)

var _ message.MessageRepository = (*MessageRepository)(nil)

type MessageRepository struct {
	mu       sync.Mutex
	messages []message.Message
}

func NewMessageRepository() *MessageRepository {
	return &MessageRepository{}
}

func (r *MessageRepository) Save(msg message.Message) (message.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var maxSeq int64
	for _, m := range r.messages {
		if m.ConversationID == msg.ConversationID && m.SeqID > maxSeq {
			maxSeq = m.SeqID
		}
	}
	msg.SeqID = maxSeq + 1

	r.messages = append(r.messages, msg)
	return msg, nil
}

func (r *MessageRepository) GetByID(id string) (message.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, m := range r.messages {
		if m.ID == id {
			return m, nil
		}
	}
	return message.Message{}, message.ErrMessageNotFound
}

func (r *MessageRepository) GetByConversation(conversationID string) ([]message.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []message.Message
	for _, m := range r.messages {
		if m.ConversationID == conversationID {
			result = append(result, m)
		}
	}
	return result, nil
}

func (r *MessageRepository) GetAfterSeq(conversationID string, afterSeq int64, limit int) ([]message.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []message.Message
	for _, m := range r.messages {
		if m.ConversationID == conversationID && m.SeqID > afterSeq {
			result = append(result, m)
			if limit > 0 && len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

func (r *MessageRepository) GetLastSeq(conversationID string) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var maxSeq int64
	for _, m := range r.messages {
		if m.ConversationID == conversationID && m.SeqID > maxSeq {
			maxSeq = m.SeqID
		}
	}
	return maxSeq, nil
}

func (r *MessageRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, m := range r.messages {
		if m.ID == id {
			r.messages[i].Deleted = true
			r.messages[i].Text = ""
			return nil
		}
	}
	return message.ErrMessageNotFound
}

func (r *MessageRepository) Update(msg message.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, m := range r.messages {
		if m.ID == msg.ID {
			r.messages[i] = msg
			return nil
		}
	}
	return message.ErrMessageNotFound
}

func (r *MessageRepository) GetPinned(conversationID string) ([]message.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []message.Message
	for _, m := range r.messages {
		if m.ConversationID == conversationID && m.Pinned {
			result = append(result, m)
		}
	}
	return result, nil
}
