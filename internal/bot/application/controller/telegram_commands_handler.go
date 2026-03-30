package controller

import (
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type TelegramController struct {
	botUseCase *usecase.BotUseCase
	logger     *slog.Logger
}

func NewTelegramController(
	useCase *usecase.BotUseCase,
	logger *slog.Logger,
) *TelegramController {
	return &TelegramController{
		botUseCase: useCase,
		logger:     logger,
	}
}

func (tc *TelegramController) HandleUpdate(update tgbotapi.Update) {
	if update.Message == nil {
		return
	}

	msg := update.Message

	if msg.IsCommand() {
		tc.handleCommand(msg)
	} else {
		tc.handleText(msg)
	}
}

func (tc *TelegramController) handleCommand(msg *tgbotapi.Message) {
	commandText := "/" + msg.Command()
	cmd, err := domain.NewCommand(commandText)
	if err != nil {
		tc.logger.Warn("невалидная команда", slog.String("text", msg.Text))
		return
	}

	if cmd == domain.CommandList {
		tc.logger.Info("обработка команды",
			slog.String("command", cmd.String()),
			slog.Int64("chat_id", msg.Chat.ID))
		if err := tc.botUseCase.HandleList(msg.Chat.ID, msg.CommandArguments()); err != nil {
			tc.logger.Error("ошибка выполнения команды",
				slog.String("command", commandText),
				slog.Int64("chat_id", msg.Chat.ID),
				slog.String("error", err.Error()))
		}
		return
	}

	if msg.From == nil {
		tc.logger.Warn("сообщение без отправителя", slog.Int64("chat_id", msg.Chat.ID))
		return
	}

	if cmd.IsValid() {
		tc.logger.Info("обработка команды",
			slog.String("command", cmd.String()),
			slog.Int64("chat_id", msg.Chat.ID))
	} else {
		tc.logger.Info("неизвестная команда", slog.String("command", commandText))
	}
	err = tc.botUseCase.HandleCommand(cmd, msg.Chat.ID, msg.From.ID, msg.From.FirstName)

	if err != nil {
		tc.logger.Error("ошибка выполнения команды",
			slog.String("command", commandText),
			slog.Int64("chat_id", msg.Chat.ID),
			slog.String("error", err.Error()))
	}
}

func (tc *TelegramController) handleText(msg *tgbotapi.Message) {
	tc.logger.Info("входящее сообщение",
		slog.Int64("chat_id", msg.Chat.ID),
		slog.String("text", msg.Text))

	if err := tc.botUseCase.HandleMessage(msg.Chat.ID, msg.Text); err != nil {
		tc.logger.Error("ошибка обработки сообщения",
			slog.Int64("chat_id", msg.Chat.ID),
			slog.String("error", err.Error()))
	}
}
