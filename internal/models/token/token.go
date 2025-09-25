package token

import (
	"sync"
	"time"
)

type Token struct {
	ID           int       `json:"id"`
	OriginalLink string    `json:"originalLink"`
	ShortLink    string    `json:"shortLink"`
	ViewCount    int       `json:"viewCount"`
	CreatedAt    time.Time `json:"createdAt"`
	mtx          sync.Mutex
}

func NewToken(originalLink string, shortLink string) *Token {
	return &Token{
		OriginalLink: originalLink,
		ShortLink:    shortLink,
		ViewCount:    0,
		CreatedAt:    time.Now(),
	}
}
