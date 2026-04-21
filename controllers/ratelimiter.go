package controllers

import (
	"context"
	"strconv"
	"time"

	"ratelimiter/config"
	"ratelimiter/utils"

	"github.com/go-redis/redis/v8"
)

func IsAllowed(identifier string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), config.RedisOpTimeout)
	defer cancel()
	key := "rate:" + identifier
	now := time.Now().Unix()
	windowStart := now - int64(config.WindowSize.Seconds())

	var allowed bool
	err := utils.RetryRedisOperation(ctx, func() error {
		// Remove old entries
		config.Rdb.ZRemRangeByScore(ctx, key, "-inf", strconv.FormatInt(windowStart, 10))
		// Add current request
		config.Rdb.ZAdd(ctx, key, &redis.Z{Score: float64(now), Member: now})
		// Count in window
		count, err := config.Rdb.ZCount(ctx, key, strconv.FormatInt(windowStart, 10), "+inf").Result()
		if err != nil {
			return err
		}
		allowed = count <= config.MaxRequests
		if !allowed {
			// Remove the added entry if not allowed
			config.Rdb.ZRem(ctx, key, now)
		}
		return nil
	}, 3, time.Millisecond*100)

	return allowed, err
}
