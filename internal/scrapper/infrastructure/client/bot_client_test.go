package client

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sony/gobreaker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

var discardLogger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))

type nopFallback struct{ called atomic.Bool }

func (f *nopFallback) SendUpdate(_ context.Context, _ botapi.LinkUpdate) error {
	f.called.Store(true)
	return nil
}

type errFallback struct{}

func (f *errFallback) SendUpdate(_ context.Context, _ botapi.LinkUpdate) error {
	return errors.New("kafka unavailable")
}

type sequenceHandler struct {
	codes   []int
	current atomic.Int64
}

func (h *sequenceHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	idx := h.current.Add(1) - 1
	if int(idx) >= len(h.codes) {
		idx = int64(len(h.codes) - 1)
	}
	w.WriteHeader(h.codes[idx])
}

func (h *sequenceHandler) calls() int { return int(h.current.Load()) }

type slowHandler struct {
	delay  time.Duration
	status int
}

func (h *slowHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(h.delay):
		w.WriteHeader(h.status)
	case <-r.Context().Done():
	}
}

func defaultCBCfg() cbCfg {
	return NewCBConfig(50, 60*time.Second, 30*time.Second)
}

func trippableCBCfg(waitDuration time.Duration) cbCfg {
	return NewCBConfig(50, waitDuration, 30*time.Second)
}

func mkRetryCfg(timeout, backoff time.Duration, attempts int, codes []int) retryCfg {
	return NewRetryCfg(timeout, attempts, backoff, codes, false)
}

func mkExponentialRetryCfg(timeout, backoff time.Duration, attempts int, codes []int) retryCfg {
	return NewRetryCfg(timeout, attempts, backoff, codes, true)
}

func update() botapi.LinkUpdate {
	return botapi.LinkUpdate{URL: "https://example.com", TgChatIDs: []int64{1}}
}

func TestTC1_1_Timeout(t *testing.T) {
	t.Parallel()

	const requestTimeout = 100 * time.Millisecond
	srv := httptest.NewServer(&slowHandler{delay: 500 * time.Millisecond, status: http.StatusOK})
	defer srv.Close()

	c := NewBotClient(srv.URL, discardLogger, nil,
		defaultCBCfg(),
		mkRetryCfg(requestTimeout, 0, 1, nil),
	)

	start := time.Now()
	err := c.SendUpdate(context.Background(), update())
	elapsed := time.Since(start)

	require.Error(t, err, "expected timeout error")
	assert.Less(t, elapsed, 400*time.Millisecond, "request should fail before server delay")
}

func TestTC2_1_RetryOn5xx(t *testing.T) {
	t.Parallel()

	h := &sequenceHandler{codes: []int{500, 500, 200}}
	srv := httptest.NewServer(h)
	defer srv.Close()

	c := NewBotClient(srv.URL, discardLogger, nil,
		defaultCBCfg(),
		mkRetryCfg(5*time.Second, 10*time.Millisecond, 3, []int{500, 502, 503, 504}),
	)

	err := c.SendUpdate(context.Background(), update())
	require.NoError(t, err, "should succeed after retries")
	assert.Equal(t, 3, h.calls(), "should have made exactly 3 HTTP calls")
}

func TestTC2_2_NoRetryOn4xx(t *testing.T) {
	t.Parallel()

	h := &sequenceHandler{codes: []int{400}}
	srv := httptest.NewServer(h)
	defer srv.Close()

	c := NewBotClient(srv.URL, discardLogger, nil,
		defaultCBCfg(),
		mkRetryCfg(5*time.Second, 10*time.Millisecond, 3, []int{500, 502, 503, 504}),
	)

	err := c.SendUpdate(context.Background(), update())
	require.Error(t, err, "expected error for 4xx")
	assert.Equal(t, 1, h.calls(), "retry must NOT happen for 4xx")
}

func TestTC2_3_ConstantBackoffInterval(t *testing.T) {
	t.Parallel()

	const backoff = 80 * time.Millisecond
	const attempts = 3

	var timestamps []time.Time
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		timestamps = append(timestamps, time.Now())
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := NewBotClient(srv.URL, discardLogger, nil,
		defaultCBCfg(),
		mkRetryCfg(5*time.Second, backoff, attempts, []int{503}),
	)

	_ = c.SendUpdate(context.Background(), update())

	require.Len(t, timestamps, attempts)

	for i := 1; i < len(timestamps); i++ {
		interval := timestamps[i].Sub(timestamps[i-1])
		assert.GreaterOrEqual(t, interval, backoff-50*time.Millisecond,
			"interval %d→%d too short", i, i+1)
		assert.Less(t, interval, backoff*3,
			"interval %d→%d too long (exponential backoff?)", i, i+1)
	}
}

func TestTC4_1_CircuitBreakerOpens(t *testing.T) {
	t.Parallel()

	h := &sequenceHandler{codes: []int{503, 503, 503, 503, 503, 503, 503, 503, 503, 503}}
	srv := httptest.NewServer(h)
	defer srv.Close()

	c := NewBotClient(srv.URL, discardLogger, nil,
		trippableCBCfg(10*time.Second),
		mkRetryCfg(5*time.Second, 0, 1, []int{503}),
	)

	for range 5 {
		_ = c.SendUpdate(context.Background(), update())
	}

	httpCallsBefore := h.calls()

	start := time.Now()
	err := c.SendUpdate(context.Background(), update())
	elapsed := time.Since(start)

	httpCallsAfter := h.calls()

	require.Error(t, err)
	assert.Equal(t, httpCallsBefore, httpCallsAfter, "OPEN: no new HTTP calls should be made")
	assert.Less(t, elapsed, 200*time.Millisecond, "OPEN: must return immediately without timeout")
}

