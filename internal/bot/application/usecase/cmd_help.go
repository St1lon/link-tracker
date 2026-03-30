package usecase

import "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"

func (uc *BotUseCase) handleHelp() string {
	commands := domain.GetAllCommands()
	text := "Доступные команды:\n"
	for _, cmd := range commands {
		text += cmd.String() + " — " + cmd.Description() + "\n"
	}
	return text
}
