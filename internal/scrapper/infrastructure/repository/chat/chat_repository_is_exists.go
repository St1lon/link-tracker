package repositorychat

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

func (r *MemoryChatRepository) IsExists(ctx context.Context, chatID domain.ChatID) bool {
	defer r.withRLock(ctx)()
	if _, exists := r.chats[chatID]; exists {
		return true
	}
	return false
}
