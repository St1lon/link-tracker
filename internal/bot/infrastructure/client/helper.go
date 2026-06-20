package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func (c *ScrapperClient) doRequest(ctx context.Context, method, url string, body any, result any, chatID int64) error {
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

	req, err := http.NewRequestWithContext(ctx, method, url, buf)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Source", "bot")
	if chatID != 0 {
		req.Header.Set("Tg-Chat-Id", strconv.FormatInt(chatID, 10))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("scrapper request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr botapi.APIErrorResponse
		if decodeErr := json.NewDecoder(resp.Body).Decode(&apiErr); decodeErr != nil {
			c.logger.Warn("failed to decode scrapper error response",
				slog.String("error", decodeErr.Error()),
				slog.String("url", url),
				slog.Int("status", resp.StatusCode),
			)
			return pkgerror.NewHTTPError("scrapper", resp.Status, resp.StatusCode)
		}
		c.logger.Warn("scrapper error",
			slog.String("method", method),
			slog.String("url", url),
			slog.Int("status", resp.StatusCode),
			slog.String("code", apiErr.Code),
			slog.String("description", apiErr.Description))
		return pkgerror.NewHTTPError("scrapper", apiErr.Description, resp.StatusCode)
	}

	if result != nil && resp.ContentLength != 0 {
		if decodeErr := json.NewDecoder(resp.Body).Decode(result); decodeErr != nil {
			return fmt.Errorf("decode response: %w", decodeErr)
		}
	}
	return nil
}
