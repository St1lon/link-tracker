package sharedhttp

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/avast/retry-go/v4"
	"github.com/sony/gobreaker"
)

const (
	minRequestsForTrip = 5
	percentageDivisor  = 100.0
)

type ResilientConfig struct {
	Timeout            time.Duration
	Attempts           int
	Backoff            time.Duration
	Exponential        bool
	RetryCodes         []int
	CBName             string
	CBInterval         time.Duration
	CBWaitDuration     time.Duration
	CBFailureThreshold uint32
}

type resilientDoer struct {
	inner Doer
	cb    *gobreaker.CircuitBreaker
	cfg   ResilientConfig
}

func NewResilientDoer(inner Doer, cfg ResilientConfig) Doer {
	cbSettings := gobreaker.Settings{
		Name:     cfg.CBName,
		Interval: cfg.CBInterval,
		Timeout:  cfg.CBWaitDuration,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			if counts.Requests < minRequestsForTrip {
				return false
			}
			failureRate := float64(counts.TotalFailures) / float64(counts.Requests)
			return failureRate >= float64(cfg.CBFailureThreshold)/percentageDivisor
		},
	}
	return &resilientDoer{
		inner: inner,
		cb:    gobreaker.NewCircuitBreaker(cbSettings),
		cfg:   cfg,
	}
}

func (d *resilientDoer) Do(req *http.Request) (*http.Response, error) {
	var resp *http.Response

	_, cbErr := d.cb.Execute(func() (interface{}, error) {
		retryErr := retry.Do(
			func() error {
				attemptCtx, cancel := context.WithTimeout(req.Context(), d.cfg.Timeout)
				defer cancel()

				cloned := req.Clone(attemptCtx)
				r, err := d.inner.Do(cloned)
				if err != nil {
					return err
				}
				if d.isRetryable(r.StatusCode) {
					_ = r.Body.Close()
					return fmt.Errorf("retryable status: %d", r.StatusCode)
				}
				resp = r
				return nil
			},
			retry.Attempts(uint(d.cfg.Attempts)),
			retry.Delay(d.cfg.Backoff),
			retry.DelayType(d.delayType()),
			retry.LastErrorOnly(true),
			retry.Context(req.Context()),
		)
		return nil, retryErr
	})

	if cbErr != nil {
		return nil, cbErr
	}
	return resp, nil
}

func (d *resilientDoer) isRetryable(code int) bool {
	for _, c := range d.cfg.RetryCodes {
		if c == code {
			return true
		}
	}
	return false
}

func (d *resilientDoer) delayType() retry.DelayTypeFunc {
	if d.cfg.Exponential {
		return retry.BackOffDelay
	}
	return retry.FixedDelay
}
