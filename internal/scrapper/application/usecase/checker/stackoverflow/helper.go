package stackoverflow

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/extensions"
)

const (
	expectedMatchesLen   = 2
	maxDescriptionLength = 5000
)

func parseStackOverflowURL(rawURL string) (string, error) {
	matches := stackoverflowRegexp.FindStringSubmatch(rawURL)
	if len(matches) < expectedMatchesLen {
		return "", fmt.Errorf("cannot parse stackoverflow url: %s", rawURL)
	}
	id := matches[1]
	if _, err := strconv.ParseInt(id, 10, 64); err != nil {
		return "", fmt.Errorf("invalid question id in url: %s", rawURL)
	}
	return id, nil
}

func displayName(o soOwner) string {
	if o.DisplayName != "" {
		return o.DisplayName
	}
	return "неизвестно"
}

func handleAnswers(answers []Answer, link *domain.Link, questionID, questionTitle string, options *domain.CheckOptions) (text string, maxCreated time.Time) {
	var b strings.Builder
	for _, a := range answers {
		preview, createdAt, flag := handleObject(options, link, a)
		if !flag {
			continue
		}
		if createdAt.After(maxCreated) {
			maxCreated = createdAt
		}
		b.WriteString("\n")
		fmt.Fprintf(&b, "Тема: %s\n", questionTitle)
		fmt.Fprintf(&b, "Новый ответ #%d на вопрос #%s\n", a.AnswerID, questionID)
		fmt.Fprintf(&b, "Пользователь: %s\n", displayName(a.Owner))
		fmt.Fprintf(&b, "Время создания: %s\n", createdAt.Format(time.RFC1123))
		fmt.Fprintf(&b, "Превью: %s\n", preview)
	}
	return b.String(), maxCreated
}

func handleComments(comments []Comment, link *domain.Link, questionID, questionTitle string, options *domain.CheckOptions) (text string, maxCreated time.Time) {
	var b strings.Builder
	for _, cmt := range comments {
		preview, createdAt, flag := handleObject(options, link, cmt)
		if !flag {
			continue
		}
		if createdAt.After(maxCreated) {
			maxCreated = createdAt
		}
		b.WriteString("\n")
		fmt.Fprintf(&b, "Тема: %s\n", questionTitle)
		fmt.Fprintf(&b, "Новый комментарий #%d к вопросу #%s\n", cmt.CommentID, questionID)
		fmt.Fprintf(&b, "Пользователь: %s\n", displayName(cmt.Owner))
		fmt.Fprintf(&b, "Время создания: %s\n", createdAt.Format(time.RFC1123))
		fmt.Fprintf(&b, "Превью: %s\n", preview)
	}
	return b.String(), maxCreated
}

type soObject interface {
	GetCreationDate() int64
	GetBody() string
}

func handleObject[T soObject](options *domain.CheckOptions, link *domain.Link, obj T) (text string, createdAt time.Time, flag bool) {
	flag = true
	createdAt = time.Unix(obj.GetCreationDate(), 0)
	if !createdAt.After(link.LastUpdated) {
		flag = false
		return text, createdAt, flag
	}

	match := len(options.Tags) == 0
	if !match {
		bodyLower := strings.ToLower(obj.GetBody())
		for _, tag := range options.Tags {
			if strings.Contains(bodyLower, strings.ToLower(tag)) {
				match = true
				break
			}
		}
	}
	if !match {
		flag = false
		return text, createdAt, flag
	}
	preview := extensions.TruncateText(stripHTML(obj.GetBody()), maxDescriptionLength)
	return preview, createdAt, flag
}
