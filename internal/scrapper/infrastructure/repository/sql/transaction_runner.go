package repositorysql

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRunner struct {
	Pool *pgxpool.Pool
}

func NewSQLTransactionRunner(pool *pgxpool.Pool) *TransactionRunner {
	return &TransactionRunner{Pool: pool}
}

func (r *TransactionRunner) Run(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }() // rollback is no-op after commit

	ctxTx := CtxWithPgxTx(ctx, tx)
	if fnErr := fn(ctxTx); fnErr != nil {
		return fnErr
	}
	return tx.Commit(ctx)
}
