package memory

import (
	"strings"
	"sync"

	"github.com/francisco/proyecto-clean-architecture/domain/cursor"
)

var _ cursor.CursorRepository = (*CursorRepository)(nil)

type CursorRepository struct {
	mu      sync.RWMutex
	cursors map[string]cursor.ReadCursor // key: conversationID:userID
}

func NewCursorRepository() *CursorRepository {
	return &CursorRepository{
		cursors: make(map[string]cursor.ReadCursor),
	}
}

func cursorKey(conversationID, userID string) string {
	return conversationID + ":" + userID
}

func (r *CursorRepository) Upsert(c cursor.ReadCursor) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cursors[cursorKey(c.ConversationID, c.UserID)] = c
	return nil
}

func (r *CursorRepository) Get(conversationID, userID string) (cursor.ReadCursor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.cursors[cursorKey(conversationID, userID)]
	if !ok {
		return cursor.NewReadCursor(conversationID, userID), nil
	}
	return c, nil
}

func (r *CursorRepository) GetByConversation(conversationID string) ([]cursor.ReadCursor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	prefix := conversationID + ":"
	var result []cursor.ReadCursor
	for key, c := range r.cursors {
		if strings.HasPrefix(key, prefix) {
			result = append(result, c)
		}
	}
	return result, nil
}
