package github

import (
	"fmt"
	"time"
)

const expectedMatchesLen = 3

func maxGitHubIssueUpdatedAt(issues []issue) time.Time {
	var latest time.Time
	for _, i := range issues {
		if i.UpdatedAt.After(latest) {
			latest = i.UpdatedAt
		}
	}
	return latest
}

func maxGitHubPRCreatedAt(prs []pullRequest) time.Time {
	var latest time.Time
	for _, pr := range prs {
		if pr.CreatedAt.After(latest) {
			latest = pr.CreatedAt
		}
	}
	return latest
}

func parseGithubURL(rawURL string) (owner, repo string, err error) {
	matches := githubRepoRegexp.FindStringSubmatch(rawURL)
	if len(matches) < expectedMatchesLen {
		return "", "", fmt.Errorf("cannot parse github url: %s", rawURL)
	}
	return matches[1], matches[2], nil
}
