package usecase

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"

	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func (uc *BotUseCase) startTrack(ctx context.Context, chatID int64) error {
	if err := uc.scrapper.RegisterChat(ctx, chatID); err != nil && !errors.Is(err, pkgerror.ErrRegisterChatAlreadyExists) {
		uc.logger.Warn("не удалось зарегистрировать чат", slog.Int64("chat_id", chatID), slog.String("error", err.Error()))
	}
	uc.states.set(chatID, &chatSession{State: StateTrackWaitingURL})
	return uc.sender.Send(chatID, "Введите ссылку для отслеживания:")
}

func (uc *BotUseCase) handleTrackURL(chatID int64, text string) error {
	text = strings.TrimSpace(text)
	if !isValidTrackableURL(text) {
		return uc.sender.Send(chatID, "Ссылка некорректна. Поддерживаются только github.com и stackoverflow.com\nПопробуйте ещё раз:")
	}
	uc.states.set(chatID, &chatSession{State: StateTrackWaitingTags, PendingURL: text})
	return uc.sender.Send(chatID, "Введите теги через запятую (например: работа, баг).\nОтправьте /cancel чтобы добавить ссылку без тегов:")
}

func isValidTrackableURL(rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "github.com" || strings.HasSuffix(host, ".github.com") ||
		host == "stackoverflow.com" || strings.HasSuffix(host, ".stackoverflow.com") ||
		host == "stackexchange.com" || strings.HasSuffix(host, ".stackexchange.com")
}

func (uc *BotUseCase) handleTrackTags(ctx context.Context, chatID int64, text string, session *chatSession) error {
	var tags []string
	if strings.TrimSpace(text) != "" {
		for _, t := range strings.Split(text, ",") {
			tag := strings.TrimSpace(t)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}

	_, err := uc.scrapper.AddLink(ctx, chatID, session.PendingURL, tags)
	uc.states.reset(chatID)
	if err != nil {
		if errors.Is(err, pkgerror.ErrAddLinkAlreadyExists) {
			return uc.sender.Send(chatID, "Ссылка уже отслеживается.")
		}
		if errors.Is(err, pkgerror.ErrInvalidURL) {
			return uc.sender.Send(chatID, "Ссылка некорректна. Поддерживаются только github.com и stackoverflow.com")
		}
		uc.logger.Error("ошибка добавления ссылки",
			slog.Int64("chat_id", chatID),
			slog.String("url", session.PendingURL),
			slog.String("error", err.Error()))
		return uc.sender.Send(chatID, "Не удалось добавить ссылку. Попробуйте позже.")
	}
	return uc.sender.Send(chatID, "Ссылка добавлена в отслеживание:\n"+session.PendingURL)
}
