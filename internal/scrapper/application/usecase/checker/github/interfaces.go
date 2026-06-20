package github

import (
	"context"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
)

type Fetcher interface {
	FetchIssues(ctx context.Context, owner, repo string, filters []string, since string) ([]issue, error)
	FetchPullRequestsByIssues(ctx context.Context, owner, repo string, filters []string, since string) ([]pullRequest, error)
	FetchUpdatedAt(ctx context.Context, owner, repo string) (time.Time, error)
}

type HTTPDoer = sharedhttp.Doer
