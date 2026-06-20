package infrastructure

import (
	"context"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/observability"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type measuredLinkRepository struct {
	next    domain.LinkRepository
	metrics *observability.Metrics
}

func (r *measuredLinkRepository) UpsertURL(ctx context.Context, url domain.URL) (int64, error) {
	start := time.Now()
	id, err := r.next.UpsertURL(ctx, url)
	r.observe(start)
	return id, err
}

func (r *measuredLinkRepository) GetIDByURL(ctx context.Context, url domain.URL) (int64, error) {
	start := time.Now()
	id, err := r.next.GetIDByURL(ctx, url)
	r.observe(start)
	return id, err
}

func (r *measuredLinkRepository) DeleteByID(ctx context.Context, linkID int64) error {
	start := time.Now()
	err := r.next.DeleteByID(ctx, linkID)
	r.observe(start)
	return err
}

func (r *measuredLinkRepository) GetByChatID(ctx context.Context, chatID domain.ChatID) ([]*domain.TrackedLink, error) {
	start := time.Now()
	links, err := r.next.GetByChatID(ctx, chatID)
	r.observe(start)
	return links, err
}

func (r *measuredLinkRepository) GetByOptions(ctx context.Context, chatID domain.ChatID, tag string) ([]*domain.TrackedLink, error) {
	start := time.Now()
	links, err := r.next.GetByOptions(ctx, chatID, tag)
	r.observe(start)
	return links, err
}

func (r *measuredLinkRepository) GetAll(ctx context.Context) ([]*domain.Link, error) {
	start := time.Now()
	links, err := r.next.GetAll(ctx)
	r.observe(start)
	return links, err
}

func (r *measuredLinkRepository) GetAllPaginated(ctx context.Context, limit, offset int) ([]*domain.Link, error) {
	start := time.Now()
	links, err := r.next.GetAllPaginated(ctx, limit, offset)
	r.observe(start)
	return links, err
}

func (r *measuredLinkRepository) SaveLinkState(ctx context.Context, link *domain.Link) error {
	start := time.Now()
	err := r.next.SaveLinkState(ctx, link)
	r.observe(start)
	return err
}

func (r *measuredLinkRepository) GetSubscribers(ctx context.Context, url domain.URL) ([]domain.ChatID, error) {
	start := time.Now()
	ids, err := r.next.GetSubscribers(ctx, url)
	r.observe(start)
	return ids, err
}

func (r *measuredLinkRepository) GetSubscribersWithOptions(ctx context.Context, url domain.URL) ([]domain.SubscriberWithOptions, error) {
	start := time.Now()
	subs, err := r.next.GetSubscribersWithOptions(ctx, url)
	r.observe(start)
	return subs, err
}

func (r *measuredLinkRepository) GetCheckOptions(ctx context.Context, url domain.URL) (domain.CheckOptions, error) {
	start := time.Now()
	opts, err := r.next.GetCheckOptions(ctx, url)
	r.observe(start)
	return opts, err
}

func (r *measuredLinkRepository) observe(start time.Time) {
	r.metrics.ObserveRequestDuration(observability.ScopeDatabase, "links", start)
}

type measuredChatRepository struct {
	next    domain.ChatRepository
	metrics *observability.Metrics
}

func (r *measuredChatRepository) Register(ctx context.Context, chatID domain.ChatID) error {
	start := time.Now()
	err := r.next.Register(ctx, chatID)
	r.observe(start)
	return err
}

func (r *measuredChatRepository) Unregister(ctx context.Context, chatID domain.ChatID) error {
	start := time.Now()
	err := r.next.Unregister(ctx, chatID)
	r.observe(start)
	return err
}

func (r *measuredChatRepository) IsExists(ctx context.Context, chatID domain.ChatID) bool {
	start := time.Now()
	ok := r.next.IsExists(ctx, chatID)
	r.observe(start)
	return ok
}

func (r *measuredChatRepository) observe(start time.Time) {
	r.metrics.ObserveRequestDuration(observability.ScopeDatabase, "chats", start)
}

type measuredSubscriptionRepository struct {
	next    domain.SubscriptionRepository
	metrics *observability.Metrics
}

func (r *measuredSubscriptionRepository) Insert(ctx context.Context, chatID domain.ChatID, linkID int64) (int64, error) {
	start := time.Now()
	id, err := r.next.Insert(ctx, chatID, linkID)
	r.observe(start)
	return id, err
}

