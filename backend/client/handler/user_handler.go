// Capa: client/handler
//
// Handler HTTP para operaciones sobre usuarios.
// HandleCreateUser recibe POST /users con {"name": "..."}, delega en CreateUserUseCase
// y responde 201 con el usuario creado, o 400 si el nombre no cumple las reglas.
// HandleListUsers responde GET /users con el listado completo de usuarios registrados.
// Ninguno de estos endpoints requiere autenticación (no usan RequireUserID).
package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"gitea.quantex.com.ar/Quantex/QChatV2/app/usecases"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

type UserHandler struct {
	createUser *usecases.CreateUserUseCase
	listUsers  *usecases.ListUsersUseCase
}

func NewUserHandler(create *usecases.CreateUserUseCase, list *usecases.ListUsersUseCase) *UserHandler {
	return &UserHandler{
		createUser: create,
		listUsers:  list,
	}
}

func (h *UserHandler) HandleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.createUser.Execute(req.Name)
	if err != nil {
		if errors.Is(err, domainerrors.ErrInvalidName) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) HandleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.listUsers.Execute()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, users)
}
