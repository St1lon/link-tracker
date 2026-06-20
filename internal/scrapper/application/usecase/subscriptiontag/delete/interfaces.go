package delete

import (
	"context"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type ChatRepository interface {
	IsExists(ctx context.Context, chatID domain.ChatID) bool
}

type SubscriptionTagRepository interface {
	Delete(ctx context.Context, chatID domain.ChatID, url domain.URL, name, kind string) error
}

type CacheRepository interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}
