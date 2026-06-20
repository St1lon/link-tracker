package kafka

import (
	"testing"
	"time"
)

func TestNewConfigFromValues_Defaults(t *testing.T) {
	cfg := NewConfigFromValues("", "", "", "")

	if len(cfg.Brokers) != 1 || cfg.Brokers[0] != "127.0.0.1:9095" {
		t.Fatalf("unexpected default brokers: %#v", cfg.Brokers)
	}
	if cfg.Topic != "linktracker.updates.v1" {
		t.Fatalf("unexpected default updates topic: %s", cfg.Topic)
	}
	if cfg.FailuresTopic != "linktracker.updates.dlq.v1" {
		t.Fatalf("unexpected default failures topic: %s", cfg.FailuresTopic)
	}
	if cfg.GroupID != "scrapper.updates.v1" {
		t.Fatalf("unexpected default group id: %s", cfg.GroupID)
	}
}

func TestNewConfigFromValues_TrimAndSplit(t *testing.T) {
	cfg := NewConfigFromValues(" kafka-1:9092, ,kafka-2:9092 ", " updates ", " failures ", " group ")

	if len(cfg.Brokers) != 2 || cfg.Brokers[0] != "kafka-1:9092" || cfg.Brokers[1] != "kafka-2:9092" {
		t.Fatalf("unexpected parsed brokers: %#v", cfg.Brokers)
	}
	if cfg.Topic != "updates" || cfg.FailuresTopic != "failures" || cfg.GroupID != "group" {
		t.Fatalf("unexpected parsed config: %#v", cfg)
	}
}

func TestNew_UsesTimeoutsFromEnv(t *testing.T) {
	t.Setenv("KAFKA_DIAL_TIMEOUT", "2s")
	t.Setenv("KAFKA_READ_TIMEOUT", "3s")
	t.Setenv("KAFKA_WRITE_TIMEOUT", "4s")
	t.Setenv("KAFKA_PRODUCER_TIMEOUT", "5s")

	cfg := New()

	if cfg.Net.DialTimeout != 2*time.Second {
		t.Fatalf("unexpected dial timeout: %v", cfg.Net.DialTimeout)
	}
	if cfg.Net.ReadTimeout != 3*time.Second {
		t.Fatalf("unexpected read timeout: %v", cfg.Net.ReadTimeout)
	}
	if cfg.Net.WriteTimeout != 4*time.Second {
		t.Fatalf("unexpected write timeout: %v", cfg.Net.WriteTimeout)
	}
	if cfg.Producer.Timeout != 5*time.Second {
		t.Fatalf("unexpected producer timeout: %v", cfg.Producer.Timeout)
	}
}

func TestNew_SASLFromEnv(t *testing.T) {
	t.Setenv("KAFKA_SASL_ENABLED", "true")
	t.Setenv("KAFKA_USER", "user1")
	t.Setenv("KAFKA_PASSWORD", "secret")

	cfg := New()

	if !cfg.Net.SASL.Enable {
		t.Fatal("expected SASL to be enabled")
	}
	if cfg.Net.SASL.User != "user1" || cfg.Net.SASL.Password != "secret" {
		t.Fatalf("unexpected SASL credentials: user=%q password=%q", cfg.Net.SASL.User, cfg.Net.SASL.Password)
	}
}

func TestNew_IdempotentProducerRequiresSingleOpenRequest(t *testing.T) {
	cfg := New()

	if !cfg.Producer.Idempotent {
		t.Fatal("expected producer idempotency to be enabled")
	}
	if cfg.Net.MaxOpenRequests != 1 {
		t.Fatalf("unexpected Net.MaxOpenRequests: got %d, want 1", cfg.Net.MaxOpenRequests)
	}
}
