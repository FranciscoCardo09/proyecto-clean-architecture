// Tests de integración HTTP para CursorHandler.
// Usa un router chi real que incluye ConversationHandler (para crear conversaciones
// y enviar mensajes como precondición) y CursorHandler (los 3 endpoints bajo prueba).
// Verifica: GET devuelve {0,0} para participante nuevo, 403 para no participante,
// 404 para conversación inexistente; PUT delivery y read avanzan correctamente,
// son idempotentes, rechazan seq > lastSeq con 400, y auto-corrigen delivered
// cuando read lo supera; GET después de advances refleja los valores correctos.
package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"gitea.quantex.com.ar/Quantex/QChatV2/app/usecases"
	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
)

func newTestCursorRouter() (http.Handler, *memory.InMemoryUserRepository, *memory.InMemoryConversationRepository, *memory.InMemoryMessageRepository) {
	userRepo := memory.NewInMemoryUserRepository()
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	cursorRepo := memory.NewInMemoryCursorRepository()

	getCursor := usecases.NewGetCursorUseCase(convRepo, cursorRepo)
	advanceDelivery := usecases.NewAdvanceDeliveryUseCase(convRepo, msgRepo, cursorRepo)
	advanceRead := usecases.NewAdvanceReadUseCase(convRepo, msgRepo, cursorRepo)

	h := NewCursorHandler(getCursor, advanceDelivery, advanceRead)

	// Also wire up conversation handler for creating convs and sending messages
	createConv := usecases.NewCreateConversationUseCase(convRepo, userRepo)
	listConvs := usecases.NewListConversationsUseCase(convRepo, msgRepo)
	sendMsg := usecases.NewSendMessageUseCase(convRepo, msgRepo)
	listMsgs := usecases.NewListMessagesUseCase(convRepo, msgRepo)
	convHandler := NewConversationHandler(createConv, listConvs, sendMsg, listMsgs, userRepo, msgRepo, cursorRepo)

	r := chi.NewRouter()
	r.Route("/conversations", func(r chi.Router) {
		r.Use(RequireUserID)
		r.Post("/", convHandler.HandleCreateConversation)
		r.Post("/{id}/messages", convHandler.HandleSendMessage)
		r.Get("/{id}/cursor", h.HandleGetCursor)
		r.Put("/{id}/cursor/delivery", h.HandleAdvanceDelivery)
		r.Put("/{id}/cursor/read", h.HandleAdvanceRead)
	})

	return r, userRepo, convRepo, msgRepo
}

