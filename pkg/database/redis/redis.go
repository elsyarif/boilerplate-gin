package redis

import (
	"context"
	"fmt"

	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/redis/go-redis/v9"
)

type Redis struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Redis {
	return &Redis{
		cfg: cfg,
	}
}

func (r *Redis) Connect(ctx context.Context) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     r.cfg.Redis.Address,
		Password: r.cfg.Redis.Password,
		DB:       r.cfg.Redis.Db,
	})

	_, err := client.Ping(ctx).Result()
	if err != nil {
		fmt.Println("redis is not connected: ", err.Error())
	}

	return client
}
