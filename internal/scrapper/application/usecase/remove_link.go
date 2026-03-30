package usecase

import (
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

func (uc *ScrapperUseCase) RemoveLink(chatID domain.ChatId, rawURL string) (*domain.TrackedLink, error) {
	if !uc.repChats.IsExists(chatID) {
		return nil, pkgerror.ErrChatNotFound
	}
	url, err := domain.NewURL(rawURL)
	if err != nil {
		return nil, err
	}
	link := &domain.Link{URL: url}
	if err := uc.repLinks.Remove(chatID, link); err != nil {
		uc.logger.Warn("remove link failed", slog.Any("chat_id", chatID), slog.String("url", rawURL), slog.String("err", err.Error()))
		return nil, err
	}
	uc.logger.Info("link removed", slog.Any("chat_id", chatID), slog.String("url", rawURL))
	return &domain.TrackedLink{ID: link.ID, URL: link.URL}, nil
}
