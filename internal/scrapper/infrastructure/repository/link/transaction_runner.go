package repositorylink

import (
	"context"

	appport "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	pkgutils "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/extensions"
)

type MemoryTransactionRunner struct {
	Repo *MemoryLinkRepository
}

func NewMemoryTransactionRunner(repo *MemoryLinkRepository) appport.TransactionRunner {
	return &MemoryTransactionRunner{Repo: repo}
}

func (m *MemoryTransactionRunner) Run(ctx context.Context, fn func(ctx context.Context) error) error {
	m.Repo.mu.Lock()
	defer m.Repo.mu.Unlock()
	return fn(pkgutils.CtxWithMemoryTx(ctx))
}
