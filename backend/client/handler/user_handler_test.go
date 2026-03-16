// Tests del handler HTTP de usuarios.
// Cubre HandleCreateUser (nombre válido → 201, nombre inválido → 400),
// HandleListUsers (vacío, con usuarios) y el middleware RequireUserID
// (header ausente → 400, header presente → ID en contexto).
package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitea.quantex.com.ar/Quantex/QChatV2/app/usecases"
	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
)

func newTestHandler() *UserHandler {
	repo := memory.NewInMemoryUserRepository()
	create := usecases.NewCreateUserUseCase(repo)
	list := usecases.NewListUsersUseCase(repo)
	return NewUserHandler(create, list)
}

func TestHandleCreateUser_Valid(t *testing.T) {
	h := newTestHandler()

	body := bytes.NewBufferString(`{"name":"María"}`)
	req := httptest.NewRequest(http.MethodPost, "/users", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.HandleCreateUser(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rec.Code)
	}

	var resp map[string]string
	json.NewDecoder(rec.Body).Decode(&resp)

	if resp["name"] != "María" {
		t.Errorf("expected name 'María', got %q", resp["name"])
	}
	if resp["id"] == "" {
		t.Error("expected non-empty id")
	}
}

func TestHandleCreateUser_Invalid(t *testing.T) {
	h := newTestHandler()

	body := bytes.NewBufferString(`{"name":"x"}`)
	req := httptest.NewRequest(http.MethodPost, "/users", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.HandleCreateUser(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestHandleListUsers_Empty(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()

	h.HandleListUsers(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var users []map[string]string
	json.NewDecoder(rec.Body).Decode(&users)

	if len(users) != 0 {
		t.Errorf("expected empty array, got %d users", len(users))
	}
}

func TestHandleListUsers_WithUsers(t *testing.T) {
	repo := memory.NewInMemoryUserRepository()
	create := usecases.NewCreateUserUseCase(repo)
	list := usecases.NewListUsersUseCase(repo)
	h := NewUserHandler(create, list)

	// Create a user first
	body := bytes.NewBufferString(`{"name":"Carlos"}`)
	req := httptest.NewRequest(http.MethodPost, "/users", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.HandleCreateUser(rec, req)

	// Now list
	req = httptest.NewRequest(http.MethodGet, "/users", nil)
	rec = httptest.NewRecorder()
	h.HandleListUsers(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var users []map[string]string
	json.NewDecoder(rec.Body).Decode(&users)

	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}
	if users[0]["name"] != "Carlos" {
		t.Errorf("expected name 'Carlos', got %q", users[0]["name"])
	}
}

func TestRequireUserID_Missing(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called when header is missing")
	})

	handler := RequireUserID(inner)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestRequireUserID_Present(t *testing.T) {
	var capturedID string
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = UserIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	handler := RequireUserID(inner)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-User-ID", "user-123")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if capturedID != "user-123" {
		t.Errorf("expected userID 'user-123', got %q", capturedID)
	}
}
