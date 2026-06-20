package telegram

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

type NullMessageSender struct{}

var _ domain.MessageSender = (*NullMessageSender)(nil)

func (n *NullMessageSender) Send(_ int64, _ string) error { return nil }

type NopNotifyUseCase struct{}

func (n *NopNotifyUseCase) NotifyUpdate(_ context.Context, _ botapi.LinkUpdate) (*usecase.NotifyUpdateResult, error) {
	return &usecase.NotifyUpdateResult{}, nil
}

func (n *NopNotifyUseCase) NotifyFailures(_ context.Context, _ botapi.CheckFailuresReport) error {
	return nil
}
