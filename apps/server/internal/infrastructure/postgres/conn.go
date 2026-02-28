package postgres

import (
	"context"

	"server/internal/shared/tx"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Querier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgx.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func QuerierFrom(ctx context.Context, pool *pgxpool.Pool) Querier {
	if v, ok := tx.From(ctx); ok {
		if t, ok := v.(pgx.Tx); ok {
			return t
		}
	}
	return pool
}
