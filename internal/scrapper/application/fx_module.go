package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/observability"
	middleware2 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/middleware"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/github"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/stackoverflow"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/scheduler"
	"go.uber.org/fx"
	"google.golang.org/grpc"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/cache/linklist"
	appcontroller "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/controller"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	registerchatuc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/register"
	unregisterchatuc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/unregister"
	addlinkuc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/add"
	getlinksuc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/get"
	removelinkuc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/remove"
	createsubtaguc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/create"
	deletesubtaguc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/delete"
	listsubtaguc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/listing"
	updatesubtaguc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/update"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/client"
	infradb "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
	infragrpc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/grpc"
	infrakafka "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/kafka"
	infrasheduler "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/sheduler"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/avro"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
)

const (
	modeGrpc  = "grpc"
	modeKafka = "kafka"
)

type ServerParams struct {
	fx.In
	Logger    *slog.Logger
	Config    *infradb.Config
	Metrics   *observability.Metrics
	LinkRepo  domain.LinkRepository
	ChatRepo  domain.ChatRepository
	SubRepo   domain.SubscriptionRepository
	TagRepo   domain.SubscriptionTagRepository
	Txs       port.TransactionRunner
	CacheRepo port.CacheRepository
	Lifecycle fx.Lifecycle
}

type BotNotifierConfig struct {
	Transport            string
	CommunicationMode    string
	BotURL               string
	BotGrpcAddr          string
	KafkaBrokers         string
	KafkaTopicUpdates    string
	KafkaTopicFailures   string
	KafkaTopicRawUpdates string
	SchemaRegistryURL    string
	// Resilience
	BotTimeout                 time.Duration
	BotRetryAttempts           int
	BotRetryBackoff            time.Duration
	BotRetryBackoffExponential bool
	BotRetryCodes              []int
	BotCBFailureThreshold      uint32
	BotCBWaitDuration          time.Duration
	BotCBInterval              time.Duration
	// Rate limiting (for HTTP server)
	RateLimitRPS             float64
	RateLimitBurst           int
	RateLimitIPTTL           time.Duration
	RateLimitCleanupInterval time.Duration
}

func ProvideBotNotifierConfig(cfg *infradb.Config) *BotNotifierConfig {
	return &BotNotifierConfig{
		Transport:                  cfg.EventTransport,
		CommunicationMode:          cfg.CommunicationMode,
		BotURL:                     cfg.BotURL,
		BotGrpcAddr:                cfg.BotGrpcAddr,
		KafkaBrokers:               cfg.KafkaBrokers,
		KafkaTopicUpdates:          cfg.KafkaTopicUpdates,
		KafkaTopicFailures:         cfg.KafkaTopicFailures,
		KafkaTopicRawUpdates:       cfg.KafkaTopicRawUpdates,
		SchemaRegistryURL:          cfg.SchemaRegistryURL,
		BotTimeout:                 cfg.BotTimeout,
		BotRetryAttempts:           cfg.BotRetryAttempts,
		BotRetryBackoff:            cfg.BotRetryBackoff,
		BotRetryBackoffExponential: cfg.BotRetryBackoffExponential,
		BotRetryCodes:              cfg.BotRetryCodes,
		BotCBFailureThreshold:      cfg.BotCBFailureThreshold,
		BotCBWaitDuration:          cfg.BotCBWaitDuration,
		BotCBInterval:              cfg.BotCBInterval,
		RateLimitRPS:               cfg.RateLimitRPS,
		RateLimitBurst:             cfg.RateLimitBurst,
		RateLimitIPTTL:             cfg.RateLimitIPTTL,
		RateLimitCleanupInterval:   cfg.RateLimitCleanupInterval,
	}
}

