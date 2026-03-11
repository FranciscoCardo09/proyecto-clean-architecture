package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/francisco/proyecto-clean-architecture/domain/conversation"
	"github.com/francisco/proyecto-clean-architecture/domain/cursor"
	"github.com/francisco/proyecto-clean-architecture/domain/message"
	"github.com/francisco/proyecto-clean-architecture/domain/notifier"
	"github.com/francisco/proyecto-clean-architecture/domain/user"
)

var (
	ErrNotParticipant = errors.New("user is not a participant of this conversation")
	ErrNotSender      = errors.New("only the sender can perform this action")
)

var validEmojis = map[string]bool{
	"👍": true, "❤️": true, "😂": true, "😮": true, "😢": true, "🙏": true,
}

type ReplyInfo struct {
	MessageID  string `json:"message_id"`
	Text       string `json:"text"`
	SenderName string `json:"sender_name"`
}

type MessageWithStatus struct {
	message.Message
	Status     string     `json:"status"`
	SenderName string     `json:"sender_name"`
	ReplyInfo  *ReplyInfo `json:"reply_info,omitempty"`
}

type ChatService struct {
	messages      message.MessageRepository
	conversations conversation.ConversationRepository
	cursors       cursor.CursorRepository
	users         user.UserRepository
	notifier      notifier.Notifier
}

func NewChatService(
	messages message.MessageRepository,
	conversations conversation.ConversationRepository,
	cursors cursor.CursorRepository,
	users user.UserRepository,
	notif notifier.Notifier,
) *ChatService {
	return &ChatService{
		messages:      messages,
		conversations: conversations,
		cursors:       cursors,
		users:         users,
		notifier:      notif,
	}
}

func (s *ChatService) RegisterUser(name string) (user.User, error) {
	u, err := user.NewUser(name)
	if err != nil {
		return user.User{}, err
	}
	if err := s.users.Save(u); err != nil {
		return user.User{}, err
	}
	return u, nil
}

func (s *ChatService) ListUsers() ([]user.User, error) {
	return s.users.GetAll()
}

func (s *ChatService) CreateOrGetConversation(participant1, participant2 string) (conversation.Conversation, error) {
	conv, err := s.conversations.GetByParticipants(participant1, participant2)
	if err == nil {
		return conv, nil
	}
	if !errors.Is(err, conversation.ErrConversationNotFound) {
		return conversation.Conversation{}, err
	}

	conv, err = conversation.NewDirectConversation(participant1, participant2)
	if err != nil {
		return conversation.Conversation{}, err
	}
	if err := s.conversations.Save(conv); err != nil {
		return conversation.Conversation{}, err
	}
	return conv, nil
}

func (s *ChatService) CreateGroup(creatorID, name string, memberIDs []string) (conversation.Conversation, error) {
	found := false
	for _, id := range memberIDs {
		if id == creatorID {
			found = true
			break
		}
	}
	if !found {
		memberIDs = append([]string{creatorID}, memberIDs...)
	}

	conv, err := conversation.NewGroupConversation(name, memberIDs)
	if err != nil {
		return conversation.Conversation{}, err
	}
	if err := s.conversations.Save(conv); err != nil {
		return conversation.Conversation{}, err
	}
	return conv, nil
}

func (s *ChatService) AddGroupMember(conversationID, requesterID, newMemberID string) error {
	conv, err := s.conversations.GetByID(conversationID)
	if err != nil {
		return err
	}
	if !conv.IsGroup() {
		return conversation.ErrNotGroupConversation
	}
	if !conv.HasParticipant(requesterID) {
		return ErrNotParticipant
	}

	if err := s.conversations.AddMember(conversationID, newMemberID); err != nil {
		return err
	}

	if s.notifier != nil {
		newMemberName := ""
		if u, err := s.users.GetByID(newMemberID); err == nil {
			newMemberName = u.Name
		}
		for _, memberID := range conv.Members {
			if memberID != newMemberID {
				_ = s.notifier.NotifyMemberAdded(memberID, conversationID, newMemberID, newMemberName)
			}
		}
	}

	return nil
}

