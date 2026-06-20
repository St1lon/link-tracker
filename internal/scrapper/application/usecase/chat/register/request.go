package register

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func (r *Request) Validate() error {
	if r == nil || r.ChatID <= 0 {
		return errs.ErrInvalidChatID
	}
	return nil
}

type Request struct {
	ChatID domain.ChatID
}
