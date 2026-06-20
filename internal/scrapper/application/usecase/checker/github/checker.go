package github

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

const defaultHTTPClientTimeout = 10 * time.Second

var githubRepoRegexp = regexp.MustCompile(`^https?://github\.com/([^/]+)/([^/]+?)(?:\.git)?(?:/.*)?$`)

type Checker struct {
	fetcher Fetcher
	logger  *slog.Logger
}

func NewChecker(token string, logger *slog.Logger) *Checker {
	return NewCheckerWithAPIBase(token, "", logger)
}

func NewCheckerWithAPIBase(token, apiBase string, logger *slog.Logger) *Checker {
	hc := &http.Client{Timeout: defaultHTTPClientTimeout}
	fetcher := newHTTPFetcher(hc, token, resolveAPIRoot(apiBase))
	return NewCheckerWithFetcher(fetcher, logger)
}

func NewCheckerWithConfig(token, apiBase string, logger *slog.Logger, cfg sharedhttp.ResilientConfig) *Checker {
	hc := &http.Client{}
	doer := sharedhttp.NewResilientDoer(hc, cfg)
	fetcher := newHTTPFetcher(doer, token, resolveAPIRoot(apiBase))
	return NewCheckerWithFetcher(fetcher, logger)
}

func NewCheckerWithFetcher(fetcher Fetcher, logger *slog.Logger) *Checker {
	return &Checker{
		fetcher: fetcher,
		logger:  logger,
	}
}

func resolveAPIRoot(apiBase string) string {
	if strings.TrimSpace(apiBase) != "" {
		return strings.TrimSuffix(strings.TrimSpace(apiBase), "/")
	}
	return "https://api.github.com"
}

func (c *Checker) Supports(url string) bool {
	return githubRepoRegexp.MatchString(url)
}

func (c *Checker) CheckUpdate(ctx context.Context, link *domain.Link, options domain.CheckOptions) (bool, string, error) {
	owner, repo, err := parseGithubURL(string(link.URL))
	if err != nil {
		return false, "", err
	}

	if link.LastChecked.IsZero() {
		_, _, checkErr := c.checkIssues(ctx, link, owner, repo, options.Filters, link.LastUpdated)
		if checkErr != nil {
			return false, "", checkErr
		}
		return false, "", nil
	}

	since := link.LastUpdated

	issuesUpdated, issuesMsg, err := c.checkIssues(ctx, link, owner, repo, options.Filters, since)
	if err != nil {
		return false, "", err
	}

	prUpdated, prMsg, err := c.checkPullRequests(ctx, link, owner, repo, options.Filters, since)
	if err != nil {
		return false, "", err
	}

	switch {
	case issuesUpdated && prUpdated:
		return true, strings.TrimSpace(issuesMsg) + "\n\n" + strings.TrimSpace(prMsg), nil
	case issuesUpdated:
		return true, issuesMsg, nil
	case prUpdated:
		return true, prMsg, nil
	default:
		return false, "", nil
	}
}
