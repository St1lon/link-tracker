// Package botgrpc содержит gRPC-сервер Bot — реализует BotServiceServer.
package botgrpc

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	botv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/botv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type NotificationUseCase interface {
	NotifyUpdate(ctx context.Context, update botapi.LinkUpdate) (*usecase.NotifyUpdateResult, error)
	NotifyFailures(ctx context.Context, report botapi.CheckFailuresReport) error
}

// Server реализует botv1.BotServiceServer и пересылает уведомления.
type Server struct {
	botv1.UnimplementedBotServiceServer
	notifier NotificationUseCase
	logger   *slog.Logger
}

func NewBotGrpcServer(notifier NotificationUseCase, logger *slog.Logger) *Server {
	return &Server{notifier: notifier, logger: logger}
}

// SendUpdate получает gRPC-уведомление от Scrapper и отправляет сообщение в Telegram.
func (s *Server) SendUpdate(ctx context.Context, req *botv1.SendUpdateRequest) (*botv1.SendUpdateResponse, error) {
	update := botapi.LinkUpdate{
		URL:         req.Url,
		Description: &req.Description,
		TgChatIDs:   req.TgChatIDs,
	}

	_, err := s.notifier.NotifyUpdate(ctx, update)
	if err != nil {
		s.logger.Warn("failed to process gRPC notification", slog.String("err", err.Error()))
		// We don't return error here to match original behavior of ignoring partial failures
		// but if we want to be strict, we could.
	}

	s.logger.Info("gRPC notification processed",
		slog.String("url", req.Url),
		slog.Int("chat_count", len(req.TgChatIDs)))

	return &botv1.SendUpdateResponse{}, nil
}

func (s *Server) SendCheckFailures(ctx context.Context, req *botv1.SendCheckFailuresRequest) (*botv1.SendCheckFailuresResponse, error) {
	if req.GetTgChatID() == 0 || len(req.GetFailures()) == 0 {
		return &botv1.SendCheckFailuresResponse{}, nil
	}

	report := botapi.CheckFailuresReport{
		TgChatID: req.GetTgChatID(),
		Failures: make([]botapi.LinkCheckFailure, 0, len(req.Failures)),
	}
	for _, f := range req.Failures {
		report.Failures = append(report.Failures, botapi.LinkCheckFailure{
			URL:    f.GetUrl(),
			Reason: f.GetReason(),
		})
	}

	if err := s.notifier.NotifyFailures(ctx, report); err != nil {
		s.logger.Warn("failed to send gRPC check failure report",
			slog.Int64("chat_id", req.GetTgChatID()),
			slog.String("err", err.Error()))
		return nil, status.Errorf(codes.Internal, "send failure report: %v", err)
	}

	s.logger.Info("gRPC check failure report processed",
		slog.Int64("chat_id", req.GetTgChatID()),
		slog.Int("failures", len(report.Failures)))

	return &botv1.SendCheckFailuresResponse{}, nil
}
