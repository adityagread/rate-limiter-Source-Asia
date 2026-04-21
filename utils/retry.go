package utils

import (
	"context"
	"time"
)

func RetryRedisOperation(ctx context.Context, operation func() error, maxRetries int, backoff time.Duration) error {
	var err error
	for i := 0; i < maxRetries; i++ {
		err = operation()
		if err == nil {
			return nil
		}
		time.Sleep(backoff * time.Duration(i+1))
	}
	return err
}
