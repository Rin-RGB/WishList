package repository_postgres

import (
	"context"
	"fmt"
	"net"
	"net/url"

	"Wishlist/internal/core/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, cfg *core_config.DatabaseConfig) (*pgxpool.Pool, error) {
	connString := getConnectionString(cfg)

	newPool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("failed to create pgx pool: %w", err)
	}
	if err := newPool.Ping(ctx); err != nil {
		newPool.Close()
		return nil, fmt.Errorf("failed to ping created pool: %w", err)
	}
	return newPool, nil
}

func PoolShutdown(ctx context.Context, pool *pgxpool.Pool) error {
	closed := make(chan struct{})

	go func() {
		pool.Close()
		close(closed)
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("waiting for pool shutdown: %w", ctx.Err())
	case <-closed:
		return nil
	}
}

func getConnectionString(cfg *core_config.DatabaseConfig) string {
	connectionURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   net.JoinHostPort(cfg.Host, cfg.Port),
		Path:   "/" + cfg.Name,
	}
	query := connectionURL.Query()
	query.Set("sslmode", cfg.SSLMode)
	query.Set("TimeZone", "UTC")
	connectionURL.RawQuery = query.Encode()
	return connectionURL.String()
}
