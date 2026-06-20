//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/github"
	checker "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/stackoverflow"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/controller"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	botusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/adapter/telegram"
	appport "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	addlinkuc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/add"
	scheduler "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/scheduler"
	scrapperdomain "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	infradb "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
	repository_sql "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/sql"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

// --- WireMock (Testcontainers) ---

func setupWireMock(t *testing.T) string {
	t.Helper()
	ctx := t.Context()
	req := testcontainers.ContainerRequest{
		Image:        "wiremock/wiremock:3.10.0",
		ExposedPorts: []string{"8080/tcp"},
		WaitingFor:   wait.ForListeningPort("8080/tcp").WithStartupTimeout(90 * time.Second),
	}
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { c.Terminate(ctx) })
	port, err := c.MappedPort(ctx, "8080")
	require.NoError(t, err)
	base := "http://127.0.0.1:" + port.Port()
	waitWireMockReady(t, base)
	return base
}

func waitWireMockReady(t *testing.T, base string) {
	t.Helper()
	deadline := time.Now().Add(45 * time.Second)
	var lastErr error
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		resp, err := client.Get(base + "/__admin/mappings")
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		lastErr = err
		time.Sleep(150 * time.Millisecond)
	}
	if lastErr != nil {
		t.Fatalf("wiremock admin не отвечает: %v", lastErr)
	}
	t.Fatal("wiremock admin: таймаут ожидания")
}

func wiremockStub(t *testing.T, base string, mapping map[string]any) {
	t.Helper()
	body, err := json.Marshal(mapping)
	require.NoError(t, err)
	client := &http.Client{Timeout: 10 * time.Second}
	var resp *http.Response
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		resp, err = client.Post(base+"/__admin/mappings", "application/json", bytes.NewReader(body))
		if err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	require.NoError(t, err)
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	assert.Contains(t, []int{http.StatusOK, http.StatusCreated}, resp.StatusCode, string(b))
}

// --- recording BotNotifier ---

type recordingBot struct {
	mu       sync.Mutex
	updates  []botapi.LinkUpdate
	failures []botapi.CheckFailuresReport
	sendErr  error
	failErr  error
}

func (r *recordingBot) SendUpdate(_ context.Context, u botapi.LinkUpdate) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sendErr != nil {
		return r.sendErr
	}
	r.updates = append(r.updates, u)
	return nil
}

func (r *recordingBot) SendCheckFailures(_ context.Context, rep botapi.CheckFailuresReport) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failErr != nil {
		return r.failErr
	}
	r.failures = append(r.failures, rep)
	return nil
}

func (r *recordingBot) snapshot() (updates []botapi.LinkUpdate, failures []botapi.CheckFailuresReport) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]botapi.LinkUpdate(nil), r.updates...), append([]botapi.CheckFailuresReport(nil), r.failures...)
}

// --- capture MessageSender ---

type captureSender struct {
	mu    sync.Mutex
	texts []string
}

func (c *captureSender) Send(_ int64, text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.texts = append(c.texts, text)
	return nil
}

func (c *captureSender) messages() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.texts...)
}

