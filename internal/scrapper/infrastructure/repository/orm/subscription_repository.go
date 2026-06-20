package repositoryorm

import (
	"context"

	"gorm.io/gorm"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/extensions"
)

type SubscriptionRepository struct {
	ormConn
}

func NewOrmSubscriptionRepository(db *gorm.DB) *SubscriptionRepository {
	return &SubscriptionRepository{ormConn: ormConn{db: db}}
}

func (r *SubscriptionRepository) Insert(ctx context.Context, chatID domain.ChatID, linkID int64) (int64, error) {
	db := r.session(ctx)
	dbSub := &Subscription{ChatID: int64(chatID), LinkID: uint(linkID)}
	if err := db.Create(dbSub).Error; err != nil {
		if extensions.IsDuplicateKeyError(err) {
			return 0, pkgerrors.ErrAddLinkAlreadyExists
		}
		return 0, err
	}
	return int64(dbSub.ID), nil
}

func (r *SubscriptionRepository) DeleteByChatAndLink(ctx context.Context, chatID domain.ChatID, linkID int64) (bool, error) {
	db := r.session(ctx)
	res := db.Where("chat_id = ? AND link_id = ?", int64(chatID), uint(linkID)).Delete(&Subscription{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *SubscriptionRepository) CountByLinkID(ctx context.Context, linkID int64) (int64, error) {
	db := r.session(ctx)
	var count int64
	err := db.Model(&Subscription{}).Where("link_id = ?", uint(linkID)).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

var _ domain.SubscriptionRepository = (*SubscriptionRepository)(nil)
