package integration_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	appport "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	infradb "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
	repository_orm "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/orm"
	repositorysql "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/sql"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func setupPostgres(t *testing.T) string {
	t.Helper()
	ctx := t.Context()

	container, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
		),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		container.Terminate(ctx)
	})

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	require.NoError(t, infradb.RunMigrations(dsn, "../../migrations"))

	return dsn
}

func addLinkTx(
	ctx context.Context,
	t *testing.T,
	txs appport.TransactionRunner,
	links domain.LinkRepository,
	subs domain.SubscriptionRepository,
	tags domain.SubscriptionTagRepository,
	chatID domain.ChatID,
	url domain.URL,
	sub *domain.Subscription,
) {
	t.Helper()
	err := txs.Run(ctx, func(c context.Context) error {
		lid, err := links.UpsertURL(c, url)
		if err != nil {
			return err
		}
		if _, insertErr := subs.Insert(c, chatID, lid); insertErr != nil {
			return err
		}
		if sub != nil && (len(sub.Tags) > 0 || len(sub.Filters) > 0) {
			return tags.BulkInsertForSubscription(c, chatID, lid, sub.Tags, sub.Filters)
		}
		return nil
	})
	require.NoError(t, err)
}

func removeLinkTx(
	ctx context.Context,
	t *testing.T,
	txs appport.TransactionRunner,
	links domain.LinkRepository,
	subs domain.SubscriptionRepository,
	chatID domain.ChatID,
	url domain.URL,
) error {
	t.Helper()
	return txs.Run(ctx, func(c context.Context) error {
		lid, err := links.GetIDByURL(c, url)
		if err != nil {
			return err
		}
		deleted, err := subs.DeleteByChatAndLink(c, chatID, lid)
		if err != nil {
			return err
		}
		if !deleted {
			return pkgerrors.ErrRemoveLinkDoesntExistOnChat
		}
		n, err := subs.CountByLinkID(c, lid)
		if err != nil {
			return err
		}
		if n == 0 {
			return links.DeleteByID(c, lid)
		}
		return nil
	})
}

func testLinkRepository(
	t *testing.T,
	linkRepo domain.LinkRepository,
	subRepo domain.SubscriptionRepository,
	tagRepo domain.SubscriptionTagRepository,
	txs appport.TransactionRunner,
) {
	t.Helper()
	ctx := t.Context()
	u := domain.URL("https://github.com/user/repo")
	sub := &domain.Subscription{Tags: []string{"go", "backend"}, Filters: []string{"main"}}

	t.Run("AddLink — ссылка сохранена", func(t *testing.T) {
		addLinkTx(ctx, t, txs, linkRepo, subRepo, tagRepo, 1, u, sub)

		links, err := linkRepo.GetByChatID(ctx, 1)
		require.NoError(t, err)
		require.Len(t, links, 1)
		assert.Equal(t, u, links[0].URL)
		assert.ElementsMatch(t, []string{"go", "backend"}, links[0].Tags)
		assert.ElementsMatch(t, []string{"main"}, links[0].Filters)
	})

	t.Run("AddLink — дублирующая ссылка возвращает ошибку", func(t *testing.T) {
		err := txs.Run(ctx, func(c context.Context) error {
			lid, err := linkRepo.UpsertURL(c, u)
			if err != nil {
				return err
			}
			_, err = subRepo.Insert(c, 1, lid)
			return err
		})
		assert.ErrorIs(t, err, pkgerrors.ErrAddLinkAlreadyExists)
	})

	t.Run("GetSubscribers — возвращает подписчиков", func(t *testing.T) {
		subs, err := linkRepo.GetSubscribers(ctx, u)
		require.NoError(t, err)
		assert.Contains(t, subs, domain.ChatID(1))
	})

	t.Run("RemoveLink — ссылка удалена", func(t *testing.T) {
		require.NoError(t, removeLinkTx(ctx, t, txs, linkRepo, subRepo, 1, u))

		links, err := linkRepo.GetByChatID(ctx, 1)
		require.NoError(t, err)
		assert.Empty(t, links)
	})

	t.Run("RemoveLink — несуществующая ссылка", func(t *testing.T) {
		err := removeLinkTx(ctx, t, txs, linkRepo, subRepo, 1, u)
		assert.ErrorIs(t, err, pkgerrors.ErrLinkNotFound)
	})
}

