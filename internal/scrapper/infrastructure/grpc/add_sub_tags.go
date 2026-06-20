package grpc

import (
	"context"

	createsubtag "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/subscriptiontag/create"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
)

func (s *ScrapperGrpcServer) AddSubscriptionTags(ctx context.Context, req *scrapperv1.AddSubscriptionTagsRequest) (*scrapperv1.LinkResponse, error) {
	// Add subscription tags for a chat
	res, err := s.processSubTags(ctx, req.ChatID, req.Url, req.Kind, req.Names, func(c context.Context, name string) error {
		chat := domain.ChatID(req.ChatID)
		createReq := &createsubtag.Request{
			ChatID: chat,
			RawURL: req.Url,
			Name:   name,
			Kind:   req.Kind,
		}
		e := s.createSubTagUC.Execute(c, createReq)
		if e != nil {
			return e
		}
		return nil
	})
	return res, err
}
