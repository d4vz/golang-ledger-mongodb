package transactions

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type (
	TransactionsLock interface {
		Lock(ctx context.Context, key string, ttl time.Duration) (error, bool)
		Unlock(ctx context.Context, key string) error
	}

	RedisClient interface {
		Get(ctx context.Context, key string) *redis.StringCmd
		SetNX(ctx context.Context, key string, value any, expiration time.Duration) *redis.BoolCmd
		Del(ctx context.Context, keys ...string) *redis.IntCmd
	}
)

type transactionsLock struct {
	redisClient RedisClient
}

func NewTransactionsLock(redisClient RedisClient) TransactionsLock {
	return &transactionsLock{redisClient: redisClient}
}

func (l *transactionsLock) Lock(ctx context.Context, key string, ttl time.Duration) (error, bool) {
	result := l.redisClient.Get(ctx, key)

	if result.Err() == nil {
		return nil, true
	}

	if result.Err() != redis.Nil {
		return result.Err(), false
	}

	setResult := l.redisClient.SetNX(ctx, key, "locked", ttl)

	if setResult.Err() != nil {
		return setResult.Err(), false
	}

	return nil, setResult.Val()
}

func (l *transactionsLock) Unlock(ctx context.Context, key string) error {
	result := l.redisClient.Del(ctx, key)
	return result.Err()
}
