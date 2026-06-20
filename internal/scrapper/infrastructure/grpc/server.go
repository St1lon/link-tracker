package grpc

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	registerchat "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/register"
	unregisterchat "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/unregister"
	addlink "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/add"
	getlinks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/get"
	removelink "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/remove"
	createsubtag "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/create"
	deletesubtag "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/delete"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	scrapperv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
)

type ScrapperGrpcServer struct {
	scrapperv1.UnimplementedScrapperServiceServer
	registerChatUC   *registerchat.Usecase
	unregisterChatUC *unregisterchat.Usecase
	addLinkUC        *addlink.Usecase
	removeLinkUC     *removelink.Usecase
	getLinksUC       *getlinks.Usecase
	createSubTagUC   *createsubtag.Usecase
	deleteSubTagUC   *deletesubtag.Usecase
	logger           *slog.Logger
}

func NewScrapperGrpcServer(
	registerChatUC *registerchat.Usecase,
	unregisterChatUC *unregisterchat.Usecase,
	addLinkUC *addlink.Usecase,
	removeLinkUC *removelink.Usecase,
	getLinksUC *getlinks.Usecase,
	createSubTagUC *createsubtag.Usecase,
	deleteSubTagUC *deletesubtag.Usecase,
	logger *slog.Logger,
) *ScrapperGrpcServer {
	return &ScrapperGrpcServer{
		registerChatUC:   registerChatUC,
		unregisterChatUC: unregisterChatUC,
		addLinkUC:        addLinkUC,
		removeLinkUC:     removeLinkUC,
		getLinksUC:       getLinksUC,
		createSubTagUC:   createSubTagUC,
		deleteSubTagUC:   deleteSubTagUC,
		logger:           logger,
	}
}

func (s *ScrapperGrpcServer) DeleteSubscriptionTags(ctx context.Context, req *scrapperv1.DeleteSubscriptionTagsRequest) (*scrapperv1.LinkResponse, error) {
	exec := func(c context.Context, name string) error {
		reqDto := &deletesubtag.Request{
			ChatID: domain.ChatID(req.ChatID),
			RawURL: req.Url,
			Name:   name,
			Kind:   req.Kind,
		}
		return s.deleteSubTagUC.Execute(c, reqDto)
	}
	res, err := s.processSubTags(ctx, req.ChatID, req.Url, req.Kind, req.Names, exec)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func domainToResponse(l *domain.TrackedLink) *scrapperv1.LinkResponse {
	return &scrapperv1.LinkResponse{
		Id:      l.ID,
		Url:     string(l.URL),
		Tags:    l.Tags,
		Filters: l.Filters,
	}
}

func (s *ScrapperGrpcServer) handleSubTagGRPCError(err error) error {
	switch {
	case errors.Is(err, pkgerror.ErrChatNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, pkgerror.ErrSubscriptionNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, pkgerror.ErrSubscriptionTagAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, pkgerror.ErrSubscriptionTagNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, pkgerror.ErrSubscriptionTagInvalidKind):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.InvalidArgument, err.Error())
	}
}

type subTagExecutor func(ctx context.Context, name string) error

func (s *ScrapperGrpcServer) processSubTags(ctx context.Context, chatID int64, url string, kind string, names []string, exec subTagExecutor) (*scrapperv1.LinkResponse, error) {
	if ctx.Err() != nil {
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	for _, rawName := range names {
		name := strings.TrimSpace(rawName)
		if name == "" {
			continue
		}
		if err := exec(ctx, name); err != nil {
			s.logger.Warn("grpc sub tags execution failed",
				slog.Int64("chat_id", chatID),
				slog.String("url", url),
				slog.String("kind", kind),
				slog.String("err", err.Error()),
			)
			return nil, s.handleSubTagGRPCError(err)
		}
	}
	clean := make([]string, 0, len(names))
	for _, raw := range names {
		if t := strings.TrimSpace(raw); t != "" {
			clean = append(clean, t)
		}
	}
	out := &scrapperv1.LinkResponse{Url: url}
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "filter":
		out.Filters = clean
	default:
		out.Tags = clean
	}
	return out, nil
}
