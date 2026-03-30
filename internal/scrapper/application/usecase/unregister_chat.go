package usecase

import (
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

func (uc *ScrapperUseCase) UnregisterChat(chatID domain.ChatId) error {
	if !uc.repChats.IsExists(chatID) {
		return pkgerror.New("UnregisterChat", "chat not found")
	}
	for _, tracked := range uc.repLinks.GetByChatID(chatID) {
		_ = uc.repLinks.Remove(chatID, &domain.Link{URL: tracked.URL})
	}
	if err := uc.repChats.Unregister(chatID); err != nil {
		uc.logger.Warn("unregister chat failed", slog.Any("chat_id", chatID), slog.String("err", err.Error()))
		return err
	}
	uc.logger.Info("chat unregistered", slog.Any("chat_id", chatID))
	return nil
}
