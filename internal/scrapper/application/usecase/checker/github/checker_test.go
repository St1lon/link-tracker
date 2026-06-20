package github

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

// newTestGithubChecker создаёт Checker, который шлёт все запросы на serverURL.
func newTestGithubChecker(serverURL string) *Checker {
	return NewCheckerWithAPIBase("", serverURL, slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError})))
}

// ─────────────────────────────────────────────────────────────────
// Supports
// ─────────────────────────────────────────────────────────────────

func TestGithubChecker_Supports(t *testing.T) {
	t.Parallel()
	c := NewChecker("", slog.Default())

	assert.True(t, c.Supports("https://github.com/user/repo"))
	assert.True(t, c.Supports("http://github.com/user/repo.git"))
	assert.True(t, c.Supports("https://github.com/user/repo/issues"))

	assert.False(t, c.Supports("https://stackoverflow.com/questions/1"))
	assert.False(t, c.Supports("https://google.com"))
	assert.False(t, c.Supports("not-a-url"))
}

// ─────────────────────────────────────────────────────────────────
// CheckUpdate — без фильтров (checkRepo)
// ─────────────────────────────────────────────────────────────────

func TestGithubChecker_CheckRepo_FirstCheck(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"updated_at": time.Now().Format(time.RFC3339)})
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{URL: "https://github.com/user/repo"}

	updated, _, err := checkRepo(t.Context(), checker, link, "user", "repo")

	require.NoError(t, err)
	// При первой проверке (LastChecked.IsZero()) не уведомляем, только сохраняем дату
	assert.False(t, updated)
	assert.False(t, link.LastChecked.IsZero())
}

func TestGithubChecker_CheckRepo_UpdateDetected(t *testing.T) {
	t.Parallel()

	futureTime := time.Now().Add(time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"updated_at": futureTime.Format(time.RFC3339)})
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour), // futureTime > LastUpdated → обновление
	}

	updated, description, err := checkRepo(t.Context(), checker, link, "user", "repo")

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Contains(t, description, "user/repo")
}

func TestGithubChecker_CheckRepo_NoUpdate(t *testing.T) {
	t.Parallel()

	pastTime := time.Now().Add(-2 * time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"updated_at": pastTime.Format(time.RFC3339)})
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, _, err := checkRepo(t.Context(), checker, link, "other-user", "other-repo")

	require.NoError(t, err)
	assert.False(t, updated)
}

func TestGithubChecker_CheckRepo_NotFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{URL: "https://github.com/user/repo"}

	_, _, err := checkRepo(t.Context(), checker, link, "user", "repo")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestGithubChecker_CheckRepo_ServerError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{URL: "https://github.com/user/repo"}

	_, _, err := checkRepo(t.Context(), checker, link, "user", "repo")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestGithubChecker_CheckIssues_FirstCheck(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/user/repo/issues":
			json.NewEncoder(w).Encode([]map[string]any{
				{"number": 1, "title": "Fix bug", "created_at": time.Now().Format(time.RFC3339), "updated_at": time.Now().Format(time.RFC3339)},
			})
		case "/repos/user/repo/pulls":
			json.NewEncoder(w).Encode([]map[string]any{})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL: "https://github.com/user/repo",
	}

	updated, _, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{Filters: []string{"bug"}})

	require.NoError(t, err)
	assert.False(t, updated)
	assert.False(t, link.LastChecked.IsZero())
}

func TestGithubChecker_CheckIssues_IssuesFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/user/repo/issues":
			assert.Contains(t, r.URL.RawQuery, "labels=bug")
			json.NewEncoder(w).Encode([]map[string]any{
				{"number": 1, "title": "Fix bug", "created_at": time.Now().Format(time.RFC3339), "updated_at": time.Now().Format(time.RFC3339)},
			})
		case "/repos/user/repo/pulls":
			json.NewEncoder(w).Encode([]map[string]any{})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, description, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{Filters: []string{"bug"}})

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Contains(t, description, "user/repo")
}

func TestGithubChecker_CheckIssues_FiltersOldByCreatedAt(t *testing.T) {
	t.Parallel()

	oldTime := time.Now().Add(-2 * time.Hour)
	newTime := time.Now()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/user/repo/issues":
			json.NewEncoder(w).Encode([]map[string]any{
				{"number": 5, "title": "old", "created_at": oldTime.Format(time.RFC3339)},
				{"number": 7, "title": "new", "created_at": newTime.Format(time.RFC3339)},
			})
		case "/repos/user/repo/pulls":
			json.NewEncoder(w).Encode([]map[string]any{})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-1500 * time.Second), // Between old and new
	}

	updated, description, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{Filters: []string{"bug"}})

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Contains(t, description, "new")
	assert.NotContains(t, description, "old")
}

