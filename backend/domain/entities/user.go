// Capa: domain/entities
//
// Define la entidad User: la unidad de identidad del sistema.
// Un User tiene un ID único (UUID) y un nombre validado (2–30 caracteres, UTF-8).
// NewUser es el único punto de creación válido; garantiza invariantes desde el origen.
// Esta entidad no sabe nada de HTTP, base de datos ni casos de uso.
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
