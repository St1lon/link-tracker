package listing

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type ChatRepository interface {
	IsExists(ctx context.Context, chatID domain.ChatID) bool
}

type SubscriptionTagRepository interface {
	ListByChatAndURL(ctx context.Context, chatID domain.ChatID, url domain.URL) ([]domain.SubscriptionTag, error)
}
