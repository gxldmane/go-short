package services

import (
	"context"
	"link_shortener/internal/models/token"
	"log/slog"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) CreateToken(ctx context.Context, token *token.Token) (int, error) {
	args := m.Called(ctx, token)

	return args.Int(0), args.Error(1)
}

func (m *MockRepository) CheckTokenExists(ctx context.Context, shortLink string) (*token.Token, error) {
	args := m.Called(ctx, shortLink)
	return args.Get(0).(*token.Token), args.Error(1)
}

func (m *MockRepository) GetTokenByShortLink(ctx context.Context, shortLink string) (*token.Token, error) {
	args := m.Called(ctx, shortLink)
	return args.Get(0).(*token.Token), args.Error(1)
}

func setupTest(t *testing.T) (*TokenService, *MockRepository) {
	logger := slog.Default()
	mockRepo := &MockRepository{}
	svc := NewTokenService("localhost", "8080", logger, mockRepo)
	return svc, mockRepo
}

func TestCreateToken(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, mockRepo := setupTest(t)
		ctx := context.Background()
		url := "https://example.com"

		mockRepo.On("CheckTokenExists", ctx, url).Return((*token.Token)(nil), nil)
		mockRepo.On("CreateToken", ctx, mock.Anything).Return(1, nil)

		tk, err := svc.CreateToken(ctx, url)
		assert.NoError(t, err)
		assert.NotNil(t, tk)
		assert.Equal(t, 1, tk.ID)
		assert.Equal(t, "https://example.com", tk.OriginalLink)
		assert.Contains(t, tk.ShortLink, svc.Domain)
		assert.Equal(t, 1, tk.ID)
		mockRepo.AssertExpectations(t)
	})

	t.Run("existing token", func(t *testing.T) {
		svc, mockRepo := setupTest(t)
		ctx := context.Background()
		url := "https://example.com"
		existingToken := &token.Token{
			ID:           1,
			OriginalLink: url,
			ShortLink:    "http://localhost:8080/abcd1234",
			ViewCount:    0,
		}

		mockRepo.On("CheckTokenExists", ctx, url).Return(existingToken, nil)

		tk, err := svc.CreateToken(ctx, url)
		assert.NoError(t, err)
		assert.NotNil(t, tk)
		assert.Equal(t, existingToken, tk)
		mockRepo.AssertExpectations(t)
	})

	t.Run("empty URL", func(t *testing.T) {
		svc, _ := setupTest(t)
		ctx := context.Background()
		url := ""

		_, err := svc.CreateToken(ctx, url)
		assert.Error(t, err)
	})

	t.Run("nil context", func(t *testing.T) {
		svc, _ := setupTest(t)
		var ctx context.Context = nil
		url := "https://example.com"

		_, err := svc.CreateToken(ctx, url)
		assert.Error(t, err)
	})
}

func TestShortUrl(t *testing.T) {
	service := &TokenService{
		Domain:    "http://localhost:8080",
		logger:    nil,
		tokenRepo: &MockRepository{},
	}
	longUrl := "https://example.com"
	short := shortUrl(service, longUrl)
	if short == "" {
		t.Errorf("expected non-empty short URL, got empty string")
	}
	if !strings.Contains(short, service.Domain) {
		t.Errorf("expected short URL to contain domain %s, got %s", service.Domain, short)
	}
}

func TestShortUrlUniqueness(t *testing.T) {
	service := &TokenService{
		Domain:    "http://localhost:8080",
		logger:    nil,
		tokenRepo: &MockRepository{},
	}
	longUrl1 := "https://example.com/page1"
	longUrl2 := "https://example.com/page2"
	short1 := shortUrl(service, longUrl1)
	short2 := shortUrl(service, longUrl2)
	if short1 == short2 {
		t.Errorf("expected different short URLs for different long URLs, got identical: %s", short1)
	}
}

func TestGetUrlByShort(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, mockRepo := setupTest(t)
		ctx := context.Background()
		shortId := "abcd1234"
		shortLink := svc.Domain + "/" + shortId
		expectedToken := &token.Token{
			ID:           1,
			OriginalLink: "https://example.com",
			ShortLink:    shortLink,
			ViewCount:    10,
		}

		mockRepo.On("GetTokenByShortLink", ctx, shortLink).Return(expectedToken, nil)

		ogUrl, err := svc.GetUrlByShort(ctx, shortId)
		assert.NoError(t, err)
		assert.Equal(t, expectedToken.OriginalLink, ogUrl)
		mockRepo.AssertExpectations(t)
	})

	t.Run("empty shortId", func(t *testing.T) {
		svc, _ := setupTest(t)
		ctx := context.Background()
		shortId := ""

		_, err := svc.GetUrlByShort(ctx, shortId)
		assert.Error(t, err)
	})

	t.Run("nil context", func(t *testing.T) {
		svc, _ := setupTest(t)
		var ctx context.Context = nil
		shortId := "abcd1234"

		_, err := svc.GetUrlByShort(ctx, shortId)
		assert.Error(t, err)
	})

	t.Run("token not found", func(t *testing.T) {
		svc, mockRepo := setupTest(t)
		ctx := context.Background()
		shortId := "nonexistent"
		shortLink := svc.Domain + "/" + shortId

		mockRepo.On("GetTokenByShortLink", ctx, shortLink).Return((*token.Token)(nil), pgx.ErrNoRows)

		_, err := svc.GetUrlByShort(ctx, shortId)
		assert.Error(t, err)
		assert.Equal(t, pgx.ErrNoRows, err)
		mockRepo.AssertExpectations(t)

	})

}
