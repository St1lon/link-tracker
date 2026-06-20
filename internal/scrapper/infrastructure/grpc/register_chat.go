package grpc

import (
	"context"
	"errors"
	"log/slog"

	registerchat "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/register"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	errors2 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ScrapperGrpcServer) RegisterChat(ctx context.Context, req *scrapperv1.RegisterChatRequest) (*scrapperv1.RegisterChatResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if err := s.registerChatUC.Execute(ctx, &registerchat.Request{ChatID: domain.ChatID(req.ChatID)}); err != nil {
		s.logger.Warn("grpc RegisterChat failed", slog.Int64("chat_id", req.ChatID), slog.String("err", err.Error()))
		if errors.Is(err, errors2.ErrRegisterChatAlreadyExists) {
			return nil, status.Error(codes.AlreadyExists, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &scrapperv1.RegisterChatResponse{}, nil
}
