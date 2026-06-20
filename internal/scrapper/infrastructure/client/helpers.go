package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func (c *BotClient) isClientError(err error) bool {
	if err == nil {
		return false
	}
	var httpErr *pkgerrors.OpHTTPError
	if errors.As(err, &httpErr) {
		code := httpErr.GetCode()
		if code/100 == 4 && code != http.StatusTooManyRequests {
			return true
		}
	}
	return false
}

func (c *BotClient) isRetryable(code int) bool {
	for _, rCode := range c.retryCfg.RetryCodes {
		if rCode == code {
			return true
		}
	}
	return false
}

func (c *BotClient) handleFallback(ctx context.Context, update botapi.LinkUpdate, originalErr error) error {
	c.logger.Error("failed to send update via HTTP, trying fallback to Kafka",
		slog.String("error", originalErr.Error()),
		slog.String("url", update.URL),
	)

	if c.fallback == nil {
		c.logger.Warn("fallback provider is not configured, data might be lost")
		return originalErr
	}

	if fErr := c.fallback.SendUpdate(ctx, update); fErr != nil {
		return fmt.Errorf("fallback failed: %w (wrapped original: %w)", fErr, originalErr)
	}

	c.logger.Info("fallback to Kafka successful", slog.String("url", update.URL))

	return nil
}
