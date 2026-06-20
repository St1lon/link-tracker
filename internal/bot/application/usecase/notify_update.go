package usecase

import (
	"context"
	"fmt"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/observability"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

type NotifyUseCase struct {
	sender  domain.MessageSender
	metrics *observability.Metrics
}

func NewNotifyUseCase(sender domain.MessageSender, metricArgs ...*observability.Metrics) *NotifyUseCase {
	metrics := observability.NewMetrics("bot_test", "bot")
	if len(metricArgs) > 0 && metricArgs[0] != nil {
		metrics = metricArgs[0]
	}
	return &NotifyUseCase{sender: sender, metrics: metrics}
}

type NotifyUpdateResult struct {
	SuccessCount int
	FailedChats  []int64
}

func (uc *NotifyUseCase) NotifyUpdate(_ context.Context, update botapi.LinkUpdate) (*NotifyUpdateResult, error) {
	message := formatUpdateMessage(update)
	result := &NotifyUpdateResult{
		FailedChats: make([]int64, 0),
	}

	var lastErr error
	for _, chatID := range update.TgChatIDs {
		if err := uc.sender.Send(chatID, message); err != nil {
			result.FailedChats = append(result.FailedChats, chatID)
			lastErr = err
		} else {
			result.SuccessCount++
			uc.metrics.SentNotification.Inc()
		}
	}

	if len(result.FailedChats) > 0 && result.SuccessCount == 0 {
		return result, fmt.Errorf("all notifications failed: %w", lastErr)
	}

	return result, nil
}

func (uc *NotifyUseCase) NotifyFailures(_ context.Context, report botapi.CheckFailuresReport) error {
	message := formatCheckFailuresMessage(report.Failures)
	if err := uc.sender.Send(report.TgChatID, message); err != nil {
		return err
	}
	uc.metrics.SentNotification.Inc()
	return nil
}

func formatUpdateMessage(update botapi.LinkUpdate) string {
	var sb strings.Builder
	sb.WriteString("Обновление ссылки!\n\n")
	fmt.Fprintf(&sb, "Ссылка: %s\n", update.URL)
	if update.Description != nil && *update.Description != "" {
		fmt.Fprintf(&sb, "%s\n", *update.Description)
	}
	if update.ID >= 0 {
		fmt.Fprintf(&sb, "\n#link_%d", update.ID)
	}
	return sb.String()
}

const (
	maxFailureLinesInMessage = 32
	maxFailureReasonRunes    = 180
)

func formatCheckFailuresMessage(failures []botapi.LinkCheckFailure) string {
	var b strings.Builder
	b.WriteString("Не удалось проверить часть ссылок:\n\n")
	for i, f := range failures {
		if i >= maxFailureLinesInMessage {
			fmt.Fprintf(&b, "\n… и ещё %d\n", len(failures)-maxFailureLinesInMessage)
			break
		}
		reason := f.Reason
		runes := []rune(reason)
		if len(runes) > maxFailureReasonRunes {
			reason = string(runes[:maxFailureReasonRunes]) + "…"
		}
		fmt.Fprintf(&b, "• %s\n  %s\n\n", f.URL, reason)
	}
	return b.String()
}
