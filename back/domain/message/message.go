package message

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrEmptyAuthor     = errors.New("author cannot be empty")
	ErrEmptyText       = errors.New("text cannot be empty")
	ErrMessageNotFound = errors.New("message not found")
)

type Message struct {
	ID        string
	Author    string
	Text      string
	Timestamp time.Time
}

func NewMessage(author, text string) (Message, error) {
	author = strings.TrimSpace(author)
	text = strings.TrimSpace(text)

	if author == "" {
		return Message{}, ErrEmptyAuthor
	}
	if text == "" {
		return Message{}, ErrEmptyText
	}

	return Message{
		ID:        uuid.New().String(),
		Author:    author,
		Text:      text,
		Timestamp: time.Now(),
	}, nil
}
