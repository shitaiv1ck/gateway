package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Blacklist interface {
	TokenIsBlacklisted(ctx context.Context, jti string) (bool, error)
}

type Redis struct {
	*redis.Client

	timeout time.Duration
}

func NewRedis(ctx context.Context, config Config) (*Redis, error) {

	rdb := redis.NewClient(&redis.Options{
		Addr:     config.Addr,
		Password: config.Password,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Redis{
		Client:  rdb,
		timeout: config.Timeout,
	}, nil
}

func (r *Redis) TokenIsBlacklisted(ctx context.Context, jti string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	key := fmt.Sprintf("blacklist:%s", jti)

	exists, err := r.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}

	return exists == 1, nil
}
