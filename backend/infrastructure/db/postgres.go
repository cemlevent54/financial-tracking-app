package db

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context) (*pgxpool.Pool, error) {
	dbURL := os.Getenv("DATABASE_POOL_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_POOL_URL is not set in environment")
	}

	config, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse db config: %w", err)
	}

	// Supabase pooler (Supavisor) transaction modunda çalışır: istekler arasında
	// fiziksel bağlantı değişebilir, bu yüzden pgx'in varsayılan server-side
	// prepared statement cache'i "prepared statement ... does not exist" hatasına
	// yol açar (SPEC §1.4). Simple protocol'e geçilerek prepared statement
	// kullanımı tamamen kapatılır.
	config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to db: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("db ping failed: %w", err)
	}

	return pool, nil
}
