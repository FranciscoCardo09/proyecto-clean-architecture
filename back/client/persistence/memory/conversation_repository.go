package memory

import (
	"sync"

	"github.com/francisco/proyecto-clean-architecture/domain/conversation"
)

var _ conversation.ConversationRepository = (*ConversationRepository)(nil)

type ConversationRepository struct {
	mu    sync.RWMutex
	convs []conversation.Conversation
}

func NewConversationRepository() *ConversationRepository {
	return &ConversationRepository{}
}

func (r *ConversationRepository) Save(conv conversation.Conversation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.convs = append(r.convs, conv)
	return nil
}

func (r *ConversationRepository) GetByParticipants(userID1, userID2 string) (conversation.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.convs {
		if c.Type != conversation.TypeDirect {
			continue
		}
		if (c.Participant1 == userID1 && c.Participant2 == userID2) ||
			(c.Participant1 == userID2 && c.Participant2 == userID1) {
			return c, nil
		}
	}
	return conversation.Conversation{}, conversation.ErrConversationNotFound
}

func (r *ConversationRepository) GetByID(id string) (conversation.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.convs {
		if c.ID == id {
			return c, nil
		}
	}
	return conversation.Conversation{}, conversation.ErrConversationNotFound
}

func (r *ConversationRepository) GetByUser(userID string) ([]conversation.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []conversation.Conversation
	for _, c := range r.convs {
		if c.HasParticipant(userID) {
			result = append(result, c)
		}
	}
	return result, nil
}

func (r *ConversationRepository) AddMember(conversationID, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, c := range r.convs {
		if c.ID == conversationID {
			for _, m := range c.Members {
				if m == userID {
					return conversation.ErrMemberAlreadyExists
				}
			}
			r.convs[i].Members = append(r.convs[i].Members, userID)
			return nil
		}
	}
	return conversation.ErrConversationNotFound
}

func (r *ConversationRepository) RemoveMember(conversationID, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, c := range r.convs {
		if c.ID == conversationID {
			idx := -1
			for j, m := range c.Members {
				if m == userID {
					idx = j
					break
				}
			}
			if idx == -1 {
				return conversation.ErrConversationNotFound
			}
			if len(c.Members)-1 < 2 {
				return conversation.ErrCannotRemoveLastMembers
			}
			r.convs[i].Members = append(c.Members[:idx], c.Members[idx+1:]...)
			return nil
		}
	}
	return conversation.ErrConversationNotFound
}
