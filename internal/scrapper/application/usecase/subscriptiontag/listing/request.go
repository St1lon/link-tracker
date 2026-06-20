package listing

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type Request struct {
	ChatID domain.ChatID
	RawURL string
}

func (r *Request) Validate() error {
	if r == nil || r.ChatID <= 0 {
		return errs.ErrInvalidChatID
	}
	if r.RawURL == "" {
		return errs.ErrInvalidURL
	}
	return nil
}
