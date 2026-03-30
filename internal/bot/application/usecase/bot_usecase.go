package usecase

import (
	"errors"
	"log/slog"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

type BotUseCase struct {
	sender   domain.MessageSender
	scrapper appclient.ScrapperService
	states   *StateManager
	logger   *slog.Logger
}

func NewBotUseCase(sender domain.MessageSender, scrapper appclient.ScrapperService) *BotUseCase {
	return &BotUseCase{
		sender:   sender,
		scrapper: scrapper,
		states:   NewStateManager(),
		logger:   slog.Default(),
	}
}

func (uc *BotUseCase) HandleCommand(cmd domain.Command, chatID int64, userID int64, userName string) error {

	if cmd != domain.CommandCancel {
		uc.states.reset(chatID)
	}

	switch cmd {
	case domain.CommandStart:
		if err := uc.scrapper.RegisterChat(chatID); err != nil && !errors.Is(err, pkgerror.ErrRegisterChatAlreadyExists) {
			uc.logger.Warn("не удалось зарегистрировать чат", slog.Int64("chat_id", chatID), slog.String("error", err.Error()))
		}
		return uc.sender.Send(chatID, uc.handleStart(userName))
	case domain.CommandHelp:
		return uc.sender.Send(chatID, uc.handleHelp())
	case domain.CommandTrack:
		return uc.startTrack(chatID)
	case domain.CommandUntrack:
		return uc.startUntrack(chatID)
	case domain.CommandList:
		return uc.handleList(chatID, "")
	case domain.CommandCancel:
		return uc.handleCancel(chatID)
	default:
		return uc.sender.Send(chatID, "Неизвестная команда.\nВоспользуйтесь /help, чтобы посмотреть список доступных команд.")
	}
}

func (uc *BotUseCase) HandleMessage(chatID int64, text string) error {
	session := uc.states.get(chatID)

	switch session.State {
	case StateTrackWaitingURL:
		return uc.handleTrackURL(chatID, text)
	case StateTrackWaitingTags:
		return uc.handleTrackTags(chatID, text, session)
	case StateUntrackWaitingURL:
		return uc.handleUntrackURL(chatID, text)
	default:
		return nil
	}
}
