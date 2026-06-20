package repositorysql

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type SubscriptionTagRepository struct {
	pool *pgxpool.Pool
}

func NewSQLSubscriptionTagRepository(pool *pgxpool.Pool) *SubscriptionTagRepository {
	return &SubscriptionTagRepository{pool: pool}
}
func (r *SubscriptionTagRepository) ListByChatAndURL(ctx context.Context, chatID domain.ChatID, url domain.URL) ([]domain.SubscriptionTag, error) {
	subID, err := r.subscriptionID(ctx, chatID, url)
	if err != nil {
		if errors.Is(err, pkgerrors.ErrSubscriptionNotFound) {
			return nil, nil
		}
		return nil, pkgerrors.WrapErr(pkgerrors.ErrListSubscriptionTags, err)
	}
	rows, err := r.q(ctx).Query(ctx, `
		SELECT id, name, kind
		FROM subscription_tags
		WHERE subscription_id = $1
		ORDER BY id`,
		subID,
	)
	if err != nil {
		return nil, pkgerrors.WrapErr(pkgerrors.ErrListSubscriptionTags, err)
	}
	defer rows.Close()

	var out []domain.SubscriptionTag
	for rows.Next() {
		var t domain.SubscriptionTag
		if scanErr := rows.Scan(&t.ID, &t.Name, &t.Kind); scanErr != nil {
			return nil, pkgerrors.WrapErr(pkgerrors.ErrListSubscriptionTags, scanErr)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *SubscriptionTagRepository) Create(ctx context.Context, chatID domain.ChatID, url domain.URL, name, kind string) error {
	subID, err := r.subscriptionID(ctx, chatID, url)
	if err != nil {
		return err
	}
	_, err = r.q(ctx).Exec(ctx,
		`INSERT INTO subscription_tags (subscription_id, name, kind) VALUES ($1, $2, $3)`,
		subID, name, kind,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return pkgerrors.ErrSubscriptionTagAlreadyExists
		}
		return err
	}
	return nil
}

func (r *SubscriptionTagRepository) Update(ctx context.Context, chatID domain.ChatID, url domain.URL, oldName, newName, kind string) error {
	if oldName == newName {
		return nil
	}
	subID, err := r.subscriptionID(ctx, chatID, url)
	if err != nil {
		return err
	}
	var cnt int
	err = r.q(ctx).QueryRow(ctx,
		`SELECT COUNT(1) FROM subscription_tags WHERE subscription_id = $1 AND name = $2 AND kind = $3`,
		subID, newName, kind,
	).Scan(&cnt)
	if err != nil {
		return err
	}
	if cnt > 0 {
		return pkgerrors.ErrSubscriptionTagAlreadyExists
	}
	tag, err := r.q(ctx).Exec(ctx,
		`UPDATE subscription_tags SET name = $1
		 WHERE subscription_id = $2 AND name = $3 AND kind = $4`,
		newName, subID, oldName, kind,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pkgerrors.ErrSubscriptionTagNotFound
	}
	return nil
}

func (r *SubscriptionTagRepository) Delete(ctx context.Context, chatID domain.ChatID, url domain.URL, name, kind string) error {
	subID, err := r.subscriptionID(ctx, chatID, url)
	if err != nil {
		return err
	}
	tag, err := r.q(ctx).Exec(ctx,
		`DELETE FROM subscription_tags WHERE subscription_id = $1 AND name = $2 AND kind = $3`,
		subID, name, kind,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pkgerrors.ErrSubscriptionTagNotFound
	}
	return nil
}

func (r *SubscriptionTagRepository) BulkInsertForSubscription(ctx context.Context, chatID domain.ChatID, linkID int64, tags []string, filters []string) error {
	if len(tags) == 0 && len(filters) == 0 {
		return nil
	}
	q := r.q(ctx)
	var subID int64
	err := q.QueryRow(ctx,
		`SELECT id FROM subscriptions WHERE chat_id = $1 AND link_id = $2`,
		int64(chatID), linkID,
	).Scan(&subID)
	if errors.Is(err, pgx.ErrNoRows) {
		return pkgerrors.ErrSubscriptionNotFound
	}
	if err != nil {
		return err
	}
	return bulkInsertSubscriptionTags(ctx, q, subID, tags, filters)
}

func bulkInsertSubscriptionTags(ctx context.Context, q PgxQuerier, subID int64, tags []string, filters []string) error {
	if len(tags) == 0 && len(filters) == 0 {
		return nil
	}
	var sb strings.Builder
	args := make([]any, 0, 1+2*(len(tags)+len(filters)))
	args = append(args, subID)
	sb.WriteString("INSERT INTO subscription_tags (subscription_id, name, kind) VALUES ")
	pos := 2
	first := true
	addRow := func(name, kind string) {
		if !first {
			sb.WriteByte(',')
		}
		first = false
		sb.WriteString("($1,$")
		sb.WriteString(strconv.Itoa(pos))
		sb.WriteString(",$")
		sb.WriteString(strconv.Itoa(pos + 1))
		sb.WriteByte(')')
		args = append(args, name, kind)
		pos += 2
	}
	for _, t := range tags {
		addRow(t, "tag")
	}
	for _, f := range filters {
		addRow(f, "filter")
	}
	sb.WriteString(" ON CONFLICT DO NOTHING")
	_, err := q.Exec(ctx, sb.String(), args...)
	return err
}

func (r *SubscriptionTagRepository) q(ctx context.Context) PgxQuerier {
	return querierFromContext(ctx, r.pool)
}

func (r *SubscriptionTagRepository) subscriptionID(ctx context.Context, chatID domain.ChatID, url domain.URL) (int64, error) {
	var id int64
	err := r.q(ctx).QueryRow(ctx, `
		SELECT s.id
		FROM subscriptions s
		JOIN links l ON l.id = s.link_id
		WHERE s.chat_id = $1 AND l.url = $2`,
		int64(chatID), string(url),
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, pkgerrors.ErrSubscriptionNotFound
	}
	return id, err
}

var _ domain.SubscriptionTagRepository = (*SubscriptionTagRepository)(nil)
