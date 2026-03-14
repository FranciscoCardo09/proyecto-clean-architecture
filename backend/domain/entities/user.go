package entities

import (
	"unicode/utf8"

	"github.com/google/uuid"

	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func NewUser(name string) (User, error) {
	length := utf8.RuneCountInString(name)
	if length < 2 || length > 30 {
		return User{}, domainerrors.ErrInvalidName
	}

	return User{
		ID:   uuid.New().String(),
		Name: name,
	}, nil
}
