//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	botkafka "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/kafka"
	infradb "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
	scrapperkafka "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/kafka"
	repositorysql "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repository/sql"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/avro"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

const testKafkaImage = "docker.io/bitnamilegacy/kafka:4.0.0"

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

func ensureTopic(t *testing.T, broker, name string, partitions int32) {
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

		err = admin.CreateTopic(name, &sarama.TopicDetail{NumPartitions: partitions, ReplicationFactor: 1}, false)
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

func waitForConsumerGroup(t *testing.T, broker, groupID string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	var lastErr error
	for time.Now().Before(deadline) {
		admin, err := sarama.NewClusterAdmin([]string{broker}, kafkaAdminConfig())
		if err == nil {
			groups, err := admin.DescribeConsumerGroups([]string{groupID})
			_ = admin.Close()
			if err == nil && len(groups) > 0 {
				g := groups[0]
				if len(g.Members) > 0 && g.State == "Stable" {
					return
				}
				lastErr = fmt.Errorf("consumer group not ready yet: state=%s members=%d", g.State, len(g.Members))
			} else {
				lastErr = err
			}
		} else {
			lastErr = err
		}
		time.Sleep(1 * time.Second)
	}
	require.NoError(t, lastErr, "consumer group %s did not become ready", groupID)
}

func startKafka(t *testing.T) (string, testcontainers.Container) {
	t.Helper()
	if _, ok := t.Deadline(); !ok {
		t.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	}

	hostPort := reserveFreePort(t)
	broker := fmt.Sprintf("127.0.0.1:%s", hostPort)

	req := testcontainers.ContainerRequest{
		Image:        testKafkaImage,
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
	ensureTopic(t, broker, "linktracker.updates.v1", 1)
	ensureTopic(t, broker, "linktracker.updates.dlq.v1", 1)

	return broker, c
}

func formatUpdateMessageForTest(update botapi.LinkUpdate) string {
	message := "Обновление ссылки!\n\n"
	message += fmt.Sprintf("Ссылка: %s\n", update.URL)
	if update.Description != nil && *update.Description != "" {
		message += fmt.Sprintf("%s\n", *update.Description)
	}
	if update.ID >= 0 {
		message += fmt.Sprintf("\n#link_%d", update.ID)
	}
	return message
}

type sentMessage struct {
	chatID int64
	text   string
}

type telegramSenderSpy struct {
	messages chan sentMessage
}

func newTelegramSenderSpy(buffer int) *telegramSenderSpy {
	if buffer <= 0 {
		buffer = 1
	}
	return &telegramSenderSpy{messages: make(chan sentMessage, buffer)}
}

func (s *telegramSenderSpy) Send(chatID int64, text string) error {
	select {
	case s.messages <- sentMessage{chatID: chatID, text: text}:
	default:
	}
	return nil
}

func startMockSchemaRegistry(t *testing.T) *httptest.Server {
	t.Helper()

	type state struct {
		subjectToID map[string]int
		idToSchema  map[int]string
		nextID      int
	}
	s := &state{subjectToID: make(map[string]int), idToSchema: make(map[int]string), nextID: 1}

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		path := strings.TrimSpace(r.URL.Path)

		if r.Method == http.MethodPost && strings.HasPrefix(path, "/subjects/") && strings.HasSuffix(path, "/versions") {
			subject := strings.TrimSuffix(strings.TrimPrefix(path, "/subjects/"), "/versions")
			var req struct {
				Schema string `json:"schema"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"bad request"}`))
				return
			}
			id, ok := s.subjectToID[subject]
			if !ok {
				id = s.nextID
				s.nextID++
				s.subjectToID[subject] = id
			}
			s.idToSchema[id] = req.Schema
			_, _ = w.Write([]byte(fmt.Sprintf(`{"id":%d}`, id)))
			return
		}

		if r.Method == http.MethodGet && strings.HasPrefix(path, "/schemas/ids/") {
			idStr := strings.TrimPrefix(path, "/schemas/ids/")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"bad id"}`))
				return
			}
			schema, ok := s.idToSchema[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":"not found"}`))
				return
			}
			_, _ = w.Write([]byte(fmt.Sprintf(`{"schema":%q}`, schema)))
			return
		}

		if r.Method == http.MethodGet && path == "/subjects" {
			_, _ = w.Write([]byte(`[]`))
			return
		}

		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not found"}`))
	})

	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts
}

