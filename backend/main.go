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
	repo := memory.NewInMemoryUserRepository()

	createUser := usecases.NewCreateUserUseCase(repo)
	listUsers := usecases.NewListUsersUseCase(repo)

	userHandler := handler.NewUserHandler(createUser, listUsers)

	router := client.NewRouter(userHandler)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
