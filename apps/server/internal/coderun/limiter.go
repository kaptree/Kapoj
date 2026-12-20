package coderun

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisLimiter enforces a per-user cooldown between online runs. It is
// separate from the submission cooldown key so running code never consumes or
// blocks the formal submission quota.
type RedisLimiter struct {
	rdb      *redis.Client
	cooldown time.Duration
}

func NewRedisLimiter(rdb *redis.Client, cooldown time.Duration) *RedisLimiter {
	return &RedisLimiter{rdb: rdb, cooldown: cooldown}
}

func (l *RedisLimiter) Allow(ctx context.Context, userID int64) (bool, error) {
	cooldown := l.cooldown
	if cooldown < time.Second {
		cooldown = time.Second
	}
	ok, err := l.rdb.SetNX(ctx, fmt.Sprintf("kapoj:code_run:cool:%d", userID), "1", cooldown).Result()
	if err != nil {
		return false, err
	}
	return ok, nil
}