func ProvideBotClient(logger *slog.Logger, cfg *BotNotifierConfig, _ fx.Lifecycle, outboxRepo port.OutboxRepository) (port.BotNotifier, error) {
	transport := cfg.Transport
	if transport == "" {
		transport = cfg.CommunicationMode
	}

	if transport == modeGrpc {
		client, err := infragrpc.NewBotGrpcClient(cfg.BotGrpcAddr, logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create Bot gRPC client: %w", err)
		}
		logger.Info("Bot notifier transport: gRPC", slog.String("bot_grpc_addr", cfg.BotGrpcAddr))
		return client, nil
	}
	if transport == modeKafka {
		return createKafkaNotifier(logger, cfg, outboxRepo)
	}

	var fallback client.EventPublisher
	if outboxRepo != nil {
		cfgKafka := infrakafka.NewConfigFromValues(cfg.KafkaBrokers, cfg.KafkaTopicUpdates, cfg.KafkaTopicFailures, "")
		cfgKafka.SchemaRegistryURL = cfg.SchemaRegistryURL
		codec, err := avro.NewEventCodec(context.Background(), avro.NewSchemaRegistryClient(cfg.SchemaRegistryURL), avro.TopicValueSubject(cfgKafka.Topic), avro.TopicValueSubject(cfgKafka.FailuresTopic))
		if err != nil {
			logger.Warn("failed to init avro codec for fallback, Kafka fallback disabled", slog.String("error", err.Error()))
		} else {
			fallback = infrakafka.NewOutboxNotifier(logger, outboxRepo, cfgKafka, codec)
		}
	}

	httpClient := client.NewBotClient(
		cfg.BotURL,
		logger,
		fallback,
		client.NewCBConfig(cfg.BotCBFailureThreshold, cfg.BotCBWaitDuration, cfg.BotCBInterval),
		client.NewRetryCfg(cfg.BotTimeout, cfg.BotRetryAttempts, cfg.BotRetryBackoff, cfg.BotRetryCodes, cfg.BotRetryBackoffExponential),
	)
	logger.Info("Bot notifier transport: HTTP",
		slog.String("bot_url", cfg.BotURL),
		slog.Int("retry_attempts", cfg.BotRetryAttempts),
		slog.Duration("timeout", cfg.BotTimeout),
	)
	return httpClient, nil
}

func createKafkaNotifier(logger *slog.Logger, cfg *BotNotifierConfig, outboxRepo port.OutboxRepository) (port.BotNotifier, error) {
	if cfg.KafkaTopicRawUpdates != "" {
		pub, err := infrakafka.NewRawUpdatesPublisher(logger, cfg.KafkaBrokers, cfg.KafkaTopicRawUpdates)
		if err != nil {
			return nil, fmt.Errorf("failed to create raw updates publisher: %w", err)
		}
		logger.Info("Bot notifier transport: Kafka → AI Agent (raw updates)",
			slog.String("kafka_brokers", cfg.KafkaBrokers),
			slog.String("kafka_topic_raw_updates", cfg.KafkaTopicRawUpdates),
		)
		return pub, nil
	}
	cfgKafka := infrakafka.NewConfigFromValues(cfg.KafkaBrokers, cfg.KafkaTopicUpdates, cfg.KafkaTopicFailures, "")
	cfgKafka.SchemaRegistryURL = cfg.SchemaRegistryURL
	codec, err := avro.NewEventCodec(context.Background(), avro.NewSchemaRegistryClient(cfg.SchemaRegistryURL), avro.TopicValueSubject(cfgKafka.Topic), avro.TopicValueSubject(cfgKafka.FailuresTopic))
	if err != nil {
		return nil, fmt.Errorf("failed to init avro codec: %w", err)
	}
	logger.Info("Bot notifier transport: Kafka (transactional outbox)",
		slog.String("kafka_brokers", strings.Join(cfgKafka.Brokers, ",")),
		slog.String("kafka_topic_updates", cfgKafka.Topic),
		slog.String("kafka_topic_failures", cfgKafka.FailuresTopic),
		slog.String("schema_registry_url", cfg.SchemaRegistryURL),
	)
	if outboxRepo == nil {
		return nil, errors.New("outbox repository is not configured")
	}
	return infrakafka.NewOutboxNotifier(logger, outboxRepo, cfgKafka, codec), nil
}

func SetupOutboxRelay(logger *slog.Logger, cfg *BotNotifierConfig, lifecycle fx.Lifecycle, outboxRepo port.OutboxRepository) error {
	if strings.ToLower(strings.TrimSpace(cfg.Transport)) != "kafka" {
		return nil
	}
	if outboxRepo == nil {
		return errors.New("outbox repository is not configured")
	}

	cfgKafka := infrakafka.NewConfigFromValues(cfg.KafkaBrokers, cfg.KafkaTopicUpdates, cfg.KafkaTopicFailures, "")
	cfgKafka.SchemaRegistryURL = cfg.SchemaRegistryURL
	producer, err := infrakafka.NewProducer(logger, cfgKafka)
	if err != nil {
		return fmt.Errorf("failed to create outbox producer: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	lifecycle.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go runOutboxRelay(ctx, logger, producer, outboxRepo)
			return nil
		},
		OnStop: func(context.Context) error {
			cancel()
			return producer.Close()
		},
	})
	logger.Info("outbox relay started", slog.String("kafka_brokers", strings.Join(cfgKafka.Brokers, ",")))
	return nil
}

