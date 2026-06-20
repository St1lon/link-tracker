package getbylabel

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type LinkRepository interface {
	GetByOptions(ctx context.Context, chatID domain.ChatID, label string) ([]*domain.TrackedLink, error)
}

type ChatRepository interface {
	IsExists(ctx context.Context, chatID domain.ChatID) bool
}