func testSubscriptionTagRepository(
	t *testing.T,
	linkRepo domain.LinkRepository,
	subRepo domain.SubscriptionRepository,
	tagRepo domain.SubscriptionTagRepository,
	txs appport.TransactionRunner,
) {
	t.Helper()
	ctx := t.Context()
	raw := "https://github.com/user/tag-crud"
	u := domain.URL(raw)
	addLinkTx(ctx, t, txs, linkRepo, subRepo, tagRepo, 1, u, &domain.Subscription{Filters: []string{"init"}})

	tags, err := tagRepo.ListByChatAndURL(ctx, 1, u)
	require.NoError(t, err)
	require.Len(t, tags, 1)
	assert.Equal(t, "init", tags[0].Name)
	assert.Equal(t, "filter", tags[0].Kind)

	require.NoError(t, tagRepo.Create(ctx, 1, u, "extra", "filter"))
	tags2, err := tagRepo.ListByChatAndURL(ctx, 1, u)
	require.NoError(t, err)
	require.Len(t, tags2, 2)

	require.NoError(t, tagRepo.Update(ctx, 1, u, "extra", "renamed", "filter"))
	tags3, err := tagRepo.ListByChatAndURL(ctx, 1, u)
	require.NoError(t, err)
	require.Len(t, tags3, 2)
	names := []string{tags3[0].Name, tags3[1].Name}
	assert.Contains(t, names, "init")
	assert.Contains(t, names, "renamed")

	require.ErrorIs(t, tagRepo.Create(ctx, 1, u, "init", "filter"), pkgerrors.ErrSubscriptionTagAlreadyExists)

	require.NoError(t, tagRepo.Delete(ctx, 1, u, "renamed", "filter"))
	tags4, err := tagRepo.ListByChatAndURL(ctx, 1, u)
	require.NoError(t, err)
	require.Len(t, tags4, 1)
}

func testLinkRepositoryPaginationAndState(
	t *testing.T,
	linkRepo domain.LinkRepository,
	subRepo domain.SubscriptionRepository,
	tagRepo domain.SubscriptionTagRepository,
	txs appport.TransactionRunner,
) {
	t.Helper()
	ctx := t.Context()
	u := domain.URL("https://github.com/user/pagination-state")
	addLinkTx(ctx, t, txs, linkRepo, subRepo, tagRepo, 1, u, nil)

	all, err := linkRepo.GetAllPaginated(ctx, 500, 0)
	require.NoError(t, err)
	var found *domain.Link
	for _, l := range all {
		if l.URL == u {
			found = l
			break
		}
	}
	require.NotNil(t, found)
	lc := time.Date(2022, 3, 4, 5, 0, 0, 0, time.UTC)
	lu := time.Date(2023, 4, 5, 6, 0, 0, 0, time.UTC)
	found.LastChecked = lc
	found.LastUpdated = lu
	require.NoError(t, linkRepo.SaveLinkState(ctx, found))

	tracked, err := linkRepo.GetByChatID(ctx, 1)
	require.NoError(t, err)
	var tl *domain.TrackedLink
	for _, x := range tracked {
		if x.URL == u {
			tl = x
			break
		}
	}
	require.NotNil(t, tl)
	assert.True(t, tl.LastChecked.Equal(lc))
	assert.True(t, tl.LastUpdated.Equal(lu))

	page, err := linkRepo.GetAllPaginated(ctx, 1, 0)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(page), 1)
}

func testChatRepository(t *testing.T, chatRepo domain.ChatRepository) {
	t.Helper()
	ctx := t.Context()

	t.Run("Register — чат зарегистрирован", func(t *testing.T) {
		err := chatRepo.Register(ctx, 42)
		require.NoError(t, err)
		assert.True(t, chatRepo.IsExists(ctx, 42))
	})

	t.Run("Register — повторная регистрация возвращает ошибку", func(t *testing.T) {
		err := chatRepo.Register(ctx, 42)
		assert.ErrorIs(t, err, pkgerrors.ErrRegisterChatAlreadyExists)
	})

	t.Run("Unregister — чат удалён", func(t *testing.T) {
		err := chatRepo.Unregister(ctx, 42)
		require.NoError(t, err)
		assert.False(t, chatRepo.IsExists(ctx, 42))
	})
}

func testOutboxRepositoryBatchMarkSent(t *testing.T, outboxRepo appport.OutboxRepository) {
	t.Helper()
	ctx := t.Context()

	events := []appport.OutboxEvent{
		{Topic: "linktracker.updates.v1", MessageKey: "batch-1", Payload: []byte("payload-1"), MaxAttempts: 5},
		{Topic: "linktracker.updates.v1", MessageKey: "batch-2", Payload: []byte("payload-2"), MaxAttempts: 5},
		{Topic: "linktracker.updates.v1", MessageKey: "batch-3", Payload: []byte("payload-3"), MaxAttempts: 5},
	}
	for _, event := range events {
		require.NoError(t, outboxRepo.Enqueue(ctx, event))
	}

	pendingBefore, err := outboxRepo.FetchPending(ctx, 10)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(pendingBefore), 3)

	idByKey := make(map[string]int64, len(pendingBefore))
	for _, event := range pendingBefore {
		idByKey[event.MessageKey] = event.ID
	}

	ids := []int64{idByKey["batch-1"], idByKey["batch-2"]}
	require.NotZero(t, ids[0])
	require.NotZero(t, ids[1])
	require.NoError(t, outboxRepo.MarkSentBatch(ctx, ids))

	pendingAfter, err := outboxRepo.FetchPending(ctx, 10)
	require.NoError(t, err)

	var stillPendingKeys []string
	for _, event := range pendingAfter {
		if strings.HasPrefix(event.MessageKey, "batch-") {
			stillPendingKeys = append(stillPendingKeys, event.MessageKey)
		}
	}
	assert.ElementsMatch(t, []string{"batch-3"}, stillPendingKeys)
}

