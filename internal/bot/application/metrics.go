package application

import (
	"context"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/observability"
)

const (
	appNameBot          = "bot"
	appTypeBot          = "bot"
	pushGatewayInterval = 15 * time.Second
)

func ProvideMetrics(_ *infrastructure.BotConfig) *observability.Metrics {
	return observability.NewMetrics(appNameBot, appTypeBot)
}

func setupBotMetrics(p BotParams) {
	p.Metrics.StartMetricsServer(p.Lifecycle, p.Logger, p.Config.MetricsPort)
	p.Metrics.StartPushGateway(p.Lifecycle, p.Logger, p.Config.PushgatewayURL, pushGatewayInterval)
}

type measuredScrapperService struct {
	next    port.ScrapperService
	metrics *observability.Metrics
}

func newMeasuredScrapperService(next port.ScrapperService, metrics *observability.Metrics) port.ScrapperService {
	return &measuredScrapperService{next: next, metrics: metrics}
}

func (s *measuredScrapperService) RegisterChat(ctx context.Context, chatID int64) error {
	start := time.Now()
	err := s.next.RegisterChat(ctx, chatID)
	s.metrics.ObserveCommandDuration(observability.ScopeScrapperSync, "RegisterChat", start)
	return err
}

func (s *measuredScrapperService) UnregisterChat(ctx context.Context, chatID int64) error {
	start := time.Now()
	err := s.next.UnregisterChat(ctx, chatID)
	s.metrics.ObserveCommandDuration(observability.ScopeScrapperSync, "UnregisterChat", start)
	return err
}

func (s *measuredScrapperService) AddLink(ctx context.Context, chatID int64, rawURL string, tags []string) (*port.LinkResponse, error) {
	start := time.Now()
	result, err := s.next.AddLink(ctx, chatID, rawURL, tags)
	s.metrics.ObserveCommandDuration(observability.ScopeScrapperSync, "AddLink", start)
	return result, err
}

func (s *measuredScrapperService) RemoveLink(ctx context.Context, chatID int64, rawURL string) (*port.LinkResponse, error) {
	start := time.Now()
	result, err := s.next.RemoveLink(ctx, chatID, rawURL)
	s.metrics.ObserveCommandDuration(observability.ScopeScrapperSync, "RemoveLink", start)
	return result, err
}

func (s *measuredScrapperService) GetLinks(ctx context.Context, chatID int64) ([]port.LinkResponse, error) {
	start := time.Now()
	result, err := s.next.GetLinks(ctx, chatID)
	s.metrics.ObserveCommandDuration(observability.ScopeScrapperSync, "GetLinks", start)
	return result, err
}

func (s *measuredScrapperService) AddTags(ctx context.Context, chatID int64, rawURL string, tags []string, kind string) (*port.LinkResponse, error) {
	start := time.Now()
	result, err := s.next.AddTags(ctx, chatID, rawURL, tags, kind)
	s.metrics.ObserveCommandDuration(observability.ScopeScrapperSync, "AddTags", start)
	return result, err
}

func (s *measuredScrapperService) RemoveTags(ctx context.Context, chatID int64, rawURL string, tags []string, kind string) (*port.LinkResponse, error) {
	start := time.Now()
	result, err := s.next.RemoveTags(ctx, chatID, rawURL, tags, kind)
	s.metrics.ObserveCommandDuration(observability.ScopeScrapperSync, "RemoveTags", start)
	return result, err
}
