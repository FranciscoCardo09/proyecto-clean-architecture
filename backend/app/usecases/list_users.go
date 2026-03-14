package usecases

import (
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/repository"
)

type ListUsersUseCase struct {
	repo repository.UserRepository
}

func NewListUsersUseCase(repo repository.UserRepository) *ListUsersUseCase {
	return &ListUsersUseCase{repo: repo}
}

func (uc *ListUsersUseCase) Execute() ([]entities.User, error) {
	return uc.repo.FindAll()
}
