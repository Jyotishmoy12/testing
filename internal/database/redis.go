package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type RedisClient struct {
	Client *redis.Client
}

func NewRedisClient() (*RedisClient, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})
	status := rdb.Ping(ctx)
	if status.Err() != nil {
		return nil, fmt.Errorf("redis connection failed: %v", status.Err())
	}
	return &RedisClient{Client: rdb}, nil
}

func (r *RedisClient) CheckRateLimit(ctx context.Context, userID string, limit int, window time.Duration) (bool, error) {
	key := fmt.Sprintf("rate_limit:%s", userID)
	count, err := r.Client.Incr(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("error incrementing rate limit counter: %v", err)
	}
	if count == 1 {
		err = r.Client.Expire(ctx, key, window).Err()
		if err != nil {
			return false, fmt.Errorf("error setting expiration for rate limit key: %v", err)
		}
	}
	if int(count) > limit {
		return false, nil
	}
	return true, nil
}
