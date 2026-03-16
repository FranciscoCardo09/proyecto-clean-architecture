// Capa: app/usecases
//
// Caso de uso: listar todos los usuarios registrados en el sistema.
// Delega directamente en el repositorio; no aplica filtros ni paginación en esta fase.
// Usado principalmente para que el frontend pueda buscar a quién iniciar una conversación.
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
