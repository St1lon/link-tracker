package get

import (
	"context"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type LinkRepository interface {
	GetByChatID(ctx context.Context, chatID domain.ChatID) ([]*domain.TrackedLink, error)
}

type ChatRepository interface {
	IsExists(ctx context.Context, chatID domain.ChatID) bool
}

type CacheRepository interface {
	Get(ctx context.Context, chatID domain.ChatID) ([]*domain.TrackedLink, error)
	Set(ctx context.Context, chatID domain.ChatID, links []*domain.TrackedLink, ttl time.Duration) error
}
