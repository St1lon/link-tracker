package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

const (
	defaultMinLength              = 20
	defaultSummarizationThreshold = 500
	defaultGroupingWindowMS       = 30000
)

var (
	errMinLengthNegative    = errors.New("AGENT_MIN_LENGTH must be non-negative")
	errThresholdNotPositive = errors.New("AGENT_SUMMARIZATION_THRESHOLD must be positive")
	errGroupingNegative     = errors.New("AGENT_GROUPING_WINDOW_MS must be non-negative")
)

var (
	defaultHighKeywords = []string{"critical", "urgent", "breaking", "security"}
	defaultLowKeywords  = []string{"minor", "typo", "chore", "docs"}
)

type AgentConfig struct {
	Filter         domain.FilterConfig
	Summarization  domain.SummarizationConfig
	Prioritization domain.PrioritizationConfig
	Grouping       domain.GroupingConfig
	SummarizerMode string
	HuggingFaceURL string
	HuggingFaceKey string
	MetricsPort    string
	PushgatewayURL string
}

type yamlConfig struct {
	AiAgent struct {
		Filtering struct {
			StopWords       []string `yaml:"stop-words"`
			ExcludedAuthors []string `yaml:"excluded-authors"`
			MinLength       *int     `yaml:"min-length"`
		} `yaml:"filtering"`
		Summarization struct {
			Threshold *int `yaml:"threshold"`
		} `yaml:"summarization"`
		Prioritization struct {
			HighKeywords []string `yaml:"high-keywords"`
			LowKeywords  []string `yaml:"low-keywords"`
		} `yaml:"prioritization"`
		Grouping struct {
			WindowMS *int `yaml:"window-ms"`
		} `yaml:"grouping"`
	} `yaml:"ai-agent"`
}

type yamlOverrides struct {
	stopWords        []string
	excludedAuthors  []string
	minLength        *int
	threshold        *int
	highKeywords     []string
	lowKeywords      []string
	groupingWindowMS *int
}

var errConfigFileNotFound = errors.New("config file not found")

func tryLoadYaml() (*yamlConfig, error) {
	path := os.Getenv("AGENT_CONFIG_FILE")
	if path == "" {
		defaults := []string{"configs/ai-agent.yaml", "configs/ai-agent.yml", "ai-agent.yaml", "ai-agent.yml"}
		for _, p := range defaults {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
	}
	if path == "" {
		return nil, errConfigFileNotFound
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg yamlConfig
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}
	return &cfg, nil
}

func Load() (*AgentConfig, error) {
	overrides, err := loadYamlOverrides()
	if err != nil {
		return nil, err
	}

	minLength := intFromEnvYamlDefault("AGENT_MIN_LENGTH", overrides.minLength, defaultMinLength)
	if minLength < 0 {
		return nil, errMinLengthNegative
	}

	threshold := intFromEnvYamlDefault("AGENT_SUMMARIZATION_THRESHOLD", overrides.threshold, defaultSummarizationThreshold)
	if threshold <= 0 {
		return nil, errThresholdNotPositive
	}

	groupingWindowMS := intFromEnvYamlDefault("AGENT_GROUPING_WINDOW_MS", overrides.groupingWindowMS, defaultGroupingWindowMS)
	if groupingWindowMS < 0 {
		return nil, errGroupingNegative
	}

	mode := summarizerMode()
	if mode != "stub" && mode != "huggingface" {
		return nil, fmt.Errorf("AGENT_SUMMARIZER_MODE must be 'stub' or 'huggingface', got %q", mode)
	}

	stopWords := stringsFromEnvYaml("AGENT_STOP_WORDS", overrides.stopWords)
	excludedAuthors := stringsFromEnvYaml("AGENT_EXCLUDED_AUTHORS", overrides.excludedAuthors)
	highKeywords := keywords(os.Getenv("AGENT_HIGH_KEYWORDS"), overrides.highKeywords, defaultHighKeywords)
	lowKeywords := keywords(os.Getenv("AGENT_LOW_KEYWORDS"), overrides.lowKeywords, defaultLowKeywords)

	return &AgentConfig{
		Filter: domain.FilterConfig{
			StopWords:       stopWords,
			ExcludedAuthors: excludedAuthors,
			MinLength:       minLength,
		},
		Summarization: domain.SummarizationConfig{Threshold: threshold},
		Prioritization: domain.PrioritizationConfig{
			HighKeywords: highKeywords,
			LowKeywords:  lowKeywords,
		},
		Grouping:       domain.GroupingConfig{Window: time.Duration(groupingWindowMS) * time.Millisecond},
		SummarizerMode: mode,
		HuggingFaceURL: stringEnvDefault("AGENT_HUGGINGFACE_URL", "https://api-inference.huggingface.co/models/facebook/bart-large-cnn"),
		HuggingFaceKey: os.Getenv("AGENT_HUGGINGFACE_API_KEY"),
		MetricsPort:    stringEnvDefault("AGENT_METRICS_PORT", "8013"),
		PushgatewayURL: strings.TrimSpace(os.Getenv("PROMETHEUS_PUSHGATEWAY_URL")),
	}, nil
}

func loadYamlOverrides() (yamlOverrides, error) {
	ycfg, err := tryLoadYaml()
	if err != nil {
		if errors.Is(err, errConfigFileNotFound) {
			return yamlOverrides{}, nil
		}
		return yamlOverrides{}, err
	}
	if ycfg == nil {
		return yamlOverrides{}, nil
	}
	return yamlOverrides{
		stopWords:        ycfg.AiAgent.Filtering.StopWords,
		excludedAuthors:  ycfg.AiAgent.Filtering.ExcludedAuthors,
		minLength:        ycfg.AiAgent.Filtering.MinLength,
		threshold:        ycfg.AiAgent.Summarization.Threshold,
		highKeywords:     ycfg.AiAgent.Prioritization.HighKeywords,
		lowKeywords:      ycfg.AiAgent.Prioritization.LowKeywords,
		groupingWindowMS: ycfg.AiAgent.Grouping.WindowMS,
	}, nil
}

func intFromEnvYamlDefault(envKey string, yamlValue *int, fallback int) int {
	switch {
	case strings.TrimSpace(os.Getenv(envKey)) != "":
		return intEnv(envKey, fallback)
	case yamlValue != nil:
		return *yamlValue
	default:
		return fallback
	}
}

func summarizerMode() string {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("AGENT_SUMMARIZER_MODE")))
	if mode == "" {
		return "stub"
	}
	return mode
}

func stringEnvDefault(envKey, fallback string) string {
	value := strings.TrimSpace(os.Getenv(envKey))
	if value == "" {
		return fallback
	}
	return value
}

func stringsFromEnvYaml(envKey string, yamlValues []string) []string {
	if strings.TrimSpace(os.Getenv(envKey)) != "" {
		return splitAndTrim(os.Getenv(envKey))
	}
	if len(yamlValues) > 0 {
		return yamlValues
	}
	return nil
}

func intEnv(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func splitAndTrim(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func keywords(envValue string, yamlValues []string, defaults []string) []string {
	values := splitAndTrim(envValue)
	if len(values) > 0 {
		return values
	}
	if len(yamlValues) > 0 {
		return yamlValues
	}
	return append([]string(nil), defaults...)
}
