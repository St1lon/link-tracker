package repository_chat

import (
	"sync"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type MemoryChatRepository struct {
	chats map[domain.ChatId]struct{}
	mu    sync.RWMutex
}

func NewMemoryChatRepository() *MemoryChatRepository {
	return &MemoryChatRepository{
		chats: make(map[domain.ChatId]struct{}),
	}
}
