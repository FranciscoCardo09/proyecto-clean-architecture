package message

import "github.com/francisco/proyecto-clean-architecture/domain/cursor"

const (
	StatusSent      = "sent"
	StatusDelivered = "delivered"
	StatusRead      = "read"
)

func DeriveStatus(msg Message, requestingUserID string, otherCursor cursor.ReadCursor) string {
	if msg.SenderID == requestingUserID {
		if msg.SeqID <= otherCursor.LastReadSeq {
			return StatusRead
		}
		if msg.SeqID <= otherCursor.LastDeliveredSeq {
			return StatusDelivered
		}
		return StatusSent
	}
	return StatusRead
}

func DeriveGroupStatus(msg Message, requestingUserID string, otherCursors []cursor.ReadCursor) string {
	if msg.SenderID != requestingUserID {
		return StatusRead
	}
	if len(otherCursors) == 0 {
		return StatusSent
	}
	allRead, allDelivered := true, true
	for _, c := range otherCursors {
		if msg.SeqID > c.LastReadSeq {
			allRead = false
		}
		if msg.SeqID > c.LastDeliveredSeq {
			allDelivered = false
		}
	}
	if allRead {
		return StatusRead
	}
	if allDelivered {
		return StatusDelivered
	}
	return StatusSent
}
