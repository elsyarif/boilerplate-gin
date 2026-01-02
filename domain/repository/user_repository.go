package repository

import (
	"context"

	"github.com/elsyarif/boilerplate-gin/domain/aggregate"
)

type UserRepository interface {
	Create(ctx context.Context, user *aggregate.UserAggregate) error
	FindByEmail(ctx context.Context, email string) (*aggregate.UserAggregate, error)
	FindByID(ctx context.Context, id string) (*aggregate.UserAggregate, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}
