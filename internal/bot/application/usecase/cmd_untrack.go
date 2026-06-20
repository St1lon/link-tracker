package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
)

func (uc *BotUseCase) startUntrack(chatID int64) error {
	uc.states.set(chatID, &chatSession{State: StateUntrackWaitingURL})
	return uc.sender.Send(chatID, "Введите ссылку, которую нужно удалить из отслеживания:")
}

func (uc *BotUseCase) handleUntrackURL(ctx context.Context, chatID int64, text string) error {
	text = strings.TrimSpace(text)
	_, err := uc.scrapper.RemoveLink(ctx, chatID, text)
	uc.states.reset(chatID)
	if err != nil {
		uc.logger.Error("ошибка удаления ссылки",
			slog.Int64("chat_id", chatID),
			slog.String("url", text),
			slog.String("error", err.Error()))
		return uc.sender.Send(chatID, "Не удалось удалить ссылку. Убедитесь, что ссылка добавлена и попробуйте ещё раз.")
	}
	return uc.sender.Send(chatID, fmt.Sprintf("Ссылка удалена из отслеживания:\n%s", text))
}
