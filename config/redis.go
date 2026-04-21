package config

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/joho/godotenv"
)

var Rdb *redis.Client

const (
	WindowSize     = time.Minute
	MaxRequests    = 5
	MaxPayload     = 1024 // 1KB
	RedisOpTimeout = 5 * time.Second
)

func InitRedis() {
	godotenv.Load()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	Rdb = redis.NewClient(&redis.Options{
		Addr: addr,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), RedisOpTimeout)
	defer cancel()
	_, err := Rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis at %s: %v", addr, err)
	}

	log.Printf("Redis client initialized and connected to %s", addr)
}
