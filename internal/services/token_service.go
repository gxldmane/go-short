package services

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"link_shortener/internal/models/token"
	"link_shortener/internal/repository/token/postgres"
	"log/slog"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

type TokenService struct {
	Domain    string
	logger    *slog.Logger
	mtx       sync.RWMutex
	tokenRepo postgres.Repository
}

func NewTokenService(domain string, port string, logger *slog.Logger, repository postgres.Repository) *TokenService {
	return &TokenService{
		Domain:    domain + ":" + port,
		logger:    logger,
		tokenRepo: repository,
	}
}

func (t *TokenService) CreateToken(ctx context.Context, url string) (*token.Token, error) {
	if url == "" {
		return nil, errors.New("url is empty")
	}
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	t.mtx.RLock()
	existedToken, err := t.tokenRepo.CheckTokenExists(ctx, url)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.mtx.RUnlock()
		return nil, err
	}
	if existedToken != nil {
		t.mtx.RUnlock()
		return existedToken, nil
	}
	t.mtx.RUnlock()

	tk := token.NewToken(url, shortUrl(t, url))

	t.mtx.Lock()
	defer t.mtx.Unlock()

	id, err := t.tokenRepo.CreateToken(ctx, tk)
	if err != nil {
		return nil, err
	}
	tk.ID = id
	return tk, nil
}

func shortUrl(t *TokenService, longUrl string) string {
	hash := md5.Sum([]byte(longUrl))
	shortId := hex.EncodeToString(hash[:])[:8]

	shortUrl := t.Domain + "/" + shortId
	return shortUrl
}

func (t *TokenService) GetUrlByShort(ctx context.Context, shortId string) (string, error) {
	if shortId == "" {
		return "", errors.New("shortId is empty")
	}
	if ctx == nil {
		return "", errors.New("nil context")
	}
	t.mtx.RLock()
	defer t.mtx.RUnlock()
	shortLink := t.Domain + "/" + shortId
	tk, err := t.tokenRepo.GetTokenByShortLink(ctx, shortLink)

	if err != nil {
		return "", err
	}
	return tk.OriginalLink, nil
}
