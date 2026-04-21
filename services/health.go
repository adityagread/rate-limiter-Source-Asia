package services

import (
	"context"

	"ratelimiter/config"
)

func CheckHealth() error {
	ctx, cancel := context.WithTimeout(context.Background(), config.RedisOpTimeout)
	defer cancel()
	_, err := config.Rdb.Ping(ctx).Result()
	return err
}
