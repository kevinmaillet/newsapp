package services

import (
	"context"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient(addr, password string, db int) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
}

func RedisPing(ctx context.Context, client *redis.Client) error {
	return client.Ping(ctx).Err()
}
