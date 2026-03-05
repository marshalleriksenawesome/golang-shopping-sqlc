package v1service

type UserService interface {
	GetAllUsers(search string, page, limit int) error
	CreateUser() error
	GetUserByUUID(uuid string) error
	UpdateUser(uuid string) error
	DeleteUser(uuid string) error
}
