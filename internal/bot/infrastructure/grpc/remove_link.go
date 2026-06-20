package botgrpc

import (
	"context"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *ScrapperGrpcClient) RemoveLink(ctx context.Context, chatID int64, rawURL string) (*appclient.LinkResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()
	resp, err := c.client.RemoveLink(ctx, &scrapperv1.RemoveLinkRequest{ChatID: chatID, Url: rawURL})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			return nil, pkgerror.ErrRemoveLinkDoesntExistOnChat
		}
		return nil, err
	}
	return &appclient.LinkResponse{URL: resp.Url, Tags: resp.Tags, Filters: resp.Filters}, nil
}
