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
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/kafka"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/observability"
	"go.uber.org/fx"
	"google.golang.org/grpc"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/controller"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/adapter/telegram"
	infraclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/client"
	botgrpc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/grpc"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/idempotency"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/avro"
	grpcbotv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/botv1"
)

const (
	serverReadTimeout       = 15 * time.Second
	serverWriteTimeout      = 15 * time.Second
	serverIdleTimeout       = 60 * time.Second
	updateProcessingTimeout = 30 * time.Second
)

type BotParams struct {
	fx.In
	Logger    *slog.Logger
	Config    *infrastructure.BotConfig
	Metrics   *observability.Metrics
	Lifecycle fx.Lifecycle
}

func ProvideBotAdapter(logger *slog.Logger, cfg *infrastructure.BotConfig) (*telegram.BotAdapter, error) {
	adapter, err := telegram.NewBotAdapter(cfg.TelegramToken, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize bot: %w", err)
	}

	registerErr := adapter.RegisterAllCommands()
	if registerErr != nil {
		logger.Warn("failed to register commands", slog.String("error", registerErr.Error()))
	}

	return adapter, nil
}

func ProvideKafkaConsumer(logger *slog.Logger, cfg *infrastructure.BotConfig, _ *telegram.BotAdapter) (*kafka.Consumer, error) {
	kafkaCfg := kafka.NewConfigFromValues(cfg.KafkaBrokers, cfg.KafkaConsumerGroup, cfg.KafkaTopicUpdates, cfg.KafkaTopicFailures)
	kafkaCfg.RetryAttempts = cfg.KafkaConsumerRetryAttempts
	if ttl, err := time.ParseDuration(strings.TrimSpace(cfg.KafkaConsumerIdempotencyTTL)); err == nil && ttl > 0 {
		kafkaCfg.IdempotencyTTL = ttl
	}

	idStore := idempotency.NewRedisStore(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	consumer, err := kafka.NewConsumer(logger, kafkaCfg, kafka.WithIdempotencyStore(idStore))
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Kafka consumer: %w", err)
	}
	return consumer, nil
}

func ProvideScrapperService(logger *slog.Logger, cfg *infrastructure.BotConfig, metrics *observability.Metrics) (port.ScrapperService, error) {
	if cfg.ScrapperTransport == "grpc" {
		client, err := botgrpc.NewScrapperGrpcClient(cfg.ScrapperGrpcAddr)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize Scrapper gRPC client: %w", err)
		}
		logger.Info("клиент Scrapper: gRPC", slog.String("addr", cfg.ScrapperGrpcAddr))
		return newMeasuredScrapperService(client, metrics), nil
	}

	client := infraclient.NewScrapperClient(cfg.ScrapperURL, logger)
	logger.Info("клиент Scrapper: HTTP", slog.String("url", cfg.ScrapperURL))
	return newMeasuredScrapperService(client, metrics), nil
}

func ProvideEventCodec(cfg *infrastructure.BotConfig) (*avro.EventCodec, error) {
	registry := avro.NewSchemaRegistryClient(cfg.SchemaRegistryURL)
	codec, err := avro.NewEventCodec(context.Background(), registry, avro.TopicValueSubject(cfg.KafkaTopicUpdates), avro.TopicValueSubject(cfg.KafkaTopicFailures))
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Avro codec: %w", err)
	}
	return codec, nil
}

func setupHTTPServer(p BotParams, handler *controller.BotHandler) {
	r := chi.NewRouter()
	r.Use(p.Metrics.InstrumentHTTP)
	r.Handle("/metrics", p.Metrics.Handler())
	r.Post("/updates", handler.HandleUpdate)
	r.Post("/check-failures", handler.HandleCheckFailures)
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	httpServer := &http.Server{
		Addr:         ":" + p.Config.Port,
		Handler:      r,
		ReadTimeout:  serverReadTimeout,
		WriteTimeout: serverWriteTimeout,
		IdleTimeout:  serverIdleTimeout,
	}

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				p.Logger.Info("bot HTTP-сервер запущен", slog.String("addr", httpServer.Addr))
				if listenErr := httpServer.ListenAndServe(); listenErr != nil && !errors.Is(listenErr, http.ErrServerClosed) {
					p.Logger.Error("HTTP server error", slog.String("err", listenErr.Error()))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			p.Logger.Info("остановка HTTP-сервера")
			return httpServer.Shutdown(ctx)
		},
	})
}

