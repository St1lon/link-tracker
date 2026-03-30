package usecase

import (
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

func (uc *ScrapperUseCase) RegisterChat(chatID domain.ChatId) error {
	if err := uc.repChats.Register(chatID); err != nil {
		uc.logger.Warn("register chat failed", slog.Any("chat_id", chatID), slog.String("err", err.Error()))
		return err
	}
	uc.logger.Info("chat registered", slog.Any("chat_id", chatID))
	return nil
}
