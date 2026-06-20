package domain

import "context"

type ChatID int64

type ChatRepository interface {
	Register(ctx context.Context, chatID ChatID) error
	Unregister(ctx context.Context, chatID ChatID) error
	IsExists(ctx context.Context, chatID ChatID) bool
}
