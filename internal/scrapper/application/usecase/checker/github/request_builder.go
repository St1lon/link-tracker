package github

import (
	"fmt"
	"net/url"
	"strings"
)

func buildIssuesURL(apiRoot, owner, repo string, filters []string, since string) string {
	params := url.Values{}
	params.Set("state", "all")
	if len(filters) > 0 {
		params.Set("labels", strings.Join(filters, ","))
	}
	if since != "" {
		params.Set("since", since)
	}
	return fmt.Sprintf("%s/repos/%s/%s/issues?%s", apiRoot, owner, repo, params.Encode())
}

func buildRepoURL(apiRoot, owner, repo string) string {
	return fmt.Sprintf("%s/repos/%s/%s", apiRoot, owner, repo)
}
