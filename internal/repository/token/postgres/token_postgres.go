package postgres

import (
	"context"
	"errors"
	"fmt"
	"link_shortener/internal/models/token"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	CreateToken(ctx context.Context, token *token.Token) (int, error)
	CheckTokenExists(ctx context.Context, shortLink string) (*token.Token, error)
	GetTokenByShortLink(ctx context.Context, shortLink string) (*token.Token, error)
}

type tokenPostgresRepo struct {
	pool *pgxpool.Pool
}

const (
	queryCreateToken = `
		INSERT INTO tokens (original_link, short_link)
		VALUES ($1, $2)
		RETURNING id`
	queryCheckTokenExists = `
		SELECT id, original_link, short_link, view_count, created_at
		FROM tokens
		WHERE original_link = $1`
	queryGetTokenByShortLink = `
		UPDATE tokens
		SET view_count = view_count + 1
		WHERE short_link = $1
		RETURNING id, original_link, short_link, view_count`
)

func NewTokenPostgresRepo(pool *pgxpool.Pool) Repository {
	return &tokenPostgresRepo{pool: pool}
}

func (t *tokenPostgresRepo) CreateToken(ctx context.Context, token *token.Token) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	conn, err := t.pool.Acquire(ctx)
	if err != nil {
		return 0, err
	}
	defer conn.Release()

	var id int
	if err := conn.QueryRow(ctx, queryCreateToken, token.OriginalLink, token.ShortLink).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (t *tokenPostgresRepo) CheckTokenExists(ctx context.Context, shortLink string) (*token.Token, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	conn, err := t.pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	tk := &token.Token{}
	err = conn.QueryRow(ctx, queryCheckTokenExists, shortLink).Scan(
		&tk.ID, &tk.OriginalLink, &tk.ShortLink, &tk.ViewCount, &tk.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return tk, nil
}

func (t *tokenPostgresRepo) GetTokenByShortLink(ctx context.Context, shortLink string) (*token.Token, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	conn, err := t.pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	tk := &token.Token{}
	err = conn.QueryRow(ctx, queryGetTokenByShortLink, shortLink).Scan(
		&tk.ID, &tk.OriginalLink, &tk.ShortLink, &tk.ViewCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return tk, fmt.Errorf("token not found for short URL: %s", shortLink)
	}
	if err != nil {
		return tk, err
	}
	return tk, nil
}
