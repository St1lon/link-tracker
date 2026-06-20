package botgrpc

import (
	"context"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *ScrapperGrpcClient) AddLink(ctx context.Context, chatID int64, rawURL string, tags []string) (*appclient.LinkResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultRequestTimeout)
	defer cancel()
	resp, err := c.client.AddLink(ctx, &scrapperv1.AddLinkRequest{
		ChatID: chatID,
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
			case codes.OK, codes.Canceled, codes.Unknown, codes.DeadlineExceeded,
				codes.NotFound, codes.PermissionDenied, codes.ResourceExhausted,
				codes.FailedPrecondition, codes.Aborted, codes.OutOfRange,
				codes.Unimplemented, codes.Internal, codes.Unavailable,
				codes.DataLoss, codes.Unauthenticated:
				// no-op / default error handling
			}
		}
		return nil, err
	}
	return &appclient.LinkResponse{URL: resp.Url, Tags: resp.Tags, Filters: resp.Filters}, nil
}
