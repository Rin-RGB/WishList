package repository_postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"Wishlist/internal/core/logger"
	"Wishlist/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type txCtxKey struct{}

type TxManager struct {
	pool           *pgxpool.Pool
	requestTimeout time.Duration
}

func NewTxManager(pool *pgxpool.Pool, timeout time.Duration) *TxManager {
	return &TxManager{
		pool:           pool,
		requestTimeout: timeout,
	}
}

func (m *TxManager) WithinTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, m.requestTimeout)
	defer cancel()
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		rollbackErr := tx.Rollback(ctx)
		if rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			core_logger.FromContext(ctx).Error("failed to roll back transaction", zap.Error(rollbackErr))
		}
	}()
	txCtx := context.WithValue(ctx, txCtxKey{}, tx)
	if err := fn(txCtx); err != nil {
		return fmt.Errorf("error during transaction: %w", err)
	}
	if err := tx.Commit(txCtx); err != nil {
		return fmt.Errorf("failed to commit changes: %w", err)
	}
	return nil
}

func (m *TxManager) GetExecutor(ctx context.Context) repository.Executor {
	if tx, ok := ctx.Value(txCtxKey{}).(pgx.Tx); ok {
		return tx
	}
	return m.pool
}

func (m *TxManager) GetTimeout() time.Duration {
	return m.requestTimeout
}

var _ repository.TxManager = (*TxManager)(nil)
