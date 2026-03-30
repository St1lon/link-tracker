package usecase

import (
	"log/slog"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type ScrapperUseCase struct {
	repLinks  domain.LinkRepository
	repChats  domain.ChatRepository
	botClient appclient.BotNotifier
	logger    *slog.Logger
}

func NewScrapperUseCase(
	repLinks domain.LinkRepository,
	repChats domain.ChatRepository,
	botClient appclient.BotNotifier,
	logger *slog.Logger,
) *ScrapperUseCase {
	return &ScrapperUseCase{
		repLinks:  repLinks,
		repChats:  repChats,
		botClient: botClient,
		logger:    logger,
	}
}
