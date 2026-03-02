package disk

import (
	"encoding/json"
	"errors"
	"os"
	"sync"

	"github.com/francisco/proyecto-clean-architecture/domain/message"
)

var _ message.MessageRepository = (*DiskRepository)(nil)

type DiskRepository struct {
	mu       sync.Mutex
	filePath string
}

func NewDiskRepository(filePath string) *DiskRepository {
	return &DiskRepository{filePath: filePath}
}

func (r *DiskRepository) Save(msg message.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	msgs, err := r.load()
	if err != nil {
		return err
	}
	msgs = append(msgs, msg)
	return r.save(msgs)
}

func (r *DiskRepository) GetAll() ([]message.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.load()
}

func (r *DiskRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	msgs, err := r.load()
	if err != nil {
		return err
	}
	for i, m := range msgs {
		if m.ID == id {
			msgs = append(msgs[:i], msgs[i+1:]...)
			return r.save(msgs)
		}
	}
	return message.ErrMessageNotFound
}

func (r *DiskRepository) load() ([]message.Message, error) {
	data, err := os.ReadFile(r.filePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var msgs []message.Message
	if err := json.Unmarshal(data, &msgs); err != nil {
		return nil, err
	}
	return msgs, nil
}

func (r *DiskRepository) save(msgs []message.Message) error {
	data, err := json.Marshal(msgs)
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}
