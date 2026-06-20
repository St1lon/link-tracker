package github

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/extensions"
)

const maxDescriptionLength = 5000

func (c *Checker) checkIssues(ctx context.Context, link *domain.Link, owner, repo string, filters []string, since time.Time) (bool, string, error) {
	sinceStr := ""
	if !since.IsZero() {
		sinceStr = since.UTC().Format(time.RFC3339)
	}

	allIssues, err := c.fetcher.FetchIssues(ctx, owner, repo, filters, sinceStr)
	if err != nil {
		return false, "", err
	}

	issues := make([]issue, 0, len(allIssues))
	for _, issue := range allIssues {
		if len(issue.PullRequest) > 0 {
			continue
		}
		if issue.CreatedAt.After(since) {
			issues = append(issues, issue)
		}
	}

	if link.LastChecked.IsZero() {
		return c.initializeGitHubIssuesState(ctx, link, owner, repo, filters, issues)
	}

	link.LastChecked = time.Now()
	if len(issues) == 0 {
		return false, "", nil
	}

	link.LastUpdated = maxGitHubIssueUpdatedAt(issues)
	var description strings.Builder
	fmt.Fprintf(&description, "Новые issues в репозитории %s/%s\n", owner, repo)
	for _, issue := range issues {
		fmt.Fprintf(&description, "Пользователь: %s\n", issue.User.Login)
		fmt.Fprintf(&description, "Название: %s\n", issue.Title)
		fmt.Fprintf(&description, "Время создания: %s\n", issue.CreatedAt.Format(time.RFC1123))
		fmt.Fprintf(&description, "Описание: %s\n", extensions.TruncateText(issue.Body, maxDescriptionLength))
	}
	return true, description.String(), nil
}

func (c *Checker) checkPullRequests(ctx context.Context, link *domain.Link, owner, repo string, filters []string, since time.Time) (bool, string, error) {
	sinceStr := ""
	if !since.IsZero() {
		sinceStr = since.UTC().Format(time.RFC3339)
	}

	pullRequests, err := c.fetcher.FetchPullRequestsByIssues(ctx, owner, repo, filters, sinceStr)
	if err != nil {
		return false, "", err
	}

	newPRs := make([]pullRequest, 0, len(pullRequests))
	for _, pr := range pullRequests {
		if pr.CreatedAt.After(since) {
			newPRs = append(newPRs, pr)
		}
	}

	link.LastChecked = time.Now()
	if len(newPRs) == 0 {
		return false, "", nil
	}

	if t := maxGitHubPRCreatedAt(newPRs); t.After(link.LastUpdated) {
		link.LastUpdated = t
	}
	var description strings.Builder
	fmt.Fprintf(&description, "Новые PR в репозитории %s/%s\n", owner, repo)
	for _, pr := range newPRs {
		fmt.Fprintf(&description, "Пользователь: %s\n", pr.User.Login)
		fmt.Fprintf(&description, "Название: %s\n", pr.Title)
		fmt.Fprintf(&description, "Время создания: %s\n", pr.CreatedAt.Format(time.RFC1123))
		fmt.Fprintf(&description, "Описание: %s\n", extensions.TruncateText(pr.Body, maxDescriptionLength))
	}
	return true, description.String(), nil
}

func (c *Checker) initializeGitHubIssuesState(ctx context.Context, link *domain.Link, owner, repo string, filters []string, issues []issue) (bool, string, error) {
	link.LastChecked = time.Now()
	if len(issues) > 0 {
		link.LastUpdated = maxGitHubIssueUpdatedAt(issues)
	} else {
		link.LastUpdated = time.Now()
	}
	if prs, prErr := c.fetcher.FetchPullRequestsByIssues(ctx, owner, repo, filters, ""); prErr == nil && len(prs) > 0 {
		if pt := maxGitHubPRCreatedAt(prs); pt.After(link.LastUpdated) {
			link.LastUpdated = pt
		}
	}
	return false, "", nil
}
