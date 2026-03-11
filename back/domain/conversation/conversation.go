package conversation

import "github.com/google/uuid"

type ConversationType string

const (
	TypeDirect ConversationType = "direct"
	TypeGroup  ConversationType = "group"
)

type Conversation struct {
	ID           string
	Type         ConversationType
	Name         string           `json:",omitempty"`
	Participant1 string           `json:",omitempty"`
	Participant2 string           `json:",omitempty"`
	Members      []string
}

func NewDirectConversation(participant1, participant2 string) (Conversation, error) {
	if participant1 == participant2 {
		return Conversation{}, ErrSameParticipants
	}

	return Conversation{
		ID:           uuid.New().String(),
		Type:         TypeDirect,
		Participant1: participant1,
		Participant2: participant2,
		Members:      []string{participant1, participant2},
	}, nil
}

func NewGroupConversation(name string, memberIDs []string) (Conversation, error) {
	if name == "" {
		return Conversation{}, ErrGroupNameRequired
	}
	if len(memberIDs) < 2 {
		return Conversation{}, ErrTooFewMembers
	}
	if len(memberIDs) > 50 {
		return Conversation{}, ErrTooManyMembers
	}

	seen := make(map[string]bool, len(memberIDs))
	for _, id := range memberIDs {
		if seen[id] {
			return Conversation{}, ErrDuplicateMembers
		}
		seen[id] = true
	}

	members := make([]string, len(memberIDs))
	copy(members, memberIDs)

	return Conversation{
		ID:      uuid.New().String(),
		Type:    TypeGroup,
		Name:    name,
		Members: members,
	}, nil
}

func (c Conversation) OtherParticipant(userID string) string {
	if c.Type == TypeGroup {
		return ""
	}
	if c.Participant1 == userID {
		return c.Participant2
	}
	return c.Participant1
}

func (c Conversation) HasParticipant(userID string) bool {
	for _, m := range c.Members {
		if m == userID {
			return true
		}
	}
	return false
}

func (c Conversation) OtherMembers(userID string) []string {
	var others []string
	for _, m := range c.Members {
		if m != userID {
			others = append(others, m)
		}
	}
	return others
}

func (c Conversation) IsGroup() bool {
	return c.Type == TypeGroup
}
