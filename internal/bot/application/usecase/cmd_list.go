package usecase

import (
	"fmt"
	"log/slog"
	"strings"

	port "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
)

func (uc *BotUseCase) HandleList(chatID int64, tag string) error {
	return uc.handleList(chatID, strings.TrimSpace(tag))
}

func (uc *BotUseCase) handleList(chatID int64, tag string) error {
	links, err := uc.scrapper.GetLinks(chatID)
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
		sb.WriteString(fmt.Sprintf("Ссылки с тегом \"#%s\" (%d):\n\n", tag, len(links)))
	} else {
		sb.WriteString(fmt.Sprintf("Отслеживаемые ссылки (%d):\n\n", len(links)))
	}
	for i, l := range links {
		sb.WriteString(fmt.Sprintf("%d. %s", i+1, l.URL))
		allLabels := append(l.Tags, l.Filters...)
		if len(allLabels) > 0 {
			sb.WriteString(fmt.Sprintf("\n   🏷 %s", strings.Join(allLabels, ", ")))
		}
		sb.WriteString("\n\n")
	}
	return uc.sender.Send(chatID, sb.String())
}
