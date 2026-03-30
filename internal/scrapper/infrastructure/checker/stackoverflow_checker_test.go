package checker

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

func newTestSOChecker(serverURL string) *StackOverflowChecker {
	c := NewStackOverflowChecker("", slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError})))
	c.httpClient = &http.Client{Transport: &redirectTransport{base: serverURL}}
	return c
}

func makeAnswersBody(creationDate time.Time, body string) []byte {
	b, _ := json.Marshal(map[string]any{
		"items": []map[string]any{
			{
				"answer_id":     1,
				"creation_date": creationDate.Unix(),
				"body":          body,
			},
		},
	})
	return b
}

func TestStackOverflowChecker_Supports(t *testing.T) {
	t.Parallel()
	c := NewStackOverflowChecker("", slog.Default())

	assert.True(t, c.Supports("https://stackoverflow.com/questions/12345"))
	assert.True(t, c.Supports("https://stackoverflow.com/questions/12345/some-title"))
	assert.True(t, c.Supports("http://stackoverflow.com/questions/1"))

	assert.False(t, c.Supports("https://github.com/user/repo"))
	assert.False(t, c.Supports("https://stackoverflow.com/tags/go"))
	assert.False(t, c.Supports("not-a-url"))
}

func TestStackOverflowChecker_FirstCheck(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(makeAnswersBody(time.Now(), "some answer body"))
	}))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{URL: "https://stackoverflow.com/questions/123"}

	updated, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{})

	require.NoError(t, err)
	assert.False(t, updated)
	assert.False(t, link.LastChecked.IsZero())
}

func TestStackOverflowChecker_NewAnswer_NoTags(t *testing.T) {
	t.Parallel()

	newAnswerTime := time.Now().Add(time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(makeAnswersBody(newAnswerTime, "some answer body"))
	}))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, description, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{})

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Contains(t, description, "123")
}

func TestStackOverflowChecker_NewAnswer_TagFoundInBody(t *testing.T) {
	t.Parallel()

	newAnswerTime := time.Now().Add(time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(makeAnswersBody(newAnswerTime, "You should use golang goroutines here"))
	}))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, description, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{Tags: []string{"golang"}})

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Contains(t, description, "golang")
}

func TestStackOverflowChecker_NewAnswer_TagNotInBody(t *testing.T) {
	t.Parallel()

	newAnswerTime := time.Now().Add(time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(makeAnswersBody(newAnswerTime, "This is about Python, not about the topic you want"))
	}))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{Tags: []string{"golang"}})

	require.NoError(t, err)
	assert.False(t, updated)
}

func TestStackOverflowChecker_OldAnswer_Ignored(t *testing.T) {
	t.Parallel()

	oldAnswerTime := time.Now().Add(-2 * time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(makeAnswersBody(oldAnswerTime, "golang is great"))
	}))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{Tags: []string{"golang"}})

	require.NoError(t, err)
	assert.False(t, updated)
}

func TestStackOverflowChecker_NoAnswers(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
	}))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{})

	require.NoError(t, err)
	assert.False(t, updated)
}

func TestStackOverflowChecker_ServerError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{URL: "https://stackoverflow.com/questions/123"}

	_, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestStackOverflowChecker_TagSearch_CaseInsensitive(t *testing.T) {
	t.Parallel()

	newAnswerTime := time.Now().Add(time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(makeAnswersBody(newAnswerTime, "You should use GOLANG here"))
	}))
	defer srv.Close()

	checker := newTestSOChecker(srv.URL)
	link := &domain.Link{
		URL:         "https://stackoverflow.com/questions/123",
		LastChecked: time.Now().Add(-time.Hour),
		LastUpdated: time.Now().Add(-time.Hour),
	}

	updated, _, err := checker.CheckUpdate(context.Background(), link, domain.CheckOptions{Tags: []string{"golang"}})

	require.NoError(t, err)
	assert.True(t, updated, "поиск по тегу должен быть без учёта регистра")
}
