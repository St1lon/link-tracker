package stackoverflow

import (
	"encoding/json"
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

func newTestSOChecker(serverURL string) *Checker {
	return NewCheckerWithAPIBase("", serverURL, slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError})))
}

func makeAnswersBody(creationDate time.Time, body string) []byte {
	b, _ := json.Marshal(map[string]any{
		"items": []map[string]any{
			{
				"answer_id":     1,
				"creation_date": creationDate.Unix(),
				"body":          body,
				"owner":         map[string]any{"display_name": "Alice"},
			},
		},
	})
	return b
}

func emptyItemsBody() []byte {
	b, _ := json.Marshal(map[string]any{"items": []any{}})
	return b
}

func questionItemsBody(title string) []byte {
	b, _ := json.Marshal(map[string]any{
		"items": []map[string]any{{"title": title}},
	})
	return b
}

func soAPIHandler(t *testing.T, title string, answersBody, commentsBody []byte) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/answers"):
			w.Write(answersBody)
		case strings.Contains(r.URL.Path, "/comments"):
			w.Write(commentsBody)
		default:
			w.Write(questionItemsBody(title))
		}
	}
}

func TestStackOverflowChecker_Supports(t *testing.T) {
	t.Parallel()
	c := NewChecker("", slog.Default())

	assert.True(t, c.Supports("https://stackoverflow.com/questions/12345"))
	assert.True(t, c.Supports("https://stackoverflow.com/questions/12345/some-title"))
	assert.True(t, c.Supports("http://stackoverflow.com/questions/1"))

	assert.False(t, c.Supports("https://github.com/user/repo"))
	assert.False(t, c.Supports("https://stackoverflow.com/tags/go"))
	assert.False(t, c.Supports("not-a-url"))
}

func TestStackOverflowChecker_FirstCheck(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Fatal("при первом проходе запросы к API не нужны")
	}))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{URL: "https://stackoverflow.com/questions/123"}

	updated, _, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{})

	require.NoError(t, err)
	assert.False(t, updated)
	assert.False(t, link.LastChecked.IsZero())
}

func TestStackOverflowChecker_NewAnswer_NoTags(t *testing.T) {
	t.Parallel()

	newAnswerTime := time.Now().Add(time.Hour)
	srv := httptest.NewServer(soAPIHandler(t, "How to Go?", makeAnswersBody(newAnswerTime, "some answer body"), emptyItemsBody()))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, description, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{})

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Contains(t, description, "123")
	assert.Contains(t, description, "How to Go?")
	assert.Contains(t, description, "Alice")
}

func TestStackOverflowChecker_NewAnswer_TagFoundInBody(t *testing.T) {
	t.Parallel()

	newAnswerTime := time.Now().Add(time.Hour)
	srv := httptest.NewServer(soAPIHandler(t, "Title", makeAnswersBody(newAnswerTime, "You should use golang goroutines here"), emptyItemsBody()))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, description, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{Tags: []string{"golang"}})

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Contains(t, description, "golang")
}

func TestStackOverflowChecker_NewAnswer_TagNotInBody(t *testing.T) {
	t.Parallel()

	newAnswerTime := time.Now().Add(time.Hour)
	srv := httptest.NewServer(soAPIHandler(t, "Title", makeAnswersBody(newAnswerTime, "This is about Python, not about the topic you want"), emptyItemsBody()))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, description, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{Tags: []string{"golang"}})

	require.NoError(t, err)
	assert.False(t, updated)
	assert.Empty(t, description)
}

func TestStackOverflowChecker_OldAnswer_Ignored(t *testing.T) {
	t.Parallel()

	oldAnswerTime := time.Now().Add(-2 * time.Hour)
	srv := httptest.NewServer(soAPIHandler(t, "Title", makeAnswersBody(oldAnswerTime, "golang is great"), emptyItemsBody()))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, description, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{Tags: []string{"golang"}})

	require.NoError(t, err)
	assert.False(t, updated)
	assert.Empty(t, description)
}

func TestStackOverflowChecker_NoAnswers(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(soAPIHandler(t, "Title", emptyItemsBody(), emptyItemsBody()))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, description, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{})

	require.NoError(t, err)
	assert.False(t, updated)
	assert.Empty(t, description)
}

func TestStackOverflowChecker_ServerError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	_, _, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestStackOverflowChecker_TagSearch_CaseInsensitive(t *testing.T) {
	t.Parallel()

	newAnswerTime := time.Now().Add(time.Hour)
	srv := httptest.NewServer(soAPIHandler(t, "T", makeAnswersBody(newAnswerTime, "You should use GOLANG here"), emptyItemsBody()))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, _, err := checker.CheckUpdate(t.Context(), link, domain.CheckOptions{Tags: []string{"golang"}})

	require.NoError(t, err)
	assert.True(t, updated, "поиск по тегу должен быть без учёта регистра")
}
