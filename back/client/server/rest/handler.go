package rest

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/francisco/proyecto-clean-architecture/domain"
	"github.com/francisco/proyecto-clean-architecture/domain/conversation"
	"github.com/francisco/proyecto-clean-architecture/domain/message"
	"github.com/francisco/proyecto-clean-architecture/domain/user"
)

type Handler struct {
	svc *domain.ChatService
}

func NewHandler(svc *domain.ChatService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /users", h.handleCreateUser)
	mux.HandleFunc("GET /users", h.handleListUsers)

	mux.HandleFunc("POST /conversations", h.handleCreateConversation)
	mux.HandleFunc("GET /conversations", h.handleListConversations)

	mux.HandleFunc("GET /conversations/{id}/messages", h.handleListMessages)
	mux.HandleFunc("POST /conversations/{id}/messages", h.handleSendMessage)
	mux.HandleFunc("POST /conversations/{id}/messages/reply", h.handleSendReply)
	mux.HandleFunc("DELETE /conversations/{convID}/messages/{msgID}", h.handleDeleteMessage)

	mux.HandleFunc("GET /conversations/{id}/pinned", h.handleGetPinned)

	mux.HandleFunc("PUT /conversations/{id}/read", h.handleUpdateReadCursor)
	mux.HandleFunc("GET /conversations/{id}/read", h.handleGetCursor)
	mux.HandleFunc("GET /conversations/{id}/cursors", h.handleGetAllCursors)

	mux.HandleFunc("POST /groups", h.handleCreateGroup)
	mux.HandleFunc("GET /groups/{id}/members", h.handleGetGroupMembers)
	mux.HandleFunc("POST /groups/{id}/members", h.handleAddGroupMember)
	mux.HandleFunc("DELETE /groups/{id}/members/{userID}", h.handleRemoveGroupMember)

	mux.HandleFunc("POST /messages/{msgID}/reactions", h.handleAddReaction)
	mux.HandleFunc("DELETE /messages/{msgID}/reactions/{emoji}", h.handleRemoveReaction)
	mux.HandleFunc("POST /messages/{msgID}/forward", h.handleForwardMessage)
	mux.HandleFunc("PUT /messages/{msgID}", h.handleEditMessage)
	mux.HandleFunc("POST /messages/{msgID}/pin", h.handlePinMessage)
	mux.HandleFunc("DELETE /messages/{msgID}/pin", h.handleUnpinMessage)

	return corsMiddleware(mux)
}

func (h *Handler) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	u, err := h.svc.RegisterUser(body.Name)
	if err != nil {
		if errors.Is(err, user.ErrEmptyName) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusCreated, u)
}

func (h *Handler) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.ListUsers()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if users == nil {
		users = []user.User{}
	}
	respondJSON(w, http.StatusOK, users)
}

func (h *Handler) handleCreateConversation(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Participant1 string `json:"participant1"`
		Participant2 string `json:"participant2"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	conv, err := h.svc.CreateOrGetConversation(body.Participant1, body.Participant2)
	if err != nil {
		if errors.Is(err, conversation.ErrSameParticipants) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusCreated, conv)
}

func (h *Handler) handleListConversations(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	convs, err := h.svc.ListConversationsWithDetails(userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if convs == nil {
		convs = []domain.ConversationWithDetails{}
	}
	respondJSON(w, http.StatusOK, convs)
}

func (h *Handler) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	convID := r.PathValue("id")
	senderID := r.Header.Get("X-User-ID")
	if senderID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	var body struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	msg, err := h.svc.SendMessage(senderID, convID, body.Text)
	if err != nil {
		if errors.Is(err, message.ErrEmptyText) || errors.Is(err, message.ErrEmptySender) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) || errors.Is(err, conversation.ErrConversationNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusCreated, msg)
}

func (h *Handler) handleSendReply(w http.ResponseWriter, r *http.Request) {
	convID := r.PathValue("id")
	senderID := r.Header.Get("X-User-ID")
	if senderID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	var body struct {
		Text      string `json:"text"`
		ReplyToID string `json:"reply_to_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	msg, err := h.svc.SendReply(senderID, convID, body.Text, body.ReplyToID)
	if err != nil {
		if errors.Is(err, message.ErrEmptyText) || errors.Is(err, message.ErrEmptySender) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) || errors.Is(err, conversation.ErrConversationNotFound) || errors.Is(err, message.ErrMessageNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusCreated, msg)
}

