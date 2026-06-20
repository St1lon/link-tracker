package observability

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/client_golang/prometheus/push"
	"go.uber.org/fx"
)

const (
	ScopeDatabase       = "database"
	ScopeExternalSource = "external_source"
	ScopeLLMAgent       = "llm_agent"
	ScopeTelegram       = "telegram_command"
	ScopeScrapperSync   = "scrapper_sync_api"
	ScopeScrapperAsync  = "scrapper_async_api"
)

const (
	metricsServerReadHeaderTimeout = 5 * time.Second
	metricsServerReadTimeout       = 10 * time.Second
	metricsServerWriteTimeout      = 10 * time.Second
	metricsServerIdleTimeout       = 30 * time.Second
	defaultPushGatewayInterval     = 15 * time.Second
	millisecondsPerSecond          = 1000.0
)

type Metrics struct {
	appName string
	appType string

	registry *prometheus.Registry

	HTTPRequests     *prometheus.CounterVec
	HTTPDuration     *prometheus.HistogramVec
	APIRequests      *prometheus.CounterVec
	LinksOnTrack     *prometheus.GaugeVec
	RequestDuration  *prometheus.HistogramVec
	CommandRequests  *prometheus.CounterVec
	CommandDuration  *prometheus.HistogramVec
	SentNotification prometheus.Counter
	TelegramRequests *prometheus.CounterVec
}

func NewMetrics(appName, appType string) *Metrics {
	constLabels := prometheus.Labels{
		"application": appName,
		"app_type":    appType,
	}
	registry := prometheus.NewRegistry()
	m := &Metrics{
		appName:  appName,
		appType:  appType,
		registry: registry,
		HTTPRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "http_requests_total",
			Help:        "Total number of HTTP requests processed by the application.",
			ConstLabels: constLabels,
		}, []string{"method", "path", "status"}),
		HTTPDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:        "http_request_duration_seconds",
			Help:        "HTTP request processing duration in seconds.",
			Buckets:     prometheus.DefBuckets,
			ConstLabels: constLabels,
		}, []string{"method", "path", "status"}),
		APIRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "api_requests_total",
			Help:        "Total number of API requests by source.",
			ConstLabels: constLabels,
		}, []string{"source"}),
		LinksOnTrack: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name:        "links_on_track_total",
			Help:        "Number of links currently tracked in the database.",
			ConstLabels: constLabels,
		}, []string{"tracked_source"}),
		RequestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:        "request_duration_ms_total",
			Help:        "Duration of Scrapper operations in milliseconds.",
			Buckets:     []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000, 30000},
			ConstLabels: constLabels,
		}, []string{"scope", "scope_type"}),
		CommandRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "command_requests_total",
			Help:        "Total number of bot commands by command and request type.",
			ConstLabels: constLabels,
		}, []string{"command", "request_type"}),
		CommandDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:        "command_duration_ms_total",
			Help:        "Duration of Bot command and Scrapper API operations in milliseconds.",
			Buckets:     []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000, 30000},
			ConstLabels: constLabels,
		}, []string{"scope", "scope_type"}),
		SentNotification: prometheus.NewCounter(prometheus.CounterOpts{
			Name:        "sent_notification_total",
			Help:        "Total number of notifications sent by Bot.",
			ConstLabels: constLabels,
		}),
		TelegramRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name:        "telegram_requests_total",
			Help:        "Total number of incoming Telegram updates handled by Bot.",
			ConstLabels: constLabels,
		}, []string{"request_type"}),
	}

	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m.HTTPRequests,
		m.HTTPDuration,
		m.APIRequests,
		m.LinksOnTrack,
		m.RequestDuration,
		m.CommandRequests,
		m.CommandDuration,
		m.SentNotification,
		m.TelegramRequests,
	)

	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) InstrumentHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isMetricsNoise(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()
		ww := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(ww, r)

		status := strconv.Itoa(ww.status)
		path := routePattern(r)
		m.HTTPRequests.WithLabelValues(r.Method, path, status).Inc()
		m.HTTPDuration.WithLabelValues(r.Method, path, status).Observe(time.Since(start).Seconds())
	})
}

func (m *Metrics) ObserveRequestDuration(scope, scopeType string, startedAt time.Time) {
	m.RequestDuration.WithLabelValues(scope, scopeType).Observe(sinceMs(startedAt))
}

func (m *Metrics) ObserveCommandDuration(scope, scopeType string, startedAt time.Time) {
	m.CommandDuration.WithLabelValues(scope, scopeType).Observe(sinceMs(startedAt))
}

func (m *Metrics) StartMetricsServer(lifecycle fx.Lifecycle, logger *slog.Logger, port string) {
	if strings.TrimSpace(port) == "" {
		return
	}

	r := http.NewServeMux()
	r.Handle("/metrics", m.Handler())
	r.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: metricsServerReadHeaderTimeout,
		ReadTimeout:       metricsServerReadTimeout,
		WriteTimeout:      metricsServerWriteTimeout,
		IdleTimeout:       metricsServerIdleTimeout,
	}

	lifecycle.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				logger.Info("metrics server started", slog.String("addr", server.Addr), slog.String("app", m.appName))
				if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Error("metrics server error", slog.String("error", err.Error()))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return server.Shutdown(ctx)
		},
	})
}

func (m *Metrics) StartPushGateway(lifecycle fx.Lifecycle, logger *slog.Logger, gatewayURL string, interval time.Duration) {
	if strings.TrimSpace(gatewayURL) == "" {
		return
	}
	if interval <= 0 {
		interval = defaultPushGatewayInterval
	}
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}

	ctx, cancel := context.WithCancel(context.Background())
	lifecycle.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				ticker := time.NewTicker(interval)
				defer ticker.Stop()
				for {
					if err := m.push(gatewayURL, hostname); err != nil {
						logger.Warn("failed to push metrics", slog.String("url", gatewayURL), slog.String("error", err.Error()))
					}
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
					}
				}
			}()
			return nil
		},
		OnStop: func(context.Context) error {
			cancel()
			return nil
		},
	})
}

func (m *Metrics) push(gatewayURL, hostname string) error {
	return push.New(gatewayURL, m.appName+"_push").
		Gatherer(m.registry).
		Grouping("instance", hostname).
		Push()
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func routePattern(r *http.Request) string {
	if rc := chi.RouteContext(r.Context()); rc != nil {
		if pattern := rc.RoutePattern(); pattern != "" {
			return pattern
		}
	}
	return r.URL.Path
}

func isMetricsNoise(path string) bool {
	return path == "/metrics" || path == "/health"
}

func sinceMs(startedAt time.Time) float64 {
	return float64(time.Since(startedAt).Microseconds()) / millisecondsPerSecond
}

func ListenAddr(port string) string {
	if strings.TrimSpace(port) == "" {
		return ""
	}
	return net.JoinHostPort("", port)
}
