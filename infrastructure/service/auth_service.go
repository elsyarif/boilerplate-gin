package service

import (
	"context"

	"github.com/elsyarif/boilerplate-gin/domain/entity"
	"github.com/elsyarif/boilerplate-gin/domain/repository"
	"github.com/elsyarif/boilerplate-gin/domain/service"
)

type authService struct {
	userRepo     repository.UserRepository
	passwordHash service.PasswordHash
}

func NewAuthService(userRepo repository.UserRepository, passwordHash service.PasswordHash) service.AuthService {
	return &authService{
		userRepo:     userRepo,
		passwordHash: passwordHash,
	}
}

func (a *authService) Register(ctx context.Context, name, email, username, password string) (*entity.User, error) {
	//TODO implement me
	panic("implement me")
}

func (a *authService) Login(ctx context.Context, email, password string) (*entity.User, string, error) {
	//TODO implement me
	panic("implement me")
}

func (a *authService) ValidatePassword(password, hash string) bool {
	return a.passwordHash.Compare(password, hash)
}

func (a *authService) HashPassword(password string) string {
	return a.passwordHash.Hash(password)
}
