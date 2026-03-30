package scrappergrpc

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	botv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/botv1"
)

type BotGrpcClient struct {
	client botv1.BotServiceClient
	logger *slog.Logger
}

func NewBotGrpcClient(addr string, logger *slog.Logger) (*BotGrpcClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}
	return &BotGrpcClient{
		client: botv1.NewBotServiceClient(conn),
		logger: logger,
	}, nil
}

func (c *BotGrpcClient) SendUpdate(update botapi.LinkUpdate) error {
	req := &botv1.SendUpdateRequest{
		Url:       update.URL,
		TgChatIds: update.TgChatIds,
	}
	if update.ID != nil {
		req.Id = *update.ID
	}
	if update.Description != nil {
		req.Description = *update.Description
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := c.client.SendUpdate(ctx, req)
	if err != nil {
		c.logger.Warn("grpc SendUpdate failed",
			slog.String("url", update.URL),
			slog.String("err", err.Error()))
		return err
	}

	c.logger.Info("grpc уведомление отправлено в бот",
		slog.String("url", update.URL),
		slog.Int("chat_count", len(update.TgChatIds)))
	return nil
}
