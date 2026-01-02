package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/elsyarif/boilerplate-gin/domain/aggregate"
	"github.com/elsyarif/boilerplate-gin/domain/event"
	"github.com/elsyarif/boilerplate-gin/domain/repository"
	"github.com/elsyarif/boilerplate-gin/domain/service"
	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/elsyarif/boilerplate-gin/pkg/logger"
)

type RegisterUserUseCase struct {
	cfg          *config.Config
	log          logger.Logger
	userRepo     repository.UserRepository
	authService  service.AuthService
	eventPublish service.EventPublisher
}

type RegisterUserRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterUserResponse struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func NewRegisterUserUseCase(cfg *config.Config, log logger.Logger, userRepo repository.UserRepository, authService service.AuthService, eventPublish service.EventPublisher) *RegisterUserUseCase {
	return &RegisterUserUseCase{cfg: cfg, log: log, userRepo: userRepo, authService: authService, eventPublish: eventPublish}
}

func (r *RegisterUserUseCase) Execute(ctx context.Context, req *RegisterUserRequest) (*RegisterUserResponse, error) {

	userAgg, err := aggregate.NewUserAggregate(req.Name, req.Username, req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	exist, err := r.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	if exist {
		return nil, errors.New("user already exists")
	}

	passwordHash := r.authService.HashPassword(req.Password)

	userAgg.User().Password = passwordHash

	// create user
	err = r.userRepo.Create(ctx, userAgg)
	if err != nil {
		return nil, err
	}

	// domain event publish
	userRegistered := event.NewUserRegistered(userAgg.User().ID, userAgg.User().Name, userAgg.User().Email)

	fmt.Println("userRegistered:", userRegistered)
	// publish
	err = r.eventPublish.Publish(ctx, r.cfg.RMQ.QueueName, userRegistered, userAgg.User().ID, &map[string]interface{}{"x-delay": 300})
	if err != nil {
		return nil, err
	}

	return &RegisterUserResponse{
		Name:     userAgg.User().Name,
		Username: userAgg.User().Username,
		Email:    userAgg.User().Email,
	}, nil
}
