package domain

import "github.com/francisco/proyecto-clean-architecture/domain/message"

type MessageService struct {
	repo message.MessageRepository
}

func NewMessageService(repo message.MessageRepository) *MessageService {
	return &MessageService{repo: repo}
}

func (s *MessageService) SendMessage(author, text string) (message.Message, error) {
	msg, err := message.NewMessage(author, text)
	if err != nil {
		return message.Message{}, err
	}

	if err := s.repo.Save(msg); err != nil {
		return message.Message{}, err
	}

	return msg, nil
}

func (s *MessageService) ListMessages() ([]message.Message, error) {
	return s.repo.GetAll()
}

func (s *MessageService) DeleteMessage(id string) error {
	return s.repo.Delete(id)
}
