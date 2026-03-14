package errors

import "errors"

var (
	ErrInvalidName  = errors.New("name must be between 2 and 30 characters")
	ErrUserNotFound = errors.New("user not found")
)
