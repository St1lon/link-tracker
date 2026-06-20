package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
)

func (uc *BotUseCase) HandleList(ctx context.Context, chatID int64, tag string) error {
	return uc.handleList(ctx, chatID, strings.TrimSpace(tag))
}

func (uc *BotUseCase) handleList(ctx context.Context, chatID int64, tag string) error {
	links, err := uc.scrapper.GetLinks(ctx, chatID)
	if err != nil {
		uc.logger.Error("ошибка получения списка ссылок",
			slog.Int64("chat_id", chatID),
			slog.String("error", err.Error()))
		return uc.sender.Send(chatID, "Не удалось получить список ссылок. Попробуйте позже.")
	}

	// Фильтрация по тегу/фильтру — выполняется локально на стороне бота
	if tag != "" {
		filtered := make([]port.LinkResponse, 0)
		for _, l := range links {
			for _, label := range append(l.Tags, l.Filters...) {
				if label == tag {
					filtered = append(filtered, l)
					break
				}
			}
		}
		links = filtered
	}

	if len(links) == 0 {
		if tag != "" {
			return uc.sender.Send(chatID, fmt.Sprintf("Нет отслеживаемых ссылок с тегом \"#%s\".", tag))
		}
		return uc.sender.Send(chatID, "У вас нет отслеживаемых ссылок.\nИспользуйте /track, чтобы добавить ссылку.")
	}

	var sb strings.Builder
	if tag != "" {
		fmt.Fprintf(&sb, "Ссылки с тегом \"#%s\" (%d):\n\n", tag, len(links))
	} else {
		fmt.Fprintf(&sb, "Отслеживаемые ссылки (%d):\n\n", len(links))
	}
	for i, l := range links {
		fmt.Fprintf(&sb, "%d. %s", i+1, l.URL)
		allLabels := make([]string, 0, len(l.Tags)+len(l.Filters))
		allLabels = append(allLabels, l.Tags...)
		allLabels = append(allLabels, l.Filters...)
		if len(allLabels) > 0 {
			fmt.Fprintf(&sb, "\n   🏷 %s", strings.Join(allLabels, ", "))
		}
		sb.WriteString("\n\n")
	}
	return uc.sender.Send(chatID, sb.String())
}
