package repositorychat

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func (r *MemoryChatRepository) Register(ctx context.Context, chatID domain.ChatID) error {
	defer r.withLock(ctx)()
	if _, exists := r.chats[chatID]; exists {
		return pkgerror.ErrRegisterChatAlreadyExists
	}
	r.chats[chatID] = struct{}{}
	return nil
}
