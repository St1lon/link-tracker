package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/IBM/sarama"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

const (
	reconnectDelay = 2 * time.Second
	retryBackoff   = 300 * time.Millisecond
)

type UpdateProcessor interface {
	Process(ctx context.Context, update domain.RawUpdate) error
}

type Consumer struct {
	consumerGroup sarama.ConsumerGroup
	dlqProducer   sarama.SyncProducer
	cfg           Config
	logger        *slog.Logger
	ready         chan struct{}
}

func NewConsumer(logger *slog.Logger, cfg Config) (*Consumer, error) {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	saramaCfg := NewSaramaConfig()

	group, err := createConsumerGroupWithRetry(cfg.Brokers, cfg.GroupID, saramaCfg)
	if err != nil {
		return nil, fmt.Errorf("ai-agent kafka: create consumer group: %w", err)
	}

	prodCfg := NewSaramaConfig()
	prodCfg.Producer.Return.Successes = true
	prodCfg.Producer.Return.Errors = true

	dlq, err := createSyncProducerWithRetry(cfg.Brokers, prodCfg)
	if err != nil {
		_ = group.Close()
		return nil, fmt.Errorf("ai-agent kafka: create dlq producer: %w", err)
	}

	return &Consumer{
		consumerGroup: group,
		dlqProducer:   dlq,
		cfg:           cfg,
		logger:        logger,
		ready:         make(chan struct{}),
	}, nil
}

// Start begins consuming link.raw-updates and forwards each valid message to processor.
// It blocks until ctx is cancelled, then returns.
func (c *Consumer) Start(ctx context.Context, processor UpdateProcessor) error {
	handler := &consumerGroupHandler{
		processor:     processor,
		logger:        c.logger,
		dlqProducer:   c.dlqProducer,
		dlqTopic:      c.cfg.DLQTopic,
		retryAttempts: c.cfg.RetryAttempts,
		ready:         c.ready,
	}

	errCh := make(chan error, 1)
	go func() {
		readyOnce := false
		for {
			if err := c.consumerGroup.Consume(ctx, []string{c.cfg.RawTopic}, handler); err != nil {
				if ctx.Err() != nil {
					errCh <- nil
					return
				}
				c.logger.Error("ai-agent kafka: consumer group error", slog.String("error", err.Error()))
				time.Sleep(reconnectDelay)
			}
			if !readyOnce {
				close(c.ready)
				readyOnce = true
			}
			if ctx.Err() != nil {
				errCh <- nil
				return
			}
		}
	}()

	<-c.ready
	c.logger.Info("ai-agent kafka: consumer ready", slog.String("topic", c.cfg.RawTopic))

	<-ctx.Done()
	return <-errCh
}

// Close shuts down the consumer group and DLQ producer.
func (c *Consumer) Close() error {
	if c.dlqProducer != nil {
		_ = c.dlqProducer.Close()
	}
	return c.consumerGroup.Close()
}

// ──────────────────────────────────────────────────────────────────────────────
// consumerGroupHandler implements sarama.ConsumerGroupHandler
// ──────────────────────────────────────────────────────────────────────────────

type consumerGroupHandler struct {
	processor     UpdateProcessor
	logger        *slog.Logger
	dlqProducer   sarama.SyncProducer
	dlqTopic      string
	retryAttempts int
	ready         chan struct{}
}

func (h *consumerGroupHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (h *consumerGroupHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (h *consumerGroupHandler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	const defaultRetryAttempts = 3
	attempts := h.retryAttempts
	if attempts <= 0 {
		attempts = defaultRetryAttempts
	}

	for msg := range claim.Messages() {
		if err := h.handle(session.Context(), msg, attempts); err != nil {
			h.logger.Error("ai-agent kafka: message handling failed",
				slog.String("topic", msg.Topic),
				slog.String("error", err.Error()),
			)
		}
		session.MarkMessage(msg, "")
	}
	return nil
}

func (h *consumerGroupHandler) handle(ctx context.Context, msg *sarama.ConsumerMessage, maxAttempts int) error {
	var update domain.RawUpdate
	if err := json.Unmarshal(msg.Value, &update); err != nil {
		h.logger.Error("ai-agent kafka: failed to deserialize message",
			slog.String("topic", msg.Topic),
			slog.String("error", err.Error()),
		)
		return h.sendToDLQ(msg, fmt.Errorf("deserialize raw update: %w", err))
	}

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		processErr := h.processor.Process(ctx, update)
		if processErr == nil {
			return nil
		}
		lastErr = processErr

		if attempt < maxAttempts {
			h.logger.Warn("ai-agent kafka: retry processing",
				slog.Int("attempt", attempt),
				slog.Int("max", maxAttempts),
				slog.String("error", lastErr.Error()),
			)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(retryBackoff):
			}
		}
	}
	return h.sendToDLQ(msg, lastErr)
}

func (h *consumerGroupHandler) sendToDLQ(msg *sarama.ConsumerMessage, cause error) error {
	if h.dlqTopic == "" || h.dlqProducer == nil {
		return cause
	}
	h.logger.Warn("ai-agent kafka: sending to DLQ",
		slog.String("topic", h.dlqTopic),
		slog.String("error", cause.Error()),
	)
	dlqMsg := &sarama.ProducerMessage{
		Topic: h.dlqTopic,
		Key:   sarama.ByteEncoder(msg.Key),
		Value: sarama.ByteEncoder(msg.Value),
	}
	if _, _, err := h.dlqProducer.SendMessage(dlqMsg); err != nil {
		h.logger.Error("ai-agent kafka: failed to send to DLQ", slog.String("error", err.Error()))
		return fmt.Errorf("send to DLQ: %w", err)
	}
	return nil
}

// ──────────────────────────────────────────────────────────────────────────────
// helpers
// ──────────────────────────────────────────────────────────────────────────────

func createConsumerGroupWithRetry(brokers []string, groupID string, cfg *sarama.Config) (sarama.ConsumerGroup, error) {
	const (
		maxRetries = 10
		retryDelay = 2 * time.Second
	)
	var lastErr error
	for range maxRetries {
		g, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
		if err == nil {
			return g, nil
		}
		lastErr = err
		time.Sleep(retryDelay)
	}
	return nil, fmt.Errorf("create consumer group after %d attempts: %w", maxRetries, lastErr)
}

func createSyncProducerWithRetry(brokers []string, cfg *sarama.Config) (sarama.SyncProducer, error) {
	const (
		maxRetries = 10
		retryDelay = 2 * time.Second
	)
	var lastErr error
	for range maxRetries {
		p, err := sarama.NewSyncProducer(brokers, cfg)
		if err == nil {
			return p, nil
		}
		lastErr = err
		time.Sleep(retryDelay)
	}
	return nil, fmt.Errorf("create sync producer after %d attempts: %w", maxRetries, lastErr)
}
