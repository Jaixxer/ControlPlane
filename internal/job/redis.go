package job

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

func RedisInsert(rdb *redis.Client, key string, T any) (bool, error) {
	result := rdb.Set(context.Background(), key, T, time.Minute*5)
	if result.Err() != nil {
		return false, result.Err()
	}
	return true, nil
}
