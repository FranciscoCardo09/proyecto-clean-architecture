// Tests del handler HTTP de conversaciones.
// Usa un router chi real para validar la extracción de URL params ({id}).
// Cubre: POST /conversations (201 nueva, 200 existente, 400 mismo usuario),
// GET /conversations (con other_participant y last_message enriquecidos),
// POST /{id}/messages (201, 403 no participante, 400 vacío) y
// GET /{id}/messages (con sender_name resuelto, 403 no participante).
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

func newTestConvRouter() (http.Handler, *memory.InMemoryUserRepository) {
	userRepo := memory.NewInMemoryUserRepository()
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	cursorRepo := memory.NewInMemoryCursorRepository()

	createConv := usecases.NewCreateConversationUseCase(convRepo, userRepo)
	listConvs := usecases.NewListConversationsUseCase(convRepo, msgRepo)
	sendMsg := usecases.NewSendMessageUseCase(convRepo, msgRepo)
	listMsgs := usecases.NewListMessagesUseCase(convRepo, msgRepo)

	h := NewConversationHandler(createConv, listConvs, sendMsg, listMsgs, userRepo, msgRepo, cursorRepo)

	r := chi.NewRouter()
	r.Route("/conversations", func(r chi.Router) {
		r.Use(RequireUserID)
		r.Post("/", h.HandleCreateConversation)
		r.Get("/", h.HandleListConversations)
		r.Post("/{id}/messages", h.HandleSendMessage)
		r.Get("/{id}/messages", h.HandleListMessages)
	})

	return r, userRepo
}

func createTestUsers(userRepo *memory.InMemoryUserRepository) (string, string) {
	alice := entities.User{ID: "alice-id", Name: "Alice"}
	bob := entities.User{ID: "bob-id", Name: "Bob"}
	userRepo.Save(alice)
	userRepo.Save(bob)
	return alice.ID, bob.ID
}

func TestHandleCreateConversation_New(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)

	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", rec.Code)
	}

	var conv map[string]string
	json.NewDecoder(rec.Body).Decode(&conv)
	if conv["id"] == "" {
		t.Error("expected non-empty conversation ID")
	}
}

func TestHandleCreateConversation_Existing(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)

	// Primera creación
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var conv1 map[string]string
	json.NewDecoder(rec.Body).Decode(&conv1)

	// Segunda creación (idempotente, desde Bob)
	body = bytes.NewBufferString(`{"participant_id":"` + aliceID + `"}`)
	req = httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", bobID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 for existing, got %d", rec.Code)
	}

	var conv2 map[string]string
	json.NewDecoder(rec.Body).Decode(&conv2)
	if conv1["id"] != conv2["id"] {
		t.Errorf("expected same ID, got %s vs %s", conv1["id"], conv2["id"])
	}
}

