package client

import (
	"context"
	"net/http"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

func (c *ScrapperClient) RemoveLink(ctx context.Context, chatID int64, rawURL string) (*appclient.LinkResponse, error) {
	body := scrapperapi.RemoveLinkRequest{URL: rawURL}
	var result appclient.LinkResponse
	if err := c.doRequest(ctx, http.MethodDelete, c.baseURL+"/links", body, &result, chatID); err != nil {
		return nil, err
	}
	return &result, nil
}
