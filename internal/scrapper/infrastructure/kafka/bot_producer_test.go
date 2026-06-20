package kafka

import (
	"context"
	"errors"
	"testing"

	"github.com/IBM/sarama"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	codecmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/kafka/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

type fakeSyncProducer struct {
	sent []*sarama.ProducerMessage
	err  error
}

func (f *fakeSyncProducer) SendMessage(msg *sarama.ProducerMessage) (int32, int64, error) {
	f.sent = append(f.sent, msg)
	return 0, 0, f.err
}

func (f *fakeSyncProducer) SendMessages(msgs []*sarama.ProducerMessage) error {
	f.sent = append(f.sent, msgs...)
	return f.err
}

func (f *fakeSyncProducer) Close() error                            { return nil }
func (f *fakeSyncProducer) TxnStatus() sarama.ProducerTxnStatusFlag { return 0 }
func (f *fakeSyncProducer) IsTransactional() bool                   { return false }
func (f *fakeSyncProducer) BeginTxn() error                         { return nil }
func (f *fakeSyncProducer) CommitTxn() error                        { return nil }
func (f *fakeSyncProducer) AbortTxn() error                         { return nil }
func (f *fakeSyncProducer) AddOffsetsToTxn(map[string][]*sarama.PartitionOffsetMetadata, string) error {
	return nil
}
func (f *fakeSyncProducer) AddMessageToTxn(*sarama.ConsumerMessage, string, *string) error {
	return nil
}

func TestProducer_Publish_NotInitialized(t *testing.T) {
	p := &Producer{}
	err := p.Publish("topic", "key", []byte("value"))
	if err == nil {
		t.Fatal("expected error when producer is not initialized")
	}
}

func TestProducer_SendCheckFailures_UsesFailuresTopic(t *testing.T) {
	fake := &fakeSyncProducer{}
	codec := codecmocks.NewEventCodec(t)
	codec.On("EncodeCheckFailures", botapi.CheckFailuresReport{TgChatID: 42}).Return([]byte("encoded-failures"), nil).Once()
	p := &Producer{
		producer: fake,
		codec:    codec,
		cfg: Config{
			Topic:         "updates-topic",
			FailuresTopic: "failures-topic",
		},
	}

	err := p.SendCheckFailures(context.Background(), botapi.CheckFailuresReport{TgChatID: 42})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(fake.sent) != 1 {
		t.Fatalf("expected one message, got %d", len(fake.sent))
	}
	msg := fake.sent[0]
	if msg.Topic != "failures-topic" {
		t.Fatalf("expected failures topic, got %s", msg.Topic)
	}
	if key, _ := msg.Key.Encode(); string(key) != "42" {
		t.Fatalf("unexpected key: %s", string(key))
	}
}

func TestProducer_SendCheckFailures_FallsBackToMainTopic(t *testing.T) {
	fake := &fakeSyncProducer{}
	codec := codecmocks.NewEventCodec(t)
	codec.On("EncodeCheckFailures", botapi.CheckFailuresReport{TgChatID: 7}).Return([]byte("encoded-failures"), nil).Once()
	p := &Producer{
		producer: fake,
		codec:    codec,
		cfg:      Config{Topic: "updates-topic"},
	}

	err := p.SendCheckFailures(context.Background(), botapi.CheckFailuresReport{TgChatID: 7})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(fake.sent) != 1 {
		t.Fatalf("expected one message, got %d", len(fake.sent))
	}
	if fake.sent[0].Topic != "updates-topic" {
		t.Fatalf("expected fallback to updates topic, got %s", fake.sent[0].Topic)
	}
}

func TestProducer_SendUpdate_UsesIDAsKey(t *testing.T) {
	fake := &fakeSyncProducer{}
	codec := codecmocks.NewEventCodec(t)
	codec.On("EncodeLinkUpdate", mock.Anything).Return([]byte("encoded-update"), nil).Once()
	p := &Producer{producer: fake, codec: codec, cfg: Config{Topic: "updates-topic"}}

	id := int64(99)
	err := p.SendUpdate(context.Background(), botapi.LinkUpdate{ID: id, URL: "https://example.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(fake.sent) != 1 {
		t.Fatalf("expected one message, got %d", len(fake.sent))
	}
	if key, _ := fake.sent[0].Key.Encode(); string(key) != "99" {
		t.Fatalf("expected id key, got %s", string(key))
	}
}

func TestProducer_SendUpdate_PropagatesPublishError(t *testing.T) {
	fake := &fakeSyncProducer{err: errors.New("send failed")}
	codec := codecmocks.NewEventCodec(t)
	codec.On("EncodeLinkUpdate", mock.Anything).Return([]byte("encoded-update"), nil).Once()
	p := &Producer{producer: fake, codec: codec, cfg: Config{Topic: "updates-topic"}}

	err := p.SendUpdate(context.Background(), botapi.LinkUpdate{URL: "https://example.com"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestProducer_SendUpdate_EncodesPayloadViaCodec(t *testing.T) {
	fake := &fakeSyncProducer{}
	codec := codecmocks.NewEventCodec(t)
	p := &Producer{producer: fake, cfg: Config{Topic: "updates-topic"}, codec: codec}

	id := int64(99)
	desc := "repo updated"
	update := botapi.LinkUpdate{
		ID:          id,
		URL:         "https://example.com",
		Description: &desc,
		TgChatIDs:   []int64{1, 2},
	}
	codec.On("EncodeLinkUpdate", update).Return([]byte("encoded-update"), nil).Once()

	err := p.SendUpdate(context.Background(), update)
	require.NoError(t, err)
	require.Len(t, fake.sent, 1)

	payload, err := fake.sent[0].Value.Encode()
	require.NoError(t, err)

	require.Equal(t, "encoded-update", string(payload))
}
