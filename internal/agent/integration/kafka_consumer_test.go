//go:build integration

package agent_integration_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
	agentkafka "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/infrastructure/kafka"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/infrastructure/summarizer"
)

const (
	rawTopic       = "link.raw-updates"
	processedTopic = "link.processed-updates"
	dlqTopic       = "link.raw-updates.dlq"
	groupID        = "ai-agent-test"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// ──────────────────────────────────────────────────────────────────────────────
// Kafka test helpers (mirrors the pattern from tests/integration/kafka_flow_test.go)
// ──────────────────────────────────────────────────────────────────────────────

func reserveFreePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	return strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
}

func kafkaHostConfig(hostPort string) func(*container.HostConfig) {
	return func(hc *container.HostConfig) {
		hc.PortBindings = nat.PortMap{
			nat.Port("9092/tcp"): []nat.PortBinding{{HostIP: "127.0.0.1", HostPort: hostPort}},
		}
	}
}

func kafkaAdminConfig() *sarama.Config {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V4_0_0_0
	cfg.Net.DialTimeout = 10 * time.Second
	cfg.Net.ReadTimeout = 10 * time.Second
	cfg.Net.WriteTimeout = 10 * time.Second
	cfg.Admin.Timeout = 10 * time.Second
	return cfg
}

func waitForKafka(t *testing.T, broker string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Minute)
	var lastErr error
	for time.Now().Before(deadline) {
		admin, err := sarama.NewClusterAdmin([]string{broker}, kafkaAdminConfig())
		if err == nil {
			_, err = admin.ListTopics()
			_ = admin.Close()
			if err == nil {
				return
			}
		}
		lastErr = err
		time.Sleep(2 * time.Second)
	}
	require.NoError(t, lastErr, "kafka did not become ready")
}

func ensureTopic(t *testing.T, broker, name string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Minute)
	var lastErr error
	for time.Now().Before(deadline) {
		admin, err := sarama.NewClusterAdmin([]string{broker}, kafkaAdminConfig())
		if err != nil {
			lastErr = err
			time.Sleep(2 * time.Second)
			continue
		}
		err = admin.CreateTopic(name, &sarama.TopicDetail{NumPartitions: 1, ReplicationFactor: 1}, false)
		if err == nil || errors.Is(err, sarama.ErrTopicAlreadyExists) {
			_ = admin.Close()
			return
		}
		lastErr = err
		_ = admin.Close()
		time.Sleep(2 * time.Second)
	}
	require.NoError(t, lastErr, "failed to create topic %s", name)
}

// startKafka spins up a single-broker Kafka (KRaft) container and returns the broker address.
// It uses a pre-reserved host port so that KAFKA_CFG_ADVERTISED_LISTENERS can be set correctly
// before the container starts — solving the metadata redirect problem on Windows + Docker Desktop.
func startKafka(t *testing.T) string {
	t.Helper()
	if _, ok := t.Deadline(); !ok {
		t.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	}

	hostPort := reserveFreePort(t)
	broker := fmt.Sprintf("127.0.0.1:%s", hostPort)

	req := testcontainers.ContainerRequest{
		Image:        "docker.io/bitnamilegacy/kafka:4.0.0",
		ExposedPorts: []string{"9092/tcp"},
		Env: map[string]string{
			"KAFKA_KRAFT_CLUSTER_ID":                             "abcdefghijklmnopqrstuv",
			"KAFKA_CFG_NODE_ID":                                  "1",
			"KAFKA_CFG_PROCESS_ROLES":                            "broker,controller",
			"KAFKA_CFG_CONTROLLER_QUORUM_VOTERS":                 "1@localhost:9093",
			"KAFKA_CFG_LISTENERS":                                "PLAINTEXT://:9092,CONTROLLER://:9093",
			"KAFKA_CFG_LISTENER_SECURITY_PROTOCOL_MAP":           "PLAINTEXT:PLAINTEXT,CONTROLLER:PLAINTEXT",
			"KAFKA_CFG_INTER_BROKER_LISTENER_NAME":               "PLAINTEXT",
			"KAFKA_CFG_CONTROLLER_LISTENER_NAMES":                "CONTROLLER",
			"KAFKA_CFG_ADVERTISED_LISTENERS":                     fmt.Sprintf("PLAINTEXT://%s", broker),
			"KAFKA_CFG_OFFSETS_TOPIC_REPLICATION_FACTOR":         "1",
			"KAFKA_CFG_TRANSACTION_STATE_LOG_REPLICATION_FACTOR": "1",
			"KAFKA_CFG_TRANSACTION_STATE_LOG_MIN_ISR":            "1",
			"KAFKA_CFG_DEFAULT_REPLICATION_FACTOR":               "1",
			"KAFKA_CFG_MIN_INSYNC_REPLICAS":                      "1",
		},
		WaitingFor:         wait.ForListeningPort("9092/tcp").WithStartupTimeout(3 * time.Minute),
		HostConfigModifier: kafkaHostConfig(hostPort),
	}

	ctx := t.Context()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Terminate(ctx) })

	waitForKafka(t, broker)
	ensureTopic(t, broker, rawTopic)
	ensureTopic(t, broker, processedTopic)
	ensureTopic(t, broker, dlqTopic)

	return broker
}

