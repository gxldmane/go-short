package db

import (
	"context"
	"errors"
	"fmt"
	"link_shortener/internal/config"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewDbPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	if dsn == "" {
		return nil, errors.New("empty DSN")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create db pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	return pool, nil
}

func UpMigrations(cfg *config.Config, absPath string) error {
	if cfg == nil {
		return errors.New("nil config")
	}
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return err
	}
	migrationPath := "file://" + absPath
	m, err := migrate.New(migrationPath, cfg.DbUrl)
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
