package repositoryorm

import (
	"context"

	"gorm.io/gorm"
)

type ctxKeyGormDB struct{}

func CtxWithGormDB(ctx context.Context, db *gorm.DB) context.Context {
	return context.WithValue(ctx, ctxKeyGormDB{}, db)
}

func gormDB(ctx context.Context, defaultDB *gorm.DB) *gorm.DB {
	if db, ok := ctx.Value(ctxKeyGormDB{}).(*gorm.DB); ok {
		return db.WithContext(ctx)
	}
	return defaultDB.WithContext(ctx)
}

type ormConn struct {
	db *gorm.DB
}

func (o *ormConn) session(ctx context.Context) *gorm.DB {
	return gormDB(ctx, o.db)
}