func (s *ChatService) RemoveGroupMember(conversationID, requesterID, targetMemberID string) error {
	conv, err := s.conversations.GetByID(conversationID)
	if err != nil {
		return err
	}
	if !conv.IsGroup() {
		return conversation.ErrNotGroupConversation
	}
	if !conv.HasParticipant(requesterID) {
		return ErrNotParticipant
	}

	if err := s.conversations.RemoveMember(conversationID, targetMemberID); err != nil {
		return err
	}

	if s.notifier != nil {
		for _, memberID := range conv.OtherMembers(targetMemberID) {
			_ = s.notifier.NotifyMemberRemoved(memberID, conversationID, targetMemberID)
		}
	}

	return nil
}

func (s *ChatService) GetGroupMembers(conversationID, requesterID string) ([]user.User, error) {
	conv, err := s.conversations.GetByID(conversationID)
	if err != nil {
		return nil, err
	}
	if !conv.HasParticipant(requesterID) {
		return nil, ErrNotParticipant
	}

	var users []user.User
	for _, memberID := range conv.Members {
		u, err := s.users.GetByID(memberID)
		if err == nil {
			users = append(users, u)
		}
	}
	return users, nil
}

func (s *ChatService) GetAllCursors(conversationID, requesterID string) ([]cursor.ReadCursor, error) {
	conv, err := s.conversations.GetByID(conversationID)
	if err != nil {
		return nil, err
	}
	if !conv.HasParticipant(requesterID) {
		return nil, ErrNotParticipant
	}
	return s.cursors.GetByConversation(conversationID)
}

type ConversationWithDetails struct {
	conversation.Conversation
	OtherParticipantName string    `json:"other_participant_name"`
	GroupName            string    `json:"group_name,omitempty"`
	MemberCount          int       `json:"member_count,omitempty"`
	UnreadCount          int64     `json:"unread_count"`
	LastMessageText      string    `json:"last_message_text"`
	LastMessageTime      time.Time `json:"last_message_time"`
}

func (s *ChatService) ListConversations(userID string) ([]conversation.Conversation, error) {
	return s.conversations.GetByUser(userID)
}

func (s *ChatService) ListConversationsWithDetails(userID string) ([]ConversationWithDetails, error) {
	convs, err := s.conversations.GetByUser(userID)
	if err != nil {
		return nil, err
	}

	result := make([]ConversationWithDetails, 0, len(convs))
	for _, conv := range convs {
		d := ConversationWithDetails{Conversation: conv}

		if conv.IsGroup() {
			d.GroupName = conv.Name
			d.MemberCount = len(conv.Members)
		} else {
			otherID := conv.OtherParticipant(userID)
			if u, err := s.users.GetByID(otherID); err == nil {
				d.OtherParticipantName = u.Name
			}
		}

		msgs, _ := s.messages.GetByConversation(conv.ID)
		c, _ := s.cursors.Get(conv.ID, userID)
		var unread int64
		for _, m := range msgs {
			if m.SeqID > c.LastReadSeq && m.SenderID != userID {
				unread++
			}
		}
		d.UnreadCount = unread

		if len(msgs) > 0 {
			last := msgs[len(msgs)-1]
			if last.Deleted {
				d.LastMessageText = "Este mensaje fue eliminado"
			} else {
				d.LastMessageText = last.Text
			}
			d.LastMessageTime = last.Timestamp
		}

		result = append(result, d)
	}
	return result, nil
}

func (s *ChatService) SendMessage(senderID, conversationID, text string) (message.Message, error) {
	conv, err := s.conversations.GetByID(conversationID)
	if err != nil {
		return message.Message{}, err
	}
	if !conv.HasParticipant(senderID) {
		return message.Message{}, ErrNotParticipant
	}

	msg, err := message.NewMessage(senderID, conversationID, text)
	if err != nil {
		return message.Message{}, err
	}

	msg, err = s.messages.Save(msg)
	if err != nil {
		return message.Message{}, err
	}

	s.notifyOtherMembers(conv, senderID, func(memberID string) {
		_ = s.notifier.NotifyNewMessage(memberID, msg)
	})

	return msg, nil
}

