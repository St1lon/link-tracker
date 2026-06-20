package repositorysql

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/extensions"
)

type LinkRepository struct {
	pool *pgxpool.Pool
}

func NewSQLLinkRepository(pool *pgxpool.Pool) *LinkRepository {
	return &LinkRepository{pool: pool}
}

func (r *LinkRepository) UpsertURL(ctx context.Context, url domain.URL) (int64, error) {
	q := querierFromContext(ctx, r.pool)
	var linkID int64
	err := q.QueryRow(ctx,
		`INSERT INTO links (url) VALUES ($1)
		 ON CONFLICT (url) DO UPDATE SET url = EXCLUDED.url
		 RETURNING id`,
		string(url),
	).Scan(&linkID)
	return linkID, err
}

func (r *LinkRepository) GetIDByURL(ctx context.Context, url domain.URL) (int64, error) {
	q := querierFromContext(ctx, r.pool)
	var linkID int64
	err := q.QueryRow(ctx, `SELECT id FROM links WHERE url = $1`, string(url)).Scan(&linkID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, pkgerrors.ErrLinkNotFound
	}
	return linkID, err
}

func (r *LinkRepository) DeleteByID(ctx context.Context, linkID int64) error {
	q := querierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `DELETE FROM links WHERE id = $1`, linkID)
	return err
}

func (r *LinkRepository) GetByChatID(ctx context.Context, chatID domain.ChatID) ([]*domain.TrackedLink, error) {
	q := querierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT l.id, l.url, l.last_checked_at, l.last_updated_at,
		       st.name, st.kind
		FROM subscriptions s
		JOIN links l ON l.id = s.link_id
		LEFT JOIN subscription_tags st ON st.subscription_id = s.id
		WHERE s.chat_id = $1
		ORDER BY l.id
	`, int64(chatID))
	if err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetLinksByChatID, err)
	}
	defer rows.Close()

	return collectTrackedLinks(rows), nil
}

func (r *LinkRepository) GetByOptions(ctx context.Context, chatID domain.ChatID, tag string) ([]*domain.TrackedLink, error) {
	q := querierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT l.id, l.url, l.last_checked_at, l.last_updated_at,
		       st.name, st.kind
		FROM subscriptions s
		JOIN links l ON l.id = s.link_id
		LEFT JOIN subscription_tags st ON st.subscription_id = s.id
		WHERE s.chat_id = $1
		  AND s.id IN (
		      SELECT subscription_id FROM subscription_tags
		      WHERE name = $2
		  )
		ORDER BY l.id
	`, int64(chatID), tag)
	if err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetLinksByOptions, err)
	}
	defer rows.Close()

	return collectTrackedLinks(rows), nil
}

func (r *LinkRepository) GetAll(ctx context.Context) ([]*domain.Link, error) {
	q := querierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx,
		`SELECT id, url, last_checked_at, last_updated_at FROM links ORDER BY id`,
	)
	if err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetAllLinks, err)
	}
	defer rows.Close()

	return scanLinks(rows)
}

