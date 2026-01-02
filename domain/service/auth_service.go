package service

import (
	"context"

	"github.com/elsyarif/boilerplate-gin/domain/entity"
)

type AuthService interface {
	Register(ctx context.Context, name, email, username, password string) (*entity.User, error)
	Login(ctx context.Context, email, password string) (*entity.User, string, error)
	ValidatePassword(password, hash string) bool
	HashPassword(password string) string
}
