package client

import (
	"log/slog"
	"net/http"
	"time"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
)

const defaultHTTPClientTimeout = 10 * time.Second

type listLinksResponse struct {
	Links []appclient.LinkResponse `json:"links"`
}

type ScrapperClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *slog.Logger
}

func NewScrapperClient(baseURL string, logger *slog.Logger) *ScrapperClient {
	return &ScrapperClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: defaultHTTPClientTimeout},
		logger:     logger,
	}
}