// ──────────────────────────────────────────────────────────────────────────────
// Additional helpers
// ──────────────────────────────────────────────────────────────────────────────

func newSyncProducer(t *testing.T, broker string) sarama.SyncProducer {
	t.Helper()
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V4_0_0_0
	cfg.Producer.Return.Successes = true
	cfg.Producer.RequiredAcks = sarama.WaitForAll

	var p sarama.SyncProducer
	var err error
	for i := 0; i < 10; i++ {
		p, err = sarama.NewSyncProducer([]string{broker}, cfg)
		if err == nil {
			break
		}
		time.Sleep(time.Second)
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = p.Close() })
	return p
}

// consumeOne reads a single message from topic within timeout.
func consumeOne(t *testing.T, broker, topic, group string, timeout time.Duration) ([]byte, bool) {
	t.Helper()
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V4_0_0_0
	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest

	client, err := sarama.NewConsumerGroup([]string{broker}, group, cfg)
	require.NoError(t, err)
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	resultCh := make(chan []byte, 1)
	handler := &singleMessageHandler{ch: resultCh}

	go func() {
		for {
			if err := client.Consume(ctx, []string{topic}, handler); err != nil {
				return
			}
			if ctx.Err() != nil {
				return
			}
		}
	}()

	select {
	case msg := <-resultCh:
		return msg, true
	case <-ctx.Done():
		return nil, false
	}
}

type singleMessageHandler struct{ ch chan []byte }

func (h *singleMessageHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (h *singleMessageHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }
func (h *singleMessageHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		select {
		case h.ch <- msg.Value:
		default:
		}
		sess.MarkMessage(msg, "")
	}
	return nil
}

// buildUseCase constructs a real ProcessUpdateUseCase wired to a real Kafka publisher.
func buildUseCase(t *testing.T, broker string) (*usecase.ProcessUpdateUseCase, *agentkafka.Publisher) {
	t.Helper()
	cfg := agentkafka.Config{
		Brokers:        []string{broker},
		GroupID:        groupID,
		RawTopic:       rawTopic,
		ProcessedTopic: processedTopic,
		DLQTopic:       dlqTopic,
		RetryAttempts:  3,
	}

	pub, err := agentkafka.NewPublisher(discardLogger(), cfg)
	require.NoError(t, err)
	t.Cleanup(func() { _ = pub.Close() })

	filterCfg := domain.FilterConfig{
		StopWords:       []string{"spam"},
		ExcludedAuthors: []string{"bot-user"},
		MinLength:       10,
	}
	sumCfg := domain.SummarizationConfig{Threshold: 500}
	priorityCfg := domain.PrioritizationConfig{
		HighKeywords: []string{"critical", "urgent", "breaking", "security"},
		LowKeywords:  []string{"minor", "typo", "chore", "docs"},
	}
	groupingCfg := domain.GroupingConfig{Window: 50 * time.Millisecond}
	stub := summarizer.NewStub(500)

	uc := usecase.New(
		filterCfg,
		sumCfg,
		groupingCfg,
		stub,
		domain.NewKeywordPrioritizer(priorityCfg),
		pub,
		discardLogger(),
	)
	return uc, pub
}

// ──────────────────────────────────────────────────────────────────────────────
// TC-1.1: valid message is received, processed, and published downstream
// ──────────────────────────────────────────────────────────────────────────────