func runOutboxRelay(ctx context.Context, logger *slog.Logger, producer *infrakafka.Producer, outboxRepo port.OutboxRepository) {
	const (
		relayInterval    = 2 * time.Second
		maxPendingEvents = 100
		maxRetryDelay    = 5 * time.Second
	)
	ticker := time.NewTicker(relayInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			events, err := outboxRepo.FetchPending(ctx, maxPendingEvents)
			if err != nil {
				logger.Warn("failed to fetch outbox events", slog.String("error", err.Error()))
				continue
			}
			ids := make([]int64, 0, len(events))
			for _, event := range events {
				if publishErr := producer.Publish(event.Topic, event.MessageKey, event.Payload); publishErr != nil {
					logger.Warn("failed to publish outbox event", slog.Int64("id", event.ID), slog.String("error", publishErr.Error()))
					_ = outboxRepo.MarkRetryOrFail(ctx, event.ID, maxRetryDelay, publishErr.Error())
					continue
				}
				ids = append(ids, event.ID)
			}
			if len(ids) > 0 {
				if markErr := outboxRepo.MarkSentBatch(ctx, ids); markErr != nil {
					logger.Warn("failed to mark outbox events as sent", slog.Int("count", len(ids)), slog.String("error", markErr.Error()))
				}
			}
		}
	}
}

func ProvideCheckers(logger *slog.Logger, cfg *infradb.Config, metrics *observability.Metrics) []scheduler.LinkChecker {
	checkerCfg := func(cbName string) sharedhttp.ResilientConfig {
		return sharedhttp.ResilientConfig{
			Timeout:            cfg.CheckerHTTPTimeout,
			Attempts:           cfg.CheckerRetryAttempts,
			Backoff:            cfg.CheckerRetryBackoff,
			Exponential:        cfg.CheckerRetryBackoffExponential,
			RetryCodes:         cfg.CheckerRetryCodes,
			CBName:             cbName,
			CBInterval:         cfg.CheckerCBInterval,
			CBWaitDuration:     cfg.CheckerCBWaitDuration,
			CBFailureThreshold: cfg.CheckerCBFailureThreshold,
		}
	}
	checkers := []scheduler.LinkChecker{
		github.NewCheckerWithConfig(cfg.GithubToken, "", logger, checkerCfg("GitHub-CircuitBreaker")),
		stackoverflow.NewCheckerWithConfig(cfg.StackOverflowKey, "", logger, checkerCfg("StackOverflow-CircuitBreaker")),
	}
	return measuredCheckers(checkers, metrics)
}

func setupHTTPServer(serverCtx context.Context, p ServerParams, httpHandler *appcontroller.ScrapperHandler, serverCancel context.CancelFunc) {
	logger := p.Logger
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(p.Metrics.InstrumentHTTP)
	r.Use(apiRequestSourceMiddleware(p.Metrics))
	r.Use(middleware2.RateLimitMiddleware(serverCtx, p.Config.RateLimitRPS, p.Config.RateLimitBurst, p.Config.RateLimitIPTTL, p.Config.RateLimitCleanupInterval, logger))
	r.Handle("/metrics", p.Metrics.Handler())
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	httpHandler.RegisterRoutes(r)

	const (
		readWriteTimeout = 15 * time.Second
		idleTimeout      = 60 * time.Second
	)
	httpServer := &http.Server{
		Addr:         ":" + p.Config.Port,
		Handler:      r,
		ReadTimeout:  readWriteTimeout,
		WriteTimeout: readWriteTimeout,
		IdleTimeout:  idleTimeout,
	}

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				logger.Info("scrapper HTTP-сервер запущен", slog.String("addr", httpServer.Addr))
				if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Error("HTTP server error", slog.String("err", err.Error()))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			serverCancel() // останавливаем горутину чистки rate limiter
			logger.Info("остановка HTTP-сервера")
			return httpServer.Shutdown(ctx)
		},
	})
}

func setupScheduler(p ServerParams, botClient port.BotNotifier, checkers []scheduler.LinkChecker) error {
	logger := p.Logger
	checkCycle, err := scheduler.NewLinkScheduler(
		p.LinkRepo,
		botClient,
		checkers,
		logger,
		p.Config.SchedulerLinkPageSize,
		p.Config.SchedulerLinkWorkers,
		p.Config.SchedulerMegaBatchSize,
		p.Txs,
	)
	if err != nil {
		return fmt.Errorf("failed to create scheduler: %w", err)
	}

	trigger, err := infrasheduler.New(logger, func() {
		_ = checkCycle.RunCheckCycle(context.Background())
	})
	if err != nil {
		return fmt.Errorf("failed to create scheduler trigger: %w", err)
	}

	interval, err := time.ParseDuration(p.Config.SchedulerInterval)
	if err != nil {
		logger.Warn("invalid SCHEDULER_INTERVAL format, using 1m",
			slog.String("value", p.Config.SchedulerInterval))
		interval = time.Minute
	}

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			return trigger.Start(interval)
		},
		OnStop: func(_ context.Context) error {
			logger.Info("остановка планировщика")
			return trigger.Stop()
		},
	})
	return nil
}

