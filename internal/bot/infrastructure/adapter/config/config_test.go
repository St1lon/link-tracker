package config

import (
	"os"
	"testing"

	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

func TestLoad_Success(t *testing.T) {
	testToken := "test-token-123456:ABC-DEF"
	os.Setenv("APP_TELEGRAM_TOKEN", testToken)
	defer os.Unsetenv("APP_TELEGRAM_TOKEN")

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

	if opErr, ok := err.(pkgerrors.OperationalError); ok {
		if opErr.GetOp() != "Load" {
			t.Errorf("Expected operation 'Load', got '%s'", opErr.GetOp())
		}
	} else {
		t.Error("Error should be OperationalError")
	}
}

func TestLoad_EmptyToken(t *testing.T) {
	os.Setenv("APP_TELEGRAM_TOKEN", "")
	defer os.Unsetenv("APP_TELEGRAM_TOKEN")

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
	os.Setenv("APP_TELEGRAM_TOKEN", testToken)
	defer os.Unsetenv("APP_TELEGRAM_TOKEN")

	cfg, err := Load()

	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}

	if cfg.TelegramToken != testToken {
		t.Errorf("TelegramToken = %s, want %s", cfg.TelegramToken, testToken)
	}
}
