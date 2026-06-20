package github

import (
	"context"
	"net/http"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
)

type httpFetcher struct {
	doer    HTTPDoer
	token   string
	apiRoot string
}

func newHTTPFetcher(doer HTTPDoer, token, apiRoot string) *httpFetcher {
	if doer == nil {
		doer = &http.Client{Timeout: defaultHTTPClientTimeout}
	}
	return &httpFetcher{doer: doer, token: token, apiRoot: apiRoot}
}

func (f *httpFetcher) FetchIssues(ctx context.Context, owner, repo string, filters []string, since string) ([]issue, error) {
	req, err := makeGitHubRequest(ctx, buildIssuesURL(f.apiRoot, owner, repo, filters, since), f.token)
	if err != nil {
		return nil, err
	}
	resp, err := sharedhttp.Do(f.doer, req, "github")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	return decodeGitHubResponse[[]issue](resp, owner, repo)
}

func (f *httpFetcher) FetchPullRequestsByIssues(ctx context.Context, owner, repo string, filters []string, since string) ([]pullRequest, error) {
	allIssues, err := f.FetchIssues(ctx, owner, repo, filters, since)
	if err != nil {
		return nil, err
	}

	prs := make([]pullRequest, 0, len(allIssues))
	for _, it := range allIssues {
		if len(it.PullRequest) == 0 {
			continue
		}
		pr := pullRequest{
			Title:     it.Title,
			UpdatedAt: it.UpdatedAt,
			CreatedAt: it.CreatedAt,
			Body:      it.Body,
		}
		pr.User.Login = it.User.Login
		prs = append(prs, pr)
	}

	return prs, nil
}

func (f *httpFetcher) FetchUpdatedAt(ctx context.Context, owner, repo string) (time.Time, error) {
	req, err := makeGitHubRequest(ctx, buildRepoURL(f.apiRoot, owner, repo), f.token)
	if err != nil {
		return time.Time{}, err
	}
	resp, err := sharedhttp.Do(f.doer, req, "github")
	if err != nil {
		return time.Time{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	repoInfo, err := decodeGitHubResponse[struct {
		UpdatedAt time.Time `json:"updated_at"`
	}](resp, owner, repo)
	if err != nil {
		return time.Time{}, err
	}
	return repoInfo.UpdatedAt, nil
}
