// Package botgrpc содержит gRPC-сервер Bot — реализует BotServiceServer.
package botgrpc

import (
	"context"
	"fmt"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	botv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/botv1"
)

// BotGrpcServer реализует botv1.BotServiceServer и пересылает уведомления
// пользователям через domain.MessageSender.
type BotGrpcServer struct {
	botv1.UnimplementedBotServiceServer
	sender domain.MessageSender
	logger *slog.Logger
}

func NewBotGrpcServer(sender domain.MessageSender, logger *slog.Logger) *BotGrpcServer {
	return &BotGrpcServer{sender: sender, logger: logger}
}

// SendUpdate получает gRPC-уведомление от Scrapper и отправляет сообщение в Telegram.
func (s *BotGrpcServer) SendUpdate(_ context.Context, req *botv1.SendUpdateRequest) (*botv1.SendUpdateResponse, error) {
	message := fmt.Sprintf("Обновление по ссылке: %s", req.Url)
	if req.Description != "" {
		message += "\n" + req.Description
	}

	for _, chatID := range req.TgChatIds {
		if err := s.sender.Send(chatID, message); err != nil {
			s.logger.Warn("не удалось отправить grpc-уведомление",
				slog.Int64("chat_id", chatID),
				slog.String("err", err.Error()))
		}
	}

	s.logger.Info("grpc уведомление обработано",
		slog.String("url", req.Url),
		slog.Int("chat_count", len(req.TgChatIds)))

	return &botv1.SendUpdateResponse{}, nil
}
