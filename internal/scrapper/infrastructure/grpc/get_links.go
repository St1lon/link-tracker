package grpc

import (
	"context"
	"errors"
	"log/slog"

	getlinks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/get"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	errors2 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ScrapperGrpcServer) GetLinks(ctx context.Context, req *scrapperv1.GetLinksRequest) (*scrapperv1.ListLinksResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	links, err := s.getLinksUC.Execute(ctx, &getlinks.Request{ChatID: domain.ChatID(req.ChatID)})
	if err != nil {
		s.logger.Warn("grpc GetLinks failed", slog.Int64("chat_id", req.ChatID), slog.String("err", err.Error()))
		if errors.Is(err, errors2.ErrChatNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &scrapperv1.ListLinksResponse{
		Links: make([]*scrapperv1.LinkResponse, 0, len(links)),
	}
	for _, l := range links {
		resp.Links = append(resp.Links, domainToResponse(l))
	}
	resp.Size = int32(len(resp.Links))
	return resp, nil
}
