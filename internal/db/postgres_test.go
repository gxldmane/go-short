package db

import (
	"context"
	"link_shortener/internal/config"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDbPool(t *testing.T) {
	tests := []struct {
		name    string
		ctx     context.Context
		dsn     string
		wantErr bool
	}{
		{
			name:    "invalid DSN",
			ctx:     context.Background(),
			dsn:     "invalid-dsn",
			wantErr: true,
		},
		{
			name:    "empty DSN",
			ctx:     context.Background(),
			dsn:     "",
			wantErr: true,
		},
		{
			name:    "nil context",
			ctx:     nil,
			dsn:     "postgres://user:pass@localhost/db",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewDbPool(tt.ctx, tt.dsn)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, got)
				got.Close()
			}
		})
	}
}

func TestUpMigrations(t *testing.T) {
	tests := []struct {
		name     string
		cfg      *config.Config
		absPath  string
		wantErr  bool
		setupDir bool
	}{
		{
			name: "non-existent migration path",
			cfg: &config.Config{
				DbUrl: "postgres://user:pass@localhost/db",
			},
			absPath: "/non/existent/path",
			wantErr: true,
		},
		{
			name: "empty migration path",
			cfg: &config.Config{
				DbUrl: "postgres://user:pass@localhost/db",
			},
			absPath: "",
			wantErr: true,
		},
		{
			name: "nil config",
			cfg:  nil,
			absPath: func() string {
				dir := t.TempDir()
				return dir
			}(),
			wantErr: true,
		},
		{
			name: "existing directory but invalid db url",
			cfg: &config.Config{
				DbUrl: "invalid-db-url",
			},
			absPath: func() string {
				dir := t.TempDir()
				return dir
			}(),
			wantErr: true,
		},
		{
			name: "valid directory with valid config",
			cfg: &config.Config{
				DbUrl: "postgres://user:pass@localhost:5432/testdb?sslmode=disable",
			},
			setupDir: true,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var absPath string
			if tt.setupDir {
				dir := t.TempDir()
				migrationFile := filepath.Join(dir, "001_init.up.sql")
				err := os.WriteFile(migrationFile, []byte("CREATE TABLE test (id INT);"), 0644)
				require.NoError(t, err)
				absPath = dir
			} else {
				absPath = tt.absPath
			}

			err := UpMigrations(tt.cfg, absPath)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
