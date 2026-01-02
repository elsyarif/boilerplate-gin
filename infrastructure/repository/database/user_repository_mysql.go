package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/elsyarif/boilerplate-gin/domain/aggregate"
	"github.com/elsyarif/boilerplate-gin/domain/repository"
	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/jmoiron/sqlx"
)

type userRepositoryMysql struct {
	cfg *config.Config
	db  *sql.DB
	dbx *sqlx.DB
}

func NewUserRepositoryMysql(cfg *config.Config, db *sql.DB) repository.UserRepository {
	return &userRepositoryMysql{
		cfg: cfg,
		db:  db,
		dbx: sqlx.NewDb(db, cfg.MySql.DriverName),
	}
}

func (u userRepositoryMysql) Create(ctx context.Context, user *aggregate.UserAggregate) error {
	fmt.Println("implement repository called")
	return nil
}

func (u userRepositoryMysql) FindByEmail(ctx context.Context, email string) (*aggregate.UserAggregate, error) {
	//TODO implement me
	panic("implement me")
}

func (u userRepositoryMysql) FindByID(ctx context.Context, id string) (*aggregate.UserAggregate, error) {
	//TODO implement me
	panic("implement me")
}

func (u userRepositoryMysql) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	fmt.Println("implement repository ExistsByEmail called")
	return false, nil
}
