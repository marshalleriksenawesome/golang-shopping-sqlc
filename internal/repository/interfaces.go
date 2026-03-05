package repository

type UserRepository interface {
	FindAll() error
	Create() error
	FindByUUID(uuid string) bool
	Update(uuid string) error
	Delete(uuid string) error
	FindByEmail(email string) bool
}
