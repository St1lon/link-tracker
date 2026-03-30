package checker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

var githubRepoRegexp = regexp.MustCompile(`^https?://github\.com/([^/]+)/([^/]+?)(?:\.git)?(?:/.*)?$`)

type GithubChecker struct {
	httpClient *http.Client
	token      string
	logger     *slog.Logger
}

func NewGithubChecker(token string, logger *slog.Logger) *GithubChecker {
	return &GithubChecker{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		token:      token,
		logger:     logger,
	}
}

func (c *GithubChecker) Supports(url string) bool {
	return githubRepoRegexp.MatchString(url)
}

func (c *GithubChecker) CheckUpdate(ctx context.Context, link *domain.Link, options domain.CheckOptions) (bool, string, error) {
	owner, repo, err := parseGithubURL(string(link.URL))
	if err != nil {
		return false, "", err
	}

	// Если у ссылки есть фильтры (labels) — ищем новые/обновлённые issues по ним.
	// Иначе — старое поведение: проверяем дату обновления самого репозитория.
	if len(options.Filters) > 0 {
		return c.checkIssues(ctx, link, owner, repo, options.Filters)
	}
	return c.checkRepo(ctx, link, owner, repo)
}

// checkRepo — старое поведение: смотрим поле updated_at репозитория.
func (c *GithubChecker) checkRepo(ctx context.Context, link *domain.Link, owner, repo string) (bool, string, error) {
	updatedAt, err := c.fetchUpdatedAt(ctx, owner, repo)
	if err != nil {
		return false, "", err
	}

	if link.LastChecked.IsZero() {
		link.LastChecked = time.Now()
		link.LastUpdated = updatedAt
		return false, "", nil
	}

	link.LastChecked = time.Now()
	if !updatedAt.After(link.LastUpdated) {
		return false, "", nil
	}

	link.LastUpdated = updatedAt
	description := fmt.Sprintf("Обновление в репозитории %s/%s", owner, repo)
	return true, description, nil
}

// checkIssues — новое поведение: ищем issues с нужными labels, обновлённые после LastUpdated.
func (c *GithubChecker) checkIssues(ctx context.Context, link *domain.Link, owner, repo string, filters []string) (bool, string, error) {
	// since=... заставляет GitHub вернуть только issues, обновлённые ПОСЛЕ этой даты
	sinceStr := ""
	if !link.LastUpdated.IsZero() {
		sinceStr = link.LastUpdated.UTC().Format(time.RFC3339)
	}

	issues, err := c.fetchIssues(ctx, owner, repo, filters, sinceStr)
	if err != nil {
		return false, "", err
	}

	if link.LastChecked.IsZero() {
		link.LastChecked = time.Now()
		link.LastUpdated = time.Now()
		return false, "", nil
	}

	link.LastChecked = time.Now()
	if len(issues) == 0 {
		return false, "", nil
	}

	link.LastUpdated = time.Now()
	description := fmt.Sprintf("Новые issues в репозитории %s/%s", owner, repo)
	return true, description, nil
}

type githubIssue struct {
	Title     string    `json:"title"`
	UpdatedAt time.Time `json:"updated_at"`
}

// fetchIssues запрашивает issues с заданными labels, опционально фильтруя по дате.
func (c *GithubChecker) fetchIssues(ctx context.Context, owner, repo string, filters []string, since string) ([]githubIssue, error) {
	params := url.Values{}
	params.Set("state", "all")
	params.Set("labels", strings.Join(filters, ","))
	if since != "" {
		params.Set("since", since)
	}
	u := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues?%s", owner, repo, params.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("repository %s/%s not found", owner, repo)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github API returned status %d", resp.StatusCode)
	}

	var issues []githubIssue
	if err := json.NewDecoder(resp.Body).Decode(&issues); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return issues, nil
}

func (c *GithubChecker) fetchUpdatedAt(ctx context.Context, owner, repo string) (time.Time, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return time.Time{}, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return time.Time{}, fmt.Errorf("github request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return time.Time{}, fmt.Errorf("repository %s/%s not found", owner, repo)
	}
	if resp.StatusCode != http.StatusOK {
		return time.Time{}, fmt.Errorf("github API returned status %d", resp.StatusCode)
	}

	var repoInfo struct {
		UpdatedAt time.Time `json:"updated_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&repoInfo); err != nil {
		return time.Time{}, fmt.Errorf("decode response: %w", err)
	}
	return repoInfo.UpdatedAt, nil
}

func parseGithubURL(rawURL string) (owner, repo string, err error) {
	matches := githubRepoRegexp.FindStringSubmatch(rawURL)
	if len(matches) < 3 {
		return "", "", fmt.Errorf("cannot parse github url: %s", rawURL)
	}
	return matches[1], matches[2], nil
}
