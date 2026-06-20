package kafka

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/avro"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

const (
	maxOutboxAttempts   = 5
	maxProducerAttempts = 10
	reconnectDelay      = 2 * time.Second
)

type Producer struct {
	producer sarama.SyncProducer
	cfg      Config
	logger   *slog.Logger
	codec    eventCodec
}

type OutboxNotifier struct {
	repo   port.OutboxRepository
	cfg    Config
	logger *slog.Logger
	codec  eventCodec
}

type eventCodec interface {
	EncodeLinkUpdate(update botapi.LinkUpdate) ([]byte, error)
	EncodeCheckFailures(report botapi.CheckFailuresReport) ([]byte, error)
}

func NewOutboxNotifier(logger *slog.Logger, repo port.OutboxRepository, cfg Config, codec eventCodec) *OutboxNotifier {
	return &OutboxNotifier{repo: repo, cfg: cfg, logger: logger, codec: codec}
}

func (n *OutboxNotifier) SendUpdate(ctx context.Context, update botapi.LinkUpdate) error {
	if n.codec == nil {
		return errors.New("event codec is not initialized")
	}
	body, err := n.codec.EncodeLinkUpdate(update)
	if err != nil {
		return fmt.Errorf("encode link update to avro: %w", err)
	}
	key := update.URL
	if update.ID >= 0 {
		key = strconv.FormatInt(update.ID, 10)
	}
	return n.enqueue(ctx, n.cfg.Topic, key, body)
}

func (n *OutboxNotifier) SendCheckFailures(ctx context.Context, report botapi.CheckFailuresReport) error {
	if n.codec == nil {
		return errors.New("event codec is not initialized")
	}
	body, err := n.codec.EncodeCheckFailures(report)
	if err != nil {
		return fmt.Errorf("encode check failures report to avro: %w", err)
	}
	key := strconv.FormatInt(report.TgChatID, 10)
	topic := n.cfg.FailuresTopic
	if strings.TrimSpace(topic) == "" {
		topic = n.cfg.Topic
	}
	return n.enqueue(ctx, topic, key, body)
}

func (n *OutboxNotifier) enqueue(ctx context.Context, topic, key string, payload []byte) error {
	if n == nil || n.repo == nil {
		return errors.New("outbox notifier is not initialized")
	}
	if err := n.repo.Enqueue(ctx, port.OutboxEvent{Topic: topic, MessageKey: key, Payload: payload, MaxAttempts: maxOutboxAttempts}); err != nil {
		return fmt.Errorf("enqueue outbox event: %w", err)
	}
	if n.logger != nil {
		n.logger.Info("event enqueued to outbox", slog.String("topic", topic), slog.String("key", key))
	}
	return nil
}

func NewProducer(logger *slog.Logger, cfg Config) (*Producer, error) {
	registry := avro.NewSchemaRegistryClient(cfg.SchemaRegistryURL)
	codec, err := avro.NewEventCodec(context.Background(), registry, avro.TopicValueSubject(cfg.Topic), avro.TopicValueSubject(cfg.FailuresTopic))
	if err != nil {
		return nil, fmt.Errorf("init avro event codec: %w", err)
	}

	saramaCfg := New()
	if valErr := saramaCfg.Validate(); valErr != nil {
		return nil, fmt.Errorf("invalid kafka producer config: %w", valErr)
	}

	producer, err := createProducerWithRetry(cfg.Brokers, saramaCfg)
	if err != nil {
		return nil, err
	}

	return &Producer{producer: producer, cfg: cfg, logger: logger, codec: codec}, nil
}

func (p *Producer) Close() error {
	if p == nil || p.producer == nil {
		return nil
	}
	return p.producer.Close()
}

func (p *Producer) Publish(topic string, key string, message []byte) error {
	if p == nil || p.producer == nil {
		return errors.New("kafka producer is not initialized")
	}

	msg := &sarama.ProducerMessage{Topic: topic, Value: sarama.ByteEncoder(message)}
	if key != "" {
		msg.Key = sarama.StringEncoder(key)
	}
	eventID := uuid.New().String()
	msg.Headers = []sarama.RecordHeader{{Key: []byte("idempotency-key"), Value: []byte(eventID)}}

	_, _, err := p.producer.SendMessage(msg)
	return err
}

func (p *Producer) SendUpdate(_ context.Context, update botapi.LinkUpdate) error {
	if p.codec == nil {
		return errors.New("event codec is not initialized")
	}
	body, err := p.codec.EncodeLinkUpdate(update)
	if err != nil {
		return fmt.Errorf("encode link update to avro: %w", err)
	}

	key := update.URL
	if update.ID >= 0 {
		key = strconv.FormatInt(update.ID, 10)
	}

	if err = p.Publish(p.cfg.Topic, key, body); err != nil {
		return fmt.Errorf("publish link update: %w", err)
	}
	return nil
}

func createProducerWithRetry(brokers []string, cfg *sarama.Config) (sarama.SyncProducer, error) {
	const attempts = maxProducerAttempts
	var lastErr error
	for i := 1; i <= attempts; i++ {
		producer, err := sarama.NewSyncProducer(brokers, cfg)
		if err == nil {
			return producer, nil
		}
		lastErr = err
		time.Sleep(reconnectDelay)
	}
	return nil, fmt.Errorf("create kafka producer: %w", lastErr)
}

func (p *Producer) SendCheckFailures(_ context.Context, report botapi.CheckFailuresReport) error {
	if p.codec == nil {
		return errors.New("event codec is not initialized")
	}
	body, err := p.codec.EncodeCheckFailures(report)
	if err != nil {
		return fmt.Errorf("encode check failures report to avro: %w", err)
	}

	key := strconv.FormatInt(report.TgChatID, 10)
	topic := p.cfg.FailuresTopic
	if strings.TrimSpace(topic) == "" {
		topic = p.cfg.Topic
	}
	if err = p.Publish(topic, key, body); err != nil {
		return fmt.Errorf("publish check failures report: %w", err)
	}
	return nil
}
