package domain

import pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"

type Command string

const (
	CommandStart   Command = "/start"
	CommandHelp    Command = "/help"
	CommandTrack   Command = "/track"
	CommandUntrack Command = "/untrack"
	CommandList    Command = "/list"
	CommandCancel  Command = "/cancel"
	CommandAddTag  Command = "/addtag"
	CommandDelTag  Command = "/deltag"
)

func NewCommand(raw string) (Command, error) {
	if len(raw) == 0 {
		return "", pkgerrors.New("NewCommand", "команда не может быть пустой")
	}
	return Command(raw), nil
}

func (c Command) String() string {
	return string(c)
}

func (c Command) IsValid() bool {
	switch c {
	case CommandStart, CommandHelp, CommandTrack, CommandUntrack, CommandList, CommandCancel, CommandAddTag, CommandDelTag:
		return true
	default:
		return false
	}
}

func (c Command) Description() string {
	switch c {
	case CommandStart:
		return "Начало работы с ботом"
	case CommandHelp:
		return "Показать список доступных команд"
	case CommandTrack:
		return "Начать отслеживание ссылки"
	case CommandUntrack:
		return "Прекратить отслеживание ссылки"
	case CommandList:
		return "Показать список отслеживаемых ссылок"
	case CommandCancel:
		return "Отменить текущее действие"
	case CommandAddTag:
		return "Добавить тег к отслеживаемой ссылке"
	case CommandDelTag:
		return "Удалить тег/фильтр у отслеживаемой ссылки"
	default:
		return "Неизвестная команда. Воспользуйтесь /help, чтобы посмотреть список доступных команд."
	}
}

func GetAllCommands() []Command {
	return []Command{CommandStart, CommandHelp, CommandTrack, CommandUntrack, CommandList, CommandCancel, CommandAddTag, CommandDelTag}
}
