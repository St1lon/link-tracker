package config

import (
	"errors"
	"os"
	"testing"

	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func TestLoad_Success(t *testing.T) {
	testToken := "test-token-123456:ABC-DEF"
	t.Setenv("APP_TELEGRAM_TOKEN", testToken)

	cfg, err := Load()

	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}

	if cfg == nil {
		t.Fatal("Load() returned nil config")
	}

	if cfg.TelegramToken != testToken {
		t.Errorf("TelegramToken = %s, want %s", cfg.TelegramToken, testToken)
	}
}

func TestLoad_MissingToken(t *testing.T) {
	os.Unsetenv("APP_TELEGRAM_TOKEN")

	cfg, err := Load()

	if err == nil {
		t.Error("Load() should return error when APP_TELEGRAM_TOKEN is not set")
	}

	if cfg != nil {
		t.Error("Load() should return nil config when error occurs")
	}

	var opErr pkgerrors.OperationalError
	if errors.As(err, &opErr) {
		if opErr.GetOp() != "Load" {
			t.Errorf("Expected operation 'Load', got '%s'", opErr.GetOp())
		}
	} else {
		t.Error("Error should be OperationalError")
	}
}

func TestLoad_EmptyToken(t *testing.T) {
	t.Setenv("APP_TELEGRAM_TOKEN", "")

	cfg, err := Load()

	if err == nil {
		t.Error("Load() should return error when APP_TELEGRAM_TOKEN is empty")
	}

	if cfg != nil {
		t.Error("Load() should return nil config when token is empty")
	}
}

func TestLoad_WithEnvFile(t *testing.T) {
	testToken := "env-file-token-123"
	t.Setenv("APP_TELEGRAM_TOKEN", testToken)

	cfg, err := Load()

	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}

	if cfg.TelegramToken != testToken {
		t.Errorf("TelegramToken = %s, want %s", cfg.TelegramToken, testToken)
	}
}

func TestLoad_WithKafkaConsumerRetryAttempts(t *testing.T) {
	t.Setenv("APP_TELEGRAM_TOKEN", "token")
	t.Setenv("KAFKA_CONSUMER_RETRY_ATTEMPTS", "5")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if cfg.KafkaConsumerRetryAttempts != 5 {
		t.Fatalf("KafkaConsumerRetryAttempts = %d, want 5", cfg.KafkaConsumerRetryAttempts)
	}
}

func TestLoad_KafkaConsumerRetryAttemptsDefault(t *testing.T) {
	t.Setenv("APP_TELEGRAM_TOKEN", "token")
	os.Unsetenv("KAFKA_CONSUMER_RETRY_ATTEMPTS")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if cfg.KafkaConsumerRetryAttempts != defaultKafkaConsumerRetryAttempts {
		t.Fatalf("KafkaConsumerRetryAttempts = %d, want %d", cfg.KafkaConsumerRetryAttempts, defaultKafkaConsumerRetryAttempts)
	}
}

func TestLoad_WithRedisAndIdempotencySettings(t *testing.T) {
	t.Setenv("APP_TELEGRAM_TOKEN", "token")
	t.Setenv("KAFKA_CONSUMER_IDEMPOTENCY_TTL", "48h")
	t.Setenv("REDIS_ADDR", "redis:6379")
	t.Setenv("REDIS_PASSWORD", "secret")
	t.Setenv("REDIS_DB", "3")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}

	if cfg.KafkaConsumerIdempotencyTTL != "48h" {
		t.Fatalf("KafkaConsumerIdempotencyTTL = %s, want 48h", cfg.KafkaConsumerIdempotencyTTL)
	}
	if cfg.RedisAddr != "redis:6379" || cfg.RedisPassword != "secret" || cfg.RedisDB != 3 {
		t.Fatalf("unexpected redis config: %+v", cfg)
	}
}
