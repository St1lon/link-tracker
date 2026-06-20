package idempotency

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const defaultTTL = 24 * time.Hour

var errEmptyKey = errors.New("idempotency key is empty")

type RedisStore struct {
	client redis.UniversalClient
}

func parseRedisAddrs(addr string) []string {
	parts := strings.Split(addr, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return []string{"127.0.0.1:6379"}
	}
	return out
}

func NewRedisStore(addr, password string, db int) *RedisStore {
	if db < 0 {
		db = 0
	}

	client := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs:    parseRedisAddrs(addr),
		Password: password,
		DB:       db,
	})

	return &RedisStore{client: client}
}

func (r *RedisStore) Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if strings.TrimSpace(key) == "" {
		return false, errEmptyKey
	}
	if ttl <= 0 {
		ttl = defaultTTL
	}

	ok, err := r.client.SetNX(ctx, key, "1", ttl).Result()
	return ok, err
}

func (r *RedisStore) Release(ctx context.Context, key string) error {
	if strings.TrimSpace(key) == "" {
		return nil
	}
	return r.client.Del(ctx, key).Err()
}

func (r *RedisStore) Close() error {
	return r.client.Close()
}
