package botgrpc

import (
	"strings"
	"time"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const defaultRequestTimeout = 5 * time.Second

func formateOut(resp *scrapperv1.LinkResponse, tags []string, kind string) *appclient.LinkResponse {
	out := &appclient.LinkResponse{URL: resp.Url, Tags: resp.Tags, Filters: resp.Filters}
	if len(out.Tags) == 0 && len(out.Filters) == 0 && len(tags) > 0 {
		if strings.EqualFold(strings.TrimSpace(kind), "filter") {
			out.Filters = tags
		} else {
			out.Tags = tags
		}
	}
	return out
}

func mapGrpcError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}
	msg := st.Message()
	switch st.Code() {
	case codes.NotFound:
		if msg == pkgerror.ErrChatNotFound.Error() {
			return pkgerror.ErrChatNotFound
		}
		if msg == pkgerror.ErrSubscriptionNotFound.Error() {
			return pkgerror.ErrSubscriptionNotFound
		}
		return err
	case codes.AlreadyExists:
		return pkgerror.ErrSubscriptionTagAlreadyExists
	case codes.InvalidArgument:
		if msg == pkgerror.ErrSubscriptionTagInvalidKind.Error() {
			return pkgerror.ErrSubscriptionTagInvalidKind
		}
		return pkgerror.ErrInvalidURL
	case codes.OK,
		codes.Canceled,
		codes.Unknown,
		codes.DeadlineExceeded,
		codes.PermissionDenied,
		codes.ResourceExhausted,
		codes.FailedPrecondition,
		codes.Aborted,
		codes.OutOfRange,
		codes.Unimplemented,
		codes.Internal,
		codes.Unavailable,
		codes.DataLoss,
		codes.Unauthenticated:
		return err
	}
	return err
}

func mapDeleteTagsGrpcError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}
	msg := st.Message()
	switch st.Code() {
	case codes.NotFound:
		if msg == pkgerror.ErrChatNotFound.Error() {
			return pkgerror.ErrChatNotFound
		}
		if msg == pkgerror.ErrSubscriptionTagNotFound.Error() {
			return pkgerror.ErrSubscriptionTagNotFound
		}
		if msg == pkgerror.ErrSubscriptionNotFound.Error() {
			return pkgerror.ErrSubscriptionNotFound
		}
		return err
	case codes.InvalidArgument:
		if msg == pkgerror.ErrSubscriptionTagInvalidKind.Error() {
			return pkgerror.ErrSubscriptionTagInvalidKind
		}
		return pkgerror.ErrInvalidURL
	case codes.OK,
		codes.Canceled,
		codes.Unknown,
		codes.DeadlineExceeded,
		codes.AlreadyExists,
		codes.PermissionDenied,
		codes.ResourceExhausted,
		codes.FailedPrecondition,
		codes.Aborted,
		codes.OutOfRange,
		codes.Unimplemented,
		codes.Internal,
		codes.Unavailable,
		codes.DataLoss,
		codes.Unauthenticated:
		return err
	}
	return err
}
