package github

import (
	"fmt"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
)

func decodeGitHubResponse[T any](resp *http.Response, owner, repo string) (T, error) {
	var zero T

	if resp.StatusCode == http.StatusNotFound {
		return zero, fmt.Errorf("repository %s/%s not found", owner, repo)
	}
	if resp.StatusCode != http.StatusOK {
		return zero, fmt.Errorf("github API returned status %d", resp.StatusCode)
	}

	return sharedhttp.DecodeJSON[T](resp)
}