func TestKafkaFlow_ScrapperToBot(t *testing.T) {
	broker, _ := startKafka(t)
	schemaRegistry := startMockSchemaRegistry(t)
	t.Setenv("SCHEMA_REGISTRY_URL", schemaRegistry.URL)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	updatesTopic := "linktracker.updates.v1"
	dlqTopic := "linktracker.updates.dlq.v1"
	groupID := "integration-bot-group"
	codec, err := avro.NewEventCodec(ctx, avro.NewSchemaRegistryClient(schemaRegistry.URL), avro.TopicValueSubject(updatesTopic), avro.TopicValueSubject(dlqTopic))
	require.NoError(t, err)

	producer, err := scrapperkafka.NewProducer(logger, scrapperkafka.NewConfigFromValues(broker, updatesTopic, dlqTopic, ""))
	require.NoError(t, err)
	defer func() { _ = producer.Close() }()

	consumer, err := botkafka.NewConsumer(logger, botkafka.NewConfigFromValues(broker, groupID, updatesTopic, dlqTopic))
	require.NoError(t, err)
	defer func() { _ = consumer.Close() }()

	received := make(chan string, 1)
	consumeDone := make(chan error, 1)
	go func() {
		consumeDone <- consumer.Consume(ctx, []string{updatesTopic}, func(_ context.Context, topic string, _ []byte, value []byte) error {
			update, err := codec.DecodeLinkUpdate(ctx, value)
			if err != nil {
				return err
			}
			if topic != updatesTopic {
				return fmt.Errorf("unexpected topic: %s", topic)
			}
			message := formatUpdateMessageForTest(update)
			select {
			case received <- message:
			default:
			}
			return nil
		})
	}()

	waitForConsumerGroup(t, broker, groupID)

	id := int64(42)
	desc := "updated description"
	update := botapi.LinkUpdate{
		ID:          id,
		URL:         "https://example.com/go",
		Description: &desc,
		TgChatIDs:   []int64{123456789},
	}

	require.NoError(t, producer.SendUpdate(ctx, update))

	select {
	case got := <-received:
		require.Equal(t, formatUpdateMessageForTest(update), got)
	case err := <-consumeDone:
		require.NoError(t, err)
	case <-time.After(60 * time.Second):
		t.Fatal("timeout waiting for message from Kafka consumer")
	}

	cancel()
	select {
	case err := <-consumeDone:
		require.Error(t, err)
		require.Contains(t, err.Error(), "context canceled")
	case <-time.After(30 * time.Second):
		t.Fatal("consumer did not stop after cancellation")
	}
}

