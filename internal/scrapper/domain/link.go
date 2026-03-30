package domain

import (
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

type LinkRepository interface {
	Add(chatID ChatId, link *Link, sub *Subscription) error
	Remove(chatID ChatId, link *Link) error
	GetByChatID(chatID ChatId) []*TrackedLink
	GetByOptions(chatID ChatId, tag string) []*TrackedLink
	GetAll() []*Link
	GetSubscribers(url URL) []ChatId
	GetCheckOptions(url URL) CheckOptions
}
