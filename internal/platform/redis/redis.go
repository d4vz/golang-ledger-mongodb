package redis

import (
	"context"
	"log"

	"github.com/d4vz/golang-ledger-mongodb/internal/config"
	"github.com/redis/go-redis/v9"
)

type Redis struct {
	Client *redis.Client
}

func NewRedis(config *config.Config) *Redis {
	client := redis.NewClient(&redis.Options{
		Addr: config.RedisURI,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		log.Fatal(err)
	}

	return &Redis{Client: client}
}
