// Capa: client/handler
//
// Handler HTTP para operaciones de cursor de lectura y entrega.
// Expone 3 endpoints bajo /conversations/{id}/cursor:
//   GET  /cursor           — devuelve el cursor actual del usuario en la conversación
//   PUT  /cursor/delivery  — avanza el cursor de entrega { "seq": N }
//   PUT  /cursor/read      — avanza el cursor de lectura { "seq": N }
//
// Reutiliza mapConversationError, writeJSON, writeError y UserIDFromContext
// del mismo paquete. Los errores de dominio (ErrSeqExceedsLast, ErrNotParticipant,
// ErrConversationNotFound) se traducen a 400, 403 y 404 respectivamente.
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"gitea.quantex.com.ar/Quantex/QChatV2/app/usecases"
)

type CursorHandler struct {
	getCursor       *usecases.GetCursorUseCase
	advanceDelivery *usecases.AdvanceDeliveryUseCase
	advanceRead     *usecases.AdvanceReadUseCase
}

func NewCursorHandler(
	getCursor *usecases.GetCursorUseCase,
	advanceDelivery *usecases.AdvanceDeliveryUseCase,
	advanceRead *usecases.AdvanceReadUseCase,
) *CursorHandler {
	return &CursorHandler{
		getCursor:       getCursor,
		advanceDelivery: advanceDelivery,
		advanceRead:     advanceRead,
	}
}

func (h *CursorHandler) HandleGetCursor(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	convID := chi.URLParam(r, "id")

	cursor, err := h.getCursor.Execute(convID, userID)
	if err != nil {
		mapConversationError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, cursor)
}

func (h *CursorHandler) HandleAdvanceDelivery(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	convID := chi.URLParam(r, "id")

	var req struct {
		Seq uint64 `json:"seq"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cursor, err := h.advanceDelivery.Execute(convID, userID, req.Seq)
	if err != nil {
		mapConversationError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, cursor)
}

func (h *CursorHandler) HandleAdvanceRead(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	convID := chi.URLParam(r, "id")

	var req struct {
		Seq uint64 `json:"seq"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cursor, err := h.advanceRead.Execute(convID, userID, req.Seq)
	if err != nil {
		mapConversationError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, cursor)
}
