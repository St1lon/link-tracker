package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/IBM/sarama"
	"github.com/google/uuid"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

type rawUpdate struct {
	ID          int64   `json:"id"`
	URL         string  `json:"url"`
	Description string  `json:"description"`
	Author      string  `json:"author"`
	TgChatIDs   []int64 `json:"tgChatIds"`
}

type RawUpdatesPublisher struct {
	producer sarama.SyncProducer
	topic    string
	logger   *slog.Logger
}

func NewRawUpdatesPublisher(logger *slog.Logger, brokers, topic string) (*RawUpdatesPublisher, error) {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V4_0_0_0
	cfg.Producer.Return.Successes = true
	cfg.Producer.Return.Errors = true
	cfg.Producer.RequiredAcks = sarama.WaitForAll

	bList := strings.Split(brokers, ",")
	for i, b := range bList {
		bList[i] = strings.TrimSpace(b)
	}

	producer, err := sarama.NewSyncProducer(bList, cfg)
	if err != nil {
		return nil, fmt.Errorf("raw updates publisher: create producer: %w", err)
	}

	return &RawUpdatesPublisher{
		producer: producer,
		topic:    topic,
		logger:   logger,
	}, nil
}

func (p *RawUpdatesPublisher) SendUpdate(ctx context.Context, update botapi.LinkUpdate) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("raw updates publisher: context cancelled before send: %w", err)
	}
	desc := ""
	if update.Description != nil {
		desc = *update.Description
	}

	raw := rawUpdate{
		ID:          update.ID,
		URL:         update.URL,
		Description: desc,
		Author:      "",
		TgChatIDs:   update.TgChatIDs,
	}

	body, err := json.Marshal(raw)
	if err != nil {
		return fmt.Errorf("raw updates publisher: marshal: %w", err)
	}

	msg := &sarama.ProducerMessage{
		Topic: p.topic,
		Key:   sarama.StringEncoder(strconv.FormatInt(update.ID, 10)),
		Value: sarama.ByteEncoder(body),
		Headers: []sarama.RecordHeader{
			{Key: []byte("idempotency-key"), Value: []byte(uuid.New().String())},
		},
	}

	if _, _, sendErr := p.producer.SendMessage(msg); sendErr != nil {
		return fmt.Errorf("raw updates publisher: send: %w", sendErr)
	}

	p.logger.Info("scrapper: published raw update to AI Agent",
		slog.Int64("id", update.ID),
		slog.String("topic", p.topic),
	)
	return nil
}

func (p *RawUpdatesPublisher) SendCheckFailures(_ context.Context, _ botapi.CheckFailuresReport) error {
	return nil
}

func (p *RawUpdatesPublisher) Close() error {
	if p == nil || p.producer == nil {
		return nil
	}
	return p.producer.Close()
}
