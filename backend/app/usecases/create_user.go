// Capa: app/usecases
//
// Caso de uso: crear un nuevo usuario.
// Orquesta la validación del nombre (delegada a la entidad User) y la persistencia
// en el repositorio. Es el único camino válido para registrar un usuario en el sistema.
// Si el nombre no cumple las reglas, el error llega desde el dominio sin modificaciones.
package usecases

import (
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	"gitea.quantex.com.ar/Quantex/QChatV2/domain/repository"
)

type CreateUserUseCase struct {
	repo repository.UserRepository
}

func NewCreateUserUseCase(repo repository.UserRepository) *CreateUserUseCase {
	return &CreateUserUseCase{repo: repo}
}

func (uc *CreateUserUseCase) Execute(name string) (entities.User, error) {
	user, err := entities.NewUser(name)
	if err != nil {
		return entities.User{}, err
	}

	if err := uc.repo.Save(user); err != nil {
		return entities.User{}, err
	}

	return user, nil
}