func TestSqlRepositories(t *testing.T) {
	dsn := setupPostgres(t)

	pool, err := infradb.NewPgxPool(t.Context(), dsn)
	require.NoError(t, err)

	chatRepo := repositorysql.NewSQLChatRepository(pool)
	require.NoError(t, chatRepo.Register(t.Context(), 1))

	linkRepo := repositorysql.NewSQLLinkRepository(pool)
	subRepo := repositorysql.NewSQLSubscriptionRepository(pool)
	tagRepo := repositorysql.NewSQLSubscriptionTagRepository(pool)
	outboxRepo := repositorysql.NewSQLOutboxRepository(pool)
	txs := repositorysql.NewSQLTransactionRunner(pool)

	t.Run("ChatRepository", func(t *testing.T) {
		testChatRepository(t, repositorysql.NewSQLChatRepository(pool))
	})

	t.Run("LinkRepository", func(t *testing.T) {
		testLinkRepository(t, linkRepo, subRepo, tagRepo, txs)
	})

	t.Run("SubscriptionTagRepository", func(t *testing.T) {
		testSubscriptionTagRepository(t, linkRepo, subRepo, tagRepo, txs)
	})

	t.Run("LinkRepository pagination and SaveLinkState", func(t *testing.T) {
		testLinkRepositoryPaginationAndState(t, linkRepo, subRepo, tagRepo, txs)
	})

	t.Run("OutboxRepository MarkSentBatch", func(t *testing.T) {
		testOutboxRepositoryBatchMarkSent(t, outboxRepo)
	})
}

func TestOrmRepositories(t *testing.T) {
	dsn := setupPostgres(t)

	gormDB, err := infradb.NewGormDB(dsn)
	require.NoError(t, err)

	chatRepo := repository_orm.NewOrmChatRepository(gormDB)
	require.NoError(t, chatRepo.Register(t.Context(), 1))

	linkRepo := repository_orm.NewOrmLinkRepository(gormDB)
	subRepo := repository_orm.NewOrmSubscriptionRepository(gormDB)
	tagRepo := repository_orm.NewOrmSubscriptionTagRepository(gormDB)
	outboxRepo := repository_orm.NewOrmOutboxRepository(gormDB)
	txs := repository_orm.NewOrmTransactionRunner(gormDB)

	t.Run("ChatRepository", func(t *testing.T) {
		testChatRepository(t, repository_orm.NewOrmChatRepository(gormDB))
	})

	t.Run("LinkRepository", func(t *testing.T) {
		testLinkRepository(t, linkRepo, subRepo, tagRepo, txs)
	})

	t.Run("SubscriptionTagRepository", func(t *testing.T) {
		testSubscriptionTagRepository(t, linkRepo, subRepo, tagRepo, txs)
	})

	t.Run("LinkRepository pagination and SaveLinkState", func(t *testing.T) {
		testLinkRepositoryPaginationAndState(t, linkRepo, subRepo, tagRepo, txs)
	})

	t.Run("OutboxRepository MarkSentBatch", func(t *testing.T) {
		testOutboxRepositoryBatchMarkSent(t, outboxRepo)
	})
}

func TestAccessTypeConfig(t *testing.T) {
	dsn := setupPostgres(t)

	t.Run("SQL реализация", func(t *testing.T) {
		pool, err := infradb.NewPgxPool(t.Context(), dsn)
		require.NoError(t, err)
		repo := repositorysql.NewSQLLinkRepository(pool)
		assert.NotNil(t, repo)
		var _ domain.LinkRepository = repo
	})

	t.Run("ORM реализация", func(t *testing.T) {
		gormDB, err := infradb.NewGormDB(dsn)
		require.NoError(t, err)
		repo := repository_orm.NewOrmLinkRepository(gormDB)
		assert.NotNil(t, repo)
		var _ domain.LinkRepository = repo
	})

	t.Run("SQL SubscriptionTagRepository", func(t *testing.T) {
		pool, err := infradb.NewPgxPool(t.Context(), dsn)
		require.NoError(t, err)
		repo := repositorysql.NewSQLSubscriptionTagRepository(pool)
		var _ domain.SubscriptionTagRepository = repo
		assert.NotNil(t, repo)
	})

	t.Run("ORM SubscriptionTagRepository", func(t *testing.T) {
		gormDB, err := infradb.NewGormDB(dsn)
		require.NoError(t, err)
		repo := repository_orm.NewOrmSubscriptionTagRepository(gormDB)
		var _ domain.SubscriptionTagRepository = repo
		assert.NotNil(t, repo)
	})
}
