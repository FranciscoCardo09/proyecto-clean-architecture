package cursor

type ReadCursor struct {
	ConversationID   string
	UserID           string
	LastReadSeq      int64
	LastDeliveredSeq int64
}

func NewReadCursor(conversationID, userID string) ReadCursor {
	return ReadCursor{
		ConversationID: conversationID,
		UserID:         userID,
	}
}

func (c *ReadCursor) AdvanceRead(seq int64) bool {
	if seq > c.LastReadSeq {
		c.LastReadSeq = seq
		if c.LastDeliveredSeq < seq {
			c.LastDeliveredSeq = seq
		}
		return true
	}
	return false
}

func (c *ReadCursor) AdvanceDelivery(seq int64) bool {
	if seq > c.LastDeliveredSeq {
		c.LastDeliveredSeq = seq
		return true
	}
	return false
}