func setupCursorTestConv(t *testing.T, router http.Handler, userRepo *memory.InMemoryUserRepository) string {
	t.Helper()
	userRepo.Save(entities.User{ID: "alice-id", Name: "Alice"})
	userRepo.Save(entities.User{ID: "bob-id", Name: "Bob"})

	body := bytes.NewBufferString(`{"participant_id":"bob-id"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "alice-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// Send 3 messages
	for _, content := range []string{"msg-1", "msg-2", "msg-3"} {
		body = bytes.NewBufferString(`{"content":"` + content + `"}`)
		req = httptest.NewRequest(http.MethodPost, "/conversations/"+convID+"/messages", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", "alice-id")
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
	}

	return convID
}

func TestHandleGetCursor_ZeroValue(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	req := httptest.NewRequest(http.MethodGet, "/conversations/"+convID+"/cursor", nil)
	req.Header.Set("X-User-ID", "alice-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var cursor map[string]any
	json.NewDecoder(rec.Body).Decode(&cursor)
	if cursor["last_delivered_seq"].(float64) != 0 {
		t.Errorf("expected delivered 0, got %v", cursor["last_delivered_seq"])
	}
	if cursor["last_read_seq"].(float64) != 0 {
		t.Errorf("expected read 0, got %v", cursor["last_read_seq"])
	}
}

func TestHandleGetCursor_NotParticipant(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	req := httptest.NewRequest(http.MethodGet, "/conversations/"+convID+"/cursor", nil)
	req.Header.Set("X-User-ID", "carol-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestHandleGetCursor_ConversationNotFound(t *testing.T) {
	router, _, _, _ := newTestCursorRouter()

	req := httptest.NewRequest(http.MethodGet, "/conversations/nonexistent/cursor", nil)
	req.Header.Set("X-User-ID", "alice-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestHandleAdvanceDelivery_HappyPath(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	body := bytes.NewBufferString(`{"seq":2}`)
	req := httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/delivery", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "alice-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var cursor map[string]any
	json.NewDecoder(rec.Body).Decode(&cursor)
	if cursor["last_delivered_seq"].(float64) != 2 {
		t.Errorf("expected delivered 2, got %v", cursor["last_delivered_seq"])
	}
}

func TestHandleAdvanceDelivery_Idempotent(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	for i := 0; i < 2; i++ {
		body := bytes.NewBufferString(`{"seq":2}`)
		req := httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/delivery", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", "alice-id")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("attempt %d: expected 200, got %d", i+1, rec.Code)
		}
	}
}

func TestHandleAdvanceDelivery_SeqExceedsLast(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	body := bytes.NewBufferString(`{"seq":10}`)
	req := httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/delivery", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "alice-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestHandleAdvanceDelivery_NotParticipant(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	body := bytes.NewBufferString(`{"seq":1}`)
	req := httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/delivery", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "carol-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestHandleAdvanceRead_HappyPath(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	body := bytes.NewBufferString(`{"seq":2}`)
	req := httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/read", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "alice-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var cursor map[string]any
	json.NewDecoder(rec.Body).Decode(&cursor)
	if cursor["last_read_seq"].(float64) != 2 {
		t.Errorf("expected read 2, got %v", cursor["last_read_seq"])
	}
}

func TestHandleAdvanceRead_AutoCorrectsDelivery(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	// First set delivery to 1
	body := bytes.NewBufferString(`{"seq":1}`)
	req := httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/delivery", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "alice-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	// Now advance read to 3 → should auto-correct delivery to 3
	body = bytes.NewBufferString(`{"seq":3}`)
	req = httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/read", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "alice-id")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var cursor map[string]any
	json.NewDecoder(rec.Body).Decode(&cursor)
	if cursor["last_read_seq"].(float64) != 3 {
		t.Errorf("expected read 3, got %v", cursor["last_read_seq"])
	}
	if cursor["last_delivered_seq"].(float64) != 3 {
		t.Errorf("expected delivered auto-corrected to 3, got %v", cursor["last_delivered_seq"])
	}
}

func TestHandleAdvanceRead_SeqExceedsLast(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	body := bytes.NewBufferString(`{"seq":10}`)
	req := httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/read", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "alice-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestHandleGetCursor_AfterAdvances(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	// Advance delivery to 2
	body := bytes.NewBufferString(`{"seq":2}`)
	req := httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/delivery", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "alice-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	// Advance read to 1
	body = bytes.NewBufferString(`{"seq":1}`)
	req = httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/read", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "alice-id")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	// GET cursor
	req = httptest.NewRequest(http.MethodGet, "/conversations/"+convID+"/cursor", nil)
	req.Header.Set("X-User-ID", "alice-id")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var cursor map[string]any
	json.NewDecoder(rec.Body).Decode(&cursor)
	if cursor["last_delivered_seq"].(float64) != 2 {
		t.Errorf("expected delivered 2, got %v", cursor["last_delivered_seq"])
	}
	if cursor["last_read_seq"].(float64) != 1 {
		t.Errorf("expected read 1, got %v", cursor["last_read_seq"])
	}
}

func TestHandleAdvanceDelivery_InvalidBody(t *testing.T) {
	router, userRepo, _, _ := newTestCursorRouter()
	convID := setupCursorTestConv(t, router, userRepo)

	body := bytes.NewBufferString(`not json`)
	req := httptest.NewRequest(http.MethodPut, "/conversations/"+convID+"/cursor/delivery", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "alice-id")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}
