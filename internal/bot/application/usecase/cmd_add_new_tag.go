package usecase

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"

	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func (uc *BotUseCase) handleStartAddTag(chatID int64) error {
	uc.states.set(chatID, &chatSession{State: StateAddTagWaitingURL})
	return uc.sender.Send(chatID, "Введите ссылку, к которой нужно добавить теги:")
}

func (uc *BotUseCase) handleAddTagURL(chatID int64, text string) error {
	text = strings.TrimSpace(text)
	if !isValidTrackableURL(text) {
		return uc.sender.Send(chatID, "Ссылка некорректна. Поддерживаются только github.com и stackoverflow.com\nПопробуйте ещё раз:")
	}
	uc.states.set(chatID, &chatSession{State: StateAddTagWaitingTags, PendingURL: text})
	return uc.sender.Send(chatID, "Введите теги через запятую (например: работа, баг).\nОтправьте /cancel чтобы отменить.")
}

func (uc *BotUseCase) handleAddTag(ctx context.Context, chatID int64, text string, session *chatSession) error {
	var tags []string
	if strings.TrimSpace(text) != "" {
		for _, t := range strings.Split(text, ",") {
			tag := strings.TrimSpace(t)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}
	kind := tagKindForURL(session.PendingURL)
	_, err := uc.scrapper.AddTags(ctx, chatID, session.PendingURL, tags, kind)
	uc.states.reset(chatID)
	if err != nil {
		if errors.Is(err, pkgerror.ErrChatNotFound) {
			return uc.sender.Send(chatID, "Чат не зарегистрирован. Воспользуйтесь /start для регистрации.")
		}
		if errors.Is(err, pkgerror.ErrSubscriptionTagAlreadyExists) {
			return uc.sender.Send(chatID, "Тег уже существует для этой ссылки.")
		}
		if errors.Is(err, pkgerror.ErrSubscriptionNotFound) {
			return uc.sender.Send(chatID, "Ссылка не найдена в отслеживаемых. Воспользуйтесь /track для добавления новой ссылки.")
		}
		uc.logger.Info("не удалось добавить теги к ссылке",
			slog.Int64("chat_id", chatID),
			slog.String("url", session.PendingURL),
			slog.String("error", err.Error()))
		return uc.sender.Send(chatID, "Не удалось добавить теги к ссылке. Попробуйте ещё раз.")
	}
	return uc.sender.Send(chatID, "Теги добавлены к ссылке:\n"+session.PendingURL)
}

func tagKindForURL(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "tag"
	}
	host := strings.ToLower(u.Hostname())
	if host == "github.com" || strings.HasSuffix(host, ".github.com") {
		return "filter"
	}
	return "tag"
}
