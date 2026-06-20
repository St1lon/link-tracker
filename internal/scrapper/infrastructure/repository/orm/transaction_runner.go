package repositoryorm

import (
	"context"

	"gorm.io/gorm"
)

type TransactionRunner struct {
	DB *gorm.DB
}

func NewOrmTransactionRunner(db *gorm.DB) *TransactionRunner {
	return &TransactionRunner{DB: db}
}

func (r *TransactionRunner) Run(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ctxTx := CtxWithGormDB(ctx, tx)
		return fn(ctxTx)
	})
}
