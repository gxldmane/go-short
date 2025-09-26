package postgres

import (
	"context"
	"errors"
	"link_shortener/internal/models/token"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockPgxPool struct {
	mock.Mock
}

func (m *MockPgxPool) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	argsMock := m.Called(ctx, sql, args)
	return argsMock.Get(0).(pgx.Row)
}

func TestCreateToken(t *testing.T) {
	ctx := context.Background()
	mockPool := new(MockPgxPool)
	repo := NewTokenPostgresRepo(mockPool)

	tk := &token.Token{
		OriginalLink: "https://example.com",
		ShortLink:    "abc123",
	}

	mockRow := new(MockRow)
	mockRow.On("Scan", mock.Anything).Run(func(args mock.Arguments) {
		id := args.Get(0).(*int)
		*id = 1
	}).Return(nil)

	mockPool.On("QueryRow", ctx, queryCreateToken, []interface{}{tk.OriginalLink, tk.ShortLink}).Return(mockRow)

	id, err := repo.CreateToken(ctx, tk)

	assert.NoError(t, err)
	assert.Equal(t, 1, id)
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestCheckTokenExists(t *testing.T) {
	ctx := context.Background()
	mockPool := new(MockPgxPool)
	repo := NewTokenPostgresRepo(mockPool)

	ogLink := "https://example.com"
	expectedToken := &token.Token{
		ID:           1,
		OriginalLink: ogLink,
		ShortLink:    "abc123",
		ViewCount:    0,
		CreatedAt:    time.Now(),
	}

	mockRow := new(MockRow)
	mockRow.On("Scan", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			id := args.Get(0).(*int)
			original := args.Get(1).(*string)
			short := args.Get(2).(*string)
			count := args.Get(3).(*int)
			created := args.Get(4).(*time.Time)
			*id = expectedToken.ID
			*original = expectedToken.OriginalLink
			*short = expectedToken.ShortLink
			*count = expectedToken.ViewCount
			*created = expectedToken.CreatedAt
		}).Return(nil)

	mockPool.On("QueryRow", ctx, queryCheckTokenExists, []interface{}{ogLink}).Return(mockRow)

	result, err := repo.CheckTokenExists(ctx, ogLink)

	assert.NoError(t, err)
	assert.Equal(t, expectedToken.ID, result.ID)
	assert.Equal(t, expectedToken.OriginalLink, result.OriginalLink)
	assert.Equal(t, expectedToken.ShortLink, result.ShortLink)
	assert.Equal(t, expectedToken.ViewCount, result.ViewCount)
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestCheckTokenExists_NotFound(t *testing.T) {
	ctx := context.Background()
	mockPool := new(MockPgxPool)
	repo := NewTokenPostgresRepo(mockPool)

	ogLink := "https://example.com"

	mockRow := new(MockRow)
	mockRow.On("Scan", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(pgx.ErrNoRows)

	mockPool.On("QueryRow", ctx, queryCheckTokenExists, []interface{}{ogLink}).Return(mockRow)

	result, err := repo.CheckTokenExists(ctx, ogLink)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, errors.Is(err, pgx.ErrNoRows))
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestGetTokenByShortLink(t *testing.T) {
	ctx := context.Background()
	mockPool := new(MockPgxPool)
	repo := NewTokenPostgresRepo(mockPool)

	shortLink := "abc123"
	expectedToken := &token.Token{
		ID:           1,
		OriginalLink: "https://example.com",
		ShortLink:    shortLink,
		ViewCount:    1,
	}

	mockRow := new(MockRow)
	mockRow.On("Scan", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			id := args.Get(0).(*int)
			original := args.Get(1).(*string)
			short := args.Get(2).(*string)
			count := args.Get(3).(*int)
			*id = expectedToken.ID
			*original = expectedToken.OriginalLink
			*short = expectedToken.ShortLink
			*count = expectedToken.ViewCount
		}).Return(nil)

	mockPool.On("QueryRow", ctx, queryGetTokenByShortLink, []interface{}{shortLink}).Return(mockRow)

	result, err := repo.GetTokenByShortLink(ctx, shortLink)

	assert.NoError(t, err)
	assert.Equal(t, expectedToken.ID, result.ID)
	assert.Equal(t, expectedToken.OriginalLink, result.OriginalLink)
	assert.Equal(t, expectedToken.ShortLink, result.ShortLink)
	assert.Equal(t, expectedToken.ViewCount, result.ViewCount)
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

func TestGetTokenByShortLink_NotFound(t *testing.T) {
	ctx := context.Background()
	mockPool := new(MockPgxPool)
	repo := NewTokenPostgresRepo(mockPool)

	shortLink := "abc123"

	mockRow := new(MockRow)
	mockRow.On("Scan", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(pgx.ErrNoRows)

	mockPool.On("QueryRow", ctx, queryGetTokenByShortLink, []interface{}{shortLink}).Return(mockRow)

	result, err := repo.GetTokenByShortLink(ctx, shortLink)

	assert.Error(t, err)
	assert.NotNil(t, result)
	assert.Contains(t, err.Error(), "no rows in result set")
	mockPool.AssertExpectations(t)
	mockRow.AssertExpectations(t)
}

type MockRow struct {
	mock.Mock
}

func (m *MockRow) Scan(dest ...interface{}) error {
	args := m.Called(dest...)
	return args.Error(0)
}
