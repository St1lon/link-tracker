package repositorysql

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
)

const (
	defaultMaxAttempts = 5
	defaultLimit       = 100
	maxErrorLength     = 1000
	trimmedErrorSuffix = 997
)

type OutboxRepository struct {
	pool *pgxpool.Pool
}

func NewSQLOutboxRepository(pool *pgxpool.Pool) *OutboxRepository {
	return &OutboxRepository{pool: pool}
}

func (r *OutboxRepository) Enqueue(ctx context.Context, event port.OutboxEvent) error {
	q := querierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO outbox_events (topic, message_key, payload, max_attempts)
		VALUES ($1, $2, $3, $4)
	`, event.Topic, event.MessageKey, event.Payload, nonZero(event.MaxAttempts, defaultMaxAttempts))
	return err
}

func (r *OutboxRepository) FetchPending(ctx context.Context, limit int) ([]port.OutboxEvent, error) {
	if limit <= 0 {
		limit = defaultLimit
	}
	q := querierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT id, topic, COALESCE(message_key, ''), payload, attempts, max_attempts
		FROM outbox_events
		WHERE status = 'pending' AND next_attempt_at <= NOW()
		ORDER BY id
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]port.OutboxEvent, 0, limit)
	for rows.Next() {
		var e port.OutboxEvent
		var payload []byte
		if scanErr := rows.Scan(&e.ID, &e.Topic, &e.MessageKey, &payload, &e.Attempts, &e.MaxAttempts); scanErr != nil {
			continue
		}
		e.Payload = append([]byte(nil), payload...)
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *OutboxRepository) MarkSent(ctx context.Context, id int64) error {
	q := querierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		UPDATE outbox_events
		SET status = 'sent', updated_at = NOW()
		WHERE id = $1
	`, id)
	return err
}

func (r *OutboxRepository) MarkRetryOrFail(ctx context.Context, id int64, retryDelay time.Duration, lastError string) error {
	q := querierFromContext(ctx, r.pool)
	sec := int64(retryDelay / time.Second)
	if sec <= 0 {
		sec = 1
	}
	_, err := q.Exec(ctx, `
		UPDATE outbox_events
		SET attempts = attempts + 1,
		    status = CASE WHEN attempts + 1 >= max_attempts THEN 'failed' ELSE 'pending' END,
		    next_attempt_at = CASE WHEN attempts + 1 >= max_attempts THEN next_attempt_at ELSE NOW() + ($2 * INTERVAL '1 second') END,
		    last_error = $3,
		    updated_at = NOW()
		WHERE id = $1
	`, id, sec, trimErr(lastError))
	return err
}

func trimErr(errText string) string {
	if len(errText) <= maxErrorLength {
		return errText
	}
	return fmt.Sprintf("%s...", errText[:trimmedErrorSuffix])
}

func nonZero(v, fallback int) int {
	if v > 0 {
		return v
	}
	return fallback
}

func (r *OutboxRepository) MarkSentBatch(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	q := querierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		UPDATE outbox_events
		SET status = 'sent', updated_at = NOW()
		WHERE id = ANY($1::bigint[])
	`, ids)
	return err
}

var _ port.OutboxRepository = (*OutboxRepository)(nil)
