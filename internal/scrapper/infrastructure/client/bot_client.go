package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/avast/retry-go/v4"
	"github.com/sony/gobreaker"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

const (
	minRequestsForTrip = 5
	percentageDivisor  = 100.0
)

type BotClient struct {
	baseURL    string
	httpClient *http.Client
	cb         *gobreaker.CircuitBreaker
	fallback   EventPublisher
	logger     *slog.Logger
	cbCfg      cbCfg
	retryCfg   retryCfg
}

func NewBotClient(
	baseURL string,
	logger *slog.Logger,
	fallback EventPublisher,
	cbCfg cbCfg,
	retryCfg retryCfg,
) *BotClient {
	cbSettings := gobreaker.Settings{
		Name:     "BotAPI-CircuitBreaker",
		Interval: cbCfg.Interval,
		Timeout:  cbCfg.WaitDuration,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			if counts.Requests < minRequestsForTrip {
				return false
			}
			failureRate := float64(counts.TotalFailures) / float64(counts.Requests)
			return failureRate >= (float64(cbCfg.FailureThreshold) / percentageDivisor)
		},
		IsSuccessful: func(err error) bool {
			if err == nil {
				return true
			}
			if err := errors.Is(err, pkgerrors.ErrIgnoreError); err {
				return true
			}

			return false
		},
	}

	return &BotClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
		cb:         gobreaker.NewCircuitBreaker(cbSettings),
		fallback:   fallback,
		logger:     logger,
		cbCfg:      cbCfg,
		retryCfg:   retryCfg,
	}
}

func (c *BotClient) SendUpdate(ctx context.Context, update botapi.LinkUpdate) error {
	jsonData, err := json.Marshal(update)
	if err != nil {
		return fmt.Errorf("failed to marshal update: %w", err)
	}
	_, cbErr := c.cb.Execute(func() (interface{}, error) {
		retryErr := retry.Do(
			func() error {
				attemptCtx, cancel := context.WithTimeout(ctx, c.retryCfg.Timeout)
				defer cancel()

				// Re-create the body for each attempt because it's consumed by the first Do() call
				currentReq, rErr := http.NewRequestWithContext(attemptCtx, http.MethodPost, c.baseURL+"/updates", bytes.NewBuffer(jsonData))
				if rErr != nil {
					return retry.Unrecoverable(fmt.Errorf("failed to create retry request: %w", rErr))
				}
				currentReq.Header.Set("Content-Type", "application/json")

				resp, doErr := c.httpClient.Do(currentReq)
				if doErr != nil {
					return doErr
				}
				defer func() { _ = resp.Body.Close() }()
				if c.isRetryable(resp.StatusCode) {
					return fmt.Errorf("retryable status: %d", resp.StatusCode)
				}

				if resp.StatusCode != http.StatusOK {
					return retry.Unrecoverable(fmt.Errorf("bot error status: %d", resp.StatusCode))
				}

				return nil
			},
			retry.Attempts(uint(c.retryCfg.RetryAttempts)),
			retry.Delay(c.retryCfg.RetryBackoff),
			retry.DelayType(c.retryCfg.delayType()),
			retry.LastErrorOnly(true),
			retry.Context(ctx),
		)

		if retryErr != nil {
			if c.isClientError(retryErr) || errors.Is(retryErr, context.Canceled) {
				return nil, fmt.Errorf("%w: %w", pkgerrors.ErrIgnoreError, retryErr)
			}
			return nil, retryErr
		}

		return struct{}{}, nil
	})
	if cbErr != nil {
		if errors.Is(cbErr, gobreaker.ErrOpenState) {
			c.logger.Warn("circuit breaker is OPEN", slog.String("url", update.URL))
		}
		if errors.Is(cbErr, pkgerrors.ErrIgnoreError) {
			c.logger.Warn("circuit breaker ignore error", slog.String("url", update.URL))
			return cbErr
		}
		return c.handleFallback(ctx, update, cbErr)
	}
	c.logger.Info("update successfully sent via HTTP", slog.String("url", update.URL))
	return nil
}

func (c *BotClient) SendCheckFailures(ctx context.Context, report botapi.CheckFailuresReport) error {
	if len(report.Failures) == 0 {
		return nil
	}

	jsonData, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("failed to marshal check failures: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/check-failures", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create check-failures request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	_, cbErr := c.cb.Execute(func() (interface{}, error) {
		retryErr := retry.Do(
			func() error {
				attemptCtx, cancel := context.WithTimeout(ctx, c.retryCfg.Timeout)
				defer cancel()

				currentReq, rErr := http.NewRequestWithContext(attemptCtx, http.MethodPost, c.baseURL+"/check-failures", bytes.NewBuffer(jsonData))
				if rErr != nil {
					return retry.Unrecoverable(fmt.Errorf("failed to create retry check-failures request: %w", rErr))
				}
				currentReq.Header.Set("Content-Type", "application/json")

				resp, doErr := c.httpClient.Do(currentReq)

				if doErr != nil {
					return fmt.Errorf("network error sending check-failures: %w", doErr)
				}
				defer func() { _ = resp.Body.Close() }()
				if c.isRetryable(resp.StatusCode) {
					return fmt.Errorf("retryable status: %d", resp.StatusCode)
				}
				if resp.StatusCode != http.StatusOK {
					return retry.Unrecoverable(fmt.Errorf("bot check-failures status: %d", resp.StatusCode))
				}
				return nil
			},
			retry.Attempts(uint(c.retryCfg.RetryAttempts)),
			retry.Delay(c.retryCfg.RetryBackoff),
			retry.DelayType(c.retryCfg.delayType()),
			retry.LastErrorOnly(true),
			retry.Context(ctx),
		)
		if retryErr != nil {
			if c.isClientError(retryErr) || errors.Is(retryErr, context.Canceled) {
				return retryErr, nil
			}
			return nil, retryErr
		}
		return struct{}{}, nil
	})

	if cbErr != nil {
		if errors.Is(cbErr, gobreaker.ErrOpenState) {
			c.logger.Warn("circuit breaker is OPEN for check-failures",
				slog.Int64("chat_id", report.TgChatID))
		}
		return cbErr
	}

	c.logger.Info("check failure report sent to bot",
		slog.Int64("chat_id", report.TgChatID),
		slog.Int("failures", len(report.Failures)))
	return nil
}