func (s *ChatService) SendReply(senderID, conversationID, text, replyToID string) (message.Message, error) {
	conv, err := s.conversations.GetByID(conversationID)
	if err != nil {
		return message.Message{}, err
	}
	if !conv.HasParticipant(senderID) {
		return message.Message{}, ErrNotParticipant
	}

	// Validate that replyToID exists in the same conversation
	replyMsg, err := s.messages.GetByID(replyToID)
	if err != nil {
		return message.Message{}, err
	}
	if replyMsg.ConversationID != conversationID {
		return message.Message{}, message.ErrMessageNotFound
	}

	msg, err := message.NewReplyMessage(senderID, conversationID, text, replyToID)
	if err != nil {
		return message.Message{}, err
	}

	msg, err = s.messages.Save(msg)
	if err != nil {
		return message.Message{}, err
	}

	s.notifyOtherMembers(conv, senderID, func(memberID string) {
		_ = s.notifier.NotifyNewMessage(memberID, msg)
	})

	return msg, nil
}

func (s *ChatService) ForwardMessage(senderID, targetConversationID, sourceMessageID string) (message.Message, error) {
	// Validate participant in target conversation
	targetConv, err := s.conversations.GetByID(targetConversationID)
	if err != nil {
		return message.Message{}, err
	}
	if !targetConv.HasParticipant(senderID) {
		return message.Message{}, ErrNotParticipant
	}

	// Get source message
	srcMsg, err := s.messages.GetByID(sourceMessageID)
	if err != nil {
		return message.Message{}, err
	}

	// Validate participant in source conversation
	srcConv, err := s.conversations.GetByID(srcMsg.ConversationID)
	if err != nil {
		return message.Message{}, err
	}
	if !srcConv.HasParticipant(senderID) {
		return message.Message{}, ErrNotParticipant
	}

	// Get original sender name
	senderName := ""
	if u, err := s.users.GetByID(srcMsg.SenderID); err == nil {
		senderName = u.Name
	}

	msg, err := message.NewMessage(senderID, targetConversationID, srcMsg.Text)
	if err != nil {
		return message.Message{}, err
	}
	msg.Forwarded = true
	msg.ForwardedFromName = senderName

	msg, err = s.messages.Save(msg)
	if err != nil {
		return message.Message{}, err
	}

	s.notifyOtherMembers(targetConv, senderID, func(memberID string) {
		_ = s.notifier.NotifyNewMessage(memberID, msg)
	})

	return msg, nil
}

func (s *ChatService) AddReaction(messageID, userID, emoji string) error {
	if !validEmojis[emoji] {
		return message.ErrInvalidEmoji
	}

	msg, err := s.messages.GetByID(messageID)
	if err != nil {
		return err
	}

	conv, err := s.conversations.GetByID(msg.ConversationID)
	if err != nil {
		return err
	}
	if !conv.HasParticipant(userID) {
		return ErrNotParticipant
	}

	if msg.Reactions == nil {
		msg.Reactions = make(map[string][]string)
	}

	// Check if already reacted
	for _, uid := range msg.Reactions[emoji] {
		if uid == userID {
			return nil
		}
	}

	msg.Reactions[emoji] = append(msg.Reactions[emoji], userID)

	if err := s.messages.Update(msg); err != nil {
		return err
	}

	if s.notifier != nil {
		s.notifyOtherMembers(conv, userID, func(memberID string) {
			_ = s.notifier.NotifyReactionUpdate(memberID, msg.ConversationID, messageID, msg.Reactions)
		})
	}

	return nil
}

func (s *ChatService) RemoveReaction(messageID, userID, emoji string) error {
	msg, err := s.messages.GetByID(messageID)
	if err != nil {
		return err
	}

	conv, err := s.conversations.GetByID(msg.ConversationID)
	if err != nil {
		return err
	}
	if !conv.HasParticipant(userID) {
		return ErrNotParticipant
	}

	if msg.Reactions == nil {
		return nil
	}

	users := msg.Reactions[emoji]
	for i, uid := range users {
		if uid == userID {
			msg.Reactions[emoji] = append(users[:i], users[i+1:]...)
			break
		}
	}
	if len(msg.Reactions[emoji]) == 0 {
		delete(msg.Reactions, emoji)
	}

	if err := s.messages.Update(msg); err != nil {
		return err
	}

	if s.notifier != nil {
		s.notifyOtherMembers(conv, userID, func(memberID string) {
			_ = s.notifier.NotifyReactionUpdate(memberID, msg.ConversationID, messageID, msg.Reactions)
		})
	}

	return nil
}

