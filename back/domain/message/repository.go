package message

type MessageRepository interface {
	Save(msg Message) (Message, error)
	GetByID(id string) (Message, error)
	GetByConversation(conversationID string) ([]Message, error)
	GetAfterSeq(conversationID string, afterSeq int64, limit int) ([]Message, error)
	GetLastSeq(conversationID string) (int64, error)
	Delete(id string) error
	Update(msg Message) error
	GetPinned(conversationID string) ([]Message, error)
}
