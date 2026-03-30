package checker

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

// ─────────────────────────────────────────────────────────────────
// Вспомогательная инфраструктура
// ─────────────────────────────────────────────────────────────────

// redirectTransport — кастомный http.RoundTripper.
// Чекеры хардкодят хост ("api.github.com", "api.stackexchange.com").
// Этот транспорт перехватывает каждый исходящий запрос и подменяет
// хост и схему на адрес локального тестового сервера, оставляя путь нетронутым.
// Так реальный HTTP-клиент чекера думает, что идёт на боевой API,
// а на самом деле попадает на httptest.Server.
type redirectTransport struct {
	base string // "http://127.0.0.1:<PORT>"
}

func (t *redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	target, _ := url.Parse(t.base)
	req2.URL.Scheme = target.Scheme
	req2.URL.Host = target.Host
	return http.DefaultTransport.RoundTrip(req2)
}

// newTestGithubChecker создаёт GithubChecker, который шлёт все запросы на serverURL.
func newTestGithubChecker(serverURL string) *GithubChecker {
	c := NewGithubChecker("", slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError})))
	c.httpClient = &http.Client{Transport: &redirectTransport{base: serverURL}}
	return c
}

// ─────────────────────────────────────────────────────────────────
// Supports
// ─────────────────────────────────────────────────────────────────

func TestGithubChecker_Supports(t *testing.T) {
	t.Parallel()
	c := NewGithubChecker("", slog.Default())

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

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"updated_at": time.Now().Format(time.RFC3339)})
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{URL: "https://github.com/user/repo"}

	updated, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{})

	require.NoError(t, err)
	// При первой проверке (LastChecked.IsZero()) не уведомляем, только сохраняем дату
	assert.False(t, updated)
	assert.False(t, link.LastChecked.IsZero())
}

func TestGithubChecker_CheckRepo_UpdateDetected(t *testing.T) {
	t.Parallel()

	futureTime := time.Now().Add(time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"updated_at": futureTime.Format(time.RFC3339)})
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour), // futureTime > LastUpdated → обновление
	}

	updated, description, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{})

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Contains(t, description, "user/repo")
}

func TestGithubChecker_CheckRepo_NoUpdate(t *testing.T) {
	t.Parallel()

	pastTime := time.Now().Add(-2 * time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"updated_at": pastTime.Format(time.RFC3339)})
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{})

	require.NoError(t, err)
	assert.False(t, updated)
}

func TestGithubChecker_CheckRepo_NotFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{URL: "https://github.com/user/repo"}

	_, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestGithubChecker_CheckRepo_ServerError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{URL: "https://github.com/user/repo"}

	_, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestGithubChecker_CheckIssues_FirstCheck(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]any{
			{"title": "Fix bug", "updated_at": time.Now().Format(time.RFC3339)},
		})
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL: "https://github.com/user/repo",
	}

	updated, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{Filters: []string{"bug"}})

	require.NoError(t, err)
	assert.False(t, updated)
	assert.False(t, link.LastChecked.IsZero())
}

func TestGithubChecker_CheckIssues_IssuesFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(t, r.URL.RawQuery, "labels=bug")

		json.NewEncoder(w).Encode([]map[string]any{
			{"title": "Fix bug", "updated_at": time.Now().Format(time.RFC3339)},
		})
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, description, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{Filters: []string{"bug"}})

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Contains(t, description, "user/repo")
}

func TestGithubChecker_CheckIssues_NoIssues(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]any{})
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://github.com/user/repo",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{Filters: []string{"enhancement"}})

	require.NoError(t, err)
	assert.False(t, updated)
}

func TestGithubChecker_CheckIssues_RepoNotFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	checker := newTestGithubChecker(srv.URL)
	link := &domain.Link{
		URL: "https://github.com/user/repo",
	}

	_, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{Filters: []string{"bug"}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}
