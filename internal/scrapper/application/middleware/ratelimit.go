package middleware

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type ipEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type ipLimiter struct {
	mu      sync.Mutex
	entries map[string]*ipEntry
	rps     rate.Limit
	burst   int
	ttl     time.Duration
}

func newIPLimiter(ctx context.Context, rps float64, burst int, ipTTL, cleanupInterval time.Duration) *ipLimiter {
	il := &ipLimiter{
		entries: make(map[string]*ipEntry),
		rps:     rate.Limit(rps),
		burst:   burst,
		ttl:     ipTTL,
	}
	go il.cleanupLoop(ctx, cleanupInterval)
	return il
}

// get возвращает лимитер для IP и обновляет lastSeen.
func (il *ipLimiter) get(ip string) *rate.Limiter {
	il.mu.Lock()
	defer il.mu.Unlock()

	e, ok := il.entries[ip]
	if !ok {
		e = &ipEntry{limiter: rate.NewLimiter(il.rps, il.burst)}
		il.entries[ip] = e
	}
	e.lastSeen = time.Now()
	return e.limiter
}

func (il *ipLimiter) cleanupLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			il.cleanup()
		}
	}
}

func (il *ipLimiter) cleanup() {
	deadline := time.Now().Add(-il.ttl)
	il.mu.Lock()
	defer il.mu.Unlock()
	for ip, e := range il.entries {
		if e.lastSeen.Before(deadline) {
			delete(il.entries, ip)
		}
	}
}

func RateLimitMiddleware(
	ctx context.Context,
	rps float64,
	burst int,
	ipTTL time.Duration,
	cleanupInterval time.Duration,
	logger *slog.Logger,
) func(http.Handler) http.Handler {
	il := newIPLimiter(ctx, rps, burst, ipTTL, cleanupInterval)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			if !il.get(ip).Allow() {
				logger.Warn("rate limit exceeded",
					slog.String("ip", ip),
					slog.String("path", r.URL.Path))
				http.Error(w,
					`{"code":"RATE_LIMIT_EXCEEDED","description":"Too Many Requests"}`,
					http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