func TestHandleCreateConversation_SameUser(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, _ := createTestUsers(userRepo)

	body := bytes.NewBufferString(`{"participant_id":"` + aliceID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestHandleListConversations(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)

	// Crear conversación
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// Enviar un mensaje
	body = bytes.NewBufferString(`{"content":"Hola Bob!"}`)
	req = httptest.NewRequest(http.MethodPost, "/conversations/"+convID+"/messages", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	// Listar conversaciones
	req = httptest.NewRequest(http.MethodGet, "/conversations/", nil)
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var convs []map[string]any
	json.NewDecoder(rec.Body).Decode(&convs)
	if len(convs) != 1 {
		t.Fatalf("expected 1 conversation, got %d", len(convs))
	}

	other := convs[0]["other_participant"].(map[string]any)
	if other["id"] != bobID {
		t.Errorf("expected other_participant.id %s, got %v", bobID, other["id"])
	}
	if other["name"] != "Bob" {
		t.Errorf("expected other_participant.name Bob, got %v", other["name"])
	}

	lastMsg := convs[0]["last_message"].(map[string]any)
	if lastMsg["content"] != "Hola Bob!" {
		t.Errorf("expected last_message.content 'Hola Bob!', got %v", lastMsg["content"])
	}
}

func TestHandleSendMessage_Created(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)

	// Crear conversación
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// Enviar mensaje
	body = bytes.NewBufferString(`{"content":"Hola!"}`)
	req = httptest.NewRequest(http.MethodPost, "/conversations/"+convID+"/messages", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", rec.Code)
	}
}

func TestHandleSendMessage_NotParticipant(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)
	userRepo.Save(entities.User{ID: "carol-id", Name: "Carol"})

	// Crear conversación alice-bob
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// Carol intenta enviar mensaje
	body = bytes.NewBufferString(`{"content":"Hola!"}`)
	req = httptest.NewRequest(http.MethodPost, "/conversations/"+convID+"/messages", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "carol-id")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestHandleSendMessage_EmptyContent(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)

	// Crear conversación
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// Enviar mensaje vacío
	body = bytes.NewBufferString(`{"content":""}`)
	req = httptest.NewRequest(http.MethodPost, "/conversations/"+convID+"/messages", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestHandleListMessages_WithSenderName(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)

	// Crear conversación
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// Enviar mensajes
	body = bytes.NewBufferString(`{"content":"Hola Bob!"}`)
	req = httptest.NewRequest(http.MethodPost, "/conversations/"+convID+"/messages", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	body = bytes.NewBufferString(`{"content":"Hola Alice!"}`)
	req = httptest.NewRequest(http.MethodPost, "/conversations/"+convID+"/messages", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", bobID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	// Listar mensajes
	req = httptest.NewRequest(http.MethodGet, "/conversations/"+convID+"/messages", nil)
	req.Header.Set("X-User-ID", bobID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var msgs []map[string]any
	json.NewDecoder(rec.Body).Decode(&msgs)
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}

	if msgs[0]["sender_name"] != "Alice" {
		t.Errorf("expected sender_name Alice, got %v", msgs[0]["sender_name"])
	}
	if msgs[1]["sender_name"] != "Bob" {
		t.Errorf("expected sender_name Bob, got %v", msgs[1]["sender_name"])
	}
}

func TestHandleSendMessage_ReturnsSeqID(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)

	// Crear conversación
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// Enviar mensaje
	body = bytes.NewBufferString(`{"content":"Hola!"}`)
	req = httptest.NewRequest(http.MethodPost, "/conversations/"+convID+"/messages", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	var msg map[string]any
	json.NewDecoder(rec.Body).Decode(&msg)
	seqID, ok := msg["seq_id"].(float64)
	if !ok || seqID != 1 {
		t.Errorf("expected seq_id 1, got %v", msg["seq_id"])
	}
}

func TestHandleListMessages_NotParticipant(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)
	userRepo.Save(entities.User{ID: "carol-id", Name: "Carol"})

	// Crear conversación alice-bob
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// Carol intenta listar mensajes
	req = httptest.NewRequest(http.MethodGet, "/conversations/"+convID+"/messages", nil)
	req.Header.Set("X-User-ID", "carol-id")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rec.Code)
	}
}

func TestHandleListMessages_AfterSeq(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)

	// Crear conversación
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// Enviar 3 mensajes
	for _, content := range []string{"msg-1", "msg-2", "msg-3"} {
		body = bytes.NewBufferString(`{"content":"` + content + `"}`)
		req = httptest.NewRequest(http.MethodPost, "/conversations/"+convID+"/messages", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", aliceID)
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
	}

	// Listar con after_seq=1
	req = httptest.NewRequest(http.MethodGet, "/conversations/"+convID+"/messages?after_seq=1", nil)
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var msgs []map[string]any
	json.NewDecoder(rec.Body).Decode(&msgs)
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0]["seq_id"].(float64) != 2 {
		t.Errorf("expected seq_id 2, got %v", msgs[0]["seq_id"])
	}
	if msgs[1]["seq_id"].(float64) != 3 {
		t.Errorf("expected seq_id 3, got %v", msgs[1]["seq_id"])
	}
}

