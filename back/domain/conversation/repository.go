package conversation

type ConversationRepository interface {
	Save(conv Conversation) error
	GetByParticipants(userID1, userID2 string) (Conversation, error)
	GetByID(id string) (Conversation, error)
	GetByUser(userID string) ([]Conversation, error)
	AddMember(conversationID, userID string) error
	RemoveMember(conversationID, userID string) error
}
