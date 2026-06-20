package grpc

import (
	"context"
	"errors"
	"log/slog"

	removelink "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/remove"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	errors2 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ScrapperGrpcServer) RemoveLink(ctx context.Context, req *scrapperv1.RemoveLinkRequest) (*scrapperv1.LinkResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	link, err := s.removeLinkUC.Execute(ctx, &removelink.Request{ChatID: domain.ChatID(req.ChatID), RawURL: req.Url})
	if err != nil {
		s.logger.Warn("grpc RemoveLink failed", slog.Int64("chat_id", req.ChatID), slog.String("url", req.Url), slog.String("err", err.Error()))
		switch {
		case errors.Is(err, errors2.ErrChatNotFound),
			errors.Is(err, errors2.ErrLinkNotFound),
			errors.Is(err, errors2.ErrRemoveLinkDoesntExistOnChat):
			return nil, status.Error(codes.NotFound, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return domainToResponse(link), nil
}
