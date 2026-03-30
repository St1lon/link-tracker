package repository_chat

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

func (r *MemoryChatRepository) IsExists(chatID domain.ChatId) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, exists := r.chats[chatID]; exists {
		return true
	}
	return false
}