func (s *ChatService) PinMessage(messageID, userID string) error {
	msg, err := s.messages.GetByID(messageID)
	if err != nil {
		return err
	}

	conv, err := s.conversations.GetByID(msg.ConversationID)
	if err != nil {
		return err
	}
	if !conv.HasParticipant(userID) {
		return ErrNotParticipant
	}

	if msg.Pinned {
		return message.ErrMessagePinned
	}

	pinned, err := s.messages.GetPinned(msg.ConversationID)
	if err != nil {
		return err
	}
	if len(pinned) >= 3 {
		return message.ErrTooManyPins
	}

	msg.Pinned = true
	msg.PinnedBy = userID

	if err := s.messages.Update(msg); err != nil {
		return err
	}

	if s.notifier != nil {
		s.notifyOtherMembers(conv, userID, func(memberID string) {
			_ = s.notifier.NotifyMessagePinned(memberID, msg.ConversationID, messageID, true)
		})
	}

	return nil
}

func (s *ChatService) UnpinMessage(messageID, userID string) error {
	msg, err := s.messages.GetByID(messageID)
	if err != nil {
		return err
	}

	conv, err := s.conversations.GetByID(msg.ConversationID)
	if err != nil {
		return err
	}
	if !conv.HasParticipant(userID) {
		return ErrNotParticipant
	}

	if !msg.Pinned {
		return message.ErrMessageNotPinned
	}

	msg.Pinned = false
	msg.PinnedBy = ""

	if err := s.messages.Update(msg); err != nil {
		return err
	}

	if s.notifier != nil {
		s.notifyOtherMembers(conv, userID, func(memberID string) {
			_ = s.notifier.NotifyMessagePinned(memberID, msg.ConversationID, messageID, false)
		})
	}

	return nil
}

func (s *ChatService) GetPinnedMessages(conversationID, userID string) ([]message.Message, error) {
	conv, err := s.conversations.GetByID(conversationID)
	if err != nil {
		return nil, err
	}
	if !conv.HasParticipant(userID) {
		return nil, ErrNotParticipant
	}
	return s.messages.GetPinned(conversationID)
}

func (s *ChatService) ListMessages(conversationID, userID string, afterSeq int64, limit int) ([]MessageWithStatus, error) {
	conv, err := s.conversations.GetByID(conversationID)
	if err != nil {
		return nil, err
	}
	if !conv.HasParticipant(userID) {
		return nil, ErrNotParticipant
	}

	var msgs []message.Message
	if afterSeq > 0 || limit > 0 {
		msgs, err = s.messages.GetAfterSeq(conversationID, afterSeq, limit)
	} else {
		msgs, err = s.messages.GetByConversation(conversationID)
	}
	if err != nil {
		return nil, err
	}

	// Prepare cursor data for status derivation
	var otherCursor cursor.ReadCursor
	var otherCursors []cursor.ReadCursor
	if conv.IsGroup() {
		allCursors, _ := s.cursors.GetByConversation(conversationID)
		for _, c := range allCursors {
			if c.UserID != userID {
				otherCursors = append(otherCursors, c)
			}
		}
	} else {
		otherID := conv.OtherParticipant(userID)
		otherCursor, err = s.cursors.Get(conversationID, otherID)
		if err != nil {
			return nil, err
		}
	}

	userNames := make(map[string]string)
	result := make([]MessageWithStatus, 0, len(msgs))
	for _, msg := range msgs {
		name, ok := userNames[msg.SenderID]
		if !ok {
			u, err := s.users.GetByID(msg.SenderID)
			if err == nil {
				name = u.Name
			}
			userNames[msg.SenderID] = name
		}

		var status string
		if conv.IsGroup() {
			status = message.DeriveGroupStatus(msg, userID, otherCursors)
		} else {
			status = message.DeriveStatus(msg, userID, otherCursor)
		}

		mws := MessageWithStatus{
			Message:    msg,
			Status:     status,
			SenderName: name,
		}

		// Build ReplyInfo if this message is a reply
		if msg.ReplyToID != "" {
			replyMsg, err := s.messages.GetByID(msg.ReplyToID)
			if err == nil {
				replyName, ok := userNames[replyMsg.SenderID]
				if !ok {
					u, err := s.users.GetByID(replyMsg.SenderID)
					if err == nil {
						replyName = u.Name
					}
					userNames[replyMsg.SenderID] = replyName
				}
				text := replyMsg.Text
				if len(text) > 100 {
					text = text[:100] + "..."
				}
				if replyMsg.Deleted {
					text = "Este mensaje fue eliminado"
				}
				mws.ReplyInfo = &ReplyInfo{
					MessageID:  replyMsg.ID,
					Text:       text,
					SenderName: replyName,
				}
			}
		}

		result = append(result, mws)
	}

	return result, nil
}

