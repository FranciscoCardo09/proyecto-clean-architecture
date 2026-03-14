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
