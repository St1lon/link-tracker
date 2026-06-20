package scheduler

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type LinkChecker interface {
	Supports(url string) bool
	CheckUpdate(ctx context.Context, link *domain.Link, options domain.CheckOptions) (updated bool, description string, err error)
}
