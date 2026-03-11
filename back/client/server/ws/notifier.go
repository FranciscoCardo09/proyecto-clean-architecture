package ws

import (
	"github.com/francisco/proyecto-clean-architecture/domain/message"
	"github.com/francisco/proyecto-clean-architecture/domain/notifier"
)

var _ notifier.Notifier = (*Notifier)(nil)

type Notifier struct {
	registry *Registry
}

func NewNotifier(registry *Registry) *Notifier {
	return &Notifier{registry: registry}
}

func (n *Notifier) NotifyNewMessage(userID string, msg message.Message) error {
	n.registry.Send(userID, map[string]any{
		"type":            "new_message",
		"id":              msg.ID,
		"sender_id":       msg.SenderID,
		"conversation_id": msg.ConversationID,
		"seq_id":          msg.SeqID,
		"text":            msg.Text,
		"timestamp":       msg.Timestamp,
	})
	return nil
}

func (n *Notifier) NotifyStatusUpdate(userID string, conversationID string, lastReadSeq int64, lastDeliveredSeq int64) error {
	n.registry.Send(userID, map[string]any{
		"type":               "status_update",
		"conversation_id":    conversationID,
		"last_read_seq":      lastReadSeq,
		"last_delivered_seq": lastDeliveredSeq,
	})
	return nil
}

func (n *Notifier) NotifyMessageDeleted(userID, conversationID, messageID string) error {
	n.registry.Send(userID, map[string]any{
		"type":            "message_deleted",
		"conversation_id": conversationID,
		"message_id":      messageID,
	})
	return nil
}

func (n *Notifier) NotifyMemberAdded(userID, conversationID, newMemberID, newMemberName string) error {
	n.registry.Send(userID, map[string]any{
		"type":            "member_added",
		"conversation_id": conversationID,
		"member_id":       newMemberID,
		"member_name":     newMemberName,
	})
	return nil
}

func (n *Notifier) NotifyMemberRemoved(userID, conversationID, removedMemberID string) error {
	n.registry.Send(userID, map[string]any{
		"type":            "member_removed",
		"conversation_id": conversationID,
		"member_id":       removedMemberID,
	})
	return nil
}

func (n *Notifier) NotifyReactionUpdate(userID, conversationID, messageID string, reactions map[string][]string) error {
	n.registry.Send(userID, map[string]any{
		"type":            "reaction_update",
		"conversation_id": conversationID,
		"message_id":      messageID,
		"reactions":       reactions,
	})
	return nil
}

func (n *Notifier) NotifyMessagePinned(userID, conversationID, messageID string, pinned bool) error {
	n.registry.Send(userID, map[string]any{
		"type":            "message_pinned",
		"conversation_id": conversationID,
		"message_id":      messageID,
		"pinned":          pinned,
	})
	return nil
}

func (n *Notifier) NotifyMessageEdited(userID, conversationID, messageID, newText string) error {
	n.registry.Send(userID, map[string]any{
		"type":            "message_edited",
		"conversation_id": conversationID,
		"message_id":      messageID,
		"text":            newText,
	})
	return nil
}
