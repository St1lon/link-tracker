package usecase

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func (uc *BotUseCase) handleStartDelTag(chatID int64) error {
	uc.states.set(chatID, &chatSession{State: StateDelTagWaitingURL})
	return uc.sender.Send(chatID, "Введите ссылку, у которой нужно удалить тег/фильтр:")
}

func (uc *BotUseCase) handleDelTagURL(chatID int64, text string) error {
	text = strings.TrimSpace(text)
	if !isValidTrackableURL(text) {
		return uc.sender.Send(chatID, "Ссылка некорректна. Поддерживаются только github.com и stackoverflow.com\nПопробуйте ещё раз:")
	}
	uc.states.set(chatID, &chatSession{State: StateDelTagWaitingTagName, PendingURL: text})
	return uc.sender.Send(chatID, "Введите имя тега/фильтра для удаления (можно несколько через запятую).")
}

func (uc *BotUseCase) handleDelTag(ctx context.Context, chatID int64, text string, session *chatSession) error {
	var names []string
	for _, raw := range strings.Split(text, ",") {
		if name := strings.TrimSpace(raw); name != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return uc.sender.Send(chatID, "Имя тега/фильтра не может быть пустым. Попробуйте ещё раз.")
	}

	kind := tagKindForURL(session.PendingURL)
	_, err := uc.scrapper.RemoveTags(ctx, chatID, session.PendingURL, names, kind)
	uc.states.reset(chatID)
	if err != nil {
		if errors.Is(err, pkgerror.ErrChatNotFound) {
			return uc.sender.Send(chatID, "Чат не зарегистрирован. Воспользуйтесь /start для регистрации.")
		}
		if errors.Is(err, pkgerror.ErrSubscriptionNotFound) {
			return uc.sender.Send(chatID, "Ссылка не найдена в отслеживаемых. Воспользуйтесь /track для добавления новой ссылки.")
		}
		if errors.Is(err, pkgerror.ErrSubscriptionTagNotFound) {
			return uc.sender.Send(chatID, "Тег/фильтр не найден для этой ссылки.")
		}
		uc.logger.Info("не удалось удалить теги у ссылки",
			slog.Int64("chat_id", chatID),
			slog.String("url", session.PendingURL),
			slog.String("error", err.Error()))
		return uc.sender.Send(chatID, "Не удалось удалить тег/фильтр. Попробуйте ещё раз.")
	}

	return uc.sender.Send(chatID, "Теги/фильтры удалены у ссылки:\n"+session.PendingURL)
}
