package port

import "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"

type BotNotifier interface {
	SendUpdate(update botapi.LinkUpdate) error
}
