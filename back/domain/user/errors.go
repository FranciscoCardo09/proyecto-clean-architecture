package user

import "errors"

var (
	ErrEmptyName    = errors.New("name cannot be empty")
	ErrUserNotFound = errors.New("user not found")
)
