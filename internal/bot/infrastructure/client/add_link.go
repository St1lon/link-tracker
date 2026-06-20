package client

import (
	"context"
	"errors"
	"net/http"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

func (c *ScrapperClient) AddLink(ctx context.Context, chatID int64, rawURL string, tags []string) (*appclient.LinkResponse, error) {
	body := scrapperapi.AddLinkRequest{URL: rawURL, Tags: tags}
	var result appclient.LinkResponse
	if err := c.doRequest(ctx, http.MethodPost, c.baseURL+"/links", body, &result, chatID); err != nil {
		var httpErr *pkgerror.OpHTTPError
		if errors.As(err, &httpErr) {
			switch httpErr.GetCode() {
			case http.StatusBadRequest:
				return nil, pkgerror.ErrInvalidURL
			case http.StatusConflict:
				return nil, pkgerror.ErrAddLinkAlreadyExists
			}
		}
		return nil, err
	}
	return &result, nil
}
