package repositorysql

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type SubscriptionRepository struct {
	pool *pgxpool.Pool
}

func NewSQLSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{pool: pool}
}

func (r *SubscriptionRepository) Insert(ctx context.Context, chatID domain.ChatID, linkID int64) (int64, error) {
	q := querierFromContext(ctx, r.pool)
	var id int64
	err := q.QueryRow(ctx,
		`INSERT INTO subscriptions (chat_id, link_id) VALUES ($1, $2) RETURNING id`,
		int64(chatID), linkID,
	).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, pkgerrors.ErrAddLinkAlreadyExists
		}
		return 0, err
	}
	return id, nil
}

func (r *SubscriptionRepository) DeleteByChatAndLink(ctx context.Context, chatID domain.ChatID, linkID int64) (bool, error) {
	q := querierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx,
		`DELETE FROM subscriptions WHERE chat_id = $1 AND link_id = $2`,
		int64(chatID), linkID,
	)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *SubscriptionRepository) CountByLinkID(ctx context.Context, linkID int64) (int64, error) {
	q := querierFromContext(ctx, r.pool)
	var n int64
	err := q.QueryRow(ctx,
		`SELECT COUNT(1) FROM subscriptions WHERE link_id = $1`,
		linkID,
	).Scan(&n)
	if err != nil {
		return 0, err
	}
	return n, nil
}

var _ domain.SubscriptionRepository = (*SubscriptionRepository)(nil)
