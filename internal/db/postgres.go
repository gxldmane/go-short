package db

import (
	"context"
	"errors"
	"link_shortener/internal/config"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewDbPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return pool, nil
}

func UpMigrations(cfg *config.Config, absPath string) error {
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

func DownMigrations(cfg *config.Config, absPath string) error {
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return err
	}

	migrationPath := "file://" + absPath
	m, err := migrate.New(migrationPath, cfg.DbUrl)
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
