package controller

import (
	"context"
	"log/slog"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/observability"
)

type TelegramController struct {
	botUseCase *usecase.BotUseCase
	logger     *slog.Logger
	metrics    *observability.Metrics
}

func NewTelegramController(
	useCase *usecase.BotUseCase,
	logger *slog.Logger,
	metricArgs ...*observability.Metrics,
) *TelegramController {
	metrics := observability.NewMetrics("bot_test", "bot")
	if len(metricArgs) > 0 && metricArgs[0] != nil {
		metrics = metricArgs[0]
	}
	return &TelegramController{
		botUseCase: useCase,
		logger:     logger,
		metrics:    metrics,
	}
}

func (tc *TelegramController) HandleUpdate(ctx context.Context, update tgbotapi.Update) {
	if update.Message == nil {
		tc.metrics.TelegramRequests.WithLabelValues("non_message").Inc()
		return
	}

	msg := update.Message

	if msg.IsCommand() {
		tc.handleCommand(ctx, msg)
	} else {
		tc.handleText(ctx, msg)
	}
}

func (tc *TelegramController) handleCommand(ctx context.Context, msg *tgbotapi.Message) {
	start := time.Now()
	commandText := "/" + msg.Command()
	tc.metrics.TelegramRequests.WithLabelValues("command").Inc()
	defer tc.metrics.ObserveCommandDuration(observability.ScopeTelegram, commandText, start)

	cmd, err := domain.NewCommand(commandText)
	if err != nil {
		tc.metrics.CommandRequests.WithLabelValues(commandText, "invalid_command").Inc()
		tc.logger.Warn("invalid command", slog.String("text", msg.Text))
		return
	}
	tc.metrics.CommandRequests.WithLabelValues(cmd.String(), "command").Inc()

	if cmd == domain.CommandList {
		tc.logger.Info("processing command",
			slog.String("command", cmd.String()),
			slog.Int64("chat_id", msg.Chat.ID))
		if handleErr := tc.botUseCase.HandleList(ctx, msg.Chat.ID, msg.CommandArguments()); handleErr != nil {
			tc.logger.Error("command execution failed",
				slog.String("command", commandText),
				slog.Int64("chat_id", msg.Chat.ID),
				slog.String("error", handleErr.Error()))
		}
		return
	}

	if msg.From == nil {
		tc.logger.Warn("message without sender", slog.Int64("chat_id", msg.Chat.ID))
		return
	}

	if cmd.IsValid() {
		tc.logger.Info("processing command",
			slog.String("command", cmd.String()),
			slog.Int64("chat_id", msg.Chat.ID))
	} else {
		tc.logger.Info("unknown command", slog.String("command", commandText))
	}
	err = tc.botUseCase.HandleCommand(ctx, cmd, msg.Chat.ID, msg.From.ID, msg.From.FirstName)

	if err != nil {
		tc.logger.Error("command execution failed",
			slog.String("command", commandText),
			slog.Int64("chat_id", msg.Chat.ID),
			slog.String("error", err.Error()))
	}
}

func (tc *TelegramController) handleText(ctx context.Context, msg *tgbotapi.Message) {
	start := time.Now()
	tc.metrics.TelegramRequests.WithLabelValues("message").Inc()
	defer tc.metrics.ObserveCommandDuration(observability.ScopeTelegram, "message", start)

	tc.logger.Info("incoming message",
		slog.Int64("chat_id", msg.Chat.ID),
		slog.String("text", msg.Text))

	if err := tc.botUseCase.HandleMessage(ctx, msg.Chat.ID, msg.Text); err != nil {
		tc.logger.Error("message handling failed",
			slog.Int64("chat_id", msg.Chat.ID),
			slog.String("error", err.Error()))
	}
}
