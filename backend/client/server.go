package client

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"

	"gitea.quantex.com.ar/Quantex/QChatV2/client/handler"
)

func NewRouter(userHandler *handler.UserHandler) http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "X-User-ID"},
	}))

	r.Post("/users", userHandler.HandleCreateUser)
	r.Get("/users", userHandler.HandleListUsers)

	return r
}
