// Capa: domain/errors
//
// Centraliza todos los errores de dominio del sistema como valores centinela.
// Estas variables permiten que las capas superiores (app, client) distingan tipos
// de error con errors.Is() sin necesidad de conocer strings ni tipos concretos.
// Regla: ningún otro paquete debe definir errores que modelen reglas de negocio.
package errors

import "errors"

var (
	ErrInvalidName  = errors.New("name must be between 2 and 30 characters")
	ErrUserNotFound = errors.New("user not found")

	ErrSameParticipant      = errors.New("cannot create conversation with yourself")
	ErrConversationNotFound = errors.New("conversation not found")
	ErrNotParticipant       = errors.New("user is not a participant in this conversation")
	ErrEmptyContent         = errors.New("message content cannot be empty")
	ErrMessageTooLong       = errors.New("message content exceeds 4000 characters")
	ErrSeqExceedsLast       = errors.New("seq exceeds last message in conversation")
)
