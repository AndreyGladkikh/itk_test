package postgres

import (
	"aglad/itktest/internal/wallet/infra/config"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(cfg config.Config) (*pgxpool.Pool, func(), error) {
	pgxPoolConfig, err := pgxpool.ParseConfig(cfg.DB.DSN)
	if err != nil {
		return nil, func() {}, fmt.Errorf("parse pgx pool config: %w", err)
	}

	pgxPoolConfig.MaxConnLifetime = 1 * time.Hour
	pgxPoolConfig.MaxConnIdleTime = 5 * time.Minute
	pgxPoolConfig.MaxConns = 50

	pool, err := pgxpool.NewWithConfig(context.Background(), pgxPoolConfig)
	if err != nil {
		return nil, func() {}, fmt.Errorf("create pgx pool: %w", err)
	}
	cleanup := func() {
		pool.Close()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		return nil, cleanup, fmt.Errorf("database ping: %w", err)
	}

	return pool, cleanup, nil
}
