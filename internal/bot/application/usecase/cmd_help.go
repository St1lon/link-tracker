package usecase

import (
	"fmt"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

func (uc *BotUseCase) handleHelp() string {
	commands := domain.GetAllCommands()
	var sb strings.Builder
	sb.WriteString("Доступные команды:\n")
	for _, cmd := range commands {
		fmt.Fprintf(&sb, "%s — %s\n", cmd.String(), cmd.Description())
	}
	return sb.String()
}
