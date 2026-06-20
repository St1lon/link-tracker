package kafka

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

type EventCodec interface {
	DecodeLinkUpdate(ctx context.Context, data []byte) (botapi.LinkUpdate, error)
	DecodeCheckFailures(ctx context.Context, data []byte) (botapi.CheckFailuresReport, error)
}

type NotificationUseCase interface {
	NotifyUpdate(ctx context.Context, update botapi.LinkUpdate) (*usecase.NotifyUpdateResult, error)
	NotifyFailures(ctx context.Context, report botapi.CheckFailuresReport) error
}

func (c *Consumer) ConsumeEvents(
	ctx context.Context,
	codec EventCodec,
	notifier NotificationUseCase,
	updatesTopic string,
	failuresTopic string,
) error {
	if updatesTopic == "" {
		return errors.New("updatesTopic must not be empty")
	}
	topics := []string{updatesTopic}
	if strings.TrimSpace(failuresTopic) != "" {
		topics = append(topics, failuresTopic)
	}

	return c.Consume(ctx, topics, func(msgCtx context.Context, topic string, _ []byte, value []byte) error {
		if topic == failuresTopic {
			report, err := codec.DecodeCheckFailures(msgCtx, value)
			if err != nil {
				return NonRetryableError(fmt.Errorf("decode avro failures report: %w", err))
			}
			if report.TgChatID == 0 || len(report.Failures) == 0 {
				return NonRetryableError(errors.New("invalid failures report"))
			}
			err = notifier.NotifyFailures(msgCtx, report)
			if err != nil {
				return RetryableError(err)
			}
			return nil
		}

		if topic == updatesTopic {
			update, err := codec.DecodeLinkUpdate(msgCtx, value)
			if err != nil {
				return NonRetryableError(fmt.Errorf("decode avro link update: %w", err))
			}
			if update.URL == "" || len(update.TgChatIDs) == 0 {
				return NonRetryableError(errors.New("invalid link update"))
			}

			result, err := notifier.NotifyUpdate(msgCtx, update)
			if err != nil {
				return RetryableError(err)
			}
			if len(result.FailedChats) > 0 {
				return RetryableError(fmt.Errorf("notification failed for %d chats", len(result.FailedChats)))
			}
			return nil
		}

		return nil
	})
}
