package repository

import "gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"

type UserRepository interface {
	Save(user entities.User) error
	FindAll() ([]entities.User, error)
	FindByID(id string) (entities.User, error)
}
