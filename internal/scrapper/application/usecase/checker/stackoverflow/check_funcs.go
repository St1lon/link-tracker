package stackoverflow

import (
	"context"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

func (c *Checker) CheckUpdate(ctx context.Context, link *domain.Link, options domain.CheckOptions) (bool, string, error) {
	questionID, err := parseStackOverflowURL(string(link.URL))
	if err != nil {
		return false, "", err
	}

	if link.LastChecked.IsZero() {
		link.LastChecked = time.Now()
		link.LastUpdated = time.Now()
		return false, "", nil
	}

	title, err := c.fetcher.FetchQuestionTitle(ctx, questionID)
	if err != nil {
		return false, "", err
	}

	answers, err := c.fetcher.FetchAnswers(ctx, questionID)
	if err != nil {
		return false, "", err
	}

	comments, err := c.fetcher.FetchComments(ctx, questionID)
	if err != nil {
		return false, "", err
	}

	link.LastChecked = time.Now()

	aText, aMax := handleAnswers(answers, link, questionID, title, &options)
	cText, cMax := handleComments(comments, link, questionID, title, &options)

	var b strings.Builder
	if aText != "" {
		b.WriteString(aText)
	}
	if cText != "" {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(cText)
	}
	out := b.String()
	if strings.TrimSpace(out) == "" {
		return false, "", nil
	}

	maxEv := link.LastUpdated
	if aMax.After(maxEv) {
		maxEv = aMax
	}
	if cMax.After(maxEv) {
		maxEv = cMax
	}
	link.LastUpdated = maxEv

	return true, out, nil
}
