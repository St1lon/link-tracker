package getbylabel

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type Usecase struct {
	linkRepo LinkRepository
	chatRepo ChatRepository
}

func NewUsecase(linkRepo LinkRepository, chatRepo ChatRepository) *Usecase {
	return &Usecase{linkRepo: linkRepo, chatRepo: chatRepo}
}

func (u *Usecase) Execute(ctx context.Context, req *Request) ([]*domain.TrackedLink, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if !u.chatRepo.IsExists(ctx, req.ChatID) {
		return nil, pkgerror.ErrChatNotFound
	}
	return u.linkRepo.GetByOptions(ctx, req.ChatID, req.Label)
}
