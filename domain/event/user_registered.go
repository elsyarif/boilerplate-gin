package event

import "time"

type UserRegistered struct {
	UserID   string
	Name     string
	Email    string
	Occurred time.Time
}

func NewUserRegistered(id string, name string, email string) *UserRegistered {
	return &UserRegistered{
		UserID:   id,
		Name:     name,
		Email:    email,
		Occurred: time.Now(),
	}
}
