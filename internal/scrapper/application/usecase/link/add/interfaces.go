package add

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type LinkRepository interface {
	UpsertURL(ctx context.Context, url domain.URL) (int64, error)
}

type SubscriptionRepository interface {
	Insert(ctx context.Context, chatID domain.ChatID, linkID int64) (int64, error)
}

type ChatRepository interface {
	IsExists(ctx context.Context, chatID domain.ChatID) bool
}

type SubscriptionTagRepository interface {
	BulkInsertForSubscription(ctx context.Context, chatID domain.ChatID, linkID int64, tags []string, filters []string) error
}

type CacheRepository interface {
	Delete(ctx context.Context, key string) error
}
