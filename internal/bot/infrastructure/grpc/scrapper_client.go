package botgrpc

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
	scrapperv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
)

type ScrapperGrpcClient struct {
	client scrapperv1.ScrapperServiceClient
}

func NewScrapperGrpcClient(addr string) (*ScrapperGrpcClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}
	return &ScrapperGrpcClient{client: scrapperv1.NewScrapperServiceClient(conn)}, nil
}

func (c *ScrapperGrpcClient) RegisterChat(chatID int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := c.client.RegisterChat(ctx, &scrapperv1.RegisterChatRequest{ChatId: chatID})
	return err
}

func (c *ScrapperGrpcClient) UnregisterChat(chatID int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := c.client.UnregisterChat(ctx, &scrapperv1.UnregisterChatRequest{ChatId: chatID})
	return err
}

func (c *ScrapperGrpcClient) AddLink(chatID int64, rawURL string, tags []string) (*appclient.LinkResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp, err := c.client.AddLink(ctx, &scrapperv1.AddLinkRequest{
		ChatId: chatID,
		Url:    rawURL,
		Tags:   tags,
	})
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				return nil, pkgerror.ErrInvalidURL
			case codes.AlreadyExists:
				return nil, pkgerror.ErrAddLinkAlreadyExists
			}
		}
		return nil, err
	}
	return &appclient.LinkResponse{URL: resp.Url, Tags: resp.Tags, Filters: resp.Filters}, nil
}

func (c *ScrapperGrpcClient) RemoveLink(chatID int64, rawURL string) (*appclient.LinkResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp, err := c.client.RemoveLink(ctx, &scrapperv1.RemoveLinkRequest{ChatId: chatID, Url: rawURL})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			return nil, pkgerror.ErrRemoveLinkDoesntExistOnChat
		}
		return nil, err
	}
	return &appclient.LinkResponse{URL: resp.Url, Tags: resp.Tags, Filters: resp.Filters}, nil
}

func (c *ScrapperGrpcClient) GetLinks(chatID int64) ([]appclient.LinkResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp, err := c.client.GetLinks(ctx, &scrapperv1.GetLinksRequest{ChatId: chatID})
	if err != nil {
		return nil, err
	}
	result := make([]appclient.LinkResponse, len(resp.Links))
	for i, link := range resp.Links {
		result[i] = appclient.LinkResponse{URL: link.Url, Tags: link.Tags, Filters: link.Filters}
	}
	return result, nil
}

var _ appclient.ScrapperService = (*ScrapperGrpcClient)(nil)