func RunScrapperServer(p ServerParams, botClient port.BotNotifier, checkers []scheduler.LinkChecker) error {
	logger := p.Logger
	setupScrapperMetrics(p)

	registerChatUC := registerchatuc.NewUsecase(p.ChatRepo, logger)
	unregisterChatUC := unregisterchatuc.NewUsecase(p.LinkRepo, p.SubRepo, p.ChatRepo, p.CacheRepo, p.Txs, logger)
	addLinkUC := addlinkuc.NewUsecase(p.LinkRepo, p.SubRepo, p.ChatRepo, p.TagRepo, p.CacheRepo, p.Txs, logger)
	removeLinkUC := removelinkuc.NewUsecase(p.LinkRepo, p.SubRepo, p.ChatRepo, p.CacheRepo, p.Txs, logger)
	getLinksUC := getlinksuc.NewUsecase(p.LinkRepo, p.ChatRepo, linklist.NewCache(p.CacheRepo), p.Config.ValkeyTTL)
	listSubTagUC := listsubtaguc.NewUsecase(p.ChatRepo, p.TagRepo)
	createSubTagUC := createsubtaguc.NewUsecase(p.ChatRepo, p.TagRepo, p.CacheRepo)
	updateSubTagUC := updatesubtaguc.NewUsecase(p.ChatRepo, p.TagRepo, p.CacheRepo)
	deleteSubTagUC := deletesubtaguc.NewUsecase(p.ChatRepo, p.TagRepo, p.CacheRepo)

	httpHandler := appcontroller.NewScrapperHandler(
		registerChatUC,
		unregisterChatUC,
		addLinkUC,
		removeLinkUC,
		getLinksUC,
		listSubTagUC,
		createSubTagUC,
		updateSubTagUC,
		deleteSubTagUC,
		logger,
	)

	serverCtx, serverCancel := context.WithCancel(context.Background())
	setupHTTPServer(serverCtx, p, httpHandler, serverCancel)

	if p.Config.CommunicationMode == modeGrpc {
		err := registerScrapperGRPCServer(
			p.Lifecycle,
			p.Config,
			registerChatUC,
			unregisterChatUC,
			addLinkUC,
			removeLinkUC,
			getLinksUC,
			createSubTagUC,
			deleteSubTagUC,
			logger,
		)
		if err != nil {
			return err
		}
	}

	if err := setupScheduler(p, botClient, checkers); err != nil {
		return err
	}

	logger.Info("scrapper-приложение инициализировано")
	return nil
}

var Module = fx.Module(
	"scrapper_application",
	fx.Provide(ProvideMetrics),
	fx.Provide(ProvideBotNotifierConfig),
	fx.Provide(ProvideBotClient),
	fx.Provide(ProvideCheckers),
	fx.Invoke(SetupOutboxRelay),
	fx.Invoke(RunScrapperServer),
)

func registerScrapperGRPCServer(
	lifecycle fx.Lifecycle,
	cfg *infradb.Config,
	registerChatUC *registerchatuc.Usecase,
	unregisterChatUC *unregisterchatuc.Usecase,
	addLinkUC *addlinkuc.Usecase,
	removeLinkUC *removelinkuc.Usecase,
	getLinksUC *getlinksuc.Usecase,
	createSubTagUC *createsubtaguc.Usecase,
	deleteSubTagUC *deletesubtaguc.Usecase,
	logger *slog.Logger,
) error {
	grpcAddr := ":" + cfg.GrpcPort
	var lc net.ListenConfig
	grpcLn, err := lc.Listen(context.Background(), "tcp", grpcAddr)
	if err != nil {
		return fmt.Errorf("failed to start Scrapper gRPC server: %w", err)
	}

	grpcSrv := grpc.NewServer()
	scrapperv1.RegisterScrapperServiceServer(
		grpcSrv,
		infragrpc.NewScrapperGrpcServer(registerChatUC, unregisterChatUC, addLinkUC, removeLinkUC, getLinksUC, createSubTagUC, deleteSubTagUC, logger),
	)

	lifecycle.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				logger.Info("scrapper gRPC-сервер запущен", slog.String("addr", grpcAddr))
				if serveErr := grpcSrv.Serve(grpcLn); serveErr != nil {
					logger.Error("gRPC server error", slog.String("err", serveErr.Error()))
				}
			}()
			return nil
		},
		OnStop: func(_ context.Context) error {
			logger.Info("остановка gRPC-сервера")
			grpcSrv.GracefulStop()
			return nil
		},
	})
	return nil
}
