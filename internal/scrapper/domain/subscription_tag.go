package domain

import "context"

type SubscriptionTag struct {
	ID   int64
	Name string
	Kind string
}

type SubscriptionTagRepository interface {
	ListByChatAndURL(ctx context.Context, chatID ChatID, url URL) ([]SubscriptionTag, error)
	Create(ctx context.Context, chatID ChatID, url URL, name, kind string) error
	Update(ctx context.Context, chatID ChatID, url URL, oldName, newName, kind string) error
	Delete(ctx context.Context, chatID ChatID, url URL, name, kind string) error
	BulkInsertForSubscription(ctx context.Context, chatID ChatID, linkID int64, tags []string, filters []string) error
}
