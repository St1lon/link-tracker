package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/controller"
	repository_chat "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/chat"
	repository_link "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/link"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	chatRepo := repository_chat.NewMemoryChatRepository()
	linkRepo := repository_link.NewMemoryLinkRepository()
	uc := usecase.NewScrapperUseCase(linkRepo, chatRepo, nil, logger)
	handler := api.NewScrapperHandler(uc, logger)
	r := chi.NewRouter()
	handler.RegisterRoutes(r)
	return httptest.NewServer(r)
}


func doPost(t *testing.T, url, chatHeader string, body any) *http.Response {
	t.Helper()
	b, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if chatHeader != "" {
		req.Header.Set("Tg-Chat-Id", chatHeader)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func doDelete(t *testing.T, url, chatHeader string, body any) *http.Response {
	t.Helper()
	b, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodDelete, url, bytes.NewReader(b))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if chatHeader != "" {
		req.Header.Set("Tg-Chat-Id", chatHeader)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func doGet(t *testing.T, url, chatHeader string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.NoError(t, err)
	if chatHeader != "" {
		req.Header.Set("Tg-Chat-Id", chatHeader)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func decodeLinks(t *testing.T, resp *http.Response) scrapperapi.ListLinksResponse {
	t.Helper()
	defer resp.Body.Close()
	var result scrapperapi.ListLinksResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	return result
}

func drain(resp *http.Response) {
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
}

// ── Тест 3.1: Добавление и получение ссылки ──────────────────────────────────

func TestScrapper_3_1_AddAndGetLink(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	defer srv.Close()

	resp := doPost(t, srv.URL+"/tg-chat/1", "", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	drain(resp)

	resp = doPost(t, srv.URL+"/links", "1", scrapperapi.AddLinkRequest{URL: "https://github.com/user/repo"})
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	drain(resp)

	resp = doGet(t, srv.URL+"/links", "1")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	links := decodeLinks(t, resp)
	require.Len(t, links.Links, 1)
	assert.Equal(t, "https://github.com/user/repo", links.Links[0].URL)
}

// ── Тест 3.2: Добавление и удаление ссылки ───────────────────────────────────

func TestScrapper_3_2_AddAndRemoveLink(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	defer srv.Close()

	drain(doPost(t, srv.URL+"/tg-chat/1", "", nil))

	resp := doPost(t, srv.URL+"/links", "1", scrapperapi.AddLinkRequest{URL: "https://github.com/user/repo"})
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	drain(resp)

	resp = doDelete(t, srv.URL+"/links", "1", scrapperapi.RemoveLinkRequest{URL: "https://github.com/user/repo"})
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	drain(resp)

	resp = doGet(t, srv.URL+"/links", "1")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	links := decodeLinks(t, resp)
	assert.Empty(t, links.Links)
}

// ── Тест 3.3: Удаление ссылки из несуществующего чата ────────────────────────

func TestScrapper_3_3_RemoveFromMissingChat(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	defer srv.Close()

	drain(doPost(t, srv.URL+"/tg-chat/1", "", nil))
	drain(doPost(t, srv.URL+"/links", "1", scrapperapi.AddLinkRequest{URL: "https://github.com/user/repo"}))

	// chatID=999 не существует
	resp := doDelete(t, srv.URL+"/links", "999", scrapperapi.RemoveLinkRequest{URL: "https://github.com/user/repo"})
	assert.NotEqual(t, http.StatusOK, resp.StatusCode)
	drain(resp)

	// Ссылка chatID=1 осталась нетронутой
	resp = doGet(t, srv.URL+"/links", "1")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	links := decodeLinks(t, resp)
	assert.Len(t, links.Links, 1)
}

// ── Тест 3.4: Добавление ссылки в несуществующий чат ─────────────────────────

func TestScrapper_3_4_AddLinkToMissingChat(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	defer srv.Close()

	drain(doPost(t, srv.URL+"/tg-chat/1", "", nil))

	// chatID=2 не зарегистрирован
	resp := doPost(t, srv.URL+"/links", "2", scrapperapi.AddLinkRequest{URL: "https://github.com/user/repo"})
	assert.NotEqual(t, http.StatusOK, resp.StatusCode)
	drain(resp)
}

// ── Тест 3.5: Работа с удалённым чатом ───────────────────────────────────────

func TestScrapper_3_5_WorkWithDeletedChat(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	defer srv.Close()

	resp := doPost(t, srv.URL+"/tg-chat/1", "", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	drain(resp)

	resp = doDelete(t, srv.URL+"/tg-chat/1", "", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	drain(resp)
	resp = doPost(t, srv.URL+"/links", "1", scrapperapi.AddLinkRequest{URL: "https://github.com/user/repo"})
	assert.NotEqual(t, http.StatusOK, resp.StatusCode)
	drain(resp)
}

// ── Тест 3.6: Удаление несуществующего чата ──────────────────────────────────

func TestScrapper_3_6_DeleteMissingChat(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	defer srv.Close()
	resp := doDelete(t, srv.URL+"/tg-chat/1", "", nil)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	drain(resp)
}
