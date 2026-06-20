package stackoverflow

import (
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
)

const defaultHTTPClientTimeout = 10 * time.Second

var stackoverflowRegexp = regexp.MustCompile(`^https?://stackoverflow\.com/questions/(\d+)`)

var htmlTagRE = regexp.MustCompile(`(?s)<[^>]+>`)

func stripHTML(s string) string {
	s = htmlTagRE.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(s), " ")
}

type Checker struct {
	fetcher Fetcher
	logger  *slog.Logger
}

func NewChecker(apiKey string, logger *slog.Logger) *Checker {
	return NewCheckerWithAPIBase(apiKey, "", logger)
}

func NewCheckerWithAPIBase(apiKey, apiBase string, logger *slog.Logger) *Checker {
	hc := &http.Client{Timeout: defaultHTTPClientTimeout}
	fetcher := newHTTPFetcher(hc, apiKey, stackExchangeRoot(apiBase))
	return NewCheckerWithFetcher(fetcher, logger)
}

func NewCheckerWithConfig(apiKey, apiBase string, logger *slog.Logger, cfg sharedhttp.ResilientConfig) *Checker {
	hc := &http.Client{}
	doer := sharedhttp.NewResilientDoer(hc, cfg)
	fetcher := newHTTPFetcher(doer, apiKey, stackExchangeRoot(apiBase))
	return NewCheckerWithFetcher(fetcher, logger)
}

func NewCheckerWithFetcher(fetcher Fetcher, logger *slog.Logger) *Checker {
	return &Checker{fetcher: fetcher, logger: logger}
}

func stackExchangeRoot(apiBase string) string {
	if strings.TrimSpace(apiBase) != "" {
		return strings.TrimSuffix(strings.TrimSpace(apiBase), "/")
	}
	return "https://api.stackexchange.com"
}

func (c *Checker) Supports(url string) bool {
	return stackoverflowRegexp.MatchString(url)
}
