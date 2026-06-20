package botgrpc

import (
	"context"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
)

func (c *ScrapperGrpcClient) AddTags(ctx context.Context, chatID int64, rawURL string, tags []string, kind string) (*appclient.LinkResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()
	resp, err := c.client.AddSubscriptionTags(ctx, &scrapperv1.AddSubscriptionTagsRequest{
		ChatID: chatID,
		Url:    rawURL,
		Names:  tags,
		Kind:   kind,
	})
	if err != nil {
		return nil, mapGrpcError(err)
	}
	out := formateOut(resp, tags, kind)
	return out, nil
}
