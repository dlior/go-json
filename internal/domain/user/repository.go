package user

import (
	"database/sql"
	"fmt"
)

type Repository interface {
	GetAllUsers() ([]User, error)
	GetUserById(id uint) (User, error)
}

type UserRepository struct {
	store *sql.DB
}

func NewUserRepository(store *sql.DB) Repository {
	return &UserRepository{store: store}
}

func (r *UserRepository) GetAllUsers() ([]User, error) {
	return Users, nil
}

func (r *UserRepository) GetUserById(id uint) (User, error) {
	for _, user := range Users {
		if user.Id == id {
			return user, nil
		}
	}
	return User{}, fmt.Errorf("user with id %d not found", id)
}
