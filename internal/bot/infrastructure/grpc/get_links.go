package botgrpc

import (
	"context"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
)

func (c *ScrapperGrpcClient) GetLinks(ctx context.Context, chatID int64) ([]appclient.LinkResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()
	resp, err := c.client.GetLinks(ctx, &scrapperv1.GetLinksRequest{ChatID: chatID})
	if err != nil {
		return nil, err
	}
	result := make([]appclient.LinkResponse, len(resp.Links))
	for i, link := range resp.Links {
		result[i] = appclient.LinkResponse{URL: link.Url, Tags: link.Tags, Filters: link.Filters}
	}
	return result, nil
}
