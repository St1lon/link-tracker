package grpc

import (
	"context"
	"errors"
	"log/slog"

	unregisterchat "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/unregister"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	errors2 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ScrapperGrpcServer) UnregisterChat(ctx context.Context, req *scrapperv1.UnregisterChatRequest) (*scrapperv1.UnregisterChatResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if err := s.unregisterChatUC.Execute(ctx, &unregisterchat.Request{ChatID: domain.ChatID(req.ChatID)}); err != nil {
		s.logger.Warn("grpc UnregisterChat failed", slog.Int64("chat_id", req.ChatID), slog.String("err", err.Error()))
		if errors.Is(err, errors2.ErrUnregisterChatDoesntExist) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &scrapperv1.UnregisterChatResponse{}, nil
}
