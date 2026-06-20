package stackoverflow

import (
	"context"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
)

func makeStackOverflowRequest(ctx context.Context, u string) (*http.Request, error) {
	return sharedhttp.NewGetRequest(ctx, u, "application/json", nil)
}
