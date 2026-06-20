package agent

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	"go.uber.org/fx"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
	agentcfg "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/infrastructure/config"
	agentkafka "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/infrastructure/kafka"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/infrastructure/summarizer"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/observability"
)

func provideLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

func provideAgentConfig() *agentcfg.AgentConfig {
	cfg, err := agentcfg.Load()
	if err != nil {
		log.Fatal("ai-agent: load config:", err)
	}
	return cfg
}

func provideKafkaConfig() agentkafka.Config {
	return agentkafka.NewConfigFromEnv()
}

func provideSummarizer(cfg *agentcfg.AgentConfig, metrics *observability.Metrics) domain.Summarizer {
	var sum domain.Summarizer
	if cfg.SummarizerMode == "huggingface" {
		sum = summarizer.NewHuggingFace(cfg.HuggingFaceURL, cfg.HuggingFaceKey)
	} else {
		sum = summarizer.NewStub(cfg.Summarization.Threshold)
	}
	return newMeasuredSummarizer(sum, metrics, summarizerScopeType(cfg))
}

func providePrioritizer(cfg *agentcfg.AgentConfig) domain.Prioritizer {
	return domain.NewKeywordPrioritizer(cfg.Prioritization)
}

func provideConsumer(logger *slog.Logger, kafkaCfg agentkafka.Config) (*agentkafka.Consumer, error) {
	return agentkafka.NewConsumer(logger, kafkaCfg)
}

func providePublisher(logger *slog.Logger, kafkaCfg agentkafka.Config) (*agentkafka.Publisher, error) {
	return agentkafka.NewPublisher(logger, kafkaCfg)
}

func provideUseCase(
	agCfg *agentcfg.AgentConfig,
	sum domain.Summarizer,
	prioritizer domain.Prioritizer,
	pub *agentkafka.Publisher,
	logger *slog.Logger,
) *usecase.ProcessUpdateUseCase {
	return usecase.New(agCfg.Filter, agCfg.Summarization, agCfg.Grouping, sum, prioritizer, pub, logger)
}

func registerHooks(
	lc fx.Lifecycle,
	cfg *agentcfg.AgentConfig,
	consumer *agentkafka.Consumer,
	publisher *agentkafka.Publisher,
	uc *usecase.ProcessUpdateUseCase,
	metrics *observability.Metrics,
	logger *slog.Logger,
) {
	metrics.StartMetricsServer(lc, logger, cfg.MetricsPort)
	metrics.StartPushGateway(lc, logger, cfg.PushgatewayURL, pushGatewayInterval)

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				if err := consumer.Start(context.Background(), uc); err != nil {
					logger.Error("ai-agent: consumer stopped", slog.String("error", fmt.Sprintf("%v", err)))
				}
			}()
			return nil
		},
		OnStop: func(_ context.Context) error {
			if err := consumer.Close(); err != nil {
				logger.Warn("ai-agent: consumer close error", slog.String("error", err.Error()))
			}
			if err := uc.Close(); err != nil {
				logger.Warn("ai-agent: flush grouped updates error", slog.String("error", err.Error()))
			}
			if err := publisher.Close(); err != nil {
				logger.Warn("ai-agent: publisher close error", slog.String("error", err.Error()))
			}
			return nil
		},
	})
}

var Module = fx.Module(
	"ai_agent",
	fx.Provide(provideLogger),
	fx.Provide(provideAgentConfig),
	fx.Provide(provideMetrics),
	fx.Provide(provideKafkaConfig),
	fx.Provide(provideSummarizer),
	fx.Provide(providePrioritizer),
	fx.Provide(provideConsumer),
	fx.Provide(providePublisher),
	fx.Provide(provideUseCase),
	fx.Invoke(registerHooks),
)
