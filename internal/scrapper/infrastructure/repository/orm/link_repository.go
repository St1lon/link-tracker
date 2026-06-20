package repositoryorm

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/extensions"
)

const kindFilter = "filter"

type LinkRepository struct {
	ormConn
}

func NewOrmLinkRepository(db *gorm.DB) *LinkRepository {
	return &LinkRepository{ormConn: ormConn{db: db}}
}

func (r *LinkRepository) UpsertURL(ctx context.Context, url domain.URL) (int64, error) {
	db := r.session(ctx)
	dbLink := &Link{URL: string(url)}
	if err := db.Where(Link{URL: string(url)}).FirstOrCreate(dbLink).Error; err != nil {
		return 0, err
	}
	return int64(dbLink.ID), nil
}

func (r *LinkRepository) GetIDByURL(ctx context.Context, url domain.URL) (int64, error) {
	db := r.session(ctx)
	var dbLink Link
	if err := db.Where("url = ?", string(url)).First(&dbLink).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, pkgerrors.ErrLinkNotFound
		}
		return 0, err
	}
	return int64(dbLink.ID), nil
}

func (r *LinkRepository) DeleteByID(ctx context.Context, linkID int64) error {
	db := r.session(ctx)
	return db.Delete(&Link{}, uint(linkID)).Error
}

func (r *LinkRepository) GetByChatID(ctx context.Context, chatID domain.ChatID) ([]*domain.TrackedLink, error) {
	db := r.session(ctx)
	var subs []Subscription
	if err := db.Preload("Tags").
		Joins("JOIN links ON links.id = subscriptions.link_id").
		Where("subscriptions.chat_id = ?", int64(chatID)).
		Find(&subs).Error; err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetLinksByChatID, err)
	}

	result := make([]*domain.TrackedLink, 0, len(subs))
	for i := range subs {
		var dbLink Link
		if err := db.First(&dbLink, subs[i].LinkID).Error; err != nil {
			return nil, pkgerrors.WrapErr(pkgerrors.ErrGetLinksByChatID, err)
		}
		result = append(result, subToTrackedLink(&dbLink, &subs[i]))
	}
	return result, nil
}

func (r *LinkRepository) GetByOptions(ctx context.Context, chatID domain.ChatID, tag string) ([]*domain.TrackedLink, error) {
	db := r.session(ctx)
	var subs []Subscription
	if err := db.Preload("Tags").
		Joins("JOIN subscription_tags ON subscription_tags.subscription_id = subscriptions.id").
		Where("subscriptions.chat_id = ? AND subscription_tags.name = ?", int64(chatID), tag).
		Find(&subs).Error; err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetLinksByOptions, err)
	}

	result := make([]*domain.TrackedLink, 0, len(subs))
	for i := range subs {
		var dbLink Link
		if err := db.First(&dbLink, subs[i].LinkID).Error; err != nil {
			return nil, pkgerrors.WrapErr(pkgerrors.ErrGetLinksByOptions, err)
		}
		result = append(result, subToTrackedLink(&dbLink, &subs[i]))
	}
	return result, nil
}

func (r *LinkRepository) GetAll(ctx context.Context) ([]*domain.Link, error) {
	db := r.session(ctx)
	var dbLinks []Link
	if err := db.Find(&dbLinks).Error; err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetAllLinks, err)
	}

	result := make([]*domain.Link, 0, len(dbLinks))
	for i := range dbLinks {
		result = append(result, ormLinkToDomain(&dbLinks[i]))
	}
	return result, nil
}

func (r *LinkRepository) GetAllPaginated(ctx context.Context, limit, offset int) ([]*domain.Link, error) {
	if limit <= 0 {
		return nil, nil
	}
	if offset < 0 {
		offset = 0
	}
	db := r.session(ctx)
	var dbLinks []Link
	if err := db.Order("id").Limit(limit).Offset(offset).Find(&dbLinks).Error; err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetAllLinks, err)
	}
	result := make([]*domain.Link, 0, len(dbLinks))
	for i := range dbLinks {
		result = append(result, ormLinkToDomain(&dbLinks[i]))
	}
	return result, nil
}

