package notifier

import "github.com/francisco/proyecto-clean-architecture/domain/message"

type Notifier interface {
	NotifyNewMessage(userID string, msg message.Message) error
	NotifyStatusUpdate(userID string, conversationID string, lastReadSeq int64, lastDeliveredSeq int64) error
	NotifyMessageDeleted(userID, conversationID, messageID string) error
	NotifyMemberAdded(userID, conversationID, newMemberID, newMemberName string) error
	NotifyMemberRemoved(userID, conversationID, removedMemberID string) error
	NotifyReactionUpdate(userID, conversationID, messageID string, reactions map[string][]string) error
	NotifyMessagePinned(userID, conversationID, messageID string, pinned bool) error
	NotifyMessageEdited(userID, conversationID, messageID, newText string) error
}
