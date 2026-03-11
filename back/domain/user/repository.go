package user

type UserRepository interface {
	Save(user User) error
	GetAll() ([]User, error)
	GetByID(id string) (User, error)
}