func TestHandleListMessages_InvalidAfterSeq(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)

	// Crear conversación
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// after_seq inválido
	req = httptest.NewRequest(http.MethodGet, "/conversations/"+convID+"/messages?after_seq=abc", nil)
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestHandleListConversations_OrderedByActivity(t *testing.T) {
	router, userRepo := newTestConvRouter()
	aliceID, bobID := createTestUsers(userRepo)
	userRepo.Save(entities.User{ID: "carol-id", Name: "Carol"})

	// Crear conv1 (alice-bob) y conv2 (alice-carol)
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var conv1 map[string]string
	json.NewDecoder(rec.Body).Decode(&conv1)

	body = bytes.NewBufferString(`{"participant_id":"carol-id"}`)
	req = httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var conv2 map[string]string
	json.NewDecoder(rec.Body).Decode(&conv2)

	// Enviar 1 msg a conv1, 3 msgs a conv2
	body = bytes.NewBufferString(`{"content":"Hola Bob"}`)
	req = httptest.NewRequest(http.MethodPost, "/conversations/"+conv1["id"]+"/messages", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	for _, content := range []string{"Hola Carol", "Como estas?", "Todo bien?"} {
		body = bytes.NewBufferString(`{"content":"` + content + `"}`)
		req = httptest.NewRequest(http.MethodPost, "/conversations/"+conv2["id"]+"/messages", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", aliceID)
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
	}

	// Listar conversaciones
	req = httptest.NewRequest(http.MethodGet, "/conversations/", nil)
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var convs []map[string]any
	json.NewDecoder(rec.Body).Decode(&convs)
	if len(convs) != 2 {
		t.Fatalf("expected 2 conversations, got %d", len(convs))
	}

	// conv2 (más activa) debe ir primero
	if convs[0]["id"] != conv2["id"] {
		t.Errorf("expected conv2 first (most active), got %v", convs[0]["id"])
	}
	if convs[1]["id"] != conv1["id"] {
		t.Errorf("expected conv1 second, got %v", convs[1]["id"])
	}
}

func TestHandleListConversations_UnreadCount(t *testing.T) {
	userRepo := memory.NewInMemoryUserRepository()
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	cursorRepo := memory.NewInMemoryCursorRepository()

	createConv := usecases.NewCreateConversationUseCase(convRepo, userRepo)
	listConvs := usecases.NewListConversationsUseCase(convRepo, msgRepo)
	sendMsg := usecases.NewSendMessageUseCase(convRepo, msgRepo)
	listMsgs := usecases.NewListMessagesUseCase(convRepo, msgRepo)
	advanceRead := usecases.NewAdvanceReadUseCase(convRepo, msgRepo, cursorRepo)

	h := NewConversationHandler(createConv, listConvs, sendMsg, listMsgs, userRepo, msgRepo, cursorRepo)

	r := chi.NewRouter()
	r.Route("/conversations", func(r chi.Router) {
		r.Use(RequireUserID)
		r.Post("/", h.HandleCreateConversation)
		r.Get("/", h.HandleListConversations)
		r.Post("/{id}/messages", h.HandleSendMessage)
	})

	aliceID, bobID := createTestUsers(userRepo)

	// Create conversation
	body := bytes.NewBufferString(`{"participant_id":"` + bobID + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/conversations/", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", aliceID)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	var created map[string]string
	json.NewDecoder(rec.Body).Decode(&created)
	convID := created["id"]

	// Send 3 messages
	for _, content := range []string{"msg-1", "msg-2", "msg-3"} {
		body = bytes.NewBufferString(`{"content":"` + content + `"}`)
		req = httptest.NewRequest(http.MethodPost, "/conversations/"+convID+"/messages", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", aliceID)
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, req)
	}

	// Advance read to seq=1
	advanceRead.Execute(convID, aliceID, 1)

	// List conversations
	req = httptest.NewRequest(http.MethodGet, "/conversations/", nil)
	req.Header.Set("X-User-ID", aliceID)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var convs []map[string]any
	json.NewDecoder(rec.Body).Decode(&convs)
	if len(convs) != 1 {
		t.Fatalf("expected 1 conversation, got %d", len(convs))
	}

	unread := convs[0]["unread_count"].(float64)
	if unread != 2 {
		t.Errorf("expected unread_count 2, got %v", unread)
	}
}
