package database

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func Connect(databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return nil, err
	}

	return pool, nil

}

func Close(conn *pgxpool.Pool) (bool, error) {
	conn.Close()

	return true, nil
}

func RedisConnect(redisUrl string, port string) (*redis.Client, error) {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{
		Addr:       redisUrl + ":" + port,
		MaxRetries: 4,
	})
	pingResult := rdb.Ping(ctx)
	if pingResult.Err() != nil {
		slog.Error("Redis connection error:", "error", pingResult.Err())
		return nil, pingResult.Err()
	}
	return rdb, nil
}

func RedisClose(rdb *redis.Client) (bool, error) {
	err := rdb.Close()
	if err != nil {
		return false, err
	}
	return true, nil
}
