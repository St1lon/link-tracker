package agent

import (
	"context"
	"net/url"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
	agentcfg "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/observability"
)

const (
	appNameAgent        = "ai-agent"
	appTypeAgent        = "agent"
	pushGatewayInterval = 15 * time.Second
	huggingFaceMode     = "huggingface"
)

func provideMetrics(_ *agentcfg.AgentConfig) *observability.Metrics {
	return observability.NewMetrics(appNameAgent, appTypeAgent)
}

type measuredSummarizer struct {
	next      domain.Summarizer
	metrics   *observability.Metrics
	scopeType string
}

func newMeasuredSummarizer(next domain.Summarizer, metrics *observability.Metrics, scopeType string) domain.Summarizer {
	return &measuredSummarizer{
		next:      next,
		metrics:   metrics,
		scopeType: scopeType,
	}
}

func (s *measuredSummarizer) Summarize(ctx context.Context, text string) (string, error) {
	start := time.Now()
	result, err := s.next.Summarize(ctx, text)
	s.metrics.ObserveRequestDuration(observability.ScopeLLMAgent, s.scopeType, start)
	return result, err
}

func summarizerScopeType(cfg *agentcfg.AgentConfig) string {
	if cfg.SummarizerMode != huggingFaceMode {
		return cfg.SummarizerMode
	}
	parsed, err := url.Parse(cfg.HuggingFaceURL)
	if err != nil {
		return huggingFaceMode
	}
	path := strings.Trim(parsed.Path, "/")
	if path == "" {
		return huggingFaceMode
	}
	return huggingFaceMode + ":" + path
}
