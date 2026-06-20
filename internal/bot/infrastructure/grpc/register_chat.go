package botgrpc

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
)

func (c *ScrapperGrpcClient) RegisterChat(ctx context.Context, chatID int64) error {
	ctx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()
	_, err := c.client.RegisterChat(ctx, &scrapperv1.RegisterChatRequest{ChatID: chatID})
	return err
}
