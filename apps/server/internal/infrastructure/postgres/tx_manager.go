package postgres

import (
	"context"

	"server/internal/shared/tx"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TxManager struct {
	Pool *pgxpool.Pool
}

var _ tx.Manager = (*TxManager)(nil)

func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	txObj, err := m.Pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	ctx = tx.With(ctx, txObj)

	if err := fn(ctx); err != nil {
		_ = txObj.Rollback(ctx)
		return err
	}
	return txObj.Commit(ctx)
}
