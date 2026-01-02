package entity

import (
	"errors"

	"github.com/google/uuid"
)

type User struct {
	ID       string
	Name     string
	Username string
	Email    string
	Password string
}

func NewUser(name, username, email string) *User {
	uid, _ := uuid.NewV7()

	return &User{
		ID:       uid.String(),
		Name:     name,
		Username: username,
		Email:    email,
	}
}

func (u *User) Validate() error {
	if u.Name == "" {
		return errors.New("name is required")
	}

	if u.Username == "" {
		return errors.New("username is required")
	}

	if u.Email == "" {
		return errors.New("email is required")
	}

	return nil
}
