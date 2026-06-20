package get

import (
	"context"
	"log/slog"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type Usecase struct {
	linkRepo  LinkRepository
	chatRepo  ChatRepository
	cacheRepo CacheRepository
	cacheTTL  time.Duration
}

func NewUsecase(linkRepo LinkRepository, chatRepo ChatRepository, cacheRepo CacheRepository, cacheTTL time.Duration) *Usecase {
	return &Usecase{linkRepo: linkRepo, chatRepo: chatRepo, cacheRepo: cacheRepo, cacheTTL: cacheTTL}
}

func (u *Usecase) Execute(ctx context.Context, req *Request) ([]*domain.TrackedLink, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if u.cacheRepo != nil {
		if links, err := u.cacheRepo.Get(ctx, req.ChatID); err == nil {
			return links, nil
		}
	}

	if !u.chatRepo.IsExists(ctx, req.ChatID) {
		return nil, pkgerror.ErrChatNotFound
	}

	links, err := u.linkRepo.GetByChatID(ctx, req.ChatID)
	if err != nil {
		return nil, err
	}

	if u.cacheRepo != nil {
		if setErr := u.cacheRepo.Set(ctx, req.ChatID, links, u.cacheTTL); setErr != nil {
			slog.Warn("failed to write links to cache",
				slog.Int64("chat_id", int64(req.ChatID)),
				slog.String("error", setErr.Error()),
			)
		}
	}

	return links, nil
}
