package ws

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"

	"github.com/francisco/proyecto-clean-architecture/domain"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Handler struct {
	svc      *domain.ChatService
	registry *Registry
}

func NewHandler(svc *domain.ChatService, registry *Registry) *Handler {
	return &Handler{svc: svc, registry: registry}
}

type wsMessage struct {
	Type           string `json:"type"`
	ConversationID string `json:"conversation_id,omitempty"`
	Text           string `json:"text,omitempty"`
	SeqID          int64  `json:"seq_id,omitempty"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		userID = r.URL.Query().Get("user_id")
	}
	if userID == "" {
		http.Error(w, "user_id required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}
	defer conn.Close()

	h.registry.Add(userID, conn)
	defer h.registry.Remove(userID, conn)

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var msg wsMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "send_message":
			sent, err := h.svc.SendMessage(userID, msg.ConversationID, msg.Text)
			if err != nil {
				conn.WriteJSON(map[string]any{"type": "error", "error": err.Error()})
				continue
			}
			conn.WriteJSON(map[string]any{
				"type":            "message_sent",
				"id":              sent.ID,
				"conversation_id": sent.ConversationID,
				"seq_id":          sent.SeqID,
				"timestamp":       sent.Timestamp,
			})

		case "read_ack":
			_, err := h.svc.UpdateReadCursor(msg.ConversationID, userID, msg.SeqID)
			if err != nil {
				conn.WriteJSON(map[string]any{"type": "error", "error": err.Error()})
			}

		case "delivery_ack":
			_, err := h.svc.UpdateDeliveryCursor(msg.ConversationID, userID, msg.SeqID)
			if err != nil {
				conn.WriteJSON(map[string]any{"type": "error", "error": err.Error()})
			}
		}
	}
}
