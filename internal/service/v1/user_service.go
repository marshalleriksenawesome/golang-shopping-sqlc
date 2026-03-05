package v1service

import (
	"user-management-api/internal/repository"
)

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

func (us *userService) GetAllUsers(search string, page, limit int) error {

	return nil
}

func (us *userService) CreateUser() error {
	return nil
}

func (us *userService) GetUserByUUID(uuid string) error {

	return nil
}

func (us *userService) UpdateUser(uuid string) error {

	return nil
}

func (us *userService) DeleteUser(uuid string) error {

	return nil
}
