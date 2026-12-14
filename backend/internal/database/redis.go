package database

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var Rdb *redis.Client

func ConnectRedis(redisHost, redisPort, redisPassword string) {
	cleanHost := strings.TrimSpace(redisHost)
	cleanHost = strings.TrimPrefix(cleanHost, "REDIS_HOST=")
	cleanHost = strings.TrimPrefix(cleanHost, "https://")
	cleanHost = strings.TrimPrefix(cleanHost, "http://")
	cleanHost = strings.TrimPrefix(cleanHost, "rediss://")
	cleanHost = strings.TrimPrefix(cleanHost, "redis://")
	if strings.Contains(cleanHost, ":") {
		cleanHost = strings.Split(cleanHost, ":")[0]
	}

	cleanPort := strings.TrimSpace(redisPort)
	if cleanPort == "" {
		cleanPort = "6379"
	}

	dsn := fmt.Sprintf("%s:%s", cleanHost, cleanPort)

	opts := &redis.Options{
		Addr:     dsn,
		Password: strings.TrimSpace(redisPassword),
		DB:       0,
	}

	if strings.Contains(cleanHost, "upstash.io") || opts.Password != "" {
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	Rdb = redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := Rdb.Ping(ctx).Result(); err != nil {
		log.Fatalf("[FATAL] Failed to connect to Redis (%s): %v", dsn, err)
	}

	fmt.Println("[Redis] Connected successfully")
}

func SetCache(ctx context.Context, key string, value string, duration time.Duration) error {
	if Rdb == nil {
		return nil
	}
	return Rdb.Set(ctx, key, value, duration).Err()
}

func SetCacheJSON[T any](ctx context.Context, key string, data T, duration time.Duration) error {
	if Rdb == nil {
		return nil
	}
	bytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal cache JSON: %w", err)
	}
	return Rdb.Set(ctx, key, string(bytes), duration).Err()
}

func GetCacheJSON[T any](ctx context.Context, key string, target *T) error {
	if Rdb == nil {
		return redis.Nil
	}
	val, err := Rdb.Get(ctx, key).Result()
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(val), target)
}

func GetCache(ctx context.Context, key string) (string, error) {
	if Rdb == nil {
		return "", redis.Nil
	}
	return Rdb.Get(ctx, key).Result()
}

func DeleteCache(ctx context.Context, keys ...string) error {
	if Rdb == nil || len(keys) == 0 {
		return nil
	}
	return Rdb.Del(ctx, keys...).Err()
}

// ClearCacheByPattern scans and deletes matching keys in 500-key batches to avoid blocking the Redis event loop.
func ClearCacheByPattern(ctx context.Context, pattern string) error {
	if Rdb == nil {
		return nil
	}
	const batchSize = 500
	var keys []string

	iter := Rdb.Scan(ctx, 0, pattern, 0).Iterator()

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())

		if len(keys) >= batchSize {
			if err := Rdb.Del(ctx, keys...).Err(); err != nil {
				return err
			}
			keys = keys[:0]
		}
	}

	if err := iter.Err(); err != nil {
		return err
	}

	if len(keys) > 0 {
		if err := Rdb.Del(ctx, keys...).Err(); err != nil {
			return err
		}
	}

	return nil
}
