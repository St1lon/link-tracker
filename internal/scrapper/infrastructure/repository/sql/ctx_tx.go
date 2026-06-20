package repositorysql

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ctxKeyPgxTx struct{}

// CtxWithPgxTx сохраняет pgx.Tx в context для вызовов репозиториев внутри транзакции.
func CtxWithPgxTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, ctxKeyPgxTx{}, tx)
}

// PgxQuerier — pool или активная транзакция.
type PgxQuerier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func querierFromContext(ctx context.Context, pool *pgxpool.Pool) PgxQuerier {
	if tx, ok := ctx.Value(ctxKeyPgxTx{}).(pgx.Tx); ok {
		return tx
	}
	return pool
}
