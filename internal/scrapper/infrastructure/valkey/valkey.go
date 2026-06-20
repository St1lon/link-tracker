package valkey

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/valkey-io/valkey-go"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
)

const (
	defaultValkeyTTL = 5 * time.Minute
)
type Repository struct {
	client valkey.Client
}

func NewRepository(client valkey.Client) *Repository {
	return &Repository{client: client}
}
func NewUniversalClient(cfg *db.Config) redis.UniversalClient {
	parts := strings.Split(cfg.ValkeyAddrs, ",")
	addrs := make([]string, 0, len(parts))
	for _, p := range parts {
		addr := strings.TrimSpace(p)
		if addr != "" {
			addrs = append(addrs, addr)
		}
	}
	if len(addrs) == 0 {
		addrs = []string{"127.0.0.1:6379"}
	}

	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress: addrs,
		Password:    cfg.ValkeyPassword,
	})
}

func (r *Repository) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	err := r.client.Set(ctx, key, value, ttl).Err()
	if err != nil {
		return err
	}
	r.localCache.Store(key, cacheItem{
		val: value,
		exp: time.Now().Add(ttl),
	})
	_ = r.client.Publish(ctx, "__valkey_csc_invalidate", key).Err()
	return nil
}

func (r *Repository) Get(ctx context.Context, key string) ([]byte, error) {
	if item, ok := r.localCache.Load(key); ok {
		cached, cacheOk := item.(cacheItem)
		if !cacheOk {
			r.localCache.Delete(key)
			goto fetch
		}
		if time.Now().Before(cached.exp) {
			return cached.val, nil
		}
		r.localCache.Delete(key)
	}
fetch:

	val, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (r *Repository) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	cmd := r.client.B().Set().Key(key).Value(string(value)).Ex(ttl).Build()
	err := r.client.Do(ctx, cmd).Error()
	return err
}

func (r *Repository) Get(ctx context.Context, key string) ([]byte, error) {
	cmd := r.client.B().Get().Key(key).Cache()
	res := r.client.DoCache(ctx, cmd, defaultValkeyTTL)
	if err := res.Error(); err != nil {
		if valkey.IsValkeyNil(err) {
			return nil, err
		}
		return nil, err
	}

	val, err := res.AsBytes()
	if err != nil {
		return nil, err
	}

	return val, nil
}

func (r *Repository) Delete(ctx context.Context, key string) error {
	cmd := r.client.B().Del().Key(key).Build()
	err := r.client.Do(ctx, cmd).Error()
	return err
}

func (r *Repository) startSubscriber() {
	r.pubsub = r.client.Subscribe(context.Background(), "__valkey_csc_invalidate")
	go func() {
		ch := r.pubsub.Channel()
		for msg := range ch {
			r.localCache.Delete(msg.Payload)
		}
	}()
}
