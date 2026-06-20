package client

import (
	"context"
	"time"

	"github.com/avast/retry-go/v4"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

type EventPublisher interface {
	SendUpdate(ctx context.Context, update botapi.LinkUpdate) error
}
type CBConfig struct {
	FailureThreshold uint32
	WaitDuration     time.Duration
	Interval         time.Duration
}

type cbCfg = CBConfig

func NewCBConfig(failureThreshold uint32, waitDuration, interval time.Duration) CBConfig {
	return CBConfig{
		FailureThreshold: failureThreshold,
		WaitDuration:     waitDuration,
		Interval:         interval,
	}
}

type RetryConfig struct {
	Timeout            time.Duration
	RetryAttempts      int
	RetryBackoff       time.Duration
	RetryCodes         []int
	BackoffExponential bool
}

type retryCfg = RetryConfig

func NewRetryCfg(timeout time.Duration, attempts int, backoff time.Duration, codes []int, exponential bool) RetryConfig {
	return RetryConfig{
		Timeout:            timeout,
		RetryAttempts:      attempts,
		RetryBackoff:       backoff,
		RetryCodes:         codes,
		BackoffExponential: exponential,
	}
}

func (r retryCfg) delayType() retry.DelayTypeFunc {
	if r.BackoffExponential {
		return retry.BackOffDelay
	}
	return retry.FixedDelay
}
