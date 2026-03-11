package conversation

import "errors"

var (
	ErrSameParticipants       = errors.New("participants must be different")
	ErrConversationNotFound   = errors.New("conversation not found")
	ErrGroupNameRequired      = errors.New("group name is required")
	ErrTooFewMembers          = errors.New("group must have at least 2 members")
	ErrTooManyMembers         = errors.New("group cannot have more than 50 members")
	ErrDuplicateMembers       = errors.New("duplicate member IDs")
	ErrMemberAlreadyExists    = errors.New("member already exists in group")
	ErrCannotRemoveLastMembers = errors.New("cannot remove member: group must have at least 2 members")
	ErrNotGroupConversation   = errors.New("operation only allowed on group conversations")
)
