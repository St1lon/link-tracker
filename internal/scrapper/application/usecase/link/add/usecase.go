package add

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/cache/linklist"
	appport "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/extensions"
)

type Usecase struct {
	linkRepo  LinkRepository
	subRepo   SubscriptionRepository
	chatRepo  ChatRepository
	tagRepo   SubscriptionTagRepository
	cacheRepo CacheRepository
	txs       appport.TransactionRunner
	logger    *slog.Logger
}

func NewUsecase(
	linkRepo LinkRepository,
	subRepo SubscriptionRepository,
	chatRepo ChatRepository,
	tagRepo SubscriptionTagRepository,
	cacheRepo CacheRepository,
	txs appport.TransactionRunner,
	logger *slog.Logger,
) *Usecase {
	return &Usecase{linkRepo: linkRepo, subRepo: subRepo, chatRepo: chatRepo, tagRepo: tagRepo, cacheRepo: cacheRepo, txs: txs, logger: logger}
}

func normalizeLabels(labels []string) []string {
	if len(labels) == 0 {
		return nil
	}
	result := make([]string, 0, len(labels))
	seen := make(map[string]struct{}, len(labels))
	for _, label := range labels {
		if label == "" {
			continue
		}
		if _, exists := seen[label]; exists {
			continue
		}
		seen[label] = struct{}{}
		result = append(result, label)
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func buildSubscription(url domain.URL, labels []string) *domain.Subscription {
	normalized := normalizeLabels(labels)
	sub := &domain.Subscription{}
	if url.IsGitHub() {
		sub.Filters = normalized
		return sub
	}
	sub.Tags = normalized
	return sub
}

func (u *Usecase) Execute(ctx context.Context, req *Request) (*domain.TrackedLink, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if !u.chatRepo.IsExists(ctx, req.ChatID) {
		return nil, pkgerror.ErrChatNotFound
	}
	url, err := domain.NewURL(req.RawURL)
	if err != nil {
		return nil, err
	}
	link := &domain.Link{URL: url}
	sub := buildSubscription(url, req.Labels)

	err = u.txs.Run(ctx, func(txCtx context.Context) error {
		linkID, runErr := u.linkRepo.UpsertURL(txCtx, url)
		if runErr != nil {
			return runErr
		}
		link.ID = linkID
		if _, runErr = u.subRepo.Insert(txCtx, req.ChatID, linkID); runErr != nil {
			return runErr
		}
		if sub != nil && (len(sub.Tags) > 0 || len(sub.Filters) > 0) {
			if runErr = u.tagRepo.BulkInsertForSubscription(txCtx, req.ChatID, linkID, sub.Tags, sub.Filters); runErr != nil {
				return runErr
			}
		}
		return nil
	})
	if err != nil {
		u.logger.Warn("add link failed", slog.Any("chat_id", req.ChatID), slog.String("url", req.RawURL), slog.String("err", err.Error()))
		return nil, err
	}
	linklist.Invalidate(ctx, u.cacheRepo, req.ChatID)
	var tags, filters []string
	if sub != nil {
		tags = extensions.CloneStrings(sub.Tags)
		filters = extensions.CloneStrings(sub.Filters)
	}
	u.logger.Info("link added", slog.Any("chat_id", req.ChatID), slog.String("url", req.RawURL))
	return &domain.TrackedLink{ID: link.ID, URL: link.URL, Tags: tags, Filters: filters}, nil
}
