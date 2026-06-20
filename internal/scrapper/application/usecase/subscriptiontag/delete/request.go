package delete

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type Request struct {
	ChatID domain.ChatID
	RawURL string
	Name   string
	Kind   string
}

func (r *Request) Validate() error {
	if r == nil || r.ChatID <= 0 {
		return errs.ErrInvalidChatID
	}
	if r.RawURL == "" {
		return errs.ErrInvalidURL
	}
	if r.Name == "" || r.Kind == "" {
		return errs.ErrInvalidSubscriptionTagDeleteRequest
	}
	return nil
}