func (h *Handler) handleListMessages(w http.ResponseWriter, r *http.Request) {
	convID := r.PathValue("id")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	var afterSeq int64
	var limit int
	if v := r.URL.Query().Get("after_seq"); v != "" {
		afterSeq, _ = strconv.ParseInt(v, 10, 64)
	}
	if v := r.URL.Query().Get("limit"); v != "" {
		limit, _ = strconv.Atoi(v)
	}

	msgs, err := h.svc.ListMessages(convID, userID, afterSeq, limit)
	if err != nil {
		if errors.Is(err, domain.ErrNotParticipant) || errors.Is(err, conversation.ErrConversationNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if msgs == nil {
		msgs = []domain.MessageWithStatus{}
	}

	type replyInfoResponse struct {
		MessageID  string `json:"message_id"`
		Text       string `json:"text"`
		SenderName string `json:"sender_name"`
	}

	type messageResponse struct {
		ID                string              `json:"id"`
		SenderID          string              `json:"sender_id"`
		SenderName        string              `json:"sender_name"`
		ConversationID    string              `json:"conversation_id"`
		SeqID             int64               `json:"seq_id"`
		Text              string              `json:"text"`
		Timestamp         string              `json:"timestamp"`
		Deleted           bool                `json:"deleted"`
		Status            string              `json:"status"`
		ReplyToID         string              `json:"reply_to_id,omitempty"`
		ReplyInfo         *replyInfoResponse  `json:"reply_info,omitempty"`
		Forwarded         bool                `json:"forwarded,omitempty"`
		ForwardedFromName string              `json:"forwarded_from_name,omitempty"`
		Pinned            bool                `json:"pinned,omitempty"`
		Reactions         map[string][]string `json:"reactions,omitempty"`
		Edited            bool                `json:"edited,omitempty"`
		EditedAt          string              `json:"edited_at,omitempty"`
	}

	resp := make([]messageResponse, 0, len(msgs))
	for _, m := range msgs {
		mr := messageResponse{
			ID:                m.ID,
			SenderID:          m.SenderID,
			SenderName:        m.SenderName,
			ConversationID:    m.ConversationID,
			SeqID:             m.SeqID,
			Text:              m.Text,
			Timestamp:         m.Timestamp.Format("2006-01-02T15:04:05Z07:00"),
			Deleted:           m.Deleted,
			Status:            m.Status,
			ReplyToID:         m.ReplyToID,
			Forwarded:         m.Forwarded,
			ForwardedFromName: m.ForwardedFromName,
			Pinned:            m.Pinned,
			Reactions:         m.Reactions,
			Edited:            m.Edited,
		}
		if m.Edited {
			mr.EditedAt = m.EditedAt.Format("2006-01-02T15:04:05Z07:00")
		}
		if m.ReplyInfo != nil {
			mr.ReplyInfo = &replyInfoResponse{
				MessageID:  m.ReplyInfo.MessageID,
				Text:       m.ReplyInfo.Text,
				SenderName: m.ReplyInfo.SenderName,
			}
		}
		resp = append(resp, mr)
	}

	respondJSON(w, http.StatusOK, resp)
}

func (h *Handler) handleDeleteMessage(w http.ResponseWriter, r *http.Request) {
	msgID := r.PathValue("msgID")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	err := h.svc.DeleteMessage(msgID, userID)
	if err != nil {
		if errors.Is(err, message.ErrMessageNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotSender) {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleEditMessage(w http.ResponseWriter, r *http.Request) {
	msgID := r.PathValue("msgID")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	var body struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	err := h.svc.EditMessage(msgID, userID, body.Text)
	if err != nil {
		if errors.Is(err, message.ErrMessageNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotSender) {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		if errors.Is(err, message.ErrEditWindowExpired) || errors.Is(err, message.ErrMessageDeleted) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, message.ErrEmptyText) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleAddReaction(w http.ResponseWriter, r *http.Request) {
	msgID := r.PathValue("msgID")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	var body struct {
		Emoji string `json:"emoji"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	err := h.svc.AddReaction(msgID, userID, body.Emoji)
	if err != nil {
		if errors.Is(err, message.ErrInvalidEmoji) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, message.ErrMessageNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleRemoveReaction(w http.ResponseWriter, r *http.Request) {
	msgID := r.PathValue("msgID")
	emoji := r.PathValue("emoji")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	err := h.svc.RemoveReaction(msgID, userID, emoji)
	if err != nil {
		if errors.Is(err, message.ErrMessageNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleForwardMessage(w http.ResponseWriter, r *http.Request) {
	msgID := r.PathValue("msgID")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	var body struct {
		TargetConversationID string `json:"target_conversation_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	msg, err := h.svc.ForwardMessage(userID, body.TargetConversationID, msgID)
	if err != nil {
		if errors.Is(err, message.ErrMessageNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) || errors.Is(err, conversation.ErrConversationNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusCreated, msg)
}

func (h *Handler) handlePinMessage(w http.ResponseWriter, r *http.Request) {
	msgID := r.PathValue("msgID")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	err := h.svc.PinMessage(msgID, userID)
	if err != nil {
		if errors.Is(err, message.ErrMessageNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, message.ErrMessagePinned) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, message.ErrTooManyPins) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleUnpinMessage(w http.ResponseWriter, r *http.Request) {
	msgID := r.PathValue("msgID")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	err := h.svc.UnpinMessage(msgID, userID)
	if err != nil {
		if errors.Is(err, message.ErrMessageNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, message.ErrMessageNotPinned) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleGetPinned(w http.ResponseWriter, r *http.Request) {
	convID := r.PathValue("id")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	msgs, err := h.svc.GetPinnedMessages(convID, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotParticipant) || errors.Is(err, conversation.ErrConversationNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if msgs == nil {
		msgs = []message.Message{}
	}

	respondJSON(w, http.StatusOK, msgs)
}

func (h *Handler) handleUpdateReadCursor(w http.ResponseWriter, r *http.Request) {
	convID := r.PathValue("id")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	var body struct {
		LastReadSeq int64 `json:"last_read_seq"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	c, err := h.svc.UpdateReadCursor(convID, userID, body.LastReadSeq)
	if err != nil {
		if errors.Is(err, domain.ErrNotParticipant) || errors.Is(err, conversation.ErrConversationNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, c)
}

func (h *Handler) handleGetCursor(w http.ResponseWriter, r *http.Request) {
	convID := r.PathValue("id")
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	c, err := h.svc.GetCursor(convID, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, c)
}

func (h *Handler) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	var body struct {
		Name      string   `json:"name"`
		MemberIDs []string `json:"member_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	conv, err := h.svc.CreateGroup(userID, body.Name, body.MemberIDs)
	if err != nil {
		if errors.Is(err, conversation.ErrGroupNameRequired) ||
			errors.Is(err, conversation.ErrTooFewMembers) ||
			errors.Is(err, conversation.ErrTooManyMembers) ||
			errors.Is(err, conversation.ErrDuplicateMembers) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusCreated, conv)
}

func (h *Handler) handleGetGroupMembers(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	convID := r.PathValue("id")
	members, err := h.svc.GetGroupMembers(convID, userID)
	if err != nil {
		if errors.Is(err, conversation.ErrConversationNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if members == nil {
		members = []user.User{}
	}

	respondJSON(w, http.StatusOK, members)
}

func (h *Handler) handleAddGroupMember(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	convID := r.PathValue("id")
	var body struct {
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	err := h.svc.AddGroupMember(convID, userID, body.UserID)
	if err != nil {
		if errors.Is(err, conversation.ErrConversationNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, conversation.ErrNotGroupConversation) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		if errors.Is(err, conversation.ErrMemberAlreadyExists) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleRemoveGroupMember(w http.ResponseWriter, r *http.Request) {
	requesterID := r.Header.Get("X-User-ID")
	if requesterID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	convID := r.PathValue("id")
	targetUserID := r.PathValue("userID")

	err := h.svc.RemoveGroupMember(convID, requesterID, targetUserID)
	if err != nil {
		if errors.Is(err, conversation.ErrConversationNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, conversation.ErrNotGroupConversation) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		if errors.Is(err, conversation.ErrCannotRemoveLastMembers) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleGetAllCursors(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "X-User-ID header required")
		return
	}

	convID := r.PathValue("id")
	cursors, err := h.svc.GetAllCursors(convID, userID)
	if err != nil {
		if errors.Is(err, conversation.ErrConversationNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if errors.Is(err, domain.ErrNotParticipant) {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, cursors)
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-User-ID")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
