package message

import "errors"

var (
	ErrEmptySender      = errors.New("sender cannot be empty")
	ErrEmptyText        = errors.New("text cannot be empty")
	ErrMessageNotFound  = errors.New("message not found")
	ErrMessagePinned    = errors.New("message is already pinned")
	ErrMessageNotPinned = errors.New("message is not pinned")
	ErrTooManyPins      = errors.New("conversation already has maximum pinned messages")
	ErrInvalidEmoji     = errors.New("invalid reaction emoji")
	ErrEditWindowExpired = errors.New("edit window has expired (10 minutes)")
	ErrMessageDeleted   = errors.New("cannot edit a deleted message")
)
