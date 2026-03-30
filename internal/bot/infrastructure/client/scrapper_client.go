package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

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
		httpClient: &http.Client{Timeout: 10 * time.Second},
		logger:     logger,
	}
}

func (c *ScrapperClient) RegisterChat(chatID int64) error {
	url := fmt.Sprintf("%s/tg-chat/%s", c.baseURL, strconv.FormatInt(chatID, 10))
	return c.doRequest(http.MethodPost, url, nil, nil, chatID)
}
func (c *ScrapperClient) UnregisterChat(chatID int64) error {
	url := fmt.Sprintf("%s/tg-chat/%s", c.baseURL, strconv.FormatInt(chatID, 10))
	return c.doRequest(http.MethodDelete, url, nil, nil, chatID)
}

func (c *ScrapperClient) AddLink(chatID int64, rawURL string, tags []string) (*appclient.LinkResponse, error) {
	body := scrapperapi.AddLinkRequest{URL: rawURL, Tags: tags}
	var result appclient.LinkResponse
	if err := c.doRequest(http.MethodPost, c.baseURL+"/links", body, &result, chatID); err != nil {
		var httpErr *pkgerror.OpHttpError
		if errors.As(err, &httpErr) {
			switch httpErr.GetCode() {
			case http.StatusBadRequest:
				return nil, pkgerror.ErrInvalidURL
			case http.StatusConflict:
				return nil, pkgerror.ErrAddLinkAlreadyExists
			}
		}
		return nil, err
	}
	return &result, nil
}

func (c *ScrapperClient) RemoveLink(chatID int64, rawURL string) (*appclient.LinkResponse, error) {
	body := scrapperapi.RemoveLinkRequest{URL: rawURL}
	var result appclient.LinkResponse
	if err := c.doRequest(http.MethodDelete, c.baseURL+"/links", body, &result, chatID); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *ScrapperClient) GetLinks(chatID int64) ([]appclient.LinkResponse, error) {
	var result listLinksResponse
	if err := c.doRequest(http.MethodGet, c.baseURL+"/links", nil, &result, chatID); err != nil {
		return nil, err
	}
	return result.Links, nil
}

func (c *ScrapperClient) doRequest(method, url string, body any, result any, chatID int64) error {
	var buf *bytes.Buffer
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		buf = bytes.NewBuffer(data)
	} else {
		buf = bytes.NewBuffer(nil)
	}

	req, err := http.NewRequest(method, url, buf)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if chatID != 0 {
		req.Header.Set("Tg-Chat-Id", strconv.FormatInt(chatID, 10))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("scrapper request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr botapi.ApiErrorResponse
		_ = json.NewDecoder(resp.Body).Decode(&apiErr)
		c.logger.Warn("scrapper error",
			slog.String("method", method),
			slog.String("url", url),
			slog.Int("status", resp.StatusCode),
			slog.String("code", apiErr.Code),
			slog.String("description", apiErr.Description))
		return pkgerror.NewHttpError("scrapper", apiErr.Description, resp.StatusCode)
	}

	if result != nil && resp.ContentLength != 0 {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}
