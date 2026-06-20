package unregister

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/cache/linklist"
	appport "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type Usecase struct {
	linkRepo      LinkRepository
	subRepo       SubscriptionRepository
	chatRepo      ChatRepository
	linkListCache linklist.Deleter
	txs           appport.TransactionRunner
	logger        *slog.Logger
}

func NewUsecase(
	linkRepo LinkRepository,
	subRepo SubscriptionRepository,
	chatRepo ChatRepository,
	linkListCache linklist.Deleter,
	txs appport.TransactionRunner,
	logger *slog.Logger,
) *Usecase {
	return &Usecase{linkRepo: linkRepo, subRepo: subRepo, chatRepo: chatRepo, linkListCache: linkListCache, txs: txs, logger: logger}
}

func (u *Usecase) Execute(ctx context.Context, req *Request) error {
	if err := req.Validate(); err != nil {
		return err
	}
	if !u.chatRepo.IsExists(ctx, req.ChatID) {
		return pkgerror.New("UnregisterChat", "chat not found")
	}
	tracked, err := u.linkRepo.GetByChatID(ctx, req.ChatID)
	if err != nil {
		return err
	}
	for _, t := range tracked {
		err = u.txs.Run(ctx, func(txCtx context.Context) error {
			return u.removeLinkTx(txCtx, req.ChatID, t.URL)
		})
		if err != nil {
			u.logger.Warn("remove link failed", slog.Any("chat_id", req.ChatID), slog.String("url", t.URL.String()), slog.String("err", err.Error()))
			continue
		}
	}
	err = u.chatRepo.Unregister(ctx, req.ChatID)
	if err != nil {
		u.logger.Warn("unregister chat failed", slog.Any("chat_id", req.ChatID), slog.String("err", err.Error()))
		return err
	}
	linklist.Invalidate(ctx, u.linkListCache, req.ChatID)
	u.logger.Info("chat unregistered", slog.Any("chat_id", req.ChatID))
	return nil
}

func (u *Usecase) removeLinkTx(ctx context.Context, chatID domain.ChatID, url domain.URL) error {
	linkID, err := u.linkRepo.GetIDByURL(ctx, url)
	if err != nil {
		return err
	}
	deleted, err := u.subRepo.DeleteByChatAndLink(ctx, chatID, linkID)
	if err != nil {
		return err
	}
	if !deleted {
		return pkgerror.ErrRemoveLinkDoesntExistOnChat
	}
	n, err := u.subRepo.CountByLinkID(ctx, linkID)
	if err != nil {
		return err
	}
	if n == 0 {
		return u.linkRepo.DeleteByID(ctx, linkID)
	}
	return nil
}
