package usecase

import (
	"errors"
	"fmt"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
	"log/slog"
)

func (uc *BotUseCase) handleCancel(chatID int64) error {
	session := uc.states.get(chatID)
	if session.State == StateTrackWaitingTags {
		uc.states.reset(chatID)
		_, err := uc.scrapper.AddLink(chatID, session.PendingURL, nil)
		if err != nil {
			if errors.Is(err, pkgerror.ErrAddLinkAlreadyExists) {
				return uc.sender.Send(chatID, "ℹСсылка уже отслеживается.")
			}
			if errors.Is(err, pkgerror.ErrInvalidURL) {
				return uc.sender.Send(chatID, "Ссылка некорректна. Поддерживаются только github.com и stackoverflow.com")
			}
			uc.logger.Error("ошибка добавления ссылки без тегов",
				slog.Int64("chat_id", chatID),
				slog.String("url", session.PendingURL),
				slog.String("error", err.Error()))
			return uc.sender.Send(chatID, "Не удалось добавить ссылку. Попробуйте позже.")
		}
		return uc.sender.Send(chatID, fmt.Sprintf("Ссылка добавлена без тегов:\n%s", session.PendingURL))
	}

	uc.states.reset(chatID)
	if session.State == StateIdle {
		return uc.sender.Send(chatID, "Нет активного действия для отмены.")
	}
	return uc.sender.Send(chatID, "Действие отменено.")
}
