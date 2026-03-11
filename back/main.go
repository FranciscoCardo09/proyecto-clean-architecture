package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/francisco/proyecto-clean-architecture/client/persistence/memory"
	"github.com/francisco/proyecto-clean-architecture/client/server/rest"
	"github.com/francisco/proyecto-clean-architecture/client/server/ws"
	"github.com/francisco/proyecto-clean-architecture/domain"
)

func main() {
	addrFlag := flag.String("addr", ":8080", "server listen address")
	flag.Parse()

	userRepo := memory.NewUserRepository()
	convRepo := memory.NewConversationRepository()
	msgRepo := memory.NewMessageRepository()
	cursorRepo := memory.NewCursorRepository()

	registry := ws.NewRegistry()
	notifier := ws.NewNotifier(registry)

	svc := domain.NewChatService(msgRepo, convRepo, cursorRepo, userRepo, notifier)

	restHandler := rest.NewHandler(svc)
	wsHandler := ws.NewHandler(svc, registry)

	mux := http.NewServeMux()
	mux.Handle("/ws", wsHandler)
mux.Handle("/", restHandler.Routes())

	log.Printf("listening on %s", *addrFlag)
	log.Fatal(http.ListenAndServe(*addrFlag, mux))
}
