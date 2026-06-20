package telegram

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

const (
	getUpdatesLongPollSeconds    = 60
	additionalDeadlineSeconds    = 30
	defaultMaxIdleConns          = 10
	defaultIdleConnTimeout       = 90 * time.Second
	defaultResponseHeaderTimeout = 30 * time.Second
	defaultTLSHandshakeTimeout   = 30 * time.Second
)

type BotAdapter struct {
	api    *tgbotapi.BotAPI
	logger *slog.Logger
}

func NewBotAdapter(token string, logger *slog.Logger) (*BotAdapter, error) {
	clientDeadline := time.Duration(getUpdatesLongPollSeconds+additionalDeadlineSeconds) * time.Second
	bot, err := tgbotapi.NewBotAPIWithClient(token, tgbotapi.APIEndpoint, &http.Client{
		Timeout: clientDeadline,
		Transport: &http.Transport{
			MaxIdleConns:          defaultMaxIdleConns,
			IdleConnTimeout:       defaultIdleConnTimeout,
			DisableCompression:    true,
			ResponseHeaderTimeout: defaultResponseHeaderTimeout,
			TLSHandshakeTimeout:   defaultTLSHandshakeTimeout,
		},
	})
	if err != nil {
		wrapErr := pkgerrors.WrapErr(pkgerrors.New("NewBotAdapter", "bot authorization failed"), err)
		return nil, fmt.Errorf("%w", wrapErr)
	}
	logger.Info("bot authorized",
		slog.String("username", bot.Self.UserName),
		slog.Int64("bot_id", bot.Self.ID))

	return &BotAdapter{
		api:    bot,
		logger: logger,
	}, nil
}

func (b *BotAdapter) GetUpdates() tgbotapi.UpdatesChannel {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = getUpdatesLongPollSeconds

	b.logger.Info("starting to receive updates", slog.Int("timeout", u.Timeout))

	return b.api.GetUpdatesChan(u)
}

func (b *BotAdapter) SendMessage(chatID int64, text string) error {
	msg := tgbotapi.NewMessage(chatID, text)

	_, err := b.api.Send(msg)
	if err != nil {
		b.logger.Error("message send failed",
			slog.Int64("chat_id", chatID),
			slog.String("error", err.Error()))
		return pkgerrors.New("SendMessage", err.Error())
	}

	b.logger.Debug("message sent",
		slog.Int64("chat_id", chatID),
		slog.Int("text_length", len(text)))

	return nil
}

func (b *BotAdapter) Send(chatID int64, text string) error {
	return b.SendMessage(chatID, text)
}

func (b *BotAdapter) SetCommands(commands []tgbotapi.BotCommand) error {
	cfg := tgbotapi.NewSetMyCommands(commands...)

	_, err := b.api.Request(cfg)
	if err != nil {
		b.logger.Error("command registration failed",
			slog.String("error", err.Error()))
		return pkgerrors.New("SetCommands", err.Error())
	}

	b.logger.Info("commands registered",
		slog.Int("count", len(commands)))

	return nil
}

func (b *BotAdapter) RegisterAllCommands() error {
	commands := domain.GetAllCommands()

	tgCommands := make([]tgbotapi.BotCommand, 0, len(commands))
	for _, cmd := range commands {
		tgCommands = append(tgCommands, tgbotapi.BotCommand{
			Command:     cmd.String()[1:],
			Description: cmd.Description(),
		})
	}

	return b.SetCommands(tgCommands)
}

func (b *BotAdapter) Logger() *slog.Logger {
	return b.logger
}
