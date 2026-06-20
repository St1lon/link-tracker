package controller_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/controller"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	domainmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

func newBotTestServer(t *testing.T) (*httptest.Server, *domainmocks.MessageSender) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	sender := domainmocks.NewMessageSender(t)
	uc := usecase.NewNotifyUseCase(sender)
	h := controller.NewBotHandler(uc, logger)
	r := chi.NewRouter()
	r.Post("/updates", h.HandleUpdate)
	return httptest.NewServer(r), sender
}

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url+"/updates", "application/json", bytes.NewReader(b))
	require.NoError(t, err)
	return resp
}

func TestBot_Updates_ValidRequest(t *testing.T) {
	t.Parallel()
	srv, sender := newBotTestServer(t)
	defer srv.Close()

	desc := "repo updated"
	update := botapi.LinkUpdate{
		URL:         "https://github.com/user/repo",
		Description: &desc,
		TgChatIDs:   []int64{1, 2},
	}
	sender.EXPECT().Send(int64(1), mock.AnythingOfType("string")).Return(nil).Once()
	sender.EXPECT().Send(int64(2), mock.AnythingOfType("string")).Return(nil).Once()

	resp := postJSON(t, srv.URL, update)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestBot_Updates_MissingURL(t *testing.T) {
	t.Parallel()
	srv, _ := newBotTestServer(t)
	defer srv.Close()

	resp := postJSON(t, srv.URL, map[string]any{"tgChatIDs": []int64{1}})
	defer resp.Body.Close()

	assert.NotEqual(t, http.StatusOK, resp.StatusCode)
}

func TestBot_Updates_MissingChatIDs(t *testing.T) {
	t.Parallel()
	srv, _ := newBotTestServer(t)
	defer srv.Close()

	resp := postJSON(t, srv.URL, map[string]any{"url": "https://github.com/user/repo"})
	defer resp.Body.Close()
	assert.NotEqual(t, http.StatusOK, resp.StatusCode)
}

func TestBot_Updates_InvalidJSON(t *testing.T) {
	t.Parallel()
	srv, _ := newBotTestServer(t)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/updates", "application/json", bytes.NewBufferString("{invalid"))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestBot_Updates_AllSendsFailed(t *testing.T) {
	t.Parallel()
	srv, sender := newBotTestServer(t)
	defer srv.Close()

	update := botapi.LinkUpdate{
		URL:       "https://github.com/user/repo",
		TgChatIDs: []int64{1, 2},
	}

	sendErr := errors.New("telegram unavailable")
	sender.EXPECT().Send(int64(1), mock.AnythingOfType("string")).Return(sendErr).Once()
	sender.EXPECT().Send(int64(2), mock.AnythingOfType("string")).Return(sendErr).Once()

	resp := postJSON(t, srv.URL, update)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestBot_Updates_PartialSuccess(t *testing.T) {
	t.Parallel()
	srv, sender := newBotTestServer(t)
	defer srv.Close()

	update := botapi.LinkUpdate{
		URL:       "https://github.com/user/repo",
		TgChatIDs: []int64{1, 2},
	}

	sender.EXPECT().Send(int64(1), mock.AnythingOfType("string")).Return(nil).Once()
	sender.EXPECT().Send(int64(2), mock.AnythingOfType("string")).Return(errors.New("timeout")).Once()

	resp := postJSON(t, srv.URL, update)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "partial_success", body["status"])
}
