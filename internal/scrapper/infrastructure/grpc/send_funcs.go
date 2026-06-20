package grpc

import (
	"context"
	"log/slog"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/botv1"
)

const (
	sendUpdateTimeout        = 5 * time.Second
	sendCheckFailuresTimeout = 15 * time.Second
)

func (c *BotGrpcClient) SendUpdate(ctx context.Context, update botapi.LinkUpdate) error {
	req := &botv1.SendUpdateRequest{
		Url:       update.URL,
		TgChatIDs: update.TgChatIDs,
	}
	if update.ID >= 0 {
		req.Id = update.ID
	}
	if update.Description != nil {
		req.Description = *update.Description
	}

	ctx, cancel := context.WithTimeout(ctx, sendUpdateTimeout)
	defer cancel()

	_, err := c.client.SendUpdate(ctx, req)
	if err != nil {
		c.logger.Warn("grpc SendUpdate failed",
			slog.String("url", update.URL),
			slog.String("err", err.Error()))
		return err
	}

	c.logger.Info("grpc уведомление отправлено в бот",
		slog.String("url", update.URL),
		slog.Int("chat_count", len(update.TgChatIDs)))
	return nil
}

func (c *BotGrpcClient) SendCheckFailures(ctx context.Context, report botapi.CheckFailuresReport) error {
	if len(report.Failures) == 0 {
		return nil
	}
	failures := make([]*botv1.LinkCheckFailure, 0, len(report.Failures))
	for _, f := range report.Failures {
		failures = append(failures, &botv1.LinkCheckFailure{Url: f.URL, Reason: f.Reason})
	}
	req := &botv1.SendCheckFailuresRequest{
		TgChatID: report.TgChatID,
		Failures: failures,
	}

	ctx, cancel := context.WithTimeout(ctx, sendCheckFailuresTimeout)
	defer cancel()

	_, err := c.client.SendCheckFailures(ctx, req)
	if err != nil {
		c.logger.Warn("grpc SendCheckFailures failed",
			slog.Int64("chat_id", report.TgChatID),
			slog.String("err", err.Error()))
		return err
	}
	c.logger.Info("grpc отчёт об ошибках проверки отправлен",
		slog.Int64("chat_id", report.TgChatID),
		slog.Int("count", len(report.Failures)))
	return nil
}
