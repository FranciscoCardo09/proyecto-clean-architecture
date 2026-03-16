// Capa: client/repository/memory
//
// Implementación en memoria de UserRepository.
// Usa un map[string]User protegido por sync.RWMutex para ser seguro ante accesos
// concurrentes. Es la implementación de desarrollo y testing: no persiste datos
// entre reinicios del proceso. Para producción, se reemplaza por una implementación
// SQL sin modificar nada en domain/ ni en app/.
package memory

import (
	"sync"

	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
	domainerrors "gitea.quantex.com.ar/Quantex/QChatV2/domain/errors"
)

type InMemoryUserRepository struct {
	mu    sync.RWMutex
	users map[string]entities.User
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users: make(map[string]entities.User),
	}
}

func (r *InMemoryUserRepository) Save(user entities.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.ID] = user
	return nil
}

func (r *InMemoryUserRepository) FindAll() ([]entities.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]entities.User, 0, len(r.users))
	for _, u := range r.users {
		result = append(result, u)
	}
	return result, nil
}

func (r *InMemoryUserRepository) FindByID(id string) (entities.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[id]
	if !ok {
		return entities.User{}, domainerrors.ErrUserNotFound
	}
	return user, nil
}
