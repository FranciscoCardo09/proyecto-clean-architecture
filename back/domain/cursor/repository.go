package cursor

type CursorRepository interface {
	Upsert(cursor ReadCursor) error
	Get(conversationID, userID string) (ReadCursor, error)
	GetByConversation(conversationID string) ([]ReadCursor, error)
}