func (r *LinkRepository) GetAllPaginated(ctx context.Context, limit, offset int) ([]*domain.Link, error) {
	if limit <= 0 {
		return nil, nil
	}
	if offset < 0 {
		offset = 0
	}
	q := querierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx,
		`SELECT id, url, last_checked_at, last_updated_at FROM links ORDER BY id LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetAllLinks, err)
	}
	defer rows.Close()
	return scanLinks(rows)
}

func scanLinks(rows pgx.Rows) ([]*domain.Link, error) {
	var result []*domain.Link
	for rows.Next() {
		l := &domain.Link{}
		var lastChecked, lastUpdated *time.Time
		if err := rows.Scan(&l.ID, &l.URL, &lastChecked, &lastUpdated); err != nil {
			continue
		}
		if lastChecked != nil {
			l.LastChecked = *lastChecked
		}
		if lastUpdated != nil {
			l.LastUpdated = *lastUpdated
		}
		result = append(result, l)
	}
	return result, rows.Err()
}

func (r *LinkRepository) SaveLinkState(ctx context.Context, link *domain.Link) error {
	if link == nil || link.ID == 0 {
		return pkgerrors.ErrLinkNotFound
	}
	q := querierFromContext(ctx, r.pool)
	var lc, lu *time.Time
	if !link.LastChecked.IsZero() {
		t := link.LastChecked
		lc = &t
	}
	if !link.LastUpdated.IsZero() {
		t := link.LastUpdated
		lu = &t
	}
	tag, err := q.Exec(ctx,
		`UPDATE links SET last_checked_at = $1, last_updated_at = $2 WHERE id = $3`,
		lc, lu, link.ID,
	)
	if err != nil {
		return pkgerrors.WrapErr(pkgerrors.ErrSaveLinkState, err)
	}
	if tag.RowsAffected() == 0 {
		return pkgerrors.ErrLinkNotFound
	}
	return nil
}

func (r *LinkRepository) GetSubscribers(ctx context.Context, url domain.URL) ([]domain.ChatID, error) {
	q := querierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT s.chat_id
		FROM subscriptions s
		JOIN links l ON l.id = s.link_id
		WHERE l.url = $1
	`, string(url))
	if err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetSubscribers, err)
	}
	defer rows.Close()

	var result []domain.ChatID
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err == nil {
			result = append(result, domain.ChatID(id))
		}
	}
	return result, nil
}

func (r *LinkRepository) GetSubscribersWithOptions(ctx context.Context, url domain.URL) ([]domain.SubscriberWithOptions, error) {
	q := querierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT s.chat_id, st.name, st.kind
		FROM subscriptions s
		JOIN links l ON l.id = s.link_id
		LEFT JOIN subscription_tags st ON st.subscription_id = s.id
		WHERE l.url = $1
		ORDER BY s.chat_id
	`, string(url))
	if err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrGetSubscribers, err)
	}
	defer rows.Close()

	tmp := make(map[domain.ChatID]domain.CheckOptions)
	for rows.Next() {
		var (
			id   int64
			name *string
			kind *string
		)
		if scanErr := rows.Scan(&id, &name, &kind); scanErr != nil {
			continue
		}
		chatID := domain.ChatID(id)
		opts := tmp[chatID]
		if name != nil && kind != nil {
			if *kind == kindFilter {
				opts.Filters = append(opts.Filters, *name)
			} else {
				opts.Tags = append(opts.Tags, *name)
			}
		}
		tmp[chatID] = opts
	}

	out := make([]domain.SubscriberWithOptions, 0, len(tmp))
	for chatID, opts := range tmp {
		out = append(out, domain.SubscriberWithOptions{
			ChatID: chatID,
			Options: domain.CheckOptions{
				Tags:    extensions.Unique(opts.Tags),
				Filters: extensions.Unique(opts.Filters),
			},
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ChatID < out[j].ChatID })
	return out, nil
}

func (r *LinkRepository) GetCheckOptions(ctx context.Context, url domain.URL) (domain.CheckOptions, error) {
	q := querierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT st.name, st.kind
		FROM subscription_tags st
		JOIN subscriptions s ON s.id = st.subscription_id
		JOIN links l ON l.id = s.link_id
		WHERE l.url = $1
	`, string(url))
	if err != nil {
		return domain.CheckOptions{}, pkgerrors.WrapErr(pkgerrors.ErrGetCheckOptions, err)
	}
	defer rows.Close()

	var tags, filters []string
	for rows.Next() {
		var name, kind string
		if err = rows.Scan(&name, &kind); err == nil {
			if kind == kindFilter {
				filters = append(filters, name)
			} else {
				tags = append(tags, name)
			}
		}
	}
	return domain.CheckOptions{
		Tags:    extensions.Unique(tags),
		Filters: extensions.Unique(filters),
	}, nil
}

var _ domain.LinkRepository = (*LinkRepository)(nil)
