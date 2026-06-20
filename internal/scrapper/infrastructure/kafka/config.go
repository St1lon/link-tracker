package kafka

import (
	"os"
	"strings"
	"time"

	"github.com/IBM/sarama"
)

const (
	defaultDialTimeout        = 5 * time.Second
	defaultReadTimeout        = 10 * time.Second
	defaultWriteTimeout       = 10 * time.Second
	defaultProducerTimeout    = 10 * time.Second
	defaultRetryMax           = 3
	defaultRetryBackoff       = 200 * time.Millisecond
	defaultAutoCommitInterval = 1 * time.Second
)

type Config struct {
	Brokers           []string
	Topic             string
	FailuresTopic     string
	GroupID           string
	SchemaRegistryURL string
}

func NewConfigFromValues(brokersCSV, topic, failuresTopic, groupID string) Config {
	brokers := splitCSV(brokersCSV)
	if len(brokers) == 0 {
		brokers = []string{"127.0.0.1:9095"}
	}

	topic = strings.TrimSpace(topic)
	if topic == "" {
		topic = "linktracker.updates.v1"
	}

	failuresTopic = strings.TrimSpace(failuresTopic)
	if failuresTopic == "" {
		failuresTopic = "linktracker.updates.dlq.v1"
	}

	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		groupID = "scrapper.updates.v1"
	}

	schemaRegistryURL := strings.TrimSpace(os.Getenv("SCHEMA_REGISTRY_URL"))
	if schemaRegistryURL == "" {
		schemaRegistryURL = "http://127.0.0.1:8088"
	}

	return Config{
		Brokers:           brokers,
		Topic:             topic,
		FailuresTopic:     failuresTopic,
		GroupID:           groupID,
		SchemaRegistryURL: schemaRegistryURL,
	}
}

func NewConfigFromEnv() Config {
	brokers := strings.TrimSpace(os.Getenv("KAFKA_BROKERS"))
	if brokers == "" {
		brokers = strings.TrimSpace(os.Getenv("KAFKA_BROKER"))
	}

	topic := strings.TrimSpace(os.Getenv("KAFKA_TOPIC_UPDATES"))
	if topic == "" {
		topic = strings.TrimSpace(os.Getenv("KAFKA_TOPIC"))
	}

	failuresTopic := strings.TrimSpace(os.Getenv("KAFKA_TOPIC_FAILURES"))
	groupID := strings.TrimSpace(os.Getenv("KAFKA_CONSUMER_GROUP"))

	return NewConfigFromValues(brokers, topic, failuresTopic, groupID)
}

func New(opts ...func(*sarama.Config)) *sarama.Config {
	cfg := sarama.NewConfig()

	dialTimeout := durationFromEnv("KAFKA_DIAL_TIMEOUT", defaultDialTimeout)
	readTimeout := durationFromEnv("KAFKA_READ_TIMEOUT", defaultReadTimeout)
	writeTimeout := durationFromEnv("KAFKA_WRITE_TIMEOUT", defaultWriteTimeout)
	producerTimeout := durationFromEnv("KAFKA_PRODUCER_TIMEOUT", defaultProducerTimeout)

	cfg.Version = sarama.V4_0_0_0
	cfg.Producer.Partitioner = sarama.NewHashPartitioner
	cfg.Producer.Return.Successes = true
	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Compression = sarama.CompressionGZIP
	cfg.Producer.Idempotent = true
	cfg.Producer.Retry.Max = defaultRetryMax
	cfg.Producer.Retry.Backoff = defaultRetryBackoff
	cfg.Producer.Timeout = producerTimeout
	cfg.Net.MaxOpenRequests = 1

	cfg.Net.DialTimeout = dialTimeout
	cfg.Net.ReadTimeout = readTimeout
	cfg.Net.WriteTimeout = writeTimeout

	cfg.Consumer.Offsets.Initial = sarama.OffsetNewest
	cfg.Consumer.Offsets.AutoCommit.Enable = false
	cfg.Consumer.Offsets.AutoCommit.Interval = defaultAutoCommitInterval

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
