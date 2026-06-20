package botgrpc

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
)

func (c *ScrapperGrpcClient) UnregisterChat(ctx context.Context, chatID int64) error {
	ctx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()
	_, err := c.client.UnregisterChat(ctx, &scrapperv1.UnregisterChatRequest{ChatID: chatID})
	return err
}
