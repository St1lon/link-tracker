package grpc

import (
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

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
