package client

import (
	"context"
	"errors"
	"net/http"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

func (c *ScrapperClient) AddTags(ctx context.Context, chatID int64, rawURL string, tags []string, kind string) (*appclient.LinkResponse, error) {
	for _, tag := range tags {
		body := scrapperapi.CreateSubscriptionTagRequest{
			URL:  rawURL,
			Name: tag,
			Kind: kind,
		}
		if err := c.doRequest(ctx, http.MethodPost, c.baseURL+"/subscription-tags", body, nil, chatID); err != nil {
			var httpErr *pkgerror.OpHTTPError
			if errors.As(err, &httpErr) {
				switch httpErr.GetCode() {
				case http.StatusNotFound:
					return nil, pkgerror.ErrSubscriptionNotFound
				case http.StatusConflict:
					return nil, pkgerror.ErrSubscriptionTagAlreadyExists
				case http.StatusBadRequest:
					return nil, pkgerror.ErrInvalidURL
				}
			}
			return nil, err
		}
	}
	resp := &appclient.LinkResponse{URL: rawURL}
	if kind == "filter" {
		resp.Filters = tags
	} else {
		resp.Tags = tags
	}
	return resp, nil
}