func TestKafkaFlow_ScrapperOutboxRelayToBot(t *testing.T) {
	broker, _ := startKafka(t)
	schemaRegistry := startMockSchemaRegistry(t)
	t.Setenv("SCHEMA_REGISTRY_URL", schemaRegistry.URL)

	dsn := setupPostgres(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	updatesTopic := "linktracker.updates.v1"
	dlqTopic := "linktracker.updates.dlq.v1"
	groupID := "integration-bot-outbox-group"

	codec, err := avro.NewEventCodec(ctx, avro.NewSchemaRegistryClient(schemaRegistry.URL), avro.TopicValueSubject(updatesTopic), avro.TopicValueSubject(dlqTopic))
	require.NoError(t, err)

	pool, err := infradb.NewPgxPool(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	outboxRepo := repositorysql.NewSQLOutboxRepository(pool)
	scrapperCfg := scrapperkafka.NewConfigFromValues(broker, updatesTopic, dlqTopic, "")
	notifier := scrapperkafka.NewOutboxNotifier(logger, outboxRepo, scrapperCfg, codec)

	producer, err := scrapperkafka.NewProducer(logger, scrapperCfg)
	require.NoError(t, err)
	defer func() { _ = producer.Close() }()

	consumer, err := botkafka.NewConsumer(logger, botkafka.NewConfigFromValues(broker, groupID, updatesTopic, dlqTopic))
	require.NoError(t, err)
	defer func() { _ = consumer.Close() }()

	received := make(chan botapi.LinkUpdate, 1)
	consumeDone := make(chan error, 1)
	go func() {
		consumeDone <- consumer.Consume(ctx, []string{updatesTopic}, func(msgCtx context.Context, topic string, _ []byte, value []byte) error {
			if topic != updatesTopic {
				return fmt.Errorf("unexpected topic: %s", topic)
			}
			update, err := codec.DecodeLinkUpdate(msgCtx, value)
			if err != nil {
				return err
			}
			select {
			case received <- update:
			default:
			}
			return nil
		})
	}()

	waitForConsumerGroup(t, broker, groupID)

	id := int64(77)
	desc := "new outbox-driven update"
	expected := botapi.LinkUpdate{
		ID:          id,
		URL:         "https://example.com/outbox",
		Description: &desc,
		TgChatIDs:   []int64{101, 202},
	}

	require.NoError(t, notifier.SendUpdate(ctx, expected))

	var pending int
	err = pool.QueryRow(ctx, "SELECT count(*) FROM outbox_events WHERE status = 'pending'").Scan(&pending)
	require.NoError(t, err)
	require.Equal(t, 1, pending)

	events, err := outboxRepo.FetchPending(ctx, 10)
	require.NoError(t, err)
	require.Len(t, events, 1)

	for _, event := range events {
		require.NoError(t, producer.Publish(event.Topic, event.MessageKey, event.Payload))
		require.NoError(t, outboxRepo.MarkSent(ctx, event.ID))
	}

	select {
	case got := <-received:
		require.NotNil(t, got.ID)
		require.NotNil(t, got.Description)
		require.Equal(t, expected.ID, got.ID)
		require.Equal(t, expected.URL, got.URL)
		require.Equal(t, *expected.Description, *got.Description)
		require.Equal(t, expected.TgChatIDs, got.TgChatIDs)
	case err := <-consumeDone:
		require.NoError(t, err)
	case <-time.After(60 * time.Second):
		t.Fatal("timeout waiting for outbox-relayed message from Kafka consumer")
	}

	var sent int
	err = pool.QueryRow(ctx, "SELECT count(*) FROM outbox_events WHERE status = 'sent'").Scan(&sent)
	require.NoError(t, err)
	require.Equal(t, 1, sent)

	cancel()
	select {
	case err := <-consumeDone:
		require.Error(t, err)
		require.Contains(t, err.Error(), "context canceled")
	case <-time.After(30 * time.Second):
		t.Fatal("consumer did not stop after cancellation")
	}
}

func TestKafkaFlow_FullPath_ScrapperKafkaBotTelegramSender(t *testing.T) {
	broker, _ := startKafka(t)
	schemaRegistry := startMockSchemaRegistry(t)
	t.Setenv("SCHEMA_REGISTRY_URL", schemaRegistry.URL)

	dsn := setupPostgres(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	updatesTopic := "linktracker.updates.v1"
	dlqTopic := "linktracker.updates.dlq.v1"
	groupID := "integration-bot-full-path-group"

	codec, err := avro.NewEventCodec(ctx, avro.NewSchemaRegistryClient(schemaRegistry.URL), avro.TopicValueSubject(updatesTopic), avro.TopicValueSubject(dlqTopic))
	require.NoError(t, err)

	pool, err := infradb.NewPgxPool(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	outboxRepo := repositorysql.NewSQLOutboxRepository(pool)
	scrapperCfg := scrapperkafka.NewConfigFromValues(broker, updatesTopic, dlqTopic, "")
	notifier := scrapperkafka.NewOutboxNotifier(logger, outboxRepo, scrapperCfg, codec)

	producer, err := scrapperkafka.NewProducer(logger, scrapperCfg)
	require.NoError(t, err)
	defer func() { _ = producer.Close() }()

	consumer, err := botkafka.NewConsumer(logger, botkafka.NewConfigFromValues(broker, groupID, updatesTopic, dlqTopic))
	require.NoError(t, err)
	defer func() { _ = consumer.Close() }()

	senderSpy := newTelegramSenderSpy(10)
	consumeDone := make(chan error, 1)
	go func() {
		consumeDone <- consumer.Consume(ctx, []string{updatesTopic}, func(msgCtx context.Context, topic string, _ []byte, value []byte) error {
			if topic != updatesTopic {
				return fmt.Errorf("unexpected topic: %s", topic)
			}
			update, err := codec.DecodeLinkUpdate(msgCtx, value)
			if err != nil {
				return err
			}
			message := formatUpdateMessageForTest(update)
			for _, chatID := range update.TgChatIDs {
				if err := senderSpy.Send(chatID, message); err != nil {
					return err
				}
			}
			return nil
		})
	}()

	waitForConsumerGroup(t, broker, groupID)

	id := int64(505)
	desc := "full-path event"
	expected := botapi.LinkUpdate{
		ID:          id,
		URL:         "https://example.com/full-path",
		Description: &desc,
		TgChatIDs:   []int64{111, 222},
	}

	require.NoError(t, notifier.SendUpdate(ctx, expected))

	events, err := outboxRepo.FetchPending(ctx, 10)
	require.NoError(t, err)
	require.Len(t, events, 1)
	for _, event := range events {
		require.NoError(t, producer.Publish(event.Topic, event.MessageKey, event.Payload))
		require.NoError(t, outboxRepo.MarkSent(ctx, event.ID))
	}

	gotByChat := make(map[int64]string, len(expected.TgChatIDs))
	timeout := time.After(60 * time.Second)
	for len(gotByChat) < len(expected.TgChatIDs) {
		select {
		case msg := <-senderSpy.messages:
			gotByChat[msg.chatID] = msg.text
		case err := <-consumeDone:
			require.NoError(t, err)
		case <-timeout:
			t.Fatal("timeout waiting for telegram sender calls")
		}
	}

	expectedText := formatUpdateMessageForTest(expected)
	for _, chatID := range expected.TgChatIDs {
		gotText, ok := gotByChat[chatID]
		require.True(t, ok, "missing send for chat %d", chatID)
		require.Equal(t, expectedText, gotText)
	}

	cancel()
	select {
	case err := <-consumeDone:
		require.Error(t, err)
		require.Contains(t, err.Error(), "context canceled")
	case <-time.After(30 * time.Second):
		t.Fatal("consumer did not stop after cancellation")
	}
}
