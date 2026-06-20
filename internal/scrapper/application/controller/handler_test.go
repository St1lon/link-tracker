package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/cache/linklist"
	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/controller"
	registerchatusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/register"
	unregisterchatusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/unregister"
	addlinkusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/add"
	getlinksusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/get"
	removelinkusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/remove"
	createsubtagusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/create"
	deletesubtagusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/delete"
	listsubtagusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/listing"
	updatesubtagusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/update"
	repositorychat "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/chat"
	repositorylink "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/link"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	chatRepo := repositorychat.NewMemoryChatRepository()
	linkRepo := repositorylink.NewMemoryLinkRepository()
	cacheRepo := noopCacheRepo{}
	txs := repositorylink.NewMemoryTransactionRunner(linkRepo)
	registerChatUC := registerchatusecase.NewUsecase(chatRepo, logger)
	unregisterChatUC := unregisterchatusecase.NewUsecase(linkRepo, linkRepo, chatRepo, cacheRepo, txs, logger)
	addLinkUC := addlinkusecase.NewUsecase(linkRepo, linkRepo, chatRepo, linkRepo, cacheRepo, txs, logger)
	removeLinkUC := removelinkusecase.NewUsecase(linkRepo, linkRepo, chatRepo, cacheRepo, txs, logger)
	getLinksUC := getlinksusecase.NewUsecase(linkRepo, chatRepo, linklist.NewCache(cacheRepo), time.Minute)
	listSubTagUC := listsubtagusecase.NewUsecase(chatRepo, linkRepo)
	createSubTagUC := createsubtagusecase.NewUsecase(chatRepo, linkRepo, cacheRepo)
	updateSubTagUC := updatesubtagusecase.NewUsecase(chatRepo, linkRepo, cacheRepo)
	deleteSubTagUC := deletesubtagusecase.NewUsecase(chatRepo, linkRepo, cacheRepo)
	handler := api.NewScrapperHandler(registerChatUC, unregisterChatUC, addLinkUC, removeLinkUC, getLinksUC, listSubTagUC, createSubTagUC, updateSubTagUC, deleteSubTagUC, logger)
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

type noopCacheRepo struct{}

func (noopCacheRepo) Set(context.Context, string, []byte, time.Duration) error { return nil }
func (noopCacheRepo) Get(context.Context, string) ([]byte, error) {
	return nil, errors.New("cache miss")
}
func (noopCacheRepo) Delete(context.Context, string) error { return nil }
