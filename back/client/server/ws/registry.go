package ws

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Registry struct {
	mu    sync.RWMutex
	conns map[string][]*websocket.Conn
}

func NewRegistry() *Registry {
	return &Registry{
		conns: make(map[string][]*websocket.Conn),
	}
}

func (r *Registry) Add(userID string, conn *websocket.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.conns[userID] = append(r.conns[userID], conn)
}

func (r *Registry) Remove(userID string, conn *websocket.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	conns := r.conns[userID]
	for i, c := range conns {
		if c == conn {
			r.conns[userID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	if len(r.conns[userID]) == 0 {
		delete(r.conns, userID)
	}
}

func (r *Registry) Send(userID string, msg any) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, conn := range r.conns[userID] {
		conn.WriteJSON(msg)
	}
}
