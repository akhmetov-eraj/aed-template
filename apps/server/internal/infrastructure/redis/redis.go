package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
)

func New(addr, password string, db int) (*redis.Client, func(context.Context) error, error) {
	rdb := redis.NewClient(&redis.Options{Addr: addr, Password: password, DB: db})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, nil, err
	}
	closeFn := func(ctx context.Context) error {
		return rdb.Close()
	}
	return rdb, closeFn, nil
}
