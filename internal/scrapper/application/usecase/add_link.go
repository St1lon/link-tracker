package usecase

import (
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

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

func buildLinkForSubscription(url domain.URL) *domain.Link {
	return &domain.Link{URL: url}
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

func (uc *ScrapperUseCase) AddLink(chatID domain.ChatId, rawURL string, labels []string) (*domain.TrackedLink, error) {
	if !uc.repChats.IsExists(chatID) {
		return nil, pkgerror.ErrChatNotFound
	}
	url, err := domain.NewURL(rawURL)
	if err != nil {
		return nil, err
	}
	link := buildLinkForSubscription(url)
	sub := buildSubscription(url, labels)
	if err := uc.repLinks.Add(chatID, link, sub); err != nil {
		uc.logger.Warn("add link failed", slog.Any("chat_id", chatID), slog.String("url", rawURL), slog.String("err", err.Error()))
		return nil, err
	}
	uc.logger.Info("link added", slog.Any("chat_id", chatID), slog.String("url", rawURL))
	return &domain.TrackedLink{
		ID:      link.ID,
		URL:     link.URL,
		Tags:    sub.Tags,
		Filters: sub.Filters,
	}, nil
}
