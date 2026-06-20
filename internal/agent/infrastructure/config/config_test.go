package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_EnvFallback(t *testing.T) {
	clearAgentEnv(t)
	t.Setenv("AGENT_MIN_LENGTH", "15")
	t.Setenv("AGENT_SUMMARIZATION_THRESHOLD", "400")
	t.Setenv("AGENT_SUMMARIZER_MODE", "huggingface")
	t.Setenv("AGENT_STOP_WORDS", "click,bait")
	t.Setenv("AGENT_EXCLUDED_AUTHORS", "spammer-bot")
	t.Setenv("AGENT_HUGGINGFACE_URL", "https://custom-hf-url.com")
	t.Setenv("AGENT_HUGGINGFACE_API_KEY", "secret-key")
	t.Setenv("AGENT_HIGH_KEYWORDS", "sev1,outage")
	t.Setenv("AGENT_LOW_KEYWORDS", "style,nit")
	t.Setenv("AGENT_GROUPING_WINDOW_MS", "1500")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, 15, cfg.Filter.MinLength)
	assert.Equal(t, 400, cfg.Summarization.Threshold)
	assert.Equal(t, "huggingface", cfg.SummarizerMode)
	assert.Equal(t, []string{"click", "bait"}, cfg.Filter.StopWords)
	assert.Equal(t, []string{"spammer-bot"}, cfg.Filter.ExcludedAuthors)
	assert.Equal(t, []string{"sev1", "outage"}, cfg.Prioritization.HighKeywords)
	assert.Equal(t, []string{"style", "nit"}, cfg.Prioritization.LowKeywords)
	assert.Equal(t, int64(1500), cfg.Grouping.Window.Milliseconds())
	assert.Equal(t, "https://custom-hf-url.com", cfg.HuggingFaceURL)
	assert.Equal(t, "secret-key", cfg.HuggingFaceKey)
}

func TestLoad_YAMLConfig(t *testing.T) {
	clearAgentEnv(t)
	yamlContent := `
ai-agent:
  filtering:
    stop-words:
      - promo
      - ads
    excluded-authors:
      - blocked-user
    min-length: 30
  summarization:
    threshold: 250
  prioritization:
    high-keywords:
      - incident
      - security
    low-keywords:
      - docs
      - chore
  grouping:
    window-ms: 750
`
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "ai-agent.yaml")
	err := os.WriteFile(configPath, []byte(yamlContent), 0600)
	require.NoError(t, err)

	t.Setenv("AGENT_CONFIG_FILE", configPath)
	t.Setenv("AGENT_SUMMARIZER_MODE", "stub")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, 30, cfg.Filter.MinLength)
	assert.Equal(t, 250, cfg.Summarization.Threshold)
	assert.Equal(t, []string{"promo", "ads"}, cfg.Filter.StopWords)
	assert.Equal(t, []string{"blocked-user"}, cfg.Filter.ExcludedAuthors)
	assert.Equal(t, []string{"incident", "security"}, cfg.Prioritization.HighKeywords)
	assert.Equal(t, []string{"docs", "chore"}, cfg.Prioritization.LowKeywords)
	assert.Equal(t, int64(750), cfg.Grouping.Window.Milliseconds())
	assert.Equal(t, "stub", cfg.SummarizerMode)
}

func TestLoad_EnvOverridesYAMLConfig(t *testing.T) {
	clearAgentEnv(t)
	yamlContent := `
ai-agent:
  filtering:
    min-length: 30
  summarization:
    threshold: 250
  prioritization:
    high-keywords:
      - incident
    low-keywords:
      - docs
  grouping:
    window-ms: 750
`
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "ai-agent.yaml")
	err := os.WriteFile(configPath, []byte(yamlContent), 0600)
	require.NoError(t, err)

	t.Setenv("AGENT_CONFIG_FILE", configPath)
	t.Setenv("AGENT_MIN_LENGTH", "10")
	t.Setenv("AGENT_SUMMARIZATION_THRESHOLD", "100")
	t.Setenv("AGENT_HIGH_KEYWORDS", "critical")
	t.Setenv("AGENT_LOW_KEYWORDS", "typo")
	t.Setenv("AGENT_GROUPING_WINDOW_MS", "50")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, 10, cfg.Filter.MinLength)
	assert.Equal(t, 100, cfg.Summarization.Threshold)
	assert.Equal(t, []string{"critical"}, cfg.Prioritization.HighKeywords)
	assert.Equal(t, []string{"typo"}, cfg.Prioritization.LowKeywords)
	assert.Equal(t, int64(50), cfg.Grouping.Window.Milliseconds())
}

func TestLoad_ValidationErrors(t *testing.T) {
	t.Run("Negative min length", func(t *testing.T) {
		clearAgentEnv(t)
		t.Setenv("AGENT_MIN_LENGTH", "-5")
		_, err := Load()
		assert.ErrorIs(t, err, errMinLengthNegative)
	})

	t.Run("Zero threshold", func(t *testing.T) {
		clearAgentEnv(t)
		t.Setenv("AGENT_MIN_LENGTH", "10")
		t.Setenv("AGENT_SUMMARIZATION_THRESHOLD", "0")
		_, err := Load()
		assert.ErrorIs(t, err, errThresholdNotPositive)
	})

	t.Run("Negative grouping window", func(t *testing.T) {
		clearAgentEnv(t)
		t.Setenv("AGENT_MIN_LENGTH", "10")
		t.Setenv("AGENT_SUMMARIZATION_THRESHOLD", "100")
		t.Setenv("AGENT_GROUPING_WINDOW_MS", "-1")
		_, err := Load()
		assert.ErrorIs(t, err, errGroupingNegative)
	})
}

func clearAgentEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"AGENT_CONFIG_FILE",
		"AGENT_MIN_LENGTH",
		"AGENT_SUMMARIZATION_THRESHOLD",
		"AGENT_SUMMARIZER_MODE",
		"AGENT_STOP_WORDS",
		"AGENT_EXCLUDED_AUTHORS",
		"AGENT_HUGGINGFACE_URL",
		"AGENT_HUGGINGFACE_API_KEY",
		"AGENT_METRICS_PORT",
		"PROMETHEUS_PUSHGATEWAY_URL",
		"AGENT_HIGH_KEYWORDS",
		"AGENT_LOW_KEYWORDS",
		"AGENT_GROUPING_WINDOW_MS",
	}
	for _, key := range keys {
		t.Setenv(key, "")
	}
}
