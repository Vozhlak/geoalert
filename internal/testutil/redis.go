package testutil

import (
	"context"
	"sync"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

var (
	testRedis *redis.Client
	redisOnce sync.Once
	redisAddr = "localhost:6380"
)

// TestRedis возвращает общий экземпляр тестовой БД Redis
func TestRedis(t *testing.T) *redis.Client {
	redisOnce.Do(func() {
		testRedis = redis.NewClient(&redis.Options{Addr: redisAddr})
		require.NoError(t, testRedis.Ping(context.Background()).Err())
	})
	return testRedis
}

// ResetRedis очищает данные в тестовой БД Redis
func ResetRedis(t *testing.T) {
	rdb := TestRedis(t)
	require.NoError(t, rdb.FlushAll(context.Background()).Err())
}