func setupGRPCServer(p BotParams, notifyUseCase *usecase.NotifyUseCase) error {
	logger := p.Logger
	if p.Config.CommunicationMode == "grpc" {
		grpcAddr := ":" + p.Config.GrpcPort
		var lc net.ListenConfig
		grpcLn, err := lc.Listen(context.Background(), "tcp", grpcAddr)
		if err != nil {
			return fmt.Errorf("failed to start Bot gRPC server: %w", err)
		}

		grpcSrv := grpc.NewServer()
		grpcbotv1.RegisterBotServiceServer(grpcSrv, botgrpc.NewBotGrpcServer(notifyUseCase, logger))

		p.Lifecycle.Append(fx.Hook{
			OnStart: func(_ context.Context) error {
				go func() {
					logger.Info("bot gRPC-сервер запущен", slog.String("addr", grpcAddr))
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
	}
	return nil
}

func setupKafkaConsumer(p BotParams, consumer *kafka.Consumer, codec *avro.EventCodec, notifyUseCase *usecase.NotifyUseCase) {
	logger := p.Logger
	if consumer != nil {
		consumeCtx, cancelConsume := context.WithCancel(context.Background())

		updatesTopic := p.Config.KafkaTopicUpdates
		failuresTopic := p.Config.KafkaTopicFailures
		var eventCodec kafka.EventCodec = codec
		if p.Config.KafkaTopicProcessedUpdates != "" {
			updatesTopic = p.Config.KafkaTopicProcessedUpdates
			failuresTopic = ""
			eventCodec = kafka.NewJSONEventCodec()
			logger.Info("Bot Kafka consumer: reading from AI Agent processed updates",
				slog.String("topic", updatesTopic),
			)
		}

		p.Lifecycle.Append(fx.Hook{
			OnStart: func(_ context.Context) error {
				go func() {
					err := consumer.ConsumeEvents(consumeCtx, eventCodec, notifyUseCase, updatesTopic, failuresTopic)
					if err != nil && !errors.Is(err, context.Canceled) {
						logger.Error("остановлен Kafka consumer", slog.String("error", err.Error()))
					}
				}()
				logger.Info("Kafka consumer запущен")
				return nil
			},
			OnStop: func(_ context.Context) error {
				cancelConsume()
				return consumer.Close()
			},
		})
	}
}

func setupTelegramBot(p BotParams, botAdapter *telegram.BotAdapter, telegramController *controller.TelegramController) {
	p.Lifecycle.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				updates := botAdapter.GetUpdates()
				for update := range updates {
					updateCtx, cancel := context.WithTimeout(context.Background(), updateProcessingTimeout)
					telegramController.HandleUpdate(updateCtx, update)
					cancel()
				}
			}()
			return nil
		},
		OnStop: func(_ context.Context) error {
			p.Logger.Info("остановка бота")
			return nil
		},
	})
}

func RunBotServer(p BotParams, botAdapter *telegram.BotAdapter, scrapperService port.ScrapperService, consumer *kafka.Consumer, codec *avro.EventCodec) error {
	logger := p.Logger
	setupBotMetrics(p)

	botUseCase := usecase.NewBotUseCase(botAdapter, scrapperService)
	notifyUseCase := usecase.NewNotifyUseCase(botAdapter, p.Metrics)
	telegramController := controller.NewTelegramController(botUseCase, logger, p.Metrics)

	handler := controller.NewBotHandler(notifyUseCase, logger)
	setupHTTPServer(p, handler)

	setupKafkaConsumer(p, consumer, codec, notifyUseCase)

	if err := setupGRPCServer(p, notifyUseCase); err != nil {
		return err
	}

	setupTelegramBot(p, botAdapter, telegramController)

	logger.Info("bot-приложение инициализировано")
	return nil
}

var Module = fx.Module(
	"bot_application",
	fx.Provide(ProvideMetrics),
	fx.Provide(ProvideBotAdapter),
	fx.Provide(ProvideScrapperService),
	fx.Provide(ProvideEventCodec),
	fx.Provide(ProvideKafkaConsumer),
	fx.Invoke(RunBotServer),
)
