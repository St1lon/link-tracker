package botgrpc

import (
	"context"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
)

func (c *ScrapperGrpcClient) RemoveTags(ctx context.Context, chatID int64, rawURL string, tags []string, kind string) (*appclient.LinkResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()
	resp, err := c.client.DeleteSubscriptionTags(ctx, &scrapperv1.DeleteSubscriptionTagsRequest{
		ChatID: chatID,
		Url:    rawURL,
		Names:  tags,
		Kind:   kind,
	})
	if err != nil {
		return nil, mapDeleteTagsGrpcError(err)
	}
	out := formateOut(resp, tags, kind)
	return out, nil
}
