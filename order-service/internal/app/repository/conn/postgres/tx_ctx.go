package rcpostgres

import (
	"context"

	"gorm.io/gorm"
)

type contextKeyTx struct{}

func getTxFromCtx(ctx context.Context) *gorm.DB {
	v, _ := ctx.Value(contextKeyTx{}).(*gorm.DB)

	return v
}

func ctxWithTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, contextKeyTx{}, tx)
}
