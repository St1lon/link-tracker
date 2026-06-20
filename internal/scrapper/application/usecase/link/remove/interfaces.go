package remove

import (
	"context"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type LinkRepository interface {
	GetIDByURL(ctx context.Context, url domain.URL) (int64, error)
	DeleteByID(ctx context.Context, id int64) error
}

type SubscriptionRepository interface {
	DeleteByChatAndLink(ctx context.Context, chatID domain.ChatID, linkID int64) (bool, error)
	CountByLinkID(ctx context.Context, linkID int64) (int64, error)
}

type ChatRepository interface {
	IsExists(ctx context.Context, chatID domain.ChatID) bool
}

type CacheRepository interface {
	Delete(ctx context.Context, key string) error
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}
