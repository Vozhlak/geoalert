package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// RedisClientInterface описывает используемые методы Redis
type ClientRedisInterface interface {
	RPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd
	Del(ctx context.Context, keys ...string) *redis.IntCmd
}