func TestGithubChecker_CheckIssues_NoIssues(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/user/repo/issues", "/repos/user/repo/pulls":
			json.NewEncoder(w).Encode([]map[string]any{})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, _, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{Filters: []string{"enhancement"}})

	require.NoError(t, err)
	assert.False(t, updated)
}

func TestGithubChecker_CheckPR_IgnoresOldPulls(t *testing.T) {
	t.Parallel()

	oldPR := time.Now().Add(-48 * time.Hour)
	watermark := time.Now().Add(-time.Hour)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/user/repo/issues":
			json.NewEncoder(w).Encode([]map[string]any{})
		case "/repos/user/repo/pulls":
			json.NewEncoder(w).Encode([]map[string]any{
				{
					"title":      "Old PR",
					"created_at": oldPR.Format(time.RFC3339),
					"updated_at": oldPR.Format(time.RFC3339),
					"body":       "description",
					"user":       map[string]any{"login": "someone"},
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: time.Now().Add(-2 * time.Hour),
		LastUpdated: watermark,
	}

	updated, description, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{})

	require.NoError(t, err)
	assert.False(t, updated, "PR создан раньше watermark — уведомления быть не должно")
	assert.Empty(t, strings.TrimSpace(description))
}

func TestGithubChecker_CheckIssues_RepoNotFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL: "https://github.com/user/repo",
	}

	_, _, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{Filters: []string{"bug"}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestGithubChecker_CheckUpdate_IssueAndPRInSameCycle_BothIncluded(t *testing.T) {
	t.Parallel()

	base := time.Date(2024, 8, 15, 10, 0, 0, 0, time.UTC)
	issueCreated := base.Add(1 * time.Hour)
	prCreated := base.Add(30 * time.Minute)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/user/repo/issues":
			json.NewEncoder(w).Encode([]map[string]any{
				{
					"number":     11,
					"title":      "New Issue",
					"created_at": issueCreated.Format(time.RFC3339),
					"updated_at": issueCreated.Format(time.RFC3339),
					"body":       "issue body",
					"user":       map[string]any{"login": "issue-author"},
				},
				{
					"number":       12,
					"title":        "New PR",
					"created_at":   prCreated.Format(time.RFC3339),
					"updated_at":   prCreated.Format(time.RFC3339),
					"body":         "pr body",
					"pull_request": map[string]any{"url": "https://api.github.com/repos/user/repo/pulls/12"},
					"user":         map[string]any{"login": "pr-author"},
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: base.Add(-time.Minute),
		LastUpdated: base,
	}

	updated, description, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{})

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Contains(t, description, "Новые issues")
	assert.Contains(t, description, "New Issue")
	assert.Contains(t, description, "Новые PR")
	assert.Contains(t, description, "New PR")
}

func TestGithubChecker_CheckIssues_DoesNotTreatPRAsIssue(t *testing.T) {
	t.Parallel()

	base := time.Date(2024, 8, 15, 10, 0, 0, 0, time.UTC)
	prAsIssueCreated := base.Add(1 * time.Hour)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/user/repo/issues":
			assert.Contains(t, r.URL.RawQuery, "labels=bug")
			json.NewEncoder(w).Encode([]map[string]any{
				{
					"number":       42,
					"title":        "PR returned by /issues",
					"created_at":   prAsIssueCreated.Format(time.RFC3339),
					"updated_at":   prAsIssueCreated.Format(time.RFC3339),
					"body":         "this is pull request",
					"pull_request": map[string]any{"url": "https://api.github.com/repos/user/repo/pulls/42"},
					"user":         map[string]any{"login": "dev"},
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: base.Add(-time.Minute),
		LastUpdated: base,
	}

	updated, description, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{Filters: []string{"bug"}})

	require.NoError(t, err)
	assert.True(t, updated)
	assert.NotContains(t, description, "Новые issues")
	assert.Contains(t, description, "Новые PR")
	assert.Contains(t, description, "PR returned by /issues")
}

func checkRepo(ctx context.Context, c *Checker, link *domain.Link, owner, repo string) (bool, string, error) {
	updatedAt, err := c.fetcher.FetchUpdatedAt(ctx, owner, repo)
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
	description := fmt.Sprintf("Обновление в репозитории %s/%s\n", owner, repo)
	return true, description, nil
}
