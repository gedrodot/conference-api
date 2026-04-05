package repository

import (
	"context"

	"conference/internal/repository/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

type txKey struct{}
type BaseRepo struct {
	pool *pgxpool.Pool
	q    postgres.Querier
}
func NewBaseRepo(pool *pgxpool.Pool, q postgres.Querier) *BaseRepo {
	return &BaseRepo{pool: pool, q: q}
}
func (r *BaseRepo) getQueries(ctx context.Context) postgres.Querier {
	if tx, ok := ctx.Value(txKey{}).(postgres.Querier); ok {
		return tx
	}
	return r.q
}
func (r *BaseRepo) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qWithTx := postgres.New(tx)
	ctxWithTx := context.WithValue(ctx, txKey{}, qWithTx)
	if err := fn(ctxWithTx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}