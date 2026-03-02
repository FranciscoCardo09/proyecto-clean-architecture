package rest

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/francisco/proyecto-clean-architecture/domain"
	"github.com/francisco/proyecto-clean-architecture/domain/message"
)

type Handler struct {
	svc *domain.MessageService
}

func NewHandler(svc *domain.MessageService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /messages", h.handleSend)
	mux.HandleFunc("GET /messages", h.handleList)
	mux.HandleFunc("DELETE /messages/{id}", h.handleDelete)
	return mux
}

func (h *Handler) handleSend(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Author string `json:"author"`
		Text   string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	msg, err := h.svc.SendMessage(body.Author, body.Text)
	if err != nil {
		if errors.Is(err, message.ErrEmptyAuthor) || errors.Is(err, message.ErrEmptyText) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusCreated, msg)
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	msgs, err := h.svc.ListMessages()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if msgs == nil {
		msgs = []message.Message{}
	}
	respondJSON(w, http.StatusOK, msgs)
}

func (h *Handler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := h.svc.DeleteMessage(id)
	if err != nil {
		if errors.Is(err, message.ErrMessageNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
