package kafka

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	idmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/kafka/mocks"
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

type fakeConsumerGroupSession struct {
	ctx         context.Context
	marked      []*sarama.ConsumerMessage
	markCount   int
	commitCount int
}

func (s *fakeConsumerGroupSession) Claims() map[string][]int32               { return map[string][]int32{} }
func (s *fakeConsumerGroupSession) MemberID() string                         { return "member-1" }
func (s *fakeConsumerGroupSession) GenerationID() int32                      { return 1 }
func (s *fakeConsumerGroupSession) MarkOffset(string, int32, int64, string)  {}
func (s *fakeConsumerGroupSession) ResetOffset(string, int32, int64, string) {}
func (s *fakeConsumerGroupSession) MarkMessage(msg *sarama.ConsumerMessage, _ string) {
	s.marked = append(s.marked, msg)
	s.markCount++
}
func (s *fakeConsumerGroupSession) Commit() { s.commitCount++ }
func (s *fakeConsumerGroupSession) Context() context.Context {
	return s.ctx
}

type fakeConsumerGroupClaim struct {
	msgs chan *sarama.ConsumerMessage
}

func (c *fakeConsumerGroupClaim) Topic() string                            { return "topic" }
func (c *fakeConsumerGroupClaim) Partition() int32                         { return 0 }
func (c *fakeConsumerGroupClaim) InitialOffset() int64                     { return 0 }
func (c *fakeConsumerGroupClaim) HighWaterMarkOffset() int64               { return 0 }
func (c *fakeConsumerGroupClaim) Messages() <-chan *sarama.ConsumerMessage { return c.msgs }

func TestConsumerGroupHandler_NonRetryableErrorGoesToDLQ(t *testing.T) {
	producer := &fakeSyncProducer{}
	handlerCalls := 0
	h := &consumerGroupHandler{
		handler: func(context.Context, string, []byte, []byte) error {
			handlerCalls++
			return NonRetryableError(errors.New("invalid payload"))
		},
		dlqProducer:   producer,
		dlqTopic:      "dlq-topic",
		retryAttempts: 3,
	}

	session := &fakeConsumerGroupSession{ctx: context.Background()}
	claim := &fakeConsumerGroupClaim{msgs: make(chan *sarama.ConsumerMessage, 1)}
	claim.msgs <- &sarama.ConsumerMessage{Topic: "updates-topic", Key: []byte("k1"), Value: []byte(`{"bad":true}`), Headers: []*sarama.RecordHeader{{Key: []byte("idempotency-key"), Value: []byte("msg1")}}}
	close(claim.msgs)

	require.NoError(t, h.ConsumeClaim(session, claim))
	require.Equal(t, 1, handlerCalls)
	require.Len(t, producer.sent, 1)
	require.Equal(t, "dlq-topic", producer.sent[0].Topic)
	require.Equal(t, 1, session.markCount)
}

func TestConsumerGroupHandler_RetryableErrorRetriesThenDLQ(t *testing.T) {
	producer := &fakeSyncProducer{}
	handlerCalls := 0
	h := &consumerGroupHandler{
		handler: func(context.Context, string, []byte, []byte) error {
			handlerCalls++
			return RetryableError(errors.New("temporary telegram failure"))
		},
		dlqProducer:   producer,
		dlqTopic:      "dlq-topic",
		retryAttempts: 2,
	}

	session := &fakeConsumerGroupSession{ctx: context.Background()}
	claim := &fakeConsumerGroupClaim{msgs: make(chan *sarama.ConsumerMessage, 1)}
	claim.msgs <- &sarama.ConsumerMessage{Topic: "updates-topic", Key: []byte("k1"), Value: []byte(`{"url":"https://example.com"}`), Headers: []*sarama.RecordHeader{{Key: []byte("idempotency-key"), Value: []byte("msg2")}}}
	close(claim.msgs)

	require.NoError(t, h.ConsumeClaim(session, claim))
	require.Equal(t, 2, handlerCalls)
	require.Len(t, producer.sent, 1)
	require.Equal(t, "dlq-topic", producer.sent[0].Topic)
	require.Equal(t, 1, session.markCount)
}

