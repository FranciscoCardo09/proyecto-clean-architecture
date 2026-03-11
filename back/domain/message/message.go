package message

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID                string
	SenderID          string
	ConversationID    string
	SeqID             int64
	Text              string
	Timestamp         time.Time
	Deleted           bool
	ReplyToID         string
	Forwarded         bool
	ForwardedFromName string
	Pinned            bool
	PinnedBy          string
	Reactions         map[string][]string
	Edited            bool
	EditedAt          time.Time
}

func NewMessage(senderID, conversationID, text string) (Message, error) {
	text = strings.TrimSpace(text)

	if senderID == "" {
		return Message{}, ErrEmptySender
	}
	if text == "" {
		return Message{}, ErrEmptyText
	}

	return Message{
		ID:             uuid.New().String(),
		SenderID:       senderID,
		ConversationID: conversationID,
		Text:           text,
		Timestamp:      time.Now(),
	}, nil
}

func NewReplyMessage(senderID, conversationID, text, replyToID string) (Message, error) {
	msg, err := NewMessage(senderID, conversationID, text)
	if err != nil {
		return Message{}, err
	}
	msg.ReplyToID = replyToID
	return msg, nil
}
