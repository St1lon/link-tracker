package listing

import (
	"context"
	"fmt"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type Usecase struct {
	chatRepo ChatRepository
	tagRepo  SubscriptionTagRepository
}

func NewUsecase(chatRepo ChatRepository, tagRepo SubscriptionTagRepository) *Usecase {
	return &Usecase{chatRepo: chatRepo, tagRepo: tagRepo}
}

func (u *Usecase) Execute(ctx context.Context, req *Request) ([]domain.SubscriptionTag, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if !u.chatRepo.IsExists(ctx, req.ChatID) {
		return nil, fmt.Errorf("%w: chat with id %d not found", pkgerror.ErrChatNotFound, req.ChatID)
	}

	tags, err := u.tagRepo.ListByChatAndURL(ctx, req.ChatID, domain.URL(req.RawURL))
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription tags from repository: %w", err)
	}
	return tags, nil
}
