package kafka

import (
	"os"
	"strings"
	"time"

	"github.com/IBM/sarama"
)

const (
	defaultIdempotencyTTL     = 24 * time.Hour
	defaultDialTimeout        = 5 * time.Second
	defaultReadTimeout        = 10 * time.Second
	defaultWriteTimeout       = 10 * time.Second
	defaultAutoCommitInterval = 1 * time.Second
)

type Config struct {
	Brokers        []string
	GroupID        string
	Topic          string
	DLQTopic       string
	RetryAttempts  int
	IdempotencyTTL time.Duration
}

func NewConfigFromValues(brokersCSV string, groupID string, topic string, dlqTopic string) Config {
	brokers := splitCSV(brokersCSV)
	if len(brokers) == 0 {
		brokers = []string{"127.0.0.1:9095"}
	}
	if strings.TrimSpace(groupID) == "" {
		groupID = "bot.updates.v1"
	}
	if strings.TrimSpace(topic) == "" {
		topic = "linktracker.updates.v1"
	}
	return Config{
		Brokers:        brokers,
		GroupID:        strings.TrimSpace(groupID),
		Topic:          strings.TrimSpace(topic),
		DLQTopic:       strings.TrimSpace(dlqTopic),
		RetryAttempts:  0,
		IdempotencyTTL: defaultIdempotencyTTL,
	}
}

func New(opts ...func(*sarama.Config)) *sarama.Config {
	cfg := sarama.NewConfig()

	dialTimeout := durationFromEnv("KAFKA_DIAL_TIMEOUT", defaultDialTimeout)
	readTimeout := durationFromEnv("KAFKA_READ_TIMEOUT", defaultReadTimeout)
	writeTimeout := durationFromEnv("KAFKA_WRITE_TIMEOUT", defaultWriteTimeout)

	cfg.Version = sarama.V4_0_0_0
	cfg.Consumer.Offsets.Initial = sarama.OffsetNewest
	cfg.Consumer.Offsets.AutoCommit.Enable = false
	cfg.Consumer.Offsets.AutoCommit.Interval = defaultAutoCommitInterval

	cfg.Net.DialTimeout = dialTimeout
	cfg.Net.ReadTimeout = readTimeout
	cfg.Net.WriteTimeout = writeTimeout

	if strings.EqualFold(strings.TrimSpace(os.Getenv("KAFKA_SASL_ENABLED")), "true") {
		cfg.Net.SASL.Enable = true
		cfg.Net.SASL.User = os.Getenv("KAFKA_USER")
		cfg.Net.SASL.Password = os.Getenv("KAFKA_PASSWORD")
		cfg.Net.SASL.Mechanism = sarama.SASLTypePlaintext
		cfg.Net.SASL.Handshake = true
	}

	for _, o := range opts {
		o(cfg)
	}

	return cfg
}

func durationFromEnv(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if s := strings.TrimSpace(part); s != "" {
			out = append(out, s)
		}
	}
	return out
}
