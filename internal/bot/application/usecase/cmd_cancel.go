package usecase

import (
	"context"
	"errors"
	"log/slog"

	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func (uc *BotUseCase) handleCancel(ctx context.Context, chatID int64) error {
	session := uc.states.get(chatID)
	if session.State != StateTrackWaitingTags {
		uc.states.reset(chatID)
		if session.State == StateIdle {
			return uc.sender.Send(chatID, "Нет активного действия для отмены.")
		}
		return uc.sender.Send(chatID, "Действие отменено.")
	}

	uc.states.reset(chatID)
	_, err := uc.scrapper.AddLink(ctx, chatID, session.PendingURL, nil)
	if err == nil {
		return uc.sender.Send(chatID, "Ссылка добавлена без тегов:\n"+session.PendingURL)
	}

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
