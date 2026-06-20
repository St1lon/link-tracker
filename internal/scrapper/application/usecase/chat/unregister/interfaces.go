package unregister

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type LinkRepository interface {
	GetByChatID(ctx context.Context, chatID domain.ChatID) ([]*domain.TrackedLink, error)
	GetIDByURL(ctx context.Context, url domain.URL) (int64, error)
	DeleteByID(ctx context.Context, id int64) error
}

type SubscriptionRepository interface {
	DeleteByChatAndLink(ctx context.Context, chatID domain.ChatID, linkID int64) (bool, error)
	CountByLinkID(ctx context.Context, linkID int64) (int64, error)
}

type ChatRepository interface {
	IsExists(ctx context.Context, chatID domain.ChatID) bool
	Unregister(ctx context.Context, chatID domain.ChatID) error
}
