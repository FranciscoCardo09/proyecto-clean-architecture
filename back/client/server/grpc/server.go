package grpc

import "github.com/francisco/proyecto-clean-architecture/domain"

type Server struct {
	svc *domain.MessageService
}

func NewServer(svc *domain.MessageService) *Server {
	return &Server{svc: svc}
}
