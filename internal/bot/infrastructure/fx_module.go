package infrastructure

import (
	"log"
	"log/slog"
	"os"

	"go.uber.org/fx"

	botconfig "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/adapter/config"
)

type BotConfig struct {
	TelegramToken               string
	ScrapperURL                 string
	Port                        string
	MetricsPort                 string
	PushgatewayURL              string
	EventTransport              string
	CommunicationMode           string
	ScrapperTransport           string
	ScrapperGrpcAddr            string
	GrpcPort                    string
	KafkaBrokers                string
	KafkaTopicUpdates           string
	KafkaTopicFailures          string
	KafkaTopicProcessedUpdates  string
	SchemaRegistryURL           string
	KafkaConsumerGroup          string
	KafkaConsumerRetryAttempts  int
	KafkaConsumerIdempotencyTTL string
	RedisAddr                   string
	RedisPassword               string
	RedisDB                     int
}

func ProvideConfig() *BotConfig {
	cfg, err := botconfig.Load()
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	return &BotConfig{
		TelegramToken:               cfg.TelegramToken,
		ScrapperURL:                 cfg.ScrapperURL,
		Port:                        cfg.Port,
		MetricsPort:                 cfg.MetricsPort,
		PushgatewayURL:              cfg.PushgatewayURL,
		EventTransport:              cfg.EventTransport,
		CommunicationMode:           cfg.CommunicationMode,
		ScrapperTransport:           cfg.ScrapperTransport,
		ScrapperGrpcAddr:            cfg.ScrapperGrpcAddr,
		GrpcPort:                    cfg.GrpcPort,
		KafkaBrokers:                cfg.KafkaBrokers,
		KafkaTopicUpdates:           cfg.KafkaTopicUpdates,
		KafkaTopicFailures:          cfg.KafkaTopicFailures,
		KafkaTopicProcessedUpdates:  cfg.KafkaTopicProcessedUpdates,
		SchemaRegistryURL:           cfg.SchemaRegistryURL,
		KafkaConsumerGroup:          cfg.KafkaConsumerGroup,
		KafkaConsumerRetryAttempts:  cfg.KafkaConsumerRetryAttempts,
		KafkaConsumerIdempotencyTTL: cfg.KafkaConsumerIdempotencyTTL,
		RedisAddr:                   cfg.RedisAddr,
		RedisPassword:               cfg.RedisPassword,
		RedisDB:                     cfg.RedisDB,
	}
}

func ProvideLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}

var Module = fx.Module(
	"bot_infrastructure",
	fx.Provide(ProvideConfig),
	fx.Provide(ProvideLogger),
)
