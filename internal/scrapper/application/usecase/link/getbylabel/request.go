package getbylabel

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type Request struct {
	ChatID domain.ChatID
	Label  string
}

func (r *Request) Validate() error {
	if r == nil || r.ChatID <= 0 {
		return errs.ErrInvalidChatID
	}
	if r.Label == "" {
		return errs.ErrInvalidLabel
	}
	return nil
}
