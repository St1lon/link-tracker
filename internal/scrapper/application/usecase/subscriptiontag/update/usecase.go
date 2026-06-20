package update

import (
	"context"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/cache/linklist"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type Usecase struct {
	chatRepo        ChatRepository
	tagRepo         SubscriptionTagRepository
	cacheRepository CacheRepository
}

func NewUsecase(chatRepo ChatRepository, tagRepo SubscriptionTagRepository, cacheRepository CacheRepository) *Usecase {
	return &Usecase{chatRepo: chatRepo, tagRepo: tagRepo, cacheRepository: cacheRepository}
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

	oldName := strings.TrimSpace(req.OldName)
	newName := strings.TrimSpace(req.NewName)
	if oldName == "" || newName == "" {
		return pkgerror.New("SubscriptionTag", "old_name and new_name are required")
	}

	if updateErr := u.tagRepo.Update(ctx, req.ChatID, url, oldName, newName, kind); updateErr != nil {
		return updateErr
	}

	linklist.Invalidate(ctx, u.cacheRepository, req.ChatID)
	return nil
}
