package port

import (
	"context"
	"time"
)

type OutboxEvent struct {
	ID          int64
	Topic       string
	MessageKey  string
	Payload     []byte
	Attempts    int
	MaxAttempts int
}

type OutboxRepository interface {
	Enqueue(ctx context.Context, event OutboxEvent) error
	FetchPending(ctx context.Context, limit int) ([]OutboxEvent, error)
	MarkSent(ctx context.Context, id int64) error
	MarkSentBatch(ctx context.Context, ids []int64) error
	MarkRetryOrFail(ctx context.Context, id int64, retryDelay time.Duration, lastError string) error
}
