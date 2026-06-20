package kafka

import (
	"os"
	"strings"
	"time"

	"github.com/IBM/sarama"
)

const (
	defaultDialTimeout  = 5 * time.Second
	defaultReadTimeout  = 10 * time.Second
	defaultWriteTimeout = 10 * time.Second
	defaultRetryBackoff = 200 * time.Millisecond
)

type Config struct {
	Brokers        []string
	GroupID        string
	RawTopic       string
	ProcessedTopic string
	DLQTopic       string
	RetryAttempts  int
}

func NewConfigFromEnv() Config {
	brokers := envOrDefault("KAFKA_BROKERS", envOrDefault("KAFKA_BROKER", "127.0.0.1:9095"))
	rawTopic := envOrDefault("KAFKA_TOPIC_RAW_UPDATES", "link.raw-updates")
	processedTopic := envOrDefault("KAFKA_TOPIC_PROCESSED_UPDATES", "link.processed-updates")
	dlqTopic := envOrDefault("KAFKA_TOPIC_DLQ", "link.raw-updates.dlq")
	groupID := envOrDefault("KAFKA_CONSUMER_GROUP", "ai-agent.v1")

	retryAttempts := 3

	return Config{
		Brokers:        splitCSV(brokers),
		GroupID:        groupID,
		RawTopic:       rawTopic,
		ProcessedTopic: processedTopic,
		DLQTopic:       dlqTopic,
		RetryAttempts:  retryAttempts,
	}
}

// NewSaramaConfig returns a sarama.Config suitable for both consumer and producer.
func NewSaramaConfig() *sarama.Config {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V4_0_0_0

	dialTimeout := parseDuration(os.Getenv("KAFKA_DIAL_TIMEOUT"), defaultDialTimeout)
	readTimeout := parseDuration(os.Getenv("KAFKA_READ_TIMEOUT"), defaultReadTimeout)
	writeTimeout := parseDuration(os.Getenv("KAFKA_WRITE_TIMEOUT"), defaultWriteTimeout)

	cfg.Net.DialTimeout = dialTimeout
	cfg.Net.ReadTimeout = readTimeout
	cfg.Net.WriteTimeout = writeTimeout

	// Consumer settings
	cfg.Consumer.Offsets.Initial = sarama.OffsetNewest
	cfg.Consumer.Offsets.AutoCommit.Enable = false

	// Producer settings
	cfg.Producer.Return.Successes = true
	cfg.Producer.Return.Errors = true
	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Retry.Max = 3
	cfg.Producer.Retry.Backoff = defaultRetryBackoff

	if strings.EqualFold(strings.TrimSpace(os.Getenv("KAFKA_SASL_ENABLED")), "true") {
		cfg.Net.SASL.Enable = true
		cfg.Net.SASL.User = os.Getenv("KAFKA_USER")
		cfg.Net.SASL.Password = os.Getenv("KAFKA_PASSWORD")
		cfg.Net.SASL.Mechanism = sarama.SASLTypePlaintext
		cfg.Net.SASL.Handshake = true
	}

	return cfg
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseDuration(s string, fallback time.Duration) time.Duration {
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return fallback
	}
	return d
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}
