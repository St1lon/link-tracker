package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	scrappertypes "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

type env struct {
	scrapperURL string
	botURL      string
}

func hostGatewayExtraHost(hc *container.HostConfig) {
	if hc.ExtraHosts == nil {
		hc.ExtraHosts = []string{}
	}
	hc.ExtraHosts = append(hc.ExtraHosts, "host.docker.internal:host-gateway")
}

func setupEnv(t *testing.T) *env {
	t.Helper()
	ctx := t.Context()
	t.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")

	pgC, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() { pgC.Terminate(ctx) })

	valkeyReq := testcontainers.ContainerRequest{
		Image:        "valkey/valkey:8.1",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForListeningPort("6379/tcp").WithStartupTimeout(90 * time.Second),
	}
	valkeyC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: valkeyReq,
		Started:          true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { valkeyC.Terminate(ctx) })

	pgPort, err := pgC.MappedPort(ctx, "5432")
	require.NoError(t, err)
	dbDSN := fmt.Sprintf("postgres://testuser:testpass@host.docker.internal:%s/testdb?sslmode=disable", pgPort.Port())

	valkeyPort, err := valkeyC.MappedPort(ctx, "6379")
	require.NoError(t, err)
	valkeyAddr := fmt.Sprintf("host.docker.internal:%s", valkeyPort.Port())

	botReq := testcontainers.ContainerRequest{
		FromDockerfile: testcontainers.FromDockerfile{
			Context:    "../../",
			Dockerfile: "build/bot/Dockerfile",
			KeepImage:  true,
		},
		ExposedPorts: []string{"8080/tcp"},
		Env: map[string]string{
			"BOT_MODE":      "stub",
			"BOT_HTTP_PORT": "8080",
		},
		WaitingFor:         wait.ForLog("bot stub HTTP server started").WithStartupTimeout(90 * time.Second),
		HostConfigModifier: hostGatewayExtraHost,
	}
	botC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: botReq,
		Started:          true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { botC.Terminate(ctx) })

	botPort, err := botC.MappedPort(ctx, "8080")
	require.NoError(t, err)
	botURL := fmt.Sprintf("http://127.0.0.1:%s", botPort.Port())

	botURLForScrapper := fmt.Sprintf("http://host.docker.internal:%s", botPort.Port())

	scrapperReq := testcontainers.ContainerRequest{
		FromDockerfile: testcontainers.FromDockerfile{
			Context:    "../../",
			Dockerfile: "build/scrapper/Dockerfile",
			KeepImage:  true,
		},
		ExposedPorts: []string{"8081/tcp"},
		Env: map[string]string{
			"SCRAPPER_PORT":      "8081",
			"BOT_URL":            botURLForScrapper,
			"SCHEDULER_INTERVAL": "24h",
			"EVENT_TRANSPORT":    "http",
			"DB_DSN":             dbDSN,
			"REDIS_ADDR":         valkeyAddr,
		},
		WaitingFor:         wait.ForLog("scrapper HTTP-сервер запущен").WithStartupTimeout(90 * time.Second),
		HostConfigModifier: hostGatewayExtraHost,
	}
	scrapperC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: scrapperReq,
		Started:          true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { scrapperC.Terminate(ctx) })

	scrapperPort, err := scrapperC.MappedPort(ctx, "8081")
	require.NoError(t, err)
	scrapperURL := fmt.Sprintf("http://127.0.0.1:%s", scrapperPort.Port())

	waitForHTTP(t, scrapperURL+"/health", 30*time.Second)
	waitForHTTP(t, botURL+"/health", 30*time.Second)

	return &env{
		scrapperURL: scrapperURL,
		botURL:      botURL,
	}
}

func waitForHTTP(t *testing.T, url string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", url)
}

