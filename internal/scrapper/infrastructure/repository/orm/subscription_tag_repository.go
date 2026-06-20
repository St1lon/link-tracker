package repositoryorm

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/extensions"
)

const batchSize = 100

type SubscriptionTagRepository struct {
	ormConn
}

func NewOrmSubscriptionTagRepository(db *gorm.DB) *SubscriptionTagRepository {
	return &SubscriptionTagRepository{ormConn: ormConn{db: db}}
}
func (r *SubscriptionTagRepository) ListByChatAndURL(ctx context.Context, chatID domain.ChatID, url domain.URL) ([]domain.SubscriptionTag, error) {
	sub, err := r.findSubscription(ctx, chatID, url)
	if err != nil {
		if errors.Is(err, pkgerrors.ErrSubscriptionNotFound) {
			return nil, nil
		}
		return nil, pkgerrors.WrapErr(pkgerrors.ErrListSubscriptionTags, err)
	}
	db := r.session(ctx)
	var tags []SubscriptionTag
	if findErr := db.Where("subscription_id = ?", sub.ID).Order("id").Find(&tags).Error; findErr != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrListSubscriptionTags, findErr)
	}
	out := make([]domain.SubscriptionTag, 0, len(tags))
	for _, t := range tags {
		out = append(out, domain.SubscriptionTag{
			ID:   int64(t.ID),
			Name: t.Name,
			Kind: t.Kind,
		})
	}
	return out, nil
}

func (r *SubscriptionTagRepository) Create(ctx context.Context, chatID domain.ChatID, url domain.URL, name, kind string) error {
	sub, err := r.findSubscription(ctx, chatID, url)
	if err != nil {
		return err
	}
	db := r.session(ctx)
	row := SubscriptionTag{SubscriptionID: sub.ID, Name: name, Kind: kind}
	if createErr := db.Create(&row).Error; createErr != nil {
		if extensions.IsDuplicateKeyError(createErr) {
			return pkgerrors.ErrSubscriptionTagAlreadyExists
		}
		return createErr
	}
	return nil
}

func (r *SubscriptionTagRepository) Update(ctx context.Context, chatID domain.ChatID, url domain.URL, oldName, newName, kind string) error {
	if oldName == newName {
		return nil
	}
	sub, err := r.findSubscription(ctx, chatID, url)
	if err != nil {
		return err
	}
	db := r.session(ctx)
	var dup int64
	if countErr := db.Model(&SubscriptionTag{}).
		Where("subscription_id = ? AND name = ? AND kind = ?", sub.ID, newName, kind).
		Count(&dup).Error; countErr != nil {
		return countErr
	}
	if dup > 0 {
		return pkgerrors.ErrSubscriptionTagAlreadyExists
	}
	res := db.Model(&SubscriptionTag{}).
		Where("subscription_id = ? AND name = ? AND kind = ?", sub.ID, oldName, kind).
		Update("name", newName)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return pkgerrors.ErrSubscriptionTagNotFound
	}
	return nil
}

func (r *SubscriptionTagRepository) Delete(ctx context.Context, chatID domain.ChatID, url domain.URL, name, kind string) error {
	sub, err := r.findSubscription(ctx, chatID, url)
	if err != nil {
		return err
	}
	db := r.session(ctx)
	res := db.Where("subscription_id = ? AND name = ? AND kind = ?", sub.ID, name, kind).
		Delete(&SubscriptionTag{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return pkgerrors.ErrSubscriptionTagNotFound
	}
	return nil
}

func (r *SubscriptionTagRepository) BulkInsertForSubscription(ctx context.Context, chatID domain.ChatID, linkID int64, tags []string, filters []string) error {
	if len(tags) == 0 && len(filters) == 0 {
		return nil
	}
	db := r.session(ctx)
	var sub Subscription
	err := db.Joins("JOIN links ON links.id = subscriptions.link_id").
		Where("subscriptions.chat_id = ? AND subscriptions.link_id = ?", int64(chatID), uint(linkID)).
		First(&sub).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return pkgerrors.ErrSubscriptionNotFound
	}
	if err != nil {
		return err
	}
	rows := make([]SubscriptionTag, 0, len(tags)+len(filters))
	for _, t := range tags {
		rows = append(rows, SubscriptionTag{SubscriptionID: sub.ID, Name: t, Kind: "tag"})
	}
	for _, f := range filters {
		rows = append(rows, SubscriptionTag{SubscriptionID: sub.ID, Name: f, Kind: "filter"})
	}
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "subscription_id"},
			{Name: "name"},
			{Name: "kind"},
		},
		DoNothing: true,
	}).CreateInBatches(rows, batchSize).Error
}

func (r *SubscriptionTagRepository) findSubscription(ctx context.Context, chatID domain.ChatID, url domain.URL) (*Subscription, error) {
	db := r.session(ctx)
	var sub Subscription
	err := db.Joins("JOIN links ON links.id = subscriptions.link_id").
		Where("subscriptions.chat_id = ? AND links.url = ?", int64(chatID), string(url)).
		First(&sub).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, pkgerrors.ErrSubscriptionNotFound
	}
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

var _ domain.SubscriptionTagRepository = (*SubscriptionTagRepository)(nil)
