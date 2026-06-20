package client

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

func (c *ScrapperClient) UnregisterChat(ctx context.Context, chatID int64) error {
	url := fmt.Sprintf("%s/tg-chat/%s", c.baseURL, strconv.FormatInt(chatID, 10))
	return c.doRequest(ctx, http.MethodDelete, url, nil, nil, chatID)
}
