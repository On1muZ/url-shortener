package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"shortener/internal/domain"

	"github.com/jmoiron/sqlx"
)

type URLRepo struct {
	db  *sqlx.DB
	log *slog.Logger
}

func NewURLRepo(db *sqlx.DB, log *slog.Logger) *URLRepo {
	return &URLRepo{db: db, log: log}
}

func (r *URLRepo) Create(ctx context.Context, u *domain.URL) error {
	query := `INSERT INTO urls (short_code, original_url) VALUES ($1, $2)
	RETURNING id, clicks, created_at`
	row := r.db.QueryRowxContext(ctx, query, u.ShortCode, u.OriginalURL)
	if err := row.Scan(&u.ID, &u.Clicks, &u.CreatedAt); err != nil {
		return fmt.Errorf("insert url: %w", err)
	}
	r.log.Debug("inserted new raw into urls database", slog.Any("url_data", u))
	return nil
}

func (r *URLRepo) GetByShortCode(ctx context.Context, shortCode string) (*domain.URL, error) {
	query := "SELECT * FROM urls WHERE short_code = $1"
	var u domain.URL
	err := r.db.GetContext(ctx, &u, query, shortCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get url by short code: %w", err)
	}
	r.log.Debug("got url from urls database", slog.Any("url_data", u))
	return &u, nil
}

func (r *URLRepo) AddClicks(ctx context.Context, shortCode string, amount int) error {
	query := `UPDATE urls SET clicks = clicks + $1 WHERE short_code = $2`
	_, err := r.db.ExecContext(ctx, query, amount, shortCode)
	if err != nil {
		return fmt.Errorf("add clicks: %w", err)
	}
	r.log.Info("flushed clicks to db", slog.String("short_code", shortCode), slog.Int("added", amount))
	return nil
}
