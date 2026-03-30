package repository_chat

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

func (r *MemoryChatRepository) Register(chatID domain.ChatId) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.chats[chatID]; exists {
		return pkgerror.ErrRegisterChatAlreadyExists
	}
	r.chats[chatID] = struct{}{}
	return nil
}
