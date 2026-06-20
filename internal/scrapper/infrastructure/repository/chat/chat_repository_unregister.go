package repositorychat

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func (r *MemoryChatRepository) Unregister(ctx context.Context, chatID domain.ChatID) error {
	r.withLock(ctx)()
	if _, exists := r.chats[chatID]; !exists {
		return pkgerror.ErrUnregisterChatDoesntExist
	}
	delete(r.chats, chatID)
	return nil
}