func (s *ChatService) DeleteMessage(messageID, userID string) error {
	msg, err := s.messages.GetByID(messageID)
	if err != nil {
		return err
	}
	if msg.SenderID != userID {
		return ErrNotSender
	}
	if err := s.messages.Delete(messageID); err != nil {
		return err
	}

	if s.notifier != nil {
		conv, err := s.conversations.GetByID(msg.ConversationID)
		if err == nil {
			s.notifyOtherMembers(conv, userID, func(memberID string) {
				_ = s.notifier.NotifyMessageDeleted(memberID, msg.ConversationID, messageID)
			})
		}
	}
	return nil
}

func (s *ChatService) EditMessage(messageID, userID, newText string) error {
	msg, err := s.messages.GetByID(messageID)
	if err != nil {
		return err
	}
	if msg.SenderID != userID {
		return ErrNotSender
	}
	if msg.Deleted {
		return message.ErrMessageDeleted
	}
	if time.Since(msg.Timestamp) > 10*time.Minute {
		return message.ErrEditWindowExpired
	}

	newText = strings.TrimSpace(newText)
	if newText == "" {
		return message.ErrEmptyText
	}

	msg.Text = newText
	msg.Edited = true
	msg.EditedAt = time.Now()

	if err := s.messages.Update(msg); err != nil {
		return err
	}

	if s.notifier != nil {
		conv, err := s.conversations.GetByID(msg.ConversationID)
		if err == nil {
			s.notifyOtherMembers(conv, userID, func(memberID string) {
				_ = s.notifier.NotifyMessageEdited(memberID, msg.ConversationID, messageID, newText)
			})
		}
	}
	return nil
}

func (s *ChatService) UpdateReadCursor(conversationID, userID string, seq int64) (cursor.ReadCursor, error) {
	conv, err := s.conversations.GetByID(conversationID)
	if err != nil {
		return cursor.ReadCursor{}, err
	}
	if !conv.HasParticipant(userID) {
		return cursor.ReadCursor{}, ErrNotParticipant
	}

	c, err := s.cursors.Get(conversationID, userID)
	if err != nil {
		return cursor.ReadCursor{}, err
	}

	if !c.AdvanceRead(seq) {
		return c, nil
	}

	if err := s.cursors.Upsert(c); err != nil {
		return cursor.ReadCursor{}, err
	}

	if s.notifier != nil {
		s.notifyOtherMembers(conv, userID, func(memberID string) {
			_ = s.notifier.NotifyStatusUpdate(memberID, conversationID, c.LastReadSeq, c.LastDeliveredSeq)
		})
	}

	return c, nil
}

func (s *ChatService) UpdateDeliveryCursor(conversationID, userID string, seq int64) (cursor.ReadCursor, error) {
	conv, err := s.conversations.GetByID(conversationID)
	if err != nil {
		return cursor.ReadCursor{}, err
	}
	if !conv.HasParticipant(userID) {
		return cursor.ReadCursor{}, ErrNotParticipant
	}

	c, err := s.cursors.Get(conversationID, userID)
	if err != nil {
		return cursor.ReadCursor{}, err
	}

	if !c.AdvanceDelivery(seq) {
		return c, nil
	}

	if err := s.cursors.Upsert(c); err != nil {
		return cursor.ReadCursor{}, err
	}

	if s.notifier != nil {
		s.notifyOtherMembers(conv, userID, func(memberID string) {
			_ = s.notifier.NotifyStatusUpdate(memberID, conversationID, c.LastReadSeq, c.LastDeliveredSeq)
		})
	}

	return c, nil
}

func (s *ChatService) GetCursor(conversationID, userID string) (cursor.ReadCursor, error) {
	return s.cursors.Get(conversationID, userID)
}

// notifyOtherMembers is a helper to notify all members of a conversation except the sender
func (s *ChatService) notifyOtherMembers(conv conversation.Conversation, excludeUserID string, fn func(memberID string)) {
	if s.notifier == nil {
		return
	}
	if conv.IsGroup() {
		for _, memberID := range conv.OtherMembers(excludeUserID) {
			fn(memberID)
		}
	} else {
		otherID := conv.OtherParticipant(excludeUserID)
		fn(otherID)
	}
}
