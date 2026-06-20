package domain

import (
	"context"
	"time"
)

type Link struct {
	ID          int64
	URL         URL
	LastChecked time.Time
	LastUpdated time.Time
}

type TrackedLink struct {
	ID          int64
	URL         URL
	Tags        []string
	Filters     []string
	LastChecked time.Time
	LastUpdated time.Time
}

type CheckOptions struct {
	Tags    []string
	Filters []string
}

type SubscriberWithOptions struct {
	ChatID  ChatID
	Options CheckOptions
}

type LinkRepository interface {
	UpsertURL(ctx context.Context, url URL) (linkID int64, err error)
	GetIDByURL(ctx context.Context, url URL) (linkID int64, err error)
	DeleteByID(ctx context.Context, linkID int64) error
	GetByChatID(ctx context.Context, chatID ChatID) ([]*TrackedLink, error)
	GetByOptions(ctx context.Context, chatID ChatID, tag string) ([]*TrackedLink, error)
	GetAll(ctx context.Context) ([]*Link, error)
	GetAllPaginated(ctx context.Context, limit, offset int) ([]*Link, error)
	SaveLinkState(ctx context.Context, link *Link) error
	GetSubscribers(ctx context.Context, url URL) ([]ChatID, error)
	GetSubscribersWithOptions(ctx context.Context, url URL) ([]SubscriberWithOptions, error)
	GetCheckOptions(ctx context.Context, url URL) (CheckOptions, error)
}
