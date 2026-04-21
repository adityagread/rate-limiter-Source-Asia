package controllers

import (
	"context"
	"log"
	"strconv"

	"ratelimiter/config"
)

func GetStats() (map[string]int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), config.RedisOpTimeout)
	defer cancel()
	keys, err := config.Rdb.Keys(ctx, "total:*").Result()
	if err != nil {
		log.Printf("Failed to get keys for stats: %v", err)
		return nil, err
	}

	stats := make(map[string]int64)
	for _, key := range keys {
		userID := key[6:]
		val, err := config.Rdb.Get(ctx, key).Result()
		if err != nil {
			log.Printf("Failed to get value for key %s: %v", key, err)
			continue
		}
		count, _ := strconv.ParseInt(val, 10, 64)
		stats[userID] = count
	}
	log.Printf("Retrieved stats for %d users", len(stats))
	return stats, nil
}

func IncrementTotal(userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), config.RedisOpTimeout)
	defer cancel()
	key := "total:" + userID
	err := config.Rdb.Incr(ctx, key).Err()
	if err != nil {
		log.Printf("Failed to increment total for user %s: %v", userID, err)
	}
	return err
}