func (r *LinkRepository) SaveLinkState(ctx context.Context, link *domain.Link) error {
	if link == nil || link.ID == 0 {
		return pkgerrors.ErrLinkNotFound
	}
	db := r.session(ctx)
	updates := map[string]interface{}{}
	if !link.LastChecked.IsZero() {
		updates["last_checked_at"] = link.LastChecked
	}
	if !link.LastUpdated.IsZero() {
		updates["last_updated_at"] = link.LastUpdated
	}
	if len(updates) == 0 {
		return nil
	}
	res := db.Model(&Link{}).Where("id = ?", link.ID).Updates(updates)
	if res.Error != nil {
		return pkgerrors.WrapErr(pkgerrors.ErrSaveLinkState, res.Error)
	}
	if res.RowsAffected == 0 {
		return pkgerrors.ErrLinkNotFound
	}
	return nil
}

func (r *LinkRepository) GetSubscribers(ctx context.Context, url domain.URL) ([]domain.ChatID, error) {
	db := r.session(ctx)
	var subs []Subscription
	if err := db.Joins("JOIN links ON links.id = subscriptions.link_id").
		Where("links.url = ?", string(url)).
		Find(&subs).Error; err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetSubscribers, err)
	}

	result := make([]domain.ChatID, 0, len(subs))
	for _, s := range subs {
		result = append(result, domain.ChatID(s.ChatID))
	}
	return result, nil
}

func (r *LinkRepository) GetSubscribersWithOptions(ctx context.Context, url domain.URL) ([]domain.SubscriberWithOptions, error) {
	db := r.session(ctx)
	var subs []Subscription
	if err := db.Preload("Tags").
		Joins("JOIN links ON links.id = subscriptions.link_id").
		Where("links.url = ?", string(url)).
		Find(&subs).Error; err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetSubscribers, err)
	}

	out := make([]domain.SubscriberWithOptions, 0, len(subs))
	for _, sub := range subs {
		var tags, filters []string
		for _, t := range sub.Tags {
			if t.Kind == kindFilter {
				filters = append(filters, t.Name)
			} else {
				tags = append(tags, t.Name)
			}
		}
		out = append(out, domain.SubscriberWithOptions{
			ChatID: domain.ChatID(sub.ChatID),
			Options: domain.CheckOptions{
				Tags:    extensions.Unique(tags),
				Filters: extensions.Unique(filters),
			},
		})
	}
	return out, nil
}

func (r *LinkRepository) GetCheckOptions(ctx context.Context, url domain.URL) (domain.CheckOptions, error) {
	db := r.session(ctx)
	var tags []SubscriptionTag
	if err := db.Joins("JOIN subscriptions ON subscriptions.id = subscription_tags.subscription_id").
		Joins("JOIN links ON links.id = subscriptions.link_id").
		Where("links.url = ?", string(url)).
		Find(&tags).Error; err != nil {
		return domain.CheckOptions{}, pkgerrors.WrapErr(pkgerrors.ErrGetCheckOptions, err)
	}

	var userTags, filters []string
	for _, t := range tags {
		if t.Kind == "filter" {
			filters = append(filters, t.Name)
		} else {
			userTags = append(userTags, t.Name)
		}
	}
	return domain.CheckOptions{
		Tags:    extensions.Unique(userTags),
		Filters: extensions.Unique(filters),
	}, nil
}

func subToTrackedLink(dbLink *Link, sub *Subscription) *domain.TrackedLink {
	tl := &domain.TrackedLink{
		ID:  int64(dbLink.ID),
		URL: domain.URL(dbLink.URL),
	}
	if dbLink.LastCheckedAt != nil {
		tl.LastChecked = *dbLink.LastCheckedAt
	}
	if dbLink.LastUpdatedAt != nil {
		tl.LastUpdated = *dbLink.LastUpdatedAt
	}
	for _, t := range sub.Tags {
		if t.Kind == "filter" {
			tl.Filters = append(tl.Filters, t.Name)
		} else {
			tl.Tags = append(tl.Tags, t.Name)
		}
	}
	return tl
}

func ormLinkToDomain(l *Link) *domain.Link {
	dl := &domain.Link{
		ID:  int64(l.ID),
		URL: domain.URL(l.URL),
	}
	if l.LastCheckedAt != nil {
		dl.LastChecked = *l.LastCheckedAt
	}
	if l.LastUpdatedAt != nil {
		dl.LastUpdated = *l.LastUpdatedAt
	}
	return dl
}

var _ domain.LinkRepository = (*LinkRepository)(nil)
