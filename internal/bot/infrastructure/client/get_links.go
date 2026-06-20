package client

import (
	"context"
	"net/http"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
)

func (c *ScrapperClient) GetLinks(ctx context.Context, chatID int64) ([]appclient.LinkResponse, error) {
	var result listLinksResponse
	if err := c.doRequest(ctx, http.MethodGet, c.baseURL+"/links", nil, &result, chatID); err != nil {
		return nil, err
	}
	return result.Links, nil
}