func TestIntegration_TC1_1_ValidMessageProcessed(t *testing.T) {
	broker := startKafka(t)
	uc, _ := buildUseCase(t, broker)

	kafkaCfg := agentkafka.Config{
		Brokers:        []string{broker},
		GroupID:        groupID + "-tc11",
		RawTopic:       rawTopic,
		ProcessedTopic: processedTopic,
		DLQTopic:       dlqTopic,
		RetryAttempts:  3,
	}
	consumer, err := agentkafka.NewConsumer(discardLogger(), kafkaCfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	go func() { _ = consumer.Start(ctx, uc) }()
	t.Cleanup(func() { _ = consumer.Close() })

	// Wait for the consumer group to be ready before publishing
	waitForConsumerGroup(t, broker, groupID+"-tc11")

	update := domain.RawUpdate{
		ID:          42,
		URL:         "https://example.com/critical",
		Description: "critical update about a link change that is long enough to pass filtering",
		Author:      "alice",
		TgChatIDs:   []int64{111},
	}
	body, _ := json.Marshal(update)
	producer := newSyncProducer(t, broker)
	_, _, err = producer.SendMessage(&sarama.ProducerMessage{
		Topic: rawTopic,
		Value: sarama.ByteEncoder(body),
	})
	require.NoError(t, err)

	raw, ok := consumeOne(t, broker, processedTopic, groupID+"-tc11-reader", 60*time.Second)
	require.True(t, ok, "expected a processed update in link.processed-updates")

	var processed domain.ProcessedUpdate
	require.NoError(t, json.Unmarshal(raw, &processed))
	assert.Equal(t, int64(42), processed.ID)
	assert.NotEmpty(t, processed.Description)
	assert.Equal(t, []int64{111}, processed.TgChatIDs)
	assert.Equal(t, domain.PriorityHigh, processed.Priority)
}

// waitForConsumerGroup waits until the consumer group has at least one active member.
func waitForConsumerGroup(t *testing.T, broker, group string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	var lastErr error
	for time.Now().Before(deadline) {
		admin, err := sarama.NewClusterAdmin([]string{broker}, kafkaAdminConfig())
		if err == nil {
			groups, err := admin.DescribeConsumerGroups([]string{group})
			_ = admin.Close()
			if err == nil && len(groups) > 0 {
				g := groups[0]
				if len(g.Members) > 0 && g.State == "Stable" {
					return
				}
				lastErr = fmt.Errorf("group not ready: state=%s members=%d", g.State, len(g.Members))
			} else {
				lastErr = err
			}
		} else {
			lastErr = err
		}
		time.Sleep(time.Second)
	}
	require.NoError(t, lastErr, "consumer group %s did not become ready", group)
}

// ──────────────────────────────────────────────────────────────────────────────
// TC-1.2: malformed message does NOT crash the service
// ──────────────────────────────────────────────────────────────────────────────

func TestIntegration_TC1_2_MalformedMessageNocrash(t *testing.T) {
	broker := startKafka(t)
	uc, _ := buildUseCase(t, broker)

	kafkaCfg := agentkafka.Config{
		Brokers:        []string{broker},
		GroupID:        groupID + "-tc12",
		RawTopic:       rawTopic,
		ProcessedTopic: processedTopic,
		DLQTopic:       dlqTopic,
		RetryAttempts:  1,
	}
	consumer, err := agentkafka.NewConsumer(discardLogger(), kafkaCfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	go func() { _ = consumer.Start(ctx, uc) }()
	t.Cleanup(func() { _ = consumer.Close() })

	waitForConsumerGroup(t, broker, groupID+"-tc12")

	producer := newSyncProducer(t, broker)

	// Publish a malformed (non-JSON) message first
	_, _, err = producer.SendMessage(&sarama.ProducerMessage{
		Topic: rawTopic,
		Value: sarama.StringEncoder("this is not valid json {{{"),
	})
	require.NoError(t, err)

	// Give the consumer a moment to process (and survive) the malformed message
	time.Sleep(3 * time.Second)

	// Service must still be alive — send a valid update and confirm it appears downstream
	validUpdate := domain.RawUpdate{
		ID:          99,
		URL:         "https://example.com/after-malformed",
		Description: "valid message after the malformed one was processed",
		Author:      "alice",
		TgChatIDs:   []int64{1},
	}
	body, _ := json.Marshal(validUpdate)
	_, _, err = producer.SendMessage(&sarama.ProducerMessage{
		Topic: rawTopic,
		Value: sarama.ByteEncoder(body),
	})
	require.NoError(t, err)

	raw, ok := consumeOne(t, broker, processedTopic, groupID+"-tc12-reader", 60*time.Second)
	require.True(t, ok, "service should still process messages after a malformed one")

	var processed domain.ProcessedUpdate
	require.NoError(t, json.Unmarshal(raw, &processed))
	assert.Equal(t, int64(99), processed.ID)
}

func TestIntegration_TC3_2_FilteredMessageNotPublished(t *testing.T) {
	broker := startKafka(t)
	uc, _ := buildUseCase(t, broker)

	kafkaCfg := agentkafka.Config{
		Brokers:        []string{broker},
		GroupID:        groupID + "-tc32",
		RawTopic:       rawTopic,
		ProcessedTopic: processedTopic,
		DLQTopic:       dlqTopic,
		RetryAttempts:  3,
	}
	consumer, err := agentkafka.NewConsumer(discardLogger(), kafkaCfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	go func() { _ = consumer.Start(ctx, uc) }()
	t.Cleanup(func() { _ = consumer.Close() })

	waitForConsumerGroup(t, broker, groupID+"-tc32")

	update := domain.RawUpdate{
		ID:          100,
		URL:         "https://example.com/filtered",
		Description: "this is spam content that should be filtered",
		Author:      "alice",
		TgChatIDs:   []int64{1},
	}
	body, _ := json.Marshal(update)
	producer := newSyncProducer(t, broker)
	_, _, err = producer.SendMessage(&sarama.ProducerMessage{
		Topic: rawTopic,
		Value: sarama.ByteEncoder(body),
	})
	require.NoError(t, err)

	_, ok := consumeOne(t, broker, processedTopic, groupID+"-tc32-reader", 5*time.Second)
	require.False(t, ok, "filtered update must not be published to link.processed-updates")
}
