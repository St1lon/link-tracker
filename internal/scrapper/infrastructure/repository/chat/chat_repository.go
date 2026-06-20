package repositorychat

import (
	"context"
	"sync"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgutils "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/extensions"
)

var _ domain.ChatRepository = (*MemoryChatRepository)(nil)

type MemoryChatRepository struct {
	chats map[domain.ChatID]struct{}
	mu    sync.RWMutex
}

func NewMemoryChatRepository() *MemoryChatRepository {
	return &MemoryChatRepository{
		chats: make(map[domain.ChatID]struct{}),
	}
}

func (r *MemoryChatRepository) withRLock(ctx context.Context) func() {
	if pkgutils.InMemoryTx(ctx) {
		return func() {}
	}
	r.mu.RLock()
	return func() { r.mu.RUnlock() }
}

func (r *MemoryChatRepository) withLock(ctx context.Context) func() {
	if pkgutils.InMemoryTx(ctx) {
		return func() {}
	}
	r.mu.Lock()
	return func() { r.mu.Unlock() }
}
