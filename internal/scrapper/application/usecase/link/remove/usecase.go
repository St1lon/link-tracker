package remove

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/cache/linklist"
	appport "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type Usecase struct {
	linkRepo  LinkRepository
	subRepo   SubscriptionRepository
	chatRepo  ChatRepository
	cacheRepo CacheRepository
	txs       appport.TransactionRunner
	logger    *slog.Logger
}

func NewUsecase(linkRepo LinkRepository, subRepo SubscriptionRepository, chatRepo ChatRepository, cacheRepo CacheRepository, txs appport.TransactionRunner, logger *slog.Logger) *Usecase {
	return &Usecase{linkRepo: linkRepo, subRepo: subRepo, chatRepo: chatRepo, cacheRepo: cacheRepo, txs: txs, logger: logger}
}

func (u *Usecase) Execute(ctx context.Context, req *Request) (*domain.TrackedLink, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if !u.chatRepo.IsExists(ctx, req.ChatID) {
		return nil, pkgerror.ErrChatNotFound
	}
	url, err := domain.NewURL(req.RawURL)
	if err != nil {
		return nil, err
	}
	link := &domain.Link{URL: url}
	err = u.txs.Run(ctx, func(txCtx context.Context) error {
		linkID, runErr := u.linkRepo.GetIDByURL(txCtx, url)
		if runErr != nil {
			return runErr
		}
		link.ID = linkID
		deleted, runErr := u.subRepo.DeleteByChatAndLink(txCtx, req.ChatID, linkID)
		if runErr != nil {
			return runErr
		}
		if !deleted {
			return pkgerror.ErrRemoveLinkDoesntExistOnChat
		}
		n, runErr := u.subRepo.CountByLinkID(txCtx, linkID)
		if runErr != nil {
			return runErr
		}
		if n == 0 {
			return u.linkRepo.DeleteByID(txCtx, linkID)
		}
		return nil
	})
	if err != nil {
		u.logger.Warn("remove link failed", slog.Any("chat_id", req.ChatID), slog.String("url", req.RawURL), slog.String("err", err.Error()))
		return nil, err
	}
	linklist.Invalidate(ctx, u.cacheRepo, req.ChatID)
	u.logger.Info("link removed", slog.Any("chat_id", req.ChatID), slog.String("url", req.RawURL))
	return &domain.TrackedLink{ID: link.ID, URL: link.URL}, nil
}
