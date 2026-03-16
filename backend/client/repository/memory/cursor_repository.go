// Capa: client/repository/memory
//
// Implementación en memoria de CursorRepository.
// El mapa de cursores usa como clave "userID:conversationID" para aislar posiciones
// por usuario dentro de cada conversación. Distintos usuarios en la misma conversación
// tienen cursores completamente independientes.
//
// Thread-safe mediante sync.RWMutex: Get usa RLock (lectura concurrente sin bloqueo),
// AdvanceDelivery y AdvanceRead usan Lock completo porque el ciclo read-modify-write
// debe ser atómico para garantizar monotonicidad bajo concurrencia.
package memory

import (
	"sync"

	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
)

type InMemoryCursorRepository struct {
	mu      sync.RWMutex
	cursors map[string]entities.Cursor
}

func NewInMemoryCursorRepository() *InMemoryCursorRepository {
	return &InMemoryCursorRepository{
		cursors: make(map[string]entities.Cursor),
	}
}

func cursorKey(userID, conversationID string) string {
	return userID + ":" + conversationID
}

func (r *InMemoryCursorRepository) Get(userID, conversationID string) (entities.Cursor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := cursorKey(userID, conversationID)
	c := r.cursors[key]
	c.UserID = userID
	c.ConversationID = conversationID
	return c, nil
}

func (r *InMemoryCursorRepository) AdvanceDelivery(userID, conversationID string, seq uint64) (entities.Cursor, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := cursorKey(userID, conversationID)
	c := r.cursors[key]
	c.UserID = userID
	c.ConversationID = conversationID
	c.AdvanceDelivery(seq)
	r.cursors[key] = c
	return c, nil
}

func (r *InMemoryCursorRepository) AdvanceRead(userID, conversationID string, seq uint64) (entities.Cursor, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := cursorKey(userID, conversationID)
	c := r.cursors[key]
	c.UserID = userID
	c.ConversationID = conversationID
	c.AdvanceRead(seq)
	r.cursors[key] = c
	return c, nil
}
