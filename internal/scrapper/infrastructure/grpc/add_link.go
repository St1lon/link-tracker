package grpc

import (
	"context"
	"errors"
	"log/slog"

	addlink "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/add"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	errors2 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ScrapperGrpcServer) AddLink(ctx context.Context, req *scrapperv1.AddLinkRequest) (*scrapperv1.LinkResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	link, err := s.addLinkUC.Execute(ctx, &addlink.Request{ChatID: domain.ChatID(req.ChatID), RawURL: req.Url, Labels: req.Tags})
	if err != nil {
		s.logger.Warn("grpc AddLink failed", slog.Int64("chat_id", req.ChatID), slog.String("url", req.Url), slog.String("err", err.Error()))
		switch {
		case errors.Is(err, errors2.ErrChatNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		case errors.Is(err, errors2.ErrAddLinkAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, err.Error())
		case errors.Is(err, errors2.ErrInvalidURL):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return domainToResponse(link), nil
}
