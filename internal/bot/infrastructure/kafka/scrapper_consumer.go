package kafka

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/IBM/sarama"
)

const (
	retryBackoff          = 300 * time.Millisecond
	reconnectDelay        = 2 * time.Second
	defaultRetryAttempts  = 3
	maxConnectionAttempts = 10
)

type Consumer struct {
	consumerGroup    sarama.ConsumerGroup
	dlqProducer      sarama.SyncProducer
	cfg              Config
	logger           *slog.Logger
	ready            chan struct{}
	idempotencyStore IdempotencyStore
}

type IdempotencyStore interface {
	Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Release(ctx context.Context, key string) error
}

type ConsumerOption func(*Consumer)

func WithIdempotencyStore(store IdempotencyStore) ConsumerOption {
	return func(c *Consumer) {
		c.idempotencyStore = store
	}
}

type MessageHandler func(ctx context.Context, topic string, key, value []byte) error

func NewConsumer(logger *slog.Logger, cfg Config, opts ...ConsumerOption) (*Consumer, error) {
	if cfg.RetryAttempts <= 0 {
		cfg.RetryAttempts = defaultRetryAttempts
	}
	if cfg.IdempotencyTTL <= 0 {
		cfg.IdempotencyTTL = defaultIdempotencyTTL
	}

	saramaCfg := New()

	consumerGroup, err := createConsumerGroupWithRetry(cfg.Brokers, cfg.GroupID, saramaCfg)
	if err != nil {
		return nil, err
	}

	producerCfg := New()
	producerCfg.Producer.Return.Successes = true
	producerCfg.Producer.Return.Errors = true
	producerCfg.Producer.RequiredAcks = sarama.WaitForAll

	dlqProducer, err := createSyncProducerWithRetry(cfg.Brokers, producerCfg)
	if err != nil {
		_ = consumerGroup.Close()
		return nil, err
	}

	c := &Consumer{consumerGroup: consumerGroup, dlqProducer: dlqProducer, cfg: cfg, logger: logger, ready: make(chan struct{})}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

func (c *Consumer) Close() error {
	if c == nil || c.consumerGroup == nil {
		return nil
	}
	if c.dlqProducer != nil {
		_ = c.dlqProducer.Close()
	}
	return c.consumerGroup.Close()
}

func (c *Consumer) Consume(ctx context.Context, topics []string, handler MessageHandler) error {
	if c == nil || c.consumerGroup == nil {
		return errors.New("kafka consumer is not initialized")
	}
	if len(topics) == 0 {
		return errors.New("kafka topics are not provided")
	}
	if handler == nil {
		return errors.New("kafka message handler is nil")
	}

	groupHandler := &consumerGroupHandler{
		handler:          handler,
		logger:           c.logger,
		dlqProducer:      c.dlqProducer,
		dlqTopic:         c.cfg.DLQTopic,
		retryAttempts:    c.cfg.RetryAttempts,
		idempotencyStore: c.idempotencyStore,
		idempotencyTTL:   c.cfg.IdempotencyTTL,
	}
	for {
		if err := c.consumerGroup.Consume(ctx, topics, groupHandler); err != nil {
			return fmt.Errorf("consume kafka messages: %w", err)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

func (h *consumerGroupHandler) Setup(_ sarama.ConsumerGroupSession) error { return nil }

func (h *consumerGroupHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

type consumerGroupHandler struct {
	handler          MessageHandler
	logger           *slog.Logger
	dlqProducer      sarama.SyncProducer
	dlqTopic         string
	retryAttempts    int
	idempotencyStore IdempotencyStore
	idempotencyTTL   time.Duration
}

func (h *consumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		if h.handler == nil {
			session.MarkMessage(msg, "")
			continue
		}

		handleErr := h.handleWithRetry(session.Context(), msg)
		if handleErr != nil && h.logger != nil {
			h.logger.Error("kafka message handling failed", slog.String("error", handleErr.Error()), slog.String("topic", msg.Topic))
		}
		session.MarkMessage(msg, "")
	}
	return nil
}

func (h *consumerGroupHandler) handleWithRetry(ctx context.Context, msg *sarama.ConsumerMessage) error {
	idKey := messageIdempotencyKey(msg)
	if idKey == "" {
		if h.logger != nil {
			h.logger.Error("kafka message idempotency key is not provided", slog.String("topic", msg.Topic))
		}
		return h.sendToDLQ(msg, errors.New("kafka message idempotency key is not provided"))
	}
	locked := true
	ok, err := h.acquireIdempotency(ctx, idKey, msg)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if h.idempotencyStore != nil {
		defer func() {
			if locked {
				_ = h.idempotencyStore.Release(ctx, idKey)
			}
		}()
	}

	attempts := h.retryAttempts
	if attempts <= 0 {
		attempts = defaultRetryAttempts
	}

	for attempt := 1; attempt <= attempts; attempt++ {
		handlerErr := h.handler(ctx, msg.Topic, msg.Key, msg.Value)
		if handlerErr == nil {
			locked = false
			return nil
		}

		if !IsRetryableError(handlerErr) {
			dlqErr := h.sendToDLQ(msg, handlerErr)
			if dlqErr == nil {
				locked = false
			}
			return dlqErr
		}

		if attempt == attempts {
			dlqErr := h.sendToDLQ(msg, handlerErr)
			if dlqErr == nil {
				locked = false
			}
			return dlqErr
		}

		if h.logger != nil {
			h.logger.Warn("kafka message processing retry", slog.Int("attempt", attempt), slog.Int("max_attempts", attempts), slog.String("topic", msg.Topic), slog.String("error", handlerErr.Error()))
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryBackoff):
		}
	}

	return nil
}

func (h *consumerGroupHandler) sendToDLQ(msg *sarama.ConsumerMessage, cause error) error {
	if h.dlqTopic == "" || h.dlqProducer == nil {
		return cause
	}
	if h.logger != nil {
		h.logger.Warn("sending kafka message to dlq", slog.String("topic", msg.Topic), slog.String("error", cause.Error()))
	}
	dlqMsg := &sarama.ProducerMessage{
		Topic: h.dlqTopic,
		Key:   sarama.ByteEncoder(msg.Key),
		Value: sarama.ByteEncoder(msg.Value),
	}
	if _, _, err := h.dlqProducer.SendMessage(dlqMsg); err != nil {
		if h.logger != nil {
			h.logger.Error("failed to send message to DLQ", slog.String("error", err.Error()))
		}
		return fmt.Errorf("send kafka message to dlq: %w", err)
	}
	return nil
}

func (c *Consumer) Start(ctx context.Context) error {
	go func() {
		handler := &consumerGroupHandler{
			logger:           c.logger,
			dlqProducer:      c.dlqProducer,
			dlqTopic:         c.cfg.DLQTopic,
			retryAttempts:    c.cfg.RetryAttempts,
			idempotencyStore: c.idempotencyStore,
			idempotencyTTL:   c.cfg.IdempotencyTTL,
		}
		readySignaled := false
		for {
			if err := c.consumerGroup.Consume(ctx, []string{c.cfg.Topic}, handler); err != nil {
				c.logger.Error("kafka consumer group failed to start", slog.String("error", err.Error()))
				time.Sleep(reconnectDelay)
			}
			if !readySignaled {
				close(c.ready)
				readySignaled = true
			}
			if ctx.Err() != nil {
				return
			}
		}
	}()
	<-c.ready
	c.logger.Info("kafka consumer group is ready")
	return nil
}

func messageIdempotencyKey(msg *sarama.ConsumerMessage) string {
	for _, h := range msg.Headers {
		if string(h.Key) == "idempotency-key" {
			return "bot:kafka:idem:" + string(h.Value)
		}
	}
	return ""
}

func createConsumerGroupWithRetry(brokers []string, groupID string, cfg *sarama.Config) (sarama.ConsumerGroup, error) {
	const attempts = maxConnectionAttempts
	var lastErr error
	for i := 1; i <= attempts; i++ {
		consumerGroup, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
		if err == nil {
			return consumerGroup, nil
		}
		lastErr = err
		time.Sleep(reconnectDelay)
	}
	return nil, fmt.Errorf("create kafka consumer group: %w", lastErr)
}

func createSyncProducerWithRetry(brokers []string, cfg *sarama.Config) (sarama.SyncProducer, error) {
	const attempts = maxConnectionAttempts
	var lastErr error
	for i := 1; i <= attempts; i++ {
		producer, err := sarama.NewSyncProducer(brokers, cfg)
		if err == nil {
			return producer, nil
		}
		lastErr = err
		time.Sleep(reconnectDelay)
	}
	return nil, fmt.Errorf("create kafka dlq producer: %w", lastErr)
}

func (h *consumerGroupHandler) acquireIdempotency(ctx context.Context, idKey string, msg *sarama.ConsumerMessage) (bool, error) {
	if h.idempotencyStore == nil {
		return true, nil
	}
	acquired, err := h.idempotencyStore.Acquire(ctx, idKey, h.idempotencyTTL)
	if err != nil {
		return false, h.sendToDLQ(msg, fmt.Errorf("acquire idempotency key: %w", err))
	}
	if !acquired {
		if h.logger != nil {
			h.logger.Info("skip duplicate kafka message", slog.String("topic", msg.Topic))
		}
		return false, nil
	}
	return true, nil
}