func (r *measuredSubscriptionRepository) DeleteByChatAndLink(ctx context.Context, chatID domain.ChatID, linkID int64) (bool, error) {
	start := time.Now()
	deleted, err := r.next.DeleteByChatAndLink(ctx, chatID, linkID)
	r.observe(start)
	return deleted, err
}

func (r *measuredSubscriptionRepository) CountByLinkID(ctx context.Context, linkID int64) (int64, error) {
	start := time.Now()
	count, err := r.next.CountByLinkID(ctx, linkID)
	r.observe(start)
	return count, err
}

func (r *measuredSubscriptionRepository) observe(start time.Time) {
	r.metrics.ObserveRequestDuration(observability.ScopeDatabase, "subscriptions", start)
}

type measuredSubscriptionTagRepository struct {
	next    domain.SubscriptionTagRepository
	metrics *observability.Metrics
}

func (r *measuredSubscriptionTagRepository) ListByChatAndURL(ctx context.Context, chatID domain.ChatID, url domain.URL) ([]domain.SubscriptionTag, error) {
	start := time.Now()
	tags, err := r.next.ListByChatAndURL(ctx, chatID, url)
	r.observe(start)
	return tags, err
}

func (r *measuredSubscriptionTagRepository) Create(ctx context.Context, chatID domain.ChatID, url domain.URL, name, kind string) error {
	start := time.Now()
	err := r.next.Create(ctx, chatID, url, name, kind)
	r.observe(start)
	return err
}

func (r *measuredSubscriptionTagRepository) Update(ctx context.Context, chatID domain.ChatID, url domain.URL, oldName, newName, kind string) error {
	start := time.Now()
	err := r.next.Update(ctx, chatID, url, oldName, newName, kind)
	r.observe(start)
	return err
}

func (r *measuredSubscriptionTagRepository) Delete(ctx context.Context, chatID domain.ChatID, url domain.URL, name, kind string) error {
	start := time.Now()
	err := r.next.Delete(ctx, chatID, url, name, kind)
	r.observe(start)
	return err
}

func (r *measuredSubscriptionTagRepository) BulkInsertForSubscription(ctx context.Context, chatID domain.ChatID, linkID int64, tags []string, filters []string) error {
	start := time.Now()
	err := r.next.BulkInsertForSubscription(ctx, chatID, linkID, tags, filters)
	r.observe(start)
	return err
}

func (r *measuredSubscriptionTagRepository) observe(start time.Time) {
	r.metrics.ObserveRequestDuration(observability.ScopeDatabase, "subscription_tags", start)
}

type measuredTransactionRunner struct {
	next    port.TransactionRunner
	metrics *observability.Metrics
}

func (r *measuredTransactionRunner) Run(ctx context.Context, fn func(ctx context.Context) error) error {
	start := time.Now()
	err := r.next.Run(ctx, fn)
	r.metrics.ObserveRequestDuration(observability.ScopeDatabase, "transaction", start)
	return err
}

type measuredOutboxRepository struct {
	next    port.OutboxRepository
	metrics *observability.Metrics
}

func (r *measuredOutboxRepository) Enqueue(ctx context.Context, event port.OutboxEvent) error {
	start := time.Now()
	err := r.next.Enqueue(ctx, event)
	r.observe(start)
	return err
}

func (r *measuredOutboxRepository) FetchPending(ctx context.Context, limit int) ([]port.OutboxEvent, error) {
	start := time.Now()
	events, err := r.next.FetchPending(ctx, limit)
	r.observe(start)
	return events, err
}

func (r *measuredOutboxRepository) MarkSent(ctx context.Context, id int64) error {
	start := time.Now()
	err := r.next.MarkSent(ctx, id)
	r.observe(start)
	return err
}

func (r *measuredOutboxRepository) MarkSentBatch(ctx context.Context, ids []int64) error {
	start := time.Now()
	err := r.next.MarkSentBatch(ctx, ids)
	r.observe(start)
	return err
}

func (r *measuredOutboxRepository) MarkRetryOrFail(ctx context.Context, id int64, retryDelay time.Duration, lastError string) error {
	start := time.Now()
	err := r.next.MarkRetryOrFail(ctx, id, retryDelay, lastError)
	r.observe(start)
	return err
}

func (r *measuredOutboxRepository) observe(start time.Time) {
	r.metrics.ObserveRequestDuration(observability.ScopeDatabase, "outbox", start)
}
