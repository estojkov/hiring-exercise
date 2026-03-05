package repository

import (
	"context"
	"database/sql"
	"errors"
)

const (
	getShortURLQuery = `
	SELECT long_url
	FROM short_urls
	WHERE code = $1
`
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByCode(ctx context.Context, code string) (*string, bool, error) {
	var longUrl string
	err := r.db.QueryRowContext(ctx, getShortURLQuery, code).Scan(&longUrl)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	return &longUrl, true, nil
}