func TestTC4_2_CircuitBreakerHalfOpenToClosed(t *testing.T) {
	t.Parallel()

	const waitDuration = 200 * time.Millisecond

	var callCount atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := callCount.Add(1)
		if n <= 5 {
			w.WriteHeader(http.StatusServiceUnavailable)
		} else {
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	c := NewBotClient(srv.URL, discardLogger, &nopFallback{},
		trippableCBCfg(waitDuration),
		mkRetryCfg(5*time.Second, 0, 1, []int{503}),
	)

	for range 5 {
		_ = c.SendUpdate(context.Background(), update())
	}

	time.Sleep(waitDuration + 50*time.Millisecond)

	err := c.SendUpdate(context.Background(), update())
	require.NoError(t, err, "probe in HALF-OPEN should succeed → CLOSED")

	err = c.SendUpdate(context.Background(), update())
	require.NoError(t, err, "CLOSED: subsequent call should succeed")
}

func TestTC4_3_CircuitBreakerHalfOpenToOpen(t *testing.T) {
	t.Parallel()

	const waitDuration = 200 * time.Millisecond

	var serverHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		serverHits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := NewBotClient(srv.URL, discardLogger, nil,
		trippableCBCfg(waitDuration),
		mkRetryCfg(5*time.Second, 0, 1, []int{503}),
	)

	upd := update()

	for range 5 {
		_ = c.SendUpdate(context.Background(), upd)
	}
	hitsAfterOpen := serverHits.Load()

	time.Sleep(waitDuration + 50*time.Millisecond)

	_ = c.SendUpdate(context.Background(), upd)
	hitsAfterProbe := serverHits.Load()

	assert.Equal(t, hitsAfterOpen+1, hitsAfterProbe, "probe in HALF-OPEN must reach the server")

	start := time.Now()
	err := c.SendUpdate(context.Background(), upd)
	elapsed := time.Since(start)
	hitsAfterOpen2 := serverHits.Load()

	require.ErrorIs(t, err, gobreaker.ErrOpenState, "CB back to OPEN: ErrOpenState expected")
	assert.Equal(t, hitsAfterProbe, hitsAfterOpen2, "CB in OPEN: no new HTTP calls")
	assert.Less(t, elapsed, 200*time.Millisecond, "CB in OPEN: must return immediately")
}

func TestTC5_1_FallbackToKafkaOnHTTPFailure(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	fb := &nopFallback{}
	c := NewBotClient(srv.URL, discardLogger, fb,
		trippableCBCfg(60*time.Second),
		mkRetryCfg(5*time.Second, 0, 1, []int{503}),
	)

	upd := update()

	for range 5 {
		err := c.SendUpdate(context.Background(), upd)
		require.NoError(t, err, "fallback must absorb errors while CB trips")
	}

	err := c.SendUpdate(context.Background(), upd)
	require.NoError(t, err, "CB OPEN: fallback must handle the update")
	assert.True(t, fb.called.Load(), "fallback publisher must have been called")
}

func TestTC5_1_FallbackErrorPropagated(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := NewBotClient(srv.URL, discardLogger, &errFallback{},
		trippableCBCfg(60*time.Second),
		mkRetryCfg(5*time.Second, 0, 1, []int{503}),
	)

	upd := update()

	for range 5 {
		_ = c.SendUpdate(context.Background(), upd)
	}

	err := c.SendUpdate(context.Background(), upd)
	require.Error(t, err, "both HTTP and Kafka failed: error must not be silently dropped")
	assert.Contains(t, err.Error(), "fallback failed")
}

func TestTC2_4_ExponentialBackoffInterval(t *testing.T) {
	t.Parallel()

	const baseDelay = 50 * time.Millisecond
	const attempts = 4

	var timestamps []time.Time
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		timestamps = append(timestamps, time.Now())
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := NewBotClient(srv.URL, discardLogger, nil,
		defaultCBCfg(),
		mkExponentialRetryCfg(5*time.Second, baseDelay, attempts, []int{503}),
	)

	_ = c.SendUpdate(context.Background(), update())

	require.Len(t, timestamps, attempts)

	// exponential: delay * 2^n (n=0,1,2,...)
	// interval[0→1] ≈ baseDelay * 2^0 = 50ms
	// interval[1→2] ≈ baseDelay * 2^1 = 100ms
	// interval[2→3] ≈ baseDelay * 2^2 = 200ms
	for i := 1; i < len(timestamps); i++ {
		expected := baseDelay * (1 << (i - 1))
		interval := timestamps[i].Sub(timestamps[i-1])
		assert.GreaterOrEqual(t, interval, expected-20*time.Millisecond,
			"interval %d→%d too short (expected ≥ %v, got %v)", i, i+1, expected, interval)
		// Must grow between retries — strictly greater than the previous interval
		if i >= 2 {
			prev := timestamps[i-1].Sub(timestamps[i-2])
			assert.Greater(t, interval, prev,
				"exponential backoff: interval %d→%d must be greater than %d→%d", i, i+1, i-1, i)
		}
	}
}

func TestCircuitBreakerOpenStateErrorWithoutFallback(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := NewBotClient(srv.URL, discardLogger, nil,
		trippableCBCfg(60*time.Second),
		mkRetryCfg(5*time.Second, 0, 1, []int{503}),
	)

	upd := update()

	for range 5 {
		_ = c.SendUpdate(context.Background(), upd)
	}

	err := c.SendUpdate(context.Background(), upd)
	require.Error(t, err)
	assert.ErrorIs(t, err, gobreaker.ErrOpenState)
}
