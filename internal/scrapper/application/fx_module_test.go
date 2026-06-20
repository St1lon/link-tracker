package application

import (
	"log/slog"
	"testing"

	httpclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/client"
	infradb "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
	infragrpc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/grpc"
	infrakafka "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/kafka"
	"go.uber.org/fx"
)

type noopLifecycle struct{}

func (noopLifecycle) Append(fx.Hook) {}

func TestProvideBotClient_HTTPFallback(t *testing.T) {
	logger := slog.Default()
	cfg := &BotNotifierConfig{
		Transport:         "",
		CommunicationMode: "http",
		BotURL:            "http://example.com",
	}

	client, err := ProvideBotClient(logger, cfg, noopLifecycle{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := client.(*httpclient.BotClient); !ok {
		t.Fatalf("expected *client.BotClient, got %T", client)
	}
}

func TestProvideBotClient_TransportHasPriority(t *testing.T) {
	logger := slog.Default()
	cfg := &BotNotifierConfig{
		Transport:         "http",
		CommunicationMode: "grpc",
		BotURL:            "http://example.com",
		BotGrpcAddr:       "127.0.0.1:9090",
	}

	client, err := ProvideBotClient(logger, cfg, noopLifecycle{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := client.(*httpclient.BotClient); !ok {
		t.Fatalf("expected HTTP client due to transport override, got %T", client)
	}
}

func TestProvideBotClient_GRPC(t *testing.T) {
	logger := slog.Default()
	cfg := &BotNotifierConfig{
		Transport:   "grpc",
		BotGrpcAddr: "127.0.0.1:9090",
	}

	client, err := ProvideBotClient(logger, cfg, noopLifecycle{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := client.(*infragrpc.BotGrpcClient); !ok {
		t.Fatalf("expected *grpc.BotGrpcClient, got %T", client)
	}
}

func TestProvideBotClient_KafkaError(t *testing.T) {
	logger := slog.Default()
	cfg := &BotNotifierConfig{
		Transport:         "kafka",
		KafkaBrokers:      "127.0.0.1",
		KafkaTopicUpdates: "linktracker.updates.v1",
	}

	_, err := ProvideBotClient(logger, cfg, noopLifecycle{}, nil)
	if err == nil {
		t.Fatal("expected error for invalid Kafka broker address")
	}
}

func TestProvideBotClient_KafkaConfigDefaultsApplied(t *testing.T) {
	cfg := infrakafka.NewConfigFromValues("", "", "", "")
	if cfg.Topic == "" || cfg.FailuresTopic == "" || len(cfg.Brokers) == 0 {
		t.Fatalf("unexpected empty defaults: %+v", cfg)
	}
}

func TestProvideBotNotifierConfig_LoadsEnv(t *testing.T) {
	t.Setenv("EVENT_TRANSPORT", "kafka")
	t.Setenv("COMMUNICATION_MODE", "grpc")
	t.Setenv("BOT_URL", "http://bot:8080")
	t.Setenv("BOT_GRPC_ADDR", "bot:9090")
	t.Setenv("KAFKA_BROKERS", "kafka-1:9092,kafka-2:9092")
	t.Setenv("KAFKA_TOPIC_UPDATES", "updates")
	t.Setenv("KAFKA_TOPIC_FAILURES", "dlq")

	cfg := ProvideBotNotifierConfig(infradb.ProvideConfig())

	if cfg.Transport != "kafka" || cfg.CommunicationMode != "grpc" {
		t.Fatalf("unexpected transport settings: %+v", cfg)
	}
	if cfg.BotURL != "http://bot:8080" || cfg.BotGrpcAddr != "bot:9090" {
		t.Fatalf("unexpected bot endpoints: %+v", cfg)
	}
	if cfg.KafkaBrokers != "kafka-1:9092,kafka-2:9092" || cfg.KafkaTopicUpdates != "updates" || cfg.KafkaTopicFailures != "dlq" {
		t.Fatalf("unexpected kafka settings: %+v", cfg)
	}
}
