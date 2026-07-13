package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("url not found")

type URL struct {
	ID          uuid.UUID `db:"id"`
	ShortCode   string    `db:"short_code"`
	OriginalURL string    `db:"original_url"`
	Clicks      int       `db:"clicks"`
	CreatedAt   time.Time `db:"created_at"`
}

type URLRepository interface {
	Create(ctx context.Context, u *URL) error
	GetByShortCode(ctx context.Context, code string) (*URL, error)
	AddClicks(ctx context.Context, code string, amount int) error
}

var ErrCacheMiss = errors.New("url not found in cache")

type URLCache interface {
	Set(ctx context.Context, shortCode string, originalURL string, ttl time.Duration) error
	Get(ctx context.Context, shortCode string) (string, error)
	IsPopular(ctx context.Context, shortCode string) (bool, error)
}
