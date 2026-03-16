// Capa: client/handler
//
// Handler HTTP para operaciones sobre conversaciones y mensajes.
// Implementa los endpoints de Fases 2 y 4:
//   POST /conversations              — crea conversación (idempotente: 201 nueva, 200 existente)
//   GET  /conversations              — lista conversaciones con other_participant, last_message
//                                      y unread_count (lastSeq - lastReadSeq del usuario)
//   POST /conversations/{id}/messages — envía mensaje (201)
//   GET  /conversations/{id}/messages — lista mensajes con sender_name resuelto
//
// Resolución de nombres: sender_name y other_participant.name se calculan aquí
// consultando UserRepository, no en los casos de uso ni en el dominio.
// cursorRepo se usa solo para calcular unread_count en el listado; el avance de
// cursores vive en CursorHandler.
// mapConversationError centraliza la traducción de errores de dominio a HTTP
// (incluye ErrSeqExceedsLast → 400 introducido en Fase 4).
package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"gitea.quantex.com.ar/Quantex/QChatV2/app/usecases"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/repository"
)

type ConversationHandler struct {
	createConversation *usecases.CreateConversationUseCase
	listConversations  *usecases.ListConversationsUseCase
	sendMessage        *usecases.SendMessageUseCase
	listMessages       *usecases.ListMessagesUseCase
	userRepo           repository.UserRepository
	msgRepo            repository.MessageRepository
	cursorRepo         repository.CursorRepository
}

func NewConversationHandler(
	createConv *usecases.CreateConversationUseCase,
	listConvs *usecases.ListConversationsUseCase,
	sendMsg *usecases.SendMessageUseCase,
	listMsgs *usecases.ListMessagesUseCase,
	userRepo repository.UserRepository,
	msgRepo repository.MessageRepository,
	cursorRepo repository.CursorRepository,
) *ConversationHandler {
	return &ConversationHandler{
		createConversation: createConv,
		listConversations:  listConvs,
		sendMessage:        sendMsg,
		listMessages:       listMsgs,
		userRepo:           userRepo,
		msgRepo:            msgRepo,
		cursorRepo:         cursorRepo,
	}
}

func (h *ConversationHandler) HandleCreateConversation(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	var req struct {
		ParticipantID string `json:"participant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	conv, created, err := h.createConversation.Execute(userID, req.ParticipantID)
	if err != nil {
		mapConversationError(w, err)
		return
	}

	if created {
		writeJSON(w, http.StatusCreated, conv)
	} else {
		writeJSON(w, http.StatusOK, conv)
	}
}

type otherParticipantResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type lastMessageResponse struct {
	Content   string    `json:"content"`
	SeqID     uint64    `json:"seq_id"`
	CreatedAt time.Time `json:"created_at"`
}

type conversationListItem struct {
	ID               string                   `json:"id"`
	OtherParticipant otherParticipantResponse `json:"other_participant"`
	LastMessage      *lastMessageResponse     `json:"last_message"`
	UnreadCount      uint64                   `json:"unread_count"`
}

func (h *ConversationHandler) HandleListConversations(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	convs, err := h.listConversations.Execute(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	result := make([]conversationListItem, 0, len(convs))
	for _, conv := range convs {
		otherID := conv.OtherParticipant(userID)
		otherUser, err := h.userRepo.FindByID(otherID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		item := conversationListItem{
			ID: conv.ID,
			OtherParticipant: otherParticipantResponse{
				ID:   otherUser.ID,
				Name: otherUser.Name,
			},
		}

		lastMsg, err := h.msgRepo.FindLastByConversationID(conv.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		if lastMsg != nil {
			item.LastMessage = &lastMessageResponse{
				Content:   lastMsg.Content,
				SeqID:     lastMsg.SeqID,
				CreatedAt: lastMsg.CreatedAt,
			}
		}

		lastSeq, err := h.msgRepo.GetLastSeq(conv.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		cursor, err := h.cursorRepo.Get(userID, conv.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		if lastSeq > cursor.LastReadSeq {
			item.UnreadCount = lastSeq - cursor.LastReadSeq
		}

		result = append(result, item)
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *ConversationHandler) HandleSendMessage(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	convID := chi.URLParam(r, "id")

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	msg, err := h.sendMessage.Execute(convID, userID, req.Content)
	if err != nil {
		mapConversationError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, msg)
}

type messageResponse struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	SeqID          uint64    `json:"seq_id"`
	SenderID       string    `json:"sender_id"`
	SenderName     string    `json:"sender_name"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
}

func (h *ConversationHandler) HandleListMessages(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	convID := chi.URLParam(r, "id")

	var afterSeq uint64
	if v := r.URL.Query().Get("after_seq"); v != "" {
		parsed, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid after_seq parameter")
			return
		}
		afterSeq = parsed
	}

	limit := 100
	if v := r.URL.Query().Get("limit"); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil || parsed < 0 {
			writeError(w, http.StatusBadRequest, "invalid limit parameter")
			return
		}
		if parsed > 0 {
			limit = parsed
		}
	}

	msgs, err := h.listMessages.Execute(convID, userID, afterSeq, limit)
	if err != nil {
		mapConversationError(w, err)
		return
	}

	nameCache := make(map[string]string)
	result := make([]messageResponse, 0, len(msgs))
	for _, msg := range msgs {
		senderName, ok := nameCache[msg.SenderID]
		if !ok {
			user, err := h.userRepo.FindByID(msg.SenderID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "internal server error")
				return
			}
			senderName = user.Name
			nameCache[msg.SenderID] = senderName
		}

		result = append(result, messageResponse{
			ID:             msg.ID,
			ConversationID: msg.ConversationID,
			SeqID:          msg.SeqID,
			SenderID:       msg.SenderID,
			SenderName:     senderName,
			Content:        msg.Content,
			CreatedAt:      msg.CreatedAt,
		})
	}

	writeJSON(w, http.StatusOK, result)
}

func mapConversationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domainerrors.ErrSameParticipant):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domainerrors.ErrEmptyContent):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domainerrors.ErrMessageTooLong):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domainerrors.ErrSeqExceedsLast):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domainerrors.ErrUserNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domainerrors.ErrConversationNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domainerrors.ErrNotParticipant):
		writeError(w, http.StatusForbidden, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
