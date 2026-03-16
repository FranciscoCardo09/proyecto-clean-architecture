// Capa: client
//
// Configura el router HTTP del servidor (chi v5).
// Registra el middleware CORS y monta los grupos de rutas de cada handler.
// Las rutas bajo /conversations usan RequireUserID como middleware de grupo,
// por lo que todos los sub-endpoints exigen el header X-User-ID.
// NewRouter es el punto de composición: recibe los handlers ya construidos
// con sus dependencias inyectadas y los conecta a sus rutas correspondientes.
package client

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"

	"gitea.quantex.com.ar/Quantex/QChatV2/client/handler"
)

func NewRouter(userHandler *handler.UserHandler, convHandler *handler.ConversationHandler, cursorHandler *handler.CursorHandler) http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "X-User-ID"},
	}))

	r.Post("/users", userHandler.HandleCreateUser)
	r.Get("/users", userHandler.HandleListUsers)

	r.Route("/conversations", func(r chi.Router) {
		r.Use(handler.RequireUserID)
		r.Post("/", convHandler.HandleCreateConversation)
		r.Get("/", convHandler.HandleListConversations)
		r.Post("/{id}/messages", convHandler.HandleSendMessage)
		r.Get("/{id}/messages", convHandler.HandleListMessages)
		r.Get("/{id}/cursor", cursorHandler.HandleGetCursor)
		r.Put("/{id}/cursor/delivery", cursorHandler.HandleAdvanceDelivery)
		r.Put("/{id}/cursor/read", cursorHandler.HandleAdvanceRead)
	})

	return r
}
