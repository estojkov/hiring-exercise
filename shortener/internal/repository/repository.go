package repository

import (
	"context"
	"database/sql"
	"errors"
)

const (
	saveShortURLQuery = `
	INSERT INTO short_urls (code, long_url)
	VALUES ($1, $2)
	ON CONFLICT (long_url) DO NOTHING
`
	getShortURLQuery = `
	SELECT long_url
	FROM short_urls
	WHERE code = $1
`
	findByURLQuery = `
	SELECT code
	FROM short_urls
	WHERE long_url = $1
`
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Save inserts a new short URL. Returns (true, nil) if inserted,
// (false, nil) if the long_url already exists (ON CONFLICT DO NOTHING).
func (r *Repository) Save(ctx context.Context, originalUrl string, shortCode string) (bool, error) {
	result, err := r.db.ExecContext(ctx, saveShortURLQuery, shortCode, originalUrl)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

func (r *Repository) FindByURL(ctx context.Context, longURL string) (*string, bool, error) {
	var code string
	err := r.db.QueryRowContext(ctx, findByURLQuery, longURL).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	return &code, true, nil
}
