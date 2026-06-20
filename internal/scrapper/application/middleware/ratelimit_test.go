package middleware_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/middleware"
)

var discardLogger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))

func newRateLimitHandler(t *testing.T, rps float64, burst int) http.Handler {
	t.Helper()
	mw := middleware.RateLimitMiddlewareForTest(t, rps, burst, discardLogger)
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return mw(inner)
}

func TestTC3_1_RateLimitExceeded(t *testing.T) {
	t.Parallel()

	const rps = 5.0
	const burst = 5

	handler := newRateLimitHandler(t, rps, burst)

	var ok, limited int
	for range burst + 3 {
		req := httptest.NewRequest(http.MethodGet, "/links", nil)
		req.RemoteAddr = "10.0.0.1:12345" // один IP
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		switch w.Code {
		case http.StatusOK:
			ok++
		case http.StatusTooManyRequests:
			limited++
		}
	}

	assert.Equal(t, burst, ok, "exactly burst=%d requests should succeed", burst)
	assert.Equal(t, 3, limited, "requests over burst should get 429")
}

// TestRateLimit_DifferentIPsAreIndependent — у каждого IP своё ведро.
func TestRateLimit_DifferentIPsAreIndependent(t *testing.T) {
	t.Parallel()

	const burst = 2
	handler := newRateLimitHandler(t, 1.0, burst)

	for _, ip := range []string{"10.0.0.1:1111", "10.0.0.2:2222"} {
		for i := range burst {
			req := httptest.NewRequest(http.MethodGet, "/links", nil)
			req.RemoteAddr = ip
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			require.Equal(t, http.StatusOK, w.Code,
				"IP %s request %d should be within limit", ip, i+1)
		}
	}
}

func TestRateLimit_Response429HasCorrectBody(t *testing.T) {
	t.Parallel()

	handler := newRateLimitHandler(t, 1.0, 0) // burst=0 → каждый запрос превышает лимит

	req := httptest.NewRequest(http.MethodGet, "/links", nil)
	req.RemoteAddr = "10.0.0.1:9999"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.Contains(t, w.Body.String(), "RATE_LIMIT_EXCEEDED")
}

func TestRateLimit_TTLCleanup(t *testing.T) {
	t.Parallel()

	const ipTTL = 100 * time.Millisecond
	const cleanupInterval = 50 * time.Millisecond

	mw := middleware.RateLimitMiddlewareFullForTest(t, 1000.0, 1000, ipTTL, cleanupInterval, discardLogger)
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	handler := mw(inner)

	send := func() int {
		req := httptest.NewRequest(http.MethodGet, "/links", nil)
		req.RemoteAddr = "192.168.1.1:1234"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w.Code
	}

	require.Equal(t, http.StatusOK, send())

	time.Sleep(ipTTL + cleanupInterval + 50*time.Millisecond)

	assert.Equal(t, http.StatusOK, send(), "request after TTL cleanup should succeed")
}
