package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/francisco/proyecto-clean-architecture/client/persistence/disk"
	"github.com/francisco/proyecto-clean-architecture/client/persistence/memory"
	"github.com/francisco/proyecto-clean-architecture/client/persistence/sqlite"
	"github.com/francisco/proyecto-clean-architecture/client/server/rest"
	"github.com/francisco/proyecto-clean-architecture/domain"
	"github.com/francisco/proyecto-clean-architecture/domain/message"
)

func main() {
	repoFlag := flag.String("repo", "", "repository type: memory, disk, sqlite")
	dataFlag := flag.String("data", "", "data path for disk/sqlite repos")
	addrFlag := flag.String("addr", ":8080", "server listen address")
	flag.Parse()

	repoName := *repoFlag
	if repoName == "" {
		repoName = os.Getenv("REPO")
	}
	if repoName == "" {
		repoName = "memory"
	}

	var repo message.MessageRepository

	switch repoName {
	case "memory":
		repo = memory.NewMemoryRepository()
	case "disk":
		path := *dataFlag
		if path == "" {
			path = "messages.json"
		}
		repo = disk.NewDiskRepository(path)
	case "sqlite":
		path := *dataFlag
		if path == "" {
			path = "messages.db"
		}
		sqliteRepo, err := sqlite.NewSQLiteRepository(path)
		if err != nil {
			log.Fatalf("failed to create sqlite repository: %v", err)
		}
		defer sqliteRepo.Close()
		repo = sqliteRepo
	default:
		log.Fatalf("unknown repository type: %s", repoName)
	}

	svc := domain.NewMessageService(repo)
	handler := rest.NewHandler(svc)

	log.Printf("listening on %s (repo: %s)", *addrFlag, repoName)
	log.Fatal(http.ListenAndServe(*addrFlag, handler.Routes()))
}
