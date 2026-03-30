package telegram

import "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"

type NullMessageSender struct{}

var _ domain.MessageSender = (*NullMessageSender)(nil)

func (n *NullMessageSender) Send(_ int64, _ string) error { return nil }
