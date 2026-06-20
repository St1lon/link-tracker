package integration_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/cache/linklist"
	addlinkuc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/add"
	getlinksuc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/get"
	removelinkuc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/remove"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
	chat_repository "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/chat"
	link_repository "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/link"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/valkey"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

func TestValkeyLinkListCache(t *testing.T) {
	if testing.Short() {
		t.Skip("docker")
	}
	ctx := t.Context()
	t.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")

	req := testcontainers.ContainerRequest{
		Image:        "valkey/valkey:8.1",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForListeningPort("6379/tcp").WithStartupTimeout(90 * time.Second),
	}
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := c.Terminate(ctx); err != nil {
			t.Logf("terminate valkey container: %v", err)
		}
	})

	mapped, err := c.MappedPort(ctx, "6379")
	require.NoError(t, err)
	addr := "127.0.0.1:" + mapped.Port()

	dbCfg := &db.Config{
		ValkeyAddrs:    addr,
		ValkeyPassword: "",
		ValkeyTTL:      5 * time.Minute,
	}
	client, err := valkey.NewUniversalClient(dbCfg)
	require.NoError(t, err)
	t.Cleanup(func() { client.Close() })
	cacheRepo := valkey.NewRepository(client)

	chatRepo := chat_repository.NewMemoryChatRepository()
	linkRepo := link_repository.NewMemoryLinkRepository()
	txs := link_repository.NewMemoryTransactionRunner(linkRepo)
	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
	require.NoError(t, chatRepo.Register(ctx, domain.ChatID(42)))

	getUC := getlinksuc.NewUsecase(linkRepo, chatRepo, linklist.NewCache(cacheRepo), 30*time.Minute)
	addUC := addlinkuc.NewUsecase(linkRepo, linkRepo, chatRepo, linkRepo, cacheRepo, txs, logger)
	removeUC := removelinkuc.NewUsecase(linkRepo, linkRepo, chatRepo, cacheRepo, txs, logger)

	_, err = getUC.Execute(ctx, &getlinksuc.Request{ChatID: domain.ChatID(42)})
	require.NoError(t, err)

	raw, err := cacheRepo.Get(ctx, linklist.Key(domain.ChatID(42)))
	require.NoError(t, err)
	var body scrapperapi.ListLinksResponse
	require.NoError(t, json.Unmarshal(raw, &body))
	require.Empty(t, body.Links)
	require.EqualValues(t, 0, body.Size)

	_, err = addUC.Execute(ctx, &addlinkuc.Request{ChatID: domain.ChatID(42), RawURL: "https://github.com/a/b", Labels: nil})
	require.NoError(t, err)

	_, err = cacheRepo.Get(ctx, linklist.Key(domain.ChatID(42)))
	require.Error(t, err)

	links, err := getUC.Execute(ctx, &getlinksuc.Request{ChatID: domain.ChatID(42)})
	require.NoError(t, err)
	require.Len(t, links, 1)

	raw, err = cacheRepo.Get(ctx, linklist.Key(domain.ChatID(42)))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &body))
	require.Len(t, body.Links, 1)
	require.Equal(t, "https://github.com/a/b", body.Links[0].URL)
	require.EqualValues(t, 1, body.Size)

	_, err = removeUC.Execute(ctx, &removelinkuc.Request{ChatID: domain.ChatID(42), RawURL: "https://github.com/a/b"})
	require.NoError(t, err)

	_, err = cacheRepo.Get(ctx, linklist.Key(domain.ChatID(42)))
	require.Error(t, err)
}
