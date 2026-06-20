package infrastructure

import (
	"context"
	"log/slog"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/observability"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/valkey"
	"go.uber.org/fx"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
	repositoryorm "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/orm"
	repositorysql "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/sql"
)

type RepositoriesParams struct {
	fx.In
	Config  *db.Config
	Logger  *slog.Logger
	Metrics *observability.Metrics
}

type RepositoriesResult struct {
	fx.Out
	LinkRepo   domain.LinkRepository
	ChatRepo   domain.ChatRepository
	SubRepo    domain.SubscriptionRepository
	TagRepo    domain.SubscriptionTagRepository
	Txs        port.TransactionRunner
	OutboxRepo port.OutboxRepository
}

func ProvideRepositories(p RepositoriesParams) (RepositoriesResult, error) {
	var result RepositoriesResult

	if strings.ToUpper(p.Config.AccessType) == "ORM" {
		gormDB, err := db.NewGormDB(p.Config.DBDSN)
		if err != nil {
			return result, err
		}
		result.LinkRepo = repositoryorm.NewOrmLinkRepository(gormDB)
		result.ChatRepo = repositoryorm.NewOrmChatRepository(gormDB)
		result.SubRepo = repositoryorm.NewOrmSubscriptionRepository(gormDB)
		result.TagRepo = repositoryorm.NewOrmSubscriptionTagRepository(gormDB)
		result.Txs = repositoryorm.NewOrmTransactionRunner(gormDB)
		result.OutboxRepo = repositoryorm.NewOrmOutboxRepository(gormDB)
		p.Logger.Info("используется ORM-реализация репозитория")
	} else {
		pool, err := db.NewPgxPool(context.Background(), p.Config.DBDSN)
		if err != nil {
			return result, err
		}
		result.LinkRepo = repositorysql.NewSQLLinkRepository(pool)
		result.ChatRepo = repositorysql.NewSQLChatRepository(pool)
		result.SubRepo = repositorysql.NewSQLSubscriptionRepository(pool)
		result.TagRepo = repositorysql.NewSQLSubscriptionTagRepository(pool)
		result.Txs = repositorysql.NewSQLTransactionRunner(pool)
		result.OutboxRepo = repositorysql.NewSQLOutboxRepository(pool)
		p.Logger.Info("используется SQL-реализация репозитория")
	}

	result.LinkRepo = &measuredLinkRepository{next: result.LinkRepo, metrics: p.Metrics}
	result.ChatRepo = &measuredChatRepository{next: result.ChatRepo, metrics: p.Metrics}
	result.SubRepo = &measuredSubscriptionRepository{next: result.SubRepo, metrics: p.Metrics}
	result.TagRepo = &measuredSubscriptionTagRepository{next: result.TagRepo, metrics: p.Metrics}
	result.Txs = &measuredTransactionRunner{next: result.Txs, metrics: p.Metrics}
	result.OutboxRepo = &measuredOutboxRepository{next: result.OutboxRepo, metrics: p.Metrics}

	return result, nil
}

func ProvideCacheRepo(lc fx.Lifecycle, cfg *db.Config) (port.CacheRepository, error) {
	client, err := valkey.NewUniversalClient(cfg)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStop: func(_ context.Context) error {
			return client.Close()
		},
	})

	return valkey.NewRepository(client), nil
}

var Module = fx.Module(
	"scrapper_infrastructure",
	fx.Provide(
		ProvideRepositories,
		ProvideCacheRepo,
	),
)
