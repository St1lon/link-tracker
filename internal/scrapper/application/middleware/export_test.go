package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"testing"
	"time"
)

func RateLimitMiddlewareForTest(t *testing.T, rps float64, burst int, logger *slog.Logger) func(http.Handler) http.Handler {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return RateLimitMiddleware(ctx, rps, burst, 5*time.Minute, 2*time.Minute, logger)
}

func RateLimitMiddlewareFullForTest(t *testing.T, rps float64, burst int, ipTTL, cleanupInterval time.Duration, logger *slog.Logger) func(http.Handler) http.Handler {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return RateLimitMiddleware(ctx, rps, burst, ipTTL, cleanupInterval, logger)
}
