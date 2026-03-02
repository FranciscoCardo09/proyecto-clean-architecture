package message

type MessageRepository interface {
	Save(msg Message) error
	GetAll() ([]Message, error)
	Delete(id string) error
}