func sqlStackFromDSN(t *testing.T, dsn string) (
	*repository_sql.LinkRepository,
	*repository_sql.ChatRepository,
	*repository_sql.SubscriptionRepository,
	*repository_sql.SubscriptionTagRepository,
	appport.TransactionRunner,
) {
	t.Helper()
	ctx := t.Context()
	pool, err := infradb.NewPgxPool(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return repository_sql.NewSQLLinkRepository(pool),
		repository_sql.NewSQLChatRepository(pool),
		repository_sql.NewSQLSubscriptionRepository(pool),
		repository_sql.NewSQLSubscriptionTagRepository(pool),
		repository_sql.NewSQLTransactionRunner(pool)
}

// noopScrapperCache удовлетворяет add.CacheRepository для интеграционных тестов без Valkey.
type noopScrapperCache struct{}

func (noopScrapperCache) Set(context.Context, string, []byte, time.Duration) error { return nil }
func (noopScrapperCache) Get(context.Context, string) ([]byte, error) {
	return nil, fmt.Errorf("cache miss")
}
func (noopScrapperCache) Delete(context.Context, string) error { return nil }

func addLinkForChat(
	ctx context.Context,
	linkRepo *repository_sql.LinkRepository,
	subRepo *repository_sql.SubscriptionRepository,
	chatRepo *repository_sql.ChatRepository,
	tagRepo *repository_sql.SubscriptionTagRepository,
	cacheRepo appport.CacheRepository,
	txs appport.TransactionRunner,
	chatID int64,
	url string,
	labels []string,
) (*scrapperdomain.TrackedLink, error) {
	uc := addlinkuc.NewUsecase(linkRepo, subRepo, chatRepo, tagRepo, cacheRepo, txs, discardLoggerSlog())
	return uc.Execute(ctx, &addlinkuc.Request{ChatID: scrapperdomain.ChatID(chatID), RawURL: url, Labels: labels})
}

func TestIntegration_MockGitHubNewIssue_MessageHasTitleAuthorPreview(t *testing.T) {
	wm := setupWireMock(t)
	t0 := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	issueCreated := time.Date(2024, 8, 15, 10, 0, 0, 0, time.UTC)

	wiremockStub(t, wm, map[string]any{
		"request": map[string]any{"method": "GET", "urlPathPattern": "/repos/test/ghmock/issues.*"},
		"response": map[string]any{"status": 200, "jsonBody": []map[string]any{{
			"number":     77,
			"title":      "Mock Issue Title",
			"created_at": issueCreated.Format(time.RFC3339),
			"updated_at": issueCreated.Format(time.RFC3339),
			"body":       "Issue body preview line",
			"user":       map[string]any{"login": "gh-author"},
		}}},
	})
	wiremockStub(t, wm, map[string]any{
		"request":  map[string]any{"method": "GET", "urlPathPattern": "/repos/test/ghmock/pulls.*"},
		"response": map[string]any{"status": 200, "jsonBody": []any{}},
	})

	dsn := setupPostgres(t)
	linkRepo, chatRepo, subRepo, tagRepo, txs := sqlStackFromDSN(t, dsn)
	bot := &recordingBot{}
	gh := github.NewCheckerWithAPIBase("", wm, discardLoggerSlog())
	sched, err := scheduler.NewLinkScheduler(linkRepo, bot, []scheduler.LinkChecker{gh}, discardLoggerSlog(), 50, 4, 200)
	require.NoError(t, err)

	ctx := t.Context()
	require.NoError(t, chatRepo.Register(ctx, 501))
	_, err = addLinkForChat(ctx, linkRepo, subRepo, chatRepo, tagRepo, noopScrapperCache{}, txs, 501, "https://github.com/test/ghmock", nil)
	require.NoError(t, err)

	all, err := linkRepo.GetAllPaginated(ctx, 100, 0)
	require.NoError(t, err)
	var target *scrapperdomain.Link
	for _, l := range all {
		if strings.Contains(string(l.URL), "ghmock") {
			target = l
			break
		}
	}
	require.NotNil(t, target)
	target.LastChecked = t0
	target.LastUpdated = t0
	require.NoError(t, linkRepo.SaveLinkState(ctx, target))

	sched.RunCheckCycle(ctx)

	updates, _ := bot.snapshot()
	require.Len(t, updates, 1)
	desc := *updates[0].Description
	assert.Contains(t, desc, "Название: Mock Issue Title")
	assert.Contains(t, desc, "Пользователь: gh-author")
	assert.Contains(t, desc, "Описание: Issue body preview line")
}

func TestIntegration_MockStackOverflowNewAnswer_MessageHasPreview(t *testing.T) {
	wm := setupWireMock(t)
	qid := "88776655"

	wiremockStub(t, wm, map[string]any{
		"request":  map[string]any{"method": "GET", "urlPathPattern": fmt.Sprintf("/2.3/questions/%s.*", qid)},
		"response": map[string]any{"status": 200, "jsonBody": map[string]any{"items": []map[string]any{{"title": "Question about Go"}}}},
	})
	wiremockStub(t, wm, map[string]any{
		"request": map[string]any{"method": "GET", "urlPathPattern": fmt.Sprintf("/2.3/questions/%s/answers.*", qid)},
		"response": map[string]any{"status": 200, "jsonBody": map[string]any{"items": []map[string]any{{
			"answer_id":     9001,
			"creation_date": 1_700_000_000,
			"body":          "<p>Fresh answer text</p>",
			"owner":         map[string]any{"display_name": "so-answerer"},
		}}}},
	})
	wiremockStub(t, wm, map[string]any{
		"request":  map[string]any{"method": "GET", "urlPathPattern": fmt.Sprintf("/2.3/questions/%s/comments.*", qid)},
		"response": map[string]any{"status": 200, "jsonBody": map[string]any{"items": []any{}}},
	})

	dsn := setupPostgres(t)
	linkRepo, chatRepo, subRepo, tagRepo, txs := sqlStackFromDSN(t, dsn)
	bot := &recordingBot{}
	so := checker.NewCheckerWithAPIBase("", wm, discardLoggerSlog())
	sched, err := scheduler.NewLinkScheduler(linkRepo, bot, []scheduler.LinkChecker{so}, discardLoggerSlog(), 50, 4, 200)
	require.NoError(t, err)

	ctx := t.Context()
	require.NoError(t, chatRepo.Register(ctx, 502))
	url := fmt.Sprintf("https://stackoverflow.com/questions/%s/title-slug", qid)
	_, err = addLinkForChat(ctx, linkRepo, subRepo, chatRepo, tagRepo, noopScrapperCache{}, txs, 502, url, nil)
	require.NoError(t, err)

	sched.RunCheckCycle(ctx)

	all, err := linkRepo.GetAllPaginated(ctx, 100, 0)
	require.NoError(t, err)
	var target *scrapperdomain.Link
	for _, l := range all {
		if strings.Contains(string(l.URL), qid) {
			target = l
			break
		}
	}
	require.NotNil(t, target)
	past := time.Unix(1_600_000_000, 0)
	target.LastChecked = past
	target.LastUpdated = past
	require.NoError(t, linkRepo.SaveLinkState(ctx, target))

	sched.RunCheckCycle(ctx)

	updates, _ := bot.snapshot()
	require.Len(t, updates, 1)
	desc := *updates[0].Description
	assert.Contains(t, desc, "Новый ответ")
	assert.Contains(t, desc, "Пользователь: so-answerer")
	assert.Contains(t, desc, "Превью: Fresh answer text")
	assert.Contains(t, desc, "Question about Go")
}

func TestIntegration_MockGitHubUnavailable_FailureReportRecorded(t *testing.T) {
	wm := setupWireMock(t)
	wiremockStub(t, wm, map[string]any{
		"priority": 1,
		"request":  map[string]any{"method": "GET", "urlPathPattern": "/repos/down/repo/issues.*"},
		"response": map[string]any{"status": 503, "body": "Service Unavailable"},
	})

	dsn := setupPostgres(t)
	linkRepo, chatRepo, subRepo, tagRepo, txs := sqlStackFromDSN(t, dsn)
	bot := &recordingBot{}
	gh := github.NewCheckerWithAPIBase("", wm, discardLoggerSlog())
	sched, err := scheduler.NewLinkScheduler(linkRepo, bot, []scheduler.LinkChecker{gh}, discardLoggerSlog(), 50, 2, 100)
	require.NoError(t, err)

	ctx := t.Context()
	require.NoError(t, chatRepo.Register(ctx, 503))
	_, err = addLinkForChat(ctx, linkRepo, subRepo, chatRepo, tagRepo, noopScrapperCache{}, txs, 503, "https://github.com/down/repo", nil)
	require.NoError(t, err)

	sched.RunCheckCycle(ctx)

	_, failures := bot.snapshot()
	require.Len(t, failures, 1)
	assert.Equal(t, int64(503), failures[0].TgChatID)
	var found bool
	for _, f := range failures[0].Failures {
		if strings.Contains(f.URL, "github.com/down/repo") {
			found = true
			assert.Contains(t, f.Reason, "503")
		}
	}
	assert.True(t, found, "expected failure for down/repo")
}

func TestIntegration_BotCheckFailures_HandlesUnavailableDownstream(t *testing.T) {
	logger := discardLoggerSlog()
	h := controller.NewBotHandler(&telegram.NopNotifyUseCase{}, logger)

	report := botapi.CheckFailuresReport{
		TgChatID: 99,
		Failures: []botapi.LinkCheckFailure{
			{URL: "https://github.com/x/y", Reason: "github API returned status 503"},
		},
	}
	body, _ := json.Marshal(report)
	req := httptest.NewRequest(http.MethodPost, "/check-failures", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.HandleCheckFailures(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	failingSender := &NopErrNotifyUseCase{err: fmt.Errorf("failed to notify")}
	h2 := controller.NewBotHandler(failingSender, logger)
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/check-failures", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	h2.HandleCheckFailures(w2, req2)
	assert.Equal(t, http.StatusInternalServerError, w2.Code)
}

type NopErrNotifyUseCase struct {
	err error
}

func (n *NopErrNotifyUseCase) NotifyUpdate(_ context.Context, _ botapi.LinkUpdate) (*usecase.NotifyUpdateResult, error) {
	return nil, n.err
}

func (n *NopErrNotifyUseCase) NotifyFailures(_ context.Context, _ botapi.CheckFailuresReport) error {
	return n.err
}
func TestIntegration_Batch_AllLinksProcessed(t *testing.T) {
	wm := setupWireMock(t)
	for _, repo := range []string{"b1", "b2", "b3", "b4"} {
		pat := fmt.Sprintf("/repos/batch/%s/issues.*", repo)
		wiremockStub(t, wm, map[string]any{
			"request":  map[string]any{"method": "GET", "urlPathPattern": pat},
			"response": map[string]any{"status": 200, "jsonBody": []any{}},
		})
		wiremockStub(t, wm, map[string]any{
			"request":  map[string]any{"method": "GET", "urlPathPattern": fmt.Sprintf("/repos/batch/%s/pulls.*", repo)},
			"response": map[string]any{"status": 200, "jsonBody": []any{}},
		})
	}

	dsn := setupPostgres(t)
	linkRepo, chatRepo, subRepo, tagRepo, txs := sqlStackFromDSN(t, dsn)
	bot := &recordingBot{}
	gh := github.NewCheckerWithAPIBase("", wm, discardLoggerSlog())
	sched, err := scheduler.NewLinkScheduler(linkRepo, bot, []scheduler.LinkChecker{gh}, discardLoggerSlog(), 2, 3, 4)
	require.NoError(t, err)

	ctx := t.Context()
	require.NoError(t, chatRepo.Register(ctx, 601))
	for i := 1; i <= 4; i++ {
		_, err = addLinkForChat(ctx, linkRepo, subRepo, chatRepo, tagRepo, noopScrapperCache{}, txs, 601, fmt.Sprintf("https://github.com/batch/b%d", i), nil)
		require.NoError(t, err)
	}

	sched.RunCheckCycle(ctx)

	_, failures := bot.snapshot()
	assert.Empty(t, failures)

	all, err := linkRepo.GetAllPaginated(ctx, 50, 0)
	require.NoError(t, err)
	var checked int
	for _, l := range all {
		if strings.Contains(string(l.URL), "github.com/batch/b") && !l.LastChecked.IsZero() {
			checked++
		}
	}
	assert.Equal(t, 4, checked)
}

func TestIntegration_Batch_PartialFailure_Isolated(t *testing.T) {
	wm := setupWireMock(t)
	wiremockStub(t, wm, map[string]any{
		"priority": 5,
		"request":  map[string]any{"method": "GET", "urlPathPattern": "/repos/partial/bad/issues.*"},
		"response": map[string]any{"status": 503, "body": "no"},
	})
	wiremockStub(t, wm, map[string]any{
		"priority": 5,
		"request":  map[string]any{"method": "GET", "urlPathPattern": "/repos/partial/bad/pulls.*"},
		"response": map[string]any{"status": 200, "jsonBody": []any{}},
	})
	wiremockStub(t, wm, map[string]any{
		"priority": 10,
		"request":  map[string]any{"method": "GET", "urlPathPattern": "/repos/partial/ok/issues.*"},
		"response": map[string]any{"status": 200, "jsonBody": []any{}},
	})
	wiremockStub(t, wm, map[string]any{
		"priority": 10,
		"request":  map[string]any{"method": "GET", "urlPathPattern": "/repos/partial/ok/pulls.*"},
		"response": map[string]any{"status": 200, "jsonBody": []any{}},
	})

	dsn := setupPostgres(t)
	linkRepo, chatRepo, subRepo, tagRepo, txs := sqlStackFromDSN(t, dsn)
	bot := &recordingBot{}
	gh := github.NewCheckerWithAPIBase("", wm, discardLoggerSlog())
	sched, err := scheduler.NewLinkScheduler(linkRepo, bot, []scheduler.LinkChecker{gh}, discardLoggerSlog(), 50, 4, 100)
	require.NoError(t, err)

	ctx := t.Context()
	require.NoError(t, chatRepo.Register(ctx, 602))
	_, err = addLinkForChat(ctx, linkRepo, subRepo, chatRepo, tagRepo, noopScrapperCache{}, txs, 602, "https://github.com/partial/ok", nil)
	require.NoError(t, err)
	_, err = addLinkForChat(ctx, linkRepo, subRepo, chatRepo, tagRepo, noopScrapperCache{}, txs, 602, "https://github.com/partial/bad", nil)
	require.NoError(t, err)

	sched.RunCheckCycle(ctx)

	_, failures := bot.snapshot()
	require.NotEmpty(t, failures)
	var badReported bool
	for _, rep := range failures {
		if rep.TgChatID != 602 {
			continue
		}
		for _, f := range rep.Failures {
			if strings.Contains(f.URL, "partial/bad") {
				badReported = true
			}
		}
	}
	assert.True(t, badReported)

	all, err := linkRepo.GetAllPaginated(ctx, 50, 0)
	require.NoError(t, err)
	var okChecked bool
	for _, l := range all {
		if strings.Contains(string(l.URL), "partial/ok") && !l.LastChecked.IsZero() {
			okChecked = true
		}
	}
	assert.True(t, okChecked, "good link should have been checked and state saved")
}

func TestIntegration_GitHubFilters_AreAppliedPerChatSubscription(t *testing.T) {
	wm := setupWireMock(t)
	t0 := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	issueCreated := time.Date(2024, 8, 15, 10, 0, 0, 0, time.UTC)

	wiremockStub(t, wm, map[string]any{
		"priority": 1,
		"request": map[string]any{
			"method":          "GET",
			"urlPath":         "/repos/multi/per-chat/issues",
			"queryParameters": map[string]any{"labels": map[string]any{"equalTo": "bug"}},
		},
		"response": map[string]any{"status": 200, "jsonBody": []map[string]any{{
			"number":     1,
			"title":      "Bug only issue",
			"created_at": issueCreated.Format(time.RFC3339),
			"updated_at": issueCreated.Format(time.RFC3339),
			"body":       "body",
			"user":       map[string]any{"login": "bug-author"},
		}}},
	})
	wiremockStub(t, wm, map[string]any{
		"priority": 1,
		"request": map[string]any{
			"method":          "GET",
			"urlPath":         "/repos/multi/per-chat/issues",
			"queryParameters": map[string]any{"labels": map[string]any{"equalTo": "enhancement"}},
		},
		"response": map[string]any{"status": 200, "jsonBody": []any{}},
	})
	wiremockStub(t, wm, map[string]any{
		"priority": 1,
		"request": map[string]any{
			"method":          "GET",
			"urlPath":         "/repos/multi/per-chat/issues",
			"queryParameters": map[string]any{"labels": map[string]any{"equalTo": "bug,enhancement"}},
		},
		"response": map[string]any{"status": 200, "jsonBody": []any{}},
	})
	wiremockStub(t, wm, map[string]any{
		"request":  map[string]any{"method": "GET", "urlPathPattern": "/repos/multi/per-chat/pulls.*"},
		"response": map[string]any{"status": 200, "jsonBody": []any{}},
	})

	dsn := setupPostgres(t)
	linkRepo, chatRepo, subRepo, tagRepo, txs := sqlStackFromDSN(t, dsn)
	bot := &recordingBot{}
	gh := github.NewCheckerWithAPIBase("", wm, discardLoggerSlog())
	sched, err := scheduler.NewLinkScheduler(linkRepo, bot, []scheduler.LinkChecker{gh}, discardLoggerSlog(), 50, 2, 100)
	require.NoError(t, err)

	ctx := t.Context()
	require.NoError(t, chatRepo.Register(ctx, 910))
	require.NoError(t, chatRepo.Register(ctx, 911))

	_, err = addLinkForChat(ctx, linkRepo, subRepo, chatRepo, tagRepo, noopScrapperCache{}, txs, 910, "https://github.com/multi/per-chat", []string{"bug"})
	require.NoError(t, err)
	_, err = addLinkForChat(ctx, linkRepo, subRepo, chatRepo, tagRepo, noopScrapperCache{}, txs, 911, "https://github.com/multi/per-chat", []string{"enhancement"})
	require.NoError(t, err)

	all, err := linkRepo.GetAllPaginated(ctx, 100, 0)
	require.NoError(t, err)
	var target *scrapperdomain.Link
	for _, l := range all {
		if strings.Contains(string(l.URL), "multi/per-chat") {
			target = l
			break
		}
	}
	require.NotNil(t, target)
	target.LastChecked = t0
	target.LastUpdated = t0
	require.NoError(t, linkRepo.SaveLinkState(ctx, target))

	sched.RunCheckCycle(ctx)

	updates, _ := bot.snapshot()
	require.Len(t, updates, 1)
	assert.Contains(t, updates[0].TgChatIDs, int64(910))
	assert.NotContains(t, updates[0].TgChatIDs, int64(911))
}

func TestIntegration_BotUpdate_MessageReflectsGitHubAndStackOverflowDescriptions(t *testing.T) {
	logger := discardLoggerSlog()

	run := func(t *testing.T, desc string) string {
		t.Helper()
		sender := &captureSender{}
		uc := botusecase.NewNotifyUseCase(sender)
		h := controller.NewBotHandler(uc, logger)
		id := int64(1)
		u := botapi.LinkUpdate{
			ID:          id,
			URL:         "https://github.com/o/r",
			Description: &desc,
			TgChatIDs:   []int64{1},
		}
		b, _ := json.Marshal(u)
		req := httptest.NewRequest(http.MethodPost, "/updates", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.HandleUpdate(w, req)
		require.Equal(t, http.StatusOK, w.Code)
		msgs := sender.messages()
		require.Len(t, msgs, 1)
		return msgs[0]
	}

	t.Run("github_style", func(t *testing.T) {
		gh := "Новые issues в репозитории o/r\nПользователь: dev\nНазвание: Bug\nОписание: fix me\n"
		msg := run(t, gh)
		assert.Contains(t, msg, "Название: Bug")
		assert.Contains(t, msg, "Пользователь: dev")
	})
	t.Run("stackoverflow_style", func(t *testing.T) {
		so := "Тема: Go pointers\nНовый ответ #1\nПользователь: bob\nПревью: use & for address\n"
		msg := run(t, so)
		assert.Contains(t, msg, "Новый ответ")
		assert.Contains(t, msg, "Превью: use & for address")
	})
}

func TestIntegration_BotStartHelp_Messages(t *testing.T) {
	sender := &captureSender{}
	scr := mocks.NewScrapperService(t)
	scr.On("RegisterChat", mock.Anything, int64(701)).Return(nil).Maybe()
	uc := botusecase.NewBotUseCase(sender, scr)
	ctx := t.Context()

	require.NoError(t, uc.HandleCommand(ctx, domain.CommandStart, 701, 1, "Иван"))
	msgs := sender.messages()
	require.NotEmpty(t, msgs)
	assert.Contains(t, msgs[0], "Добро пожаловать")
	assert.Contains(t, msgs[0], "Иван")

	sender2 := &captureSender{}
	uc2 := botusecase.NewBotUseCase(sender2, scr)
	require.NoError(t, uc2.HandleCommand(ctx, domain.CommandHelp, 702, 1, "x"))
	h := sender2.messages()
	require.NotEmpty(t, h)
	assert.Contains(t, h[0], "/start")
	assert.Contains(t, h[0], "/help")
	assert.Contains(t, h[0], "Доступные команды")
}

func TestIntegration_SubscribeTrack_PersistsEntities(t *testing.T) {
	dsn := setupPostgres(t)
	linkRepo, chatRepo, subRepo, tagRepo, txs := sqlStackFromDSN(t, dsn)
	ctx := t.Context()

	require.NoError(t, chatRepo.Register(ctx, 801))
	tl, err := addLinkForChat(ctx, linkRepo, subRepo, chatRepo, tagRepo, noopScrapperCache{}, txs, 801, "https://github.com/save/ent", []string{"work", "urgent"})
	require.NoError(t, err)
	assert.Equal(t, "https://github.com/save/ent", string(tl.URL))

	tracked, err := linkRepo.GetByChatID(ctx, 801)
	require.NoError(t, err)
	require.Len(t, tracked, 1)
	assert.ElementsMatch(t, []string{"work", "urgent"}, tracked[0].Filters)

	ctx2 := t.Context()
	pool, err := infradb.NewPgxPool(ctx2, dsn)
	require.NoError(t, err)
	defer pool.Close()
	var nSub, nTag int
	require.NoError(t, pool.QueryRow(ctx2, `SELECT COUNT(*) FROM subscriptions s JOIN links l ON l.id = s.link_id WHERE s.chat_id = $1 AND l.url = $2`, int64(801), "https://github.com/save/ent").Scan(&nSub))
	require.NoError(t, pool.QueryRow(ctx2, `
		SELECT COUNT(*) FROM subscription_tags st
		JOIN subscriptions s ON s.id = st.subscription_id
		JOIN links l ON l.id = s.link_id
		WHERE s.chat_id = $1 AND l.url = $2`, int64(801), "https://github.com/save/ent").Scan(&nTag))
	assert.Equal(t, 1, nSub)
	assert.Equal(t, 2, nTag)
}

func discardLoggerSlog() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
}
