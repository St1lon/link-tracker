package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	botapi "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

type LinkUpdate = botapi.LinkUpdate

type ApiErrorResponse = botapi.ApiErrorResponse

type BotClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *slog.Logger
}

func NewBotClient(baseURL string, logger *slog.Logger) *BotClient {
	return &BotClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}
}

func (c *BotClient) SendUpdate(update LinkUpdate) error {
	jsonData, err := json.Marshal(update)
	if err != nil {
		return fmt.Errorf("failed to marshal update: %w", err)
	}

	req, err := http.NewRequest(
		http.MethodPost,
		c.baseURL+"/updates",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request to bot: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp ApiErrorResponse
		if decodeErr := json.NewDecoder(resp.Body).Decode(&errResp); decodeErr != nil {
			return fmt.Errorf("bot returned status %d", resp.StatusCode)
		}
		return fmt.Errorf("bot error [%s]: %s", errResp.Code, errResp.Description)
	}

	c.logger.Info("уведомление отправлено в бот",
		slog.String("url", update.URL),
		slog.Int("chat_count", len(update.TgChatIds)),
	)

	return nil
}
