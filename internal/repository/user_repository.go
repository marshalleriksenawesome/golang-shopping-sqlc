package repository

import (
	"fmt"
)

type InMemoryUserRepository struct {
}

func NewInMemoryUserRepository() UserRepository {
	return &InMemoryUserRepository{}
}

func (ur *InMemoryUserRepository) FindAll() error {
	return nil
}

func (ur *InMemoryUserRepository) Create() error {
	return nil
}

func (ur *InMemoryUserRepository) FindByUUID(uuid string) bool {
	return false
}

func (ur *InMemoryUserRepository) Update(uuid string) error {

	return fmt.Errorf("user not found")
}

func (ur *InMemoryUserRepository) Delete(uuid string) error {

	return fmt.Errorf("user not found")
}

func (ur *InMemoryUserRepository) FindByEmail(email string) bool {

	return false
}
