package config

import (
	"os"
	"strconv"
	"strings"

	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

const defaultKafkaConsumerRetryAttempts = 3

type Config struct {
	TelegramToken               string
	ScrapperURL                 string
	Port                        string
	MetricsPort                 string
	PushgatewayURL              string
	CommunicationMode           string
	EventTransport              string
	ScrapperTransport           string
	ScrapperGrpcAddr            string
	GrpcPort                    string
	KafkaBrokers                string
	KafkaTopicUpdates           string
	KafkaTopicFailures          string
	KafkaTopicProcessedUpdates  string // KAFKA_TOPIC_PROCESSED_UPDATES — when set, bot reads from AI Agent output
	SchemaRegistryURL           string
	KafkaConsumerGroup          string
	KafkaConsumerRetryAttempts  int
	KafkaConsumerIdempotencyTTL string
	RedisAddr                   string
	RedisPassword               string
	RedisDB                     int
}

func Load() (*Config, error) {
	token := os.Getenv("APP_TELEGRAM_TOKEN")
	if token == "" {
		return nil, pkgerrors.New("Load", "APP_TELEGRAM_TOKEN is not set")
	}

	cfg := &Config{
		TelegramToken: token,
	}

	populateServerConfig(cfg)
	populateKafkaConfig(cfg)
	populateRedisConfig(cfg)

	return cfg, nil
}

func populateServerConfig(cfg *Config) {
	scrapperURL := os.Getenv("SCRAPPER_URL")
	if scrapperURL == "" {
		scrapperURL = "http://localhost:8081"
	}
	cfg.ScrapperURL = scrapperURL

	port := os.Getenv("BOT_HTTP_PORT")
	if port == "" {
		port = "8080"
	}
	cfg.Port = port

	metricsPort := os.Getenv("BOT_METRICS_PORT")
	if metricsPort == "" {
		metricsPort = "8011"
	}
	cfg.MetricsPort = metricsPort
	cfg.PushgatewayURL = strings.TrimSpace(os.Getenv("PROMETHEUS_PUSHGATEWAY_URL"))

	communicationMode := os.Getenv("COMMUNICATION_MODE")
	if communicationMode == "" {
		communicationMode = "http"
	}
	cfg.CommunicationMode = communicationMode

	eventTransport := strings.ToLower(strings.TrimSpace(os.Getenv("EVENT_TRANSPORT")))
	if eventTransport == "" {
		eventTransport = "kafka"
	}
	cfg.EventTransport = eventTransport

	scrapperGrpcAddr := os.Getenv("SCRAPPER_GRPC_ADDR")
	if scrapperGrpcAddr == "" {
		scrapperGrpcAddr = "localhost:9091"
	}
	cfg.ScrapperGrpcAddr = scrapperGrpcAddr

	scrapperTransport := strings.ToLower(strings.TrimSpace(os.Getenv("SCRAPPER_TRANSPORT")))
	if scrapperTransport == "" && strings.ToLower(communicationMode) == "grpc" {
		scrapperTransport = "grpc"
	}
	if scrapperTransport == "" {
		scrapperTransport = "http"
	}
	cfg.ScrapperTransport = scrapperTransport

	grpcPort := os.Getenv("BOT_GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "9090"
	}
	cfg.GrpcPort = grpcPort
}

func populateKafkaConfig(cfg *Config) {
	kafkaBrokers := strings.TrimSpace(os.Getenv("KAFKA_BROKERS"))
	if kafkaBrokers == "" {
		kafkaBrokers = strings.TrimSpace(os.Getenv("KAFKA_BROKER"))
	}
	if kafkaBrokers == "" {
		kafkaBrokers = "127.0.0.1:9095"
	}
	cfg.KafkaBrokers = kafkaBrokers

	kafkaTopicUpdates := strings.TrimSpace(os.Getenv("KAFKA_TOPIC_UPDATES"))
	if kafkaTopicUpdates == "" {
		kafkaTopicUpdates = strings.TrimSpace(os.Getenv("KAFKA_TOPIC"))
	}
	if kafkaTopicUpdates == "" {
		kafkaTopicUpdates = "linktracker.updates.v1"
	}
	cfg.KafkaTopicUpdates = kafkaTopicUpdates

	kafkaTopicFailures := strings.TrimSpace(os.Getenv("KAFKA_TOPIC_FAILURES"))
	if kafkaTopicFailures == "" {
		kafkaTopicFailures = "linktracker.updates.dlq.v1"
	}
	cfg.KafkaTopicFailures = kafkaTopicFailures

	cfg.KafkaTopicProcessedUpdates = strings.TrimSpace(os.Getenv("KAFKA_TOPIC_PROCESSED_UPDATES"))

	schemaRegistryURL := strings.TrimSpace(os.Getenv("SCHEMA_REGISTRY_URL"))
	if schemaRegistryURL == "" {
		schemaRegistryURL = "http://127.0.0.1:8088"
	}
	cfg.SchemaRegistryURL = schemaRegistryURL

	kafkaConsumerGroup := strings.TrimSpace(os.Getenv("KAFKA_CONSUMER_GROUP"))
	if kafkaConsumerGroup == "" {
		kafkaConsumerGroup = "bot.updates.v1"
	}
	cfg.KafkaConsumerGroup = kafkaConsumerGroup

	kafkaConsumerRetryAttempts := defaultKafkaConsumerRetryAttempts
	if v := strings.TrimSpace(os.Getenv("KAFKA_CONSUMER_RETRY_ATTEMPTS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			kafkaConsumerRetryAttempts = n
		}
	}
	cfg.KafkaConsumerRetryAttempts = kafkaConsumerRetryAttempts

	idempotencyTTL := strings.TrimSpace(os.Getenv("KAFKA_CONSUMER_IDEMPOTENCY_TTL"))
	if idempotencyTTL == "" {
		idempotencyTTL = "24h"
	}
	cfg.KafkaConsumerIdempotencyTTL = idempotencyTTL
}

func populateRedisConfig(cfg *Config) {
	redisAddr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	if redisAddr == "" {
		redisAddr = "127.0.0.1:6379"
	}
	cfg.RedisAddr = redisAddr

	cfg.RedisPassword = os.Getenv("REDIS_PASSWORD")

	redisDB := 0
	if v := strings.TrimSpace(os.Getenv("REDIS_DB")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			redisDB = n
		}
	}
	cfg.RedisDB = redisDB
}
