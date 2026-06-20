package application

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/fx"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/observability"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/scheduler"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	infradb "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
)

const (
	appNameScrapper     = "scrapper"
	appTypeScrapper     = "scrapper"
	linksGaugeInterval  = 15 * time.Second
	linksGaugePageSize  = 500
	pushGatewayInterval = 15 * time.Second
	sourceGitHub        = "github.com"
	sourceStackOverflow = "stackoverflow.com"
	sourceStackExchange = "stackexchange.com"
	sourceUnknown       = "unknown"
)

func ProvideMetrics(_ *infradb.Config) *observability.Metrics {
	return observability.NewMetrics(appNameScrapper, appTypeScrapper)
}

type measuredChecker struct {
	next    scheduler.LinkChecker
	metrics *observability.Metrics
}

func (c measuredChecker) Supports(rawURL string) bool {
	return c.next.Supports(rawURL)
}

func (c measuredChecker) CheckUpdate(ctx context.Context, link *domain.Link, options domain.CheckOptions) (bool, string, error) {
	start := time.Now()
	updated, description, err := c.next.CheckUpdate(ctx, link, options)
	source := sourceFromURLString("")
	if link != nil {
		source = sourceFromURLString(string(link.URL))
	}
	c.metrics.ObserveRequestDuration(observability.ScopeExternalSource, source, start)
	return updated, description, err
}

func measuredCheckers(checkers []scheduler.LinkChecker, metrics *observability.Metrics) []scheduler.LinkChecker {
	result := make([]scheduler.LinkChecker, 0, len(checkers))
	for _, checker := range checkers {
		result = append(result, measuredChecker{next: checker, metrics: metrics})
	}
	return result
}

func setupScrapperMetrics(p ServerParams) {
	p.Metrics.StartMetricsServer(p.Lifecycle, p.Logger, p.Config.MetricsPort)
	p.Metrics.StartPushGateway(p.Lifecycle, p.Logger, p.Config.PushgatewayURL, pushGatewayInterval)
	setupTrackedLinksGauge(p.Lifecycle, p.Logger, p.LinkRepo, p.Metrics)
}

func setupTrackedLinksGauge(lifecycle fx.Lifecycle, logger *slog.Logger, repo domain.LinkRepository, metrics *observability.Metrics) {
	ctx, cancel := context.WithCancel(context.Background())
	lifecycle.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				ticker := time.NewTicker(linksGaugeInterval)
				defer ticker.Stop()
				for {
					refreshTrackedLinksGauge(ctx, logger, repo, metrics)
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

func apiRequestSourceMiddleware(metrics *observability.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/metrics" && r.URL.Path != "/health" {
				source := strings.TrimSpace(r.Header.Get("X-Source"))
				if source == "" {
					source = "external"
				}
				metrics.APIRequests.WithLabelValues(source).Inc()
			}
			next.ServeHTTP(w, r)
		})
	}
}

func refreshTrackedLinksGauge(ctx context.Context, logger *slog.Logger, repo domain.LinkRepository, metrics *observability.Metrics) {
	counts := map[string]float64{
		sourceGitHub:        0,
		sourceStackOverflow: 0,
	}

	offset := 0
	for {
		links, err := repo.GetAllPaginated(ctx, linksGaugePageSize, offset)
		if err != nil {
			logger.Warn("failed to refresh tracked links gauge", slog.String("error", err.Error()))
			return
		}
		if len(links) == 0 {
			break
		}
		for _, link := range links {
			if link == nil {
				continue
			}
			counts[sourceFromURLString(string(link.URL))]++
		}
		offset += len(links)
		if len(links) < linksGaugePageSize {
			break
		}
	}

	metrics.LinksOnTrack.Reset()
	for source, count := range counts {
		metrics.LinksOnTrack.WithLabelValues(source).Set(count)
	}
}

func sourceFromURLString(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return sourceUnknown
	}
	host := strings.ToLower(parsed.Hostname())
	switch {
	case host == sourceGitHub || strings.HasSuffix(host, "."+sourceGitHub):
		return sourceGitHub
	case host == sourceStackOverflow || strings.HasSuffix(host, "."+sourceStackOverflow):
		return sourceStackOverflow
	case host == sourceStackExchange || strings.HasSuffix(host, "."+sourceStackExchange):
		return sourceStackOverflow
	default:
		return sourceUnknown
	}
}
