package domain

import "context"

type SubscriptionRepository interface {
	Insert(ctx context.Context, chatID ChatID, linkID int64) (subscriptionID int64, err error)
	DeleteByChatAndLink(ctx context.Context, chatID ChatID, linkID int64) (deleted bool, err error)
	CountByLinkID(ctx context.Context, linkID int64) (int64, error)
}
