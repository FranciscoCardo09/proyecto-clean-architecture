package user

import (
	"strings"

	"github.com/google/uuid"
)

type User struct {
	ID   string
	Name string
}

func NewUser(name string) (User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return User{}, ErrEmptyName
	}

	return User{
		ID:   uuid.New().String(),
		Name: name,
	}, nil
}
