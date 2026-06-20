package port

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

type BotNotifier interface {
	SendUpdate(ctx context.Context, update botapi.LinkUpdate) error
	SendCheckFailures(ctx context.Context, report botapi.CheckFailuresReport) error
}
