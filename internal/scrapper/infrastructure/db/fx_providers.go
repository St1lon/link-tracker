package db

import (
	"log"
	"log/slog"
	"os"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/adapter/config"
)

const (
	defaultBotTimeout            = 5 * time.Second
	defaultBotRetryBackoff       = 1 * time.Second
	defaultBotCBWaitDuration     = 30 * time.Second
	defaultBotCBInterval         = 10 * time.Second
	defaultRateLimitIPTTL        = 5 * time.Minute
	defaultRateLimitCleanup      = 2 * time.Minute
	defaultCheckerTimeout        = 10 * time.Second
	defaultCheckerRetryBackoff   = 1 * time.Second
	defaultCheckerCBInterval     = 10 * time.Second
	defaultCheckerCBWaitDuration = 30 * time.Second
)

type Config struct {
	DBDSN                      string
	AccessType                 string
	GithubToken                string
	StackOverflowKey           string
	Port                       string
	MetricsPort                string
	PushgatewayURL             string
	GrpcPort                   string
	BotURL                     string
	BotGrpcAddr                string
	CommunicationMode          string
	BotTimeout                 time.Duration
	BotRetryAttempts           int
	BotRetryBackoff            time.Duration
	BotRetryBackoffExponential bool
	BotRetryCodes              []int
	BotCBFailureThreshold      uint32
	BotCBWaitDuration          time.Duration
	BotCBInterval              time.Duration
	EventTransport             string
	KafkaBrokers               string
	KafkaTopicUpdates          string
	KafkaTopicFailures         string
	KafkaTopicRawUpdates       string // when set, scrapper routes updates through AI Agent
	SchemaRegistryURL          string
	SchedulerInterval          string
	SchedulerLinkPageSize      int
	SchedulerLinkWorkers       int
	SchedulerMegaBatchSize     int
	ValkeyTTL                  time.Duration
	ValkeyAddrs                string
	ValkeyPassword             string
	RateLimitRPS               float64
	RateLimitBurst             int
	RateLimitIPTTL             time.Duration
	RateLimitCleanupInterval   time.Duration

	// Checker HTTP resilience.
	CheckerHTTPTimeout             time.Duration
	CheckerRetryAttempts           int
	CheckerRetryBackoff            time.Duration
	CheckerRetryBackoffExponential bool
	CheckerRetryCodes              []int
	CheckerCBFailureThreshold      uint32
	CheckerCBInterval              time.Duration
	CheckerCBWaitDuration          time.Duration
}

func ProvideConfig() *Config {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	parseDuration := func(s string, fallback time.Duration) time.Duration {
		d, parseErr := time.ParseDuration(s)
		if parseErr != nil {
			return fallback
		}
		return d
	}
	return &Config{
		DBDSN:                      cfg.DBDSN,
		AccessType:                 cfg.AccessType,
		GithubToken:                cfg.GithubToken,
		StackOverflowKey:           cfg.StackOverflowAPIKey,
		Port:                       cfg.Port,
		MetricsPort:                cfg.MetricsPort,
		PushgatewayURL:             cfg.PushgatewayURL,
		GrpcPort:                   cfg.GrpcPort,
		BotURL:                     cfg.BotURL,
		BotGrpcAddr:                cfg.BotGrpcAddr,
		CommunicationMode:          cfg.CommunicationMode,
		EventTransport:             cfg.EventTransport,
		KafkaBrokers:               cfg.KafkaBrokers,
		KafkaTopicUpdates:          cfg.KafkaTopicUpdates,
		KafkaTopicFailures:         cfg.KafkaTopicFailures,
		KafkaTopicRawUpdates:       cfg.KafkaTopicRawUpdates,
		SchemaRegistryURL:          cfg.SchemaRegistryURL,
		SchedulerInterval:          cfg.SchedulerInterval,
		SchedulerLinkPageSize:      cfg.SchedulerLinkPageSize,
		SchedulerLinkWorkers:       cfg.SchedulerLinkWorkers,
		SchedulerMegaBatchSize:     cfg.SchedulerMegaBatchSize,
		ValkeyTTL:                  parseDuration(cfg.ValkeyTTL, time.Minute),
		ValkeyAddrs:                cfg.ValkeyAddrs,
		ValkeyPassword:             cfg.ValkeyPassword,
		BotTimeout:                 parseDuration(cfg.BotTimeout, defaultBotTimeout),
		BotRetryAttempts:           cfg.BotRetryAttempts,
		BotRetryBackoff:            parseDuration(cfg.BotRetryBackoff, defaultBotRetryBackoff),
		BotRetryBackoffExponential: cfg.BotRetryBackoffStrategy == "exponential",
		BotRetryCodes:              cfg.BotRetryCodes,
		BotCBFailureThreshold:      uint32(cfg.BotCBFailureThreshold),
		BotCBWaitDuration:          parseDuration(cfg.BotCBWaitDuration, defaultBotCBWaitDuration),
		BotCBInterval:              parseDuration(cfg.BotCBInterval, defaultBotCBInterval),
		RateLimitRPS:               cfg.RateLimitRPS,
		RateLimitBurst:             cfg.RateLimitBurst,
		RateLimitIPTTL:             parseDuration(cfg.RateLimitIPTTL, defaultRateLimitIPTTL),
		RateLimitCleanupInterval:   parseDuration(cfg.RateLimitCleanupInterval, defaultRateLimitCleanup),

		CheckerHTTPTimeout:             parseDuration(cfg.CheckerHTTPTimeout, defaultCheckerTimeout),
		CheckerRetryAttempts:           cfg.CheckerRetryAttempts,
		CheckerRetryBackoff:            parseDuration(cfg.CheckerRetryBackoff, defaultCheckerRetryBackoff),
		CheckerRetryBackoffExponential: cfg.CheckerRetryBackoffStrategy == "exponential",
		CheckerRetryCodes:              cfg.CheckerRetryCodes,
		CheckerCBFailureThreshold:      uint32(cfg.CheckerCBFailureThreshold),
		CheckerCBInterval:              parseDuration(cfg.CheckerCBInterval, defaultCheckerCBInterval),
		CheckerCBWaitDuration:          parseDuration(cfg.CheckerCBWaitDuration, defaultCheckerCBWaitDuration),
	}
}

func ProvideLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}

func ProvideMigrations(cfg *Config, logger *slog.Logger) error {
	migrationsPath := os.Getenv("MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations"
	}

	if err := RunMigrations(cfg.DBDSN, migrationsPath); err != nil {
		logger.Error("migration failed", slog.String("error", err.Error()))
		return err
	}

	logger.Info("migrations applied successfully")
	return nil
}
