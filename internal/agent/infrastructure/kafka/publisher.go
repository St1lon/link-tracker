package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

type Publisher struct {
	producer sarama.SyncProducer
	topic    string
	logger   *slog.Logger
}

func NewPublisher(logger *slog.Logger, cfg Config) (*Publisher, error) {
	prodCfg := NewSaramaConfig()
	prodCfg.Producer.Return.Successes = true
	prodCfg.Producer.Return.Errors = true
	prodCfg.Producer.RequiredAcks = sarama.WaitForAll

	producer, err := createSyncProducerWithRetry(cfg.Brokers, prodCfg)
	if err != nil {
		return nil, fmt.Errorf("ai-agent kafka: create publisher: %w", err)
	}
	return &Publisher{producer: producer, topic: cfg.ProcessedTopic, logger: logger}, nil
}

func (p *Publisher) Publish(ctx context.Context, update domain.ProcessedUpdate) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	body, err := json.Marshal(update)
	if err != nil {
		return fmt.Errorf("marshal processed update: %w", err)
	}

	msg := &sarama.ProducerMessage{
		Topic: p.topic,
		Key:   sarama.StringEncoder(strconv.FormatInt(update.ID, 10)),
		Value: sarama.ByteEncoder(body),
		Headers: []sarama.RecordHeader{
			{Key: []byte("idempotency-key"), Value: []byte(uuid.New().String())},
		},
	}

	_, _, err = p.producer.SendMessage(msg)
	if err != nil {
		return fmt.Errorf("publish processed update: %w", err)
	}
	p.logger.Info("ai-agent kafka: published processed update",
		slog.Int64("id", update.ID),
		slog.String("topic", p.topic),
	)
	return nil
}

func (p *Publisher) Close() error {
	if p == nil || p.producer == nil {
		return nil
	}
	return p.producer.Close()
}
