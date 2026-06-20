package linklist

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type Deleter interface {
	Delete(ctx context.Context, key string) error
}

func Invalidate(ctx context.Context, cache Deleter, chatID domain.ChatID) {
	if cache == nil {
		return
	}
	key := Key(chatID)
	if err := cache.Delete(ctx, key); err != nil {
		slog.Warn("failed to invalidate links cache",
			slog.String("key", key),
			slog.String("error", err.Error()),
		)
	}
}
