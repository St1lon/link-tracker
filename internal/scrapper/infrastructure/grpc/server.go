package scrappergrpc

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
	scrapperv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
)

type ScrapperGrpcServer struct {
	scrapperv1.UnimplementedScrapperServiceServer
	uc     *usecase.ScrapperUseCase
	logger *slog.Logger
}

func NewScrapperGrpcServer(uc *usecase.ScrapperUseCase, logger *slog.Logger) *ScrapperGrpcServer {
	return &ScrapperGrpcServer{uc: uc, logger: logger}
}

func (s *ScrapperGrpcServer) RegisterChat(ctx context.Context, req *scrapperv1.RegisterChatRequest) (*scrapperv1.RegisterChatResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if err := s.uc.RegisterChat(domain.ChatId(req.ChatId)); err != nil {
		s.logger.Warn("grpc RegisterChat failed", slog.Int64("chat_id", req.ChatId), slog.String("err", err.Error()))
		if errors.Is(err, pkgerror.ErrRegisterChatAlreadyExists) {
			return nil, status.Error(codes.AlreadyExists, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &scrapperv1.RegisterChatResponse{}, nil
}

func (s *ScrapperGrpcServer) UnregisterChat(ctx context.Context, req *scrapperv1.UnregisterChatRequest) (*scrapperv1.UnregisterChatResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if err := s.uc.UnregisterChat(domain.ChatId(req.ChatId)); err != nil {
		s.logger.Warn("grpc UnregisterChat failed", slog.Int64("chat_id", req.ChatId), slog.String("err", err.Error()))
		if errors.Is(err, pkgerror.ErrUnregisterChatDoesntExist) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &scrapperv1.UnregisterChatResponse{}, nil
}

func (s *ScrapperGrpcServer) AddLink(ctx context.Context, req *scrapperv1.AddLinkRequest) (*scrapperv1.LinkResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	link, err := s.uc.AddLink(domain.ChatId(req.ChatId), req.Url, req.Tags)
	if err != nil {
		s.logger.Warn("grpc AddLink failed", slog.Int64("chat_id", req.ChatId), slog.String("url", req.Url), slog.String("err", err.Error()))
		switch {
		case errors.Is(err, pkgerror.ErrChatNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		case errors.Is(err, pkgerror.ErrAddLinkAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, err.Error())
		case errors.Is(err, pkgerror.ErrInvalidURL):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return domainToResponse(link), nil
}

func (s *ScrapperGrpcServer) RemoveLink(ctx context.Context, req *scrapperv1.RemoveLinkRequest) (*scrapperv1.LinkResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	link, err := s.uc.RemoveLink(domain.ChatId(req.ChatId), req.Url)
	if err != nil {
		s.logger.Warn("grpc RemoveLink failed", slog.Int64("chat_id", req.ChatId), slog.String("url", req.Url), slog.String("err", err.Error()))
		switch {
		case errors.Is(err, pkgerror.ErrChatNotFound),
			errors.Is(err, pkgerror.ErrLinkNotFound),
			errors.Is(err, pkgerror.ErrRemoveLinkDoesntExistOnChat):
			return nil, status.Error(codes.NotFound, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return domainToResponse(link), nil
}

func (s *ScrapperGrpcServer) GetLinks(ctx context.Context, req *scrapperv1.GetLinksRequest) (*scrapperv1.ListLinksResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	links, err := s.uc.GetLinks(domain.ChatId(req.ChatId))
	if err != nil {
		s.logger.Warn("grpc GetLinks failed", slog.Int64("chat_id", req.ChatId), slog.String("err", err.Error()))
		if errors.Is(err, pkgerror.ErrChatNotFound) {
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

func domainToResponse(l *domain.TrackedLink) *scrapperv1.LinkResponse {
	return &scrapperv1.LinkResponse{
		Id:      l.ID,
		Url:     string(l.URL),
		Tags:    l.Tags,
		Filters: l.Filters,
	}
}