func TestConsumerGroupHandler_RetryableErrorEventuallySucceeds(t *testing.T) {
	producer := &fakeSyncProducer{}
	handlerCalls := 0
	h := &consumerGroupHandler{
		handler: func(context.Context, string, []byte, []byte) error {
			handlerCalls++
			if handlerCalls < 3 {
				return RetryableError(errors.New("temporary telegram failure"))
			}
			return nil
		},
		dlqProducer:   producer,
		dlqTopic:      "dlq-topic",
		retryAttempts: 3,
	}

	session := &fakeConsumerGroupSession{ctx: context.Background()}
	claim := &fakeConsumerGroupClaim{msgs: make(chan *sarama.ConsumerMessage, 1)}
	claim.msgs <- &sarama.ConsumerMessage{Topic: "updates-topic", Key: []byte("k1"), Value: []byte(`{"url":"https://example.com"}`), Headers: []*sarama.RecordHeader{{Key: []byte("idempotency-key"), Value: []byte("msg3")}}}
	close(claim.msgs)

	require.NoError(t, h.ConsumeClaim(session, claim))
	require.Equal(t, 3, handlerCalls)
	require.Empty(t, producer.sent)
	require.Equal(t, 1, session.markCount)
}

func TestConsumerGroupHandler_DefaultRetryAttemptsFallback(t *testing.T) {
	producer := &fakeSyncProducer{}
	handlerCalls := 0
	h := &consumerGroupHandler{
		handler: func(context.Context, string, []byte, []byte) error {
			handlerCalls++
			return RetryableError(errors.New("temporary telegram failure"))
		},
		dlqProducer: producer,
		dlqTopic:    "dlq-topic",
	}

	session := &fakeConsumerGroupSession{ctx: context.Background()}
	claim := &fakeConsumerGroupClaim{msgs: make(chan *sarama.ConsumerMessage, 1)}
	claim.msgs <- &sarama.ConsumerMessage{Topic: "updates-topic", Key: []byte("k1"), Value: []byte(`{"url":"https://example.com"}`), Headers: []*sarama.RecordHeader{{Key: []byte("idempotency-key"), Value: []byte("msg4")}}}
	close(claim.msgs)

	require.NoError(t, h.ConsumeClaim(session, claim))
	require.Equal(t, 3, handlerCalls)
	require.Len(t, producer.sent, 1)
}

func TestConsumerGroupHandler_DuplicateMessageSkipped(t *testing.T) {
	handlerCalls := 0
	store := idmocks.NewIdempotencyStore(t)
	store.On("Acquire", mock.Anything, mock.AnythingOfType("string"), time.Hour).Return(false, nil).Once()

	h := &consumerGroupHandler{
		handler: func(context.Context, string, []byte, []byte) error {
			handlerCalls++
			return nil
		},
		idempotencyStore: store,
		idempotencyTTL:   time.Hour,
	}

	session := &fakeConsumerGroupSession{ctx: context.Background()}
	claim := &fakeConsumerGroupClaim{msgs: make(chan *sarama.ConsumerMessage, 1)}
	claim.msgs <- &sarama.ConsumerMessage{Topic: "updates-topic", Key: []byte("k1"), Value: []byte(`{"url":"https://example.com"}`), Headers: []*sarama.RecordHeader{{Key: []byte("idempotency-key"), Value: []byte("msg5")}}}
	close(claim.msgs)

	require.NoError(t, h.ConsumeClaim(session, claim))
	require.Equal(t, 0, handlerCalls)
	require.Equal(t, 1, session.markCount)
}

func TestConsumerGroupHandler_IdempotencyStoreErrorFailClosedToDLQ(t *testing.T) {
	producer := &fakeSyncProducer{}
	handlerCalls := 0
	store := idmocks.NewIdempotencyStore(t)
	store.On("Acquire", mock.Anything, mock.AnythingOfType("string"), time.Hour).
		Return(false, errors.New("redis down")).
		Once()

	h := &consumerGroupHandler{
		handler: func(context.Context, string, []byte, []byte) error {
			handlerCalls++
			return nil
		},
		dlqProducer:      producer,
		dlqTopic:         "dlq-topic",
		idempotencyStore: store,
		idempotencyTTL:   time.Hour,
	}

	session := &fakeConsumerGroupSession{ctx: context.Background()}
	claim := &fakeConsumerGroupClaim{msgs: make(chan *sarama.ConsumerMessage, 1)}
	claim.msgs <- &sarama.ConsumerMessage{Topic: "updates-topic", Key: []byte("k1"), Value: []byte(`{"url":"https://example.com"}`), Headers: []*sarama.RecordHeader{{Key: []byte("idempotency-key"), Value: []byte("msg6")}}}
	close(claim.msgs)

	require.NoError(t, h.ConsumeClaim(session, claim))
	require.Equal(t, 0, handlerCalls)
	require.Len(t, producer.sent, 1)
	require.Equal(t, "dlq-topic", producer.sent[0].Topic)
}
