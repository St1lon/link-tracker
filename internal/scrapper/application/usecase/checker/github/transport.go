package github

import (
	"context"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
)

func makeGitHubRequest(ctx context.Context, u, token string) (*http.Request, error) {
	headers := map[string]string{}
	if token != "" {
		headers["Authorization"] = "Bearer " + token
	}
	return sharedhttp.NewGetRequest(ctx, u, "application/vnd.github+json", headers)
}
