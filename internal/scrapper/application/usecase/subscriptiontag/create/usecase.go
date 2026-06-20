package create

import (
	"context"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/cache/linklist"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type Usecase struct {
	chatRepo      ChatRepository
	tagRepo       SubscriptionTagRepository
	linkListCache linklist.Deleter
}

func NewUsecase(chatRepo ChatRepository, tagRepo SubscriptionTagRepository, linkListCache linklist.Deleter) *Usecase {
	return &Usecase{chatRepo: chatRepo, tagRepo: tagRepo, linkListCache: linkListCache}
}

func normalizeTagKind(kind string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "tag":
		return "tag", nil
	case "filter":
		return "filter", nil
	default:
		return "", pkgerror.ErrSubscriptionTagInvalidKind
	}
}

func (u *Usecase) Execute(ctx context.Context, req *Request) error {
	if err := req.Validate(); err != nil {
		return err
	}
	if !u.chatRepo.IsExists(ctx, req.ChatID) {
		return pkgerror.ErrChatNotFound
	}
	url, err := domain.NewURL(req.RawURL)
	if err != nil {
		return err
	}
	kind, err := normalizeTagKind(req.Kind)
	if err != nil {
		return err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return pkgerror.New("SubscriptionTag", "name is required")
	}
	if createErr := u.tagRepo.Create(ctx, req.ChatID, url, name, kind); createErr != nil {
		return createErr
	}
	linklist.Invalidate(ctx, u.linkListCache, req.ChatID)
	return nil
}
