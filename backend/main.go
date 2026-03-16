// Punto de entrada de la aplicación.
//
// Construye el grafo de dependencias completo siguiendo Clean Architecture:
// repositorios en memoria -> casos de uso -> handlers -> router -> servidor HTTP.
// Cada capa recibe sus dependencias por inyección; ninguna construye sus propias.
// Para cambiar la persistencia (p. ej. a SQL) basta con reemplazar las líneas
// de creación de repositorios sin tocar domain/, app/ ni los handlers.
package main

import (
	"log"
	"net/http"

	"gitea.quantex.com.ar/Quantex/QChatV2/app/usecases"
	"gitea.quantex.com.ar/Quantex/QChatV2/client"
	"gitea.quantex.com.ar/Quantex/QChatV2/client/handler"
	"gitea.quantex.com.ar/Quantex/QChatV2/client/repository/memory"
)

func main() {
	userRepo := memory.NewInMemoryUserRepository()
	convRepo := memory.NewInMemoryConversationRepository()
	msgRepo := memory.NewInMemoryMessageRepository()
	cursorRepo := memory.NewInMemoryCursorRepository()

	createUser := usecases.NewCreateUserUseCase(userRepo)
	listUsers := usecases.NewListUsersUseCase(userRepo)

	createConv := usecases.NewCreateConversationUseCase(convRepo, userRepo)
	listConvs := usecases.NewListConversationsUseCase(convRepo, msgRepo)
	sendMsg := usecases.NewSendMessageUseCase(convRepo, msgRepo)
	listMsgs := usecases.NewListMessagesUseCase(convRepo, msgRepo)

	getCursor := usecases.NewGetCursorUseCase(convRepo, cursorRepo)
	advanceDelivery := usecases.NewAdvanceDeliveryUseCase(convRepo, msgRepo, cursorRepo)
	advanceRead := usecases.NewAdvanceReadUseCase(convRepo, msgRepo, cursorRepo)

	userHandler := handler.NewUserHandler(createUser, listUsers)
	convHandler := handler.NewConversationHandler(createConv, listConvs, sendMsg, listMsgs, userRepo, msgRepo, cursorRepo)
	cursorHandler := handler.NewCursorHandler(getCursor, advanceDelivery, advanceRead)

	router := client.NewRouter(userHandler, convHandler, cursorHandler)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