func doJSON(t *testing.T, method, url string, chatID int64, body any) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, reader)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if chatID > 0 {
		req.Header.Set("Tg-Chat-Id", strconv.FormatInt(chatID, 10))
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func readBody(t *testing.T, resp *http.Response) []byte {
	t.Helper()
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return b
}

func TestRegisterChat(t *testing.T) {
	e := setupEnv(t)

	t.Run("register new chat → 200", func(t *testing.T) {
		resp := doJSON(t, http.MethodPost, e.scrapperURL+"/tg-chat/1", 0, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("register same chat again → 409", func(t *testing.T) {
		resp := doJSON(t, http.MethodPost, e.scrapperURL+"/tg-chat/1", 0, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusConflict, resp.StatusCode)
	})
}

func TestUnregisterChat(t *testing.T) {
	e := setupEnv(t)

	t.Run("unregister non-existent chat → 404", func(t *testing.T) {
		resp := doJSON(t, http.MethodDelete, e.scrapperURL+"/tg-chat/999", 0, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("unregister existing chat → 200", func(t *testing.T) {
		doJSON(t, http.MethodPost, e.scrapperURL+"/tg-chat/2", 0, nil)
		resp := doJSON(t, http.MethodDelete, e.scrapperURL+"/tg-chat/2", 0, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

func TestLinksLifecycle(t *testing.T) {
	e := setupEnv(t)
	const chatID int64 = 10

	resp := doJSON(t, http.MethodPost, e.scrapperURL+fmt.Sprintf("/tg-chat/%d", chatID), 0, nil)
	resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	t.Run("get links empty → 200 + size=0", func(t *testing.T) {
		resp = doJSON(t, http.MethodGet, e.scrapperURL+"/links", chatID, nil)
		body := readBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var list scrappertypes.ListLinksResponse
		require.NoError(t, json.Unmarshal(body, &list))
		assert.Equal(t, int32(0), list.Size)
		assert.Empty(t, list.Links)
	})

	t.Run("add link → 200", func(t *testing.T) {
		resp = doJSON(t, http.MethodPost, e.scrapperURL+"/links", chatID,
			scrappertypes.AddLinkRequest{
				URL:  "https://github.com/golang/go",
				Tags: []string{"go", "lang"},
			})
		body := readBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var link scrappertypes.LinkResponse
		require.NoError(t, json.Unmarshal(body, &link))
		assert.Equal(t, "https://github.com/golang/go", link.URL)
		assert.ElementsMatch(t, []string{"go", "lang"}, link.Filters)
	})

	t.Run("add duplicate link → 409", func(t *testing.T) {
		resp = doJSON(t, http.MethodPost, e.scrapperURL+"/links", chatID,
			scrappertypes.AddLinkRequest{URL: "https://github.com/golang/go"})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusConflict, resp.StatusCode)
	})

	t.Run("get links → size=1", func(t *testing.T) {
		resp = doJSON(t, http.MethodGet, e.scrapperURL+"/links", chatID, nil)
		body := readBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var list scrappertypes.ListLinksResponse
		require.NoError(t, json.Unmarshal(body, &list))
		assert.Equal(t, int32(1), list.Size)
		assert.Len(t, list.Links, 1)
	})

	t.Run("remove link → 200", func(t *testing.T) {
		resp = doJSON(t, http.MethodDelete, e.scrapperURL+"/links", chatID,
			scrappertypes.RemoveLinkRequest{URL: "https://github.com/golang/go"})
		body := readBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var link scrappertypes.LinkResponse
		require.NoError(t, json.Unmarshal(body, &link))
		assert.Equal(t, "https://github.com/golang/go", link.URL)
	})

	t.Run("remove non-existent link → 404", func(t *testing.T) {
		resp = doJSON(t, http.MethodDelete, e.scrapperURL+"/links", chatID,
			scrappertypes.RemoveLinkRequest{URL: "https://github.com/no-such/repo"})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("get links after remove → size=0", func(t *testing.T) {
		resp = doJSON(t, http.MethodGet, e.scrapperURL+"/links", chatID, nil)
		body := readBody(t, resp)

		var list scrappertypes.ListLinksResponse
		require.NoError(t, json.Unmarshal(body, &list))
		assert.Equal(t, int32(0), list.Size)
	})
}

func TestLinksUnknownChat(t *testing.T) {
	e := setupEnv(t)

	t.Run("get links for unknown chat → 404", func(t *testing.T) {
		resp := doJSON(t, http.MethodGet, e.scrapperURL+"/links", 777, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("add link for unknown chat → 404", func(t *testing.T) {
		resp := doJSON(t, http.MethodPost, e.scrapperURL+"/links", 777,
			scrappertypes.AddLinkRequest{URL: "https://github.com/golang/go"})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestAddLinkInvalidURL(t *testing.T) {
	e := setupEnv(t)
	const chatID int64 = 20

	doJSON(t, http.MethodPost, e.scrapperURL+fmt.Sprintf("/tg-chat/%d", chatID), 0, nil)

	t.Run("add invalid URL → 400", func(t *testing.T) {
		resp := doJSON(t, http.MethodPost, e.scrapperURL+"/links", chatID,
			scrappertypes.AddLinkRequest{URL: "not-a-url"})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("add empty URL → 400", func(t *testing.T) {
		resp := doJSON(t, http.MethodPost, e.scrapperURL+"/links", chatID,
			scrappertypes.AddLinkRequest{URL: ""})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestBotUpdates(t *testing.T) {
	e := setupEnv(t)

	t.Run("valid update → 200 + message sent", func(t *testing.T) {
		id := int64(42)
		desc := "new commit"
		update := botapi.LinkUpdate{
			ID:          id,
			URL:         "https://github.com/golang/go",
			Description: &desc,
			TgChatIDs:   []int64{100, 200},
		}
		resp := doJSON(t, http.MethodPost, e.botURL+"/updates", 0, update)
		body := readBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var result map[string]interface{}
		require.NoError(t, json.Unmarshal(body, &result))
		assert.Equal(t, "ok", result["status"])
	})

	t.Run("empty body → 400", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, e.botURL+"/updates", bytes.NewReader([]byte("{}")))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("missing URL → 400", func(t *testing.T) {
		update := botapi.LinkUpdate{TgChatIDs: []int64{1}}
		resp := doJSON(t, http.MethodPost, e.botURL+"/updates", 0, update)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("missing chat IDs → 400", func(t *testing.T) {
		update := botapi.LinkUpdate{URL: "https://example.com"}
		resp := doJSON(t, http.MethodPost, e.botURL+"/updates", 0, update)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestScrapperToBotNotification(t *testing.T) {
	e := setupEnv(t)
	const chatID int64 = 50

	resp := doJSON(t, http.MethodPost, e.scrapperURL+fmt.Sprintf("/tg-chat/%d", chatID), 0, nil)
	resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp = doJSON(t, http.MethodPost, e.scrapperURL+"/links", chatID,
		scrappertypes.AddLinkRequest{
			URL:  "https://github.com/testcontainers/testcontainers-go",
			Tags: []string{"testing"},
		})
	resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	id := int64(1)
	desc := "new release"
	update := botapi.LinkUpdate{
		ID:          id,
		URL:         "https://github.com/testcontainers/testcontainers-go",
		Description: &desc,
		TgChatIDs:   []int64{chatID},
	}
	resp = doJSON(t, http.MethodPost, e.botURL+"/updates", 0, update)
	body := readBody(t, resp)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	require.NoError(t, json.Unmarshal(body, &result))
	assert.Equal(t, "ok", result["status"])
	assert.Equal(t, "ok", result["status"])
}
